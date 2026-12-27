// Copyright 2020-2026 Politecnico di Torino
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package crownjob

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/klog/v2"
	"k8s.io/utils/clock"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
	kueuev1beta2 "sigs.k8s.io/kueue/apis/kueue/v1beta2"

	clv1alpha1 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha1"
	ctrlcommon "github.com/netgroup-polito/CrownLabs/operators/pkg/controller/common"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/utils"
)

// QueueReconciler reconciles the job queue of a Workspace: the ResourceFlavor shared by every job queue, the
// WorkloadPriorityClass of the jobs of the Workspace and its ClusterQueue, the root Cohort of the job queues when there
// is a job capacity, and the condition QueueReady of the Workspace. The LocalQueues are applied by the CrownJob
// controller, right before each Job.
type QueueReconciler struct {
	client.Client
	// APIReader reads, without cache, the ResourceFlavor shared by every job queue, which the controller does not watch:
	// a read through the cache would start an informer of every ResourceFlavor of the cluster. It also reads the
	// ClusterQueues and the root Cohort before the quotas of the shared pool change: the cache may not show yet what the
	// last reconcile applied.
	APIReader   client.Reader
	TargetLabel ctrlcommon.KVLabel
	// Capacity is the job capacity, shared by the job queues through the root Cohort (empty: nothing is shared, and the
	// ClusterQueues have no Cohort).
	Capacity corev1.ResourceList
	// Clock tells the time, to find the override window in force (nil: the real clock).
	Clock clock.PassiveClock

	// This function, if configured, is deferred at the beginning of the Reconcile.
	// Specifically, it is meant to be set to GinkgoRecover during the tests,
	// in order to lead to a controlled failure in case the Reconcile panics.
	ReconcileDeferHook func()
}

// poolLock serializes the reconciles of the job queues that change the quotas of the shared pool: each one reads the
// ClusterQueues and the root Cohort, computes the new quotas and applies them, so that two Workspaces never take the
// same free part of the capacity. One operator runs the controller at a time (leader election).
var poolLock sync.Mutex

// SetupWithManager registers a new controller for the job queues of the Workspaces. It is named explicitly,
// since the Workspace controller already takes the default name derived from the Workspace kind. The ClusterQueues
// and the WorkloadPriorityClasses are watched to restore them if changed or deleted; the ClusterQueues, not on the
// status updates written by Kueue. With a job capacity, a change of the quotas of any ClusterQueue (or its deletion),
// and of the root Cohort, reconciles the job queues of every Workspace, since they share the pool.
func (r *QueueReconciler) SetupWithManager(mgr ctrl.Manager, concurrency int) error {
	pred, err := r.TargetLabel.GetPredicate()
	if err != nil {
		return fmt.Errorf("error creating predicate for the crownjob queue controller: %w", err)
	}
	// A change of the spec, a creation or a deletion; not the status updates written by Kueue.
	quotasChanged := predicate.GenerationChangedPredicate{}

	return ctrl.NewControllerManagedBy(mgr).
		Named("crownjob-queue").
		For(&clv1alpha1.Workspace{}, builder.WithPredicates(pred)).
		Owns(&kueuev1beta2.ClusterQueue{}, builder.WithPredicates(predicate.GenerationChangedPredicate{})).
		Owns(&kueuev1beta2.WorkloadPriorityClass{}).
		Watches(&kueuev1beta2.ClusterQueue{}, handler.EnqueueRequestsFromMapFunc(r.poolMembers), builder.WithPredicates(quotasChanged)).
		Watches(&kueuev1beta2.Cohort{}, handler.EnqueueRequestsFromMapFunc(r.poolMembers), builder.WithPredicates(quotasChanged)).
		WithOptions(controller.Options{
			MaxConcurrentReconciles: concurrency,
		}).
		WithLogConstructor(utils.LogConstructor(mgr.GetLogger(), "CrownJobQueue")).
		Complete(r)
}

// Reconcile reconciles the job queue of a Workspace.
func (r *QueueReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	if r.ReconcileDeferHook != nil {
		defer r.ReconcileDeferHook()
	}

	log := ctrl.LoggerFrom(ctx, "workspace", req.Name)
	ctx = ctrl.LoggerInto(ctx, log)

	var workspace clv1alpha1.Workspace
	if err := r.Get(ctx, req.NamespacedName, &workspace); err != nil {
		if !kerrors.IsNotFound(err) {
			log.Error(err, "failed retrieving workspace")
		}
		// The ClusterQueue of a deleted Workspace is removed by the garbage collector.
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	if !r.TargetLabel.IsIncluded(workspace.Labels) {
		log.V(utils.LogDebugLevel).Info("workspace is not responsibility of this controller, skipping reconcile")
		return ctrl.Result{}, nil
	}
	if !workspace.GetDeletionTimestamp().IsZero() {
		return ctrl.Result{}, nil
	}

	if len(r.Capacity) == 0 {
		if err := r.enforceCohortAbsence(ctx); err != nil {
			return ctrl.Result{}, err
		}
	}

	if workspace.Spec.JobOptions == nil {
		if err := r.enforceAbsence(ctx, &workspace, &kueuev1beta2.ClusterQueue{}, forge.CrownJobQueueName(workspace.Name)); err != nil {
			return ctrl.Result{}, err
		}
		if err := r.enforceAbsence(ctx, &workspace, &kueuev1beta2.WorkloadPriorityClass{}, forge.CrownJobPriorityClassName(workspace.Name)); err != nil {
			return ctrl.Result{}, err
		}
		return ctrl.Result{}, r.removeQueueReady(ctx, &workspace)
	}

	if err := r.enforceResourceFlavor(ctx); err != nil {
		return ctrl.Result{}, err
	}

	// A name too long for the label values of the Jobs: the class and the queue are applied anyway, but no job can use
	// them (each CrownJob is refused). This reason takes precedence over ApplyFailed, since it does not change by itself.
	nameErr := forge.CrownJobCheckWorkspaceName(workspace.Name)

	// The priority class is applied before the queue: Kueue never admits a Job that names a missing class.
	priorityClass := forge.KueueWorkloadPriorityClass(&workspace)
	priorityClassName := forge.CrownJobPriorityClassName(workspace.Name)
	if err := r.Apply(ctx, priorityClass, client.FieldOwner(forge.CrownJobFieldManager), client.ForceOwnership); err != nil {
		log.Error(err, "failed to apply the priority class", "workloadpriorityclass", klog.KRef("", priorityClassName))
		return ctrl.Result{}, r.applyFailed(ctx, &workspace, nameErr, "WorkloadPriorityClass", priorityClassName, err)
	}
	log.Info("priority class enforced", "workloadpriorityclass", klog.KRef("", priorityClassName), "value", *priorityClass.Value)

	// The limits in force now: the defaults, changed by the first override window that covers now (in UTC). The
	// Workspace is reconciled again right after the next start or end of a window.
	now := r.now()
	limits := forge.JobLimitsAt(workspace.Spec.JobOptions, now)
	window := ""
	if i := forge.JobWindowAt(workspace.Spec.JobOptions, now); i >= 0 {
		window = forge.FormatJobWindow(i, &workspace.Spec.JobOptions.OverrideWindows[i])
	}
	result := ctrl.Result{}
	if next, found := forge.JobNextBoundary(workspace.Spec.JobOptions, now); found {
		result.RequeueAfter = next.Sub(now) + requeueWindowMargin
	}

	clusterQueueName := forge.CrownJobQueueName(workspace.Name)
	refusal, kind, err := r.enforceQueue(ctx, &workspace, &limits, window)
	if err != nil {
		name := clusterQueueName
		if kind == "Cohort" {
			name = forge.CrownJobCohortName
		}
		return ctrl.Result{}, r.applyFailed(ctx, &workspace, nameErr, kind, name, err)
	}

	if nameErr != nil {
		return result, r.setQueueReady(ctx, &workspace, metav1.ConditionFalse, QueueReasonNameTooLong, nameErr.Error())
	}
	if refusal != nil {
		log.Info("job queue not changed", "clusterqueue", klog.KRef("", clusterQueueName), "reason", refusal.reason, "message", refusal.message)
		return result, r.setQueueReady(ctx, &workspace, metav1.ConditionFalse, refusal.reason, refusal.message)
	}
	return result, r.setQueueReady(ctx, &workspace, metav1.ConditionTrue, QueueReasonQueueCreated,
		fmt.Sprintf(msgQueueCreated, clusterQueueName, priorityClassName))
}

// now returns the time of the clock of the controller.
func (r *QueueReconciler) now() time.Time {
	if r.Clock == nil {
		return time.Now()
	}
	return r.Clock.Now()
}

// queueRefusal is why the ClusterQueue of a Workspace was left as it is (or not created): the reason and the message of
// the condition QueueReady.
type queueRefusal struct {
	reason, message string
}

// enforceQueue applies the ClusterQueue of the given Workspace, with the given limits in force, unless their requests
// exceed them or, with a job capacity, leave out cpu or memory, or grow beyond what the other job queues leave free: then
// nothing is applied, and the refusal says why (WindowDoesNotFit when the limits in force come from the given override
// window, formatted; empty for the defaults). The windows are best effort: a window that does not fit leaves the queue as
// it is. With a job capacity, the ClusterQueue is a member of the root Cohort, and the quotas of both
// change in two phases, under poolLock: first every quota that goes down (the Cohort when the requests of the Workspace
// grow, the ClusterQueue when they shrink), then every quota that goes up, so that the pool never holds more than the
// capacity. On an error, it returns the kind of the object that could not be applied.
func (r *QueueReconciler) enforceQueue(ctx context.Context, workspace *clv1alpha1.Workspace,
	limits *clv1alpha1.QueueLimits, window string) (*queueRefusal, string, error) {
	if name, requested, limit, found := forge.KueueRequestsAboveLimits(limits); found {
		queueExists, err := r.queueExists(ctx, workspace.Name)
		if err != nil {
			return nil, "ClusterQueue", err
		}
		limitText := msgNotListed
		if limit != nil {
			limitText = limit.String()
		}
		return &queueRefusal{reason: QueueReasonRequestsAboveLimits, message: fmt.Sprintf(msgRequestsAboveLimits,
			requested.String(), name, limitText, keptOrNotCreated(queueExists))}, "", nil
	}

	if reserved, missing := forge.KueueRequestsMissing(limits, r.Capacity); len(missing) > 0 {
		queueExists, err := r.queueExists(ctx, workspace.Name)
		if err != nil {
			return nil, "ClusterQueue", err
		}
		during := ""
		if window != "" {
			during = fmt.Sprintf(msgDuringWindow, window)
		}
		return &queueRefusal{reason: QueueReasonRequestsIncomplete, message: fmt.Sprintf(msgRequestsIncomplete,
			joinResourceNames(reserved), during, joinResourceNames(missing), keptOrNotCreated(queueExists))}, "", nil
	}

	desired := forge.KueueClusterQueueQuotas(limits, r.Capacity)
	if len(r.Capacity) == 0 {
		return nil, "ClusterQueue", r.applyClusterQueue(ctx, workspace, desired, false, "")
	}

	poolLock.Lock()
	defer poolLock.Unlock()

	pool, err := r.readPool(ctx, workspace.Name)
	if err != nil {
		return nil, "ClusterQueue", err
	}
	var current []forge.KueueResourceQuota
	if pool.queueInCohort {
		current = pool.queueQuotas
	}
	if name, requested, free, found := forge.KueueRequestsNotFitting(r.Capacity, pool.othersRequests, current, desired); found {
		capacity := r.Capacity[name]
		if window != "" {
			return &queueRefusal{reason: QueueReasonWindowDoesNotFit, message: fmt.Sprintf(msgWindowDoesNotFit, requested.String(), name,
				window, free.String(), capacity.String(), keptOrNotCreated(pool.queueFound))}, "", nil
		}
		return &queueRefusal{reason: QueueReasonRequestsDoNotFit, message: fmt.Sprintf(msgRequestsDoNotFit,
			requested.String(), name, free.String(), capacity.String(), keptOrNotCreated(pool.queueFound))}, "", nil
	}
	requested := forge.AddResourceLists(pool.othersRequests, forge.KueueSharedRequests(desired, r.Capacity))
	desiredPool := forge.KueueCohortQuotas(r.Capacity, requested)

	// Phase 1: what goes down.
	phase1Pool := forge.KueuePhase1(pool.cohortQuotas, desiredPool)
	if !pool.cohortFound || !forge.KueueQuotasEqual(phase1Pool, pool.cohortQuotas) {
		if err := r.applyCohort(ctx, phase1Pool, "phase 1"); err != nil {
			return nil, "Cohort", err
		}
	}
	if pool.queueFound {
		if phase1 := forge.KueuePhase1(pool.queueQuotas, desired); !pool.queueInCohort || !forge.KueueQuotasEqual(phase1, pool.queueQuotas) {
			if err := r.applyClusterQueue(ctx, workspace, phase1, true, "phase 1"); err != nil {
				return nil, "ClusterQueue", err
			}
		}
	}

	// Phase 2: what goes up.
	if err := r.applyClusterQueue(ctx, workspace, desired, true, ""); err != nil {
		return nil, "ClusterQueue", err
	}
	if !forge.KueueQuotasEqual(desiredPool, phase1Pool) {
		if err := r.applyCohort(ctx, desiredPool, "phase 2"); err != nil {
			return nil, "Cohort", err
		}
	}
	return nil, "", nil
}

// queueExists tells whether the ClusterQueue of the given Workspace exists, read with the API reader.
func (r *QueueReconciler) queueExists(ctx context.Context, workspace string) (bool, error) {
	var queue kueuev1beta2.ClusterQueue
	if err := r.APIReader.Get(ctx, types.NamespacedName{Name: forge.CrownJobQueueName(workspace)}, &queue); err != nil {
		if kerrors.IsNotFound(err) {
			return false, nil
		}
		return false, fmt.Errorf("failed retrieving the cluster queue of the workspace: %w", err)
	}
	return true, nil
}

// keptOrNotCreated ends the message of a refusal: the ClusterQueue keeps its quotas if it exists, and was not created
// otherwise.
func keptOrNotCreated(queueExists bool) string {
	if queueExists {
		return msgQueueKept
	}
	return msgQueueNotCreated
}

// joinResourceNames writes a list of resources in a sentence: "cpu", "cpu and memory", "cpu, memory and nvidia.com/gpu".
func joinResourceNames(names []corev1.ResourceName) string {
	texts := make([]string, len(names))
	for i, name := range names {
		texts[i] = name.String()
	}
	if len(texts) < 2 {
		return strings.Join(texts, "")
	}
	return strings.Join(texts[:len(texts)-1], ", ") + " and " + texts[len(texts)-1]
}

// poolState is what the quotas of the shared pool are computed from: the ClusterQueue of a Workspace (its quotas and
// whether it is a member of the root Cohort), the requests of the other members of the root Cohort (the nominal quotas
// of their resources of the capacity), and the quotas of the root Cohort.
type poolState struct {
	queueFound, queueInCohort bool
	queueQuotas               []forge.KueueResourceQuota
	othersRequests            corev1.ResourceList
	cohortFound               bool
	cohortQuotas              []forge.KueueResourceQuota
}

// readPool reads, with the API reader, the ClusterQueues of the job queues and the root Cohort, for the given Workspace.
func (r *QueueReconciler) readPool(ctx context.Context, workspace string) (*poolState, error) {
	var queues kueuev1beta2.ClusterQueueList
	if err := r.APIReader.List(ctx, &queues, client.MatchingLabels(forge.CrownJobManagedByLabels())); err != nil {
		return nil, fmt.Errorf("failed listing the cluster queues of the job queues: %w", err)
	}
	pool := &poolState{othersRequests: corev1.ResourceList{}}
	for i := range queues.Items {
		queue := &queues.Items[i]
		inCohort := queue.Spec.CohortName == forge.CrownJobCohortName
		quotas := forge.KueueQuotasOf(queue.Spec.ResourceGroups)
		if queue.Name == forge.CrownJobQueueName(workspace) {
			pool.queueFound, pool.queueInCohort, pool.queueQuotas = true, inCohort, quotas
			continue
		}
		// A ClusterQueue being deleted still counts: Kueue keeps its quotas until its last admitted Workload ends, and
		// its removal reconciles every job queue again.
		if inCohort {
			pool.othersRequests = forge.AddResourceLists(pool.othersRequests, forge.KueueSharedRequests(quotas, r.Capacity))
		}
	}

	var cohort kueuev1beta2.Cohort
	if err := r.APIReader.Get(ctx, types.NamespacedName{Name: forge.CrownJobCohortName}, &cohort); err == nil {
		pool.cohortFound, pool.cohortQuotas = true, forge.KueueQuotasOf(cohort.Spec.ResourceGroups)
	} else if !kerrors.IsNotFound(err) {
		return nil, fmt.Errorf("failed retrieving the root cohort of the job queues: %w", err)
	}
	return pool, nil
}

// applyClusterQueue applies the ClusterQueue of the given Workspace with the given quotas (as a member of the root
// Cohort if inCohort). The phase, if any, is logged.
func (r *QueueReconciler) applyClusterQueue(ctx context.Context, workspace *clv1alpha1.Workspace, quotas []forge.KueueResourceQuota,
	inCohort bool, phase string) error {
	log := ctrl.LoggerFrom(ctx)
	name := forge.CrownJobQueueName(workspace.Name)
	if err := r.Apply(ctx, forge.KueueClusterQueue(workspace, quotas, inCohort), client.FieldOwner(forge.CrownJobFieldManager), client.ForceOwnership); err != nil {
		log.Error(err, "failed to apply the cluster queue", "clusterqueue", klog.KRef("", name))
		return err
	}
	if phase == "" {
		log.Info("cluster queue enforced", "clusterqueue", klog.KRef("", name), "quotas", forge.FormatKueueQuotas(quotas))
	} else {
		log.Info("cluster queue enforced", "clusterqueue", klog.KRef("", name), "quotas", forge.FormatKueueQuotas(quotas), "phase", phase)
	}
	return nil
}

// applyCohort applies the root Cohort of the job queues with the given quotas, in the given phase.
func (r *QueueReconciler) applyCohort(ctx context.Context, quotas []forge.KueueResourceQuota, phase string) error {
	log := ctrl.LoggerFrom(ctx)
	if err := r.Apply(ctx, forge.KueueCohort(quotas), client.FieldOwner(forge.CrownJobFieldManager), client.ForceOwnership); err != nil {
		log.Error(err, "failed to apply the root cohort", "cohort", klog.KRef("", forge.CrownJobCohortName))
		return err
	}
	log.Info("root cohort enforced", "cohort", klog.KRef("", forge.CrownJobCohortName), "quotas", forge.FormatKueueQuotas(quotas), "phase", phase)
	return nil
}

// enforceCohortAbsence deletes the root Cohort of the job queues, if it exists with the managed-by label of the job
// queues: without a job capacity, nothing is shared. It is read with the API reader.
func (r *QueueReconciler) enforceCohortAbsence(ctx context.Context) error {
	var cohort kueuev1beta2.Cohort
	if err := r.APIReader.Get(ctx, types.NamespacedName{Name: forge.CrownJobCohortName}, &cohort); err != nil {
		return client.IgnoreNotFound(err)
	}
	if cohort.Labels[forge.LabelManagedByKey] != forge.CrownJobManagedByLabels()[forge.LabelManagedByKey] || !cohort.DeletionTimestamp.IsZero() {
		return nil
	}
	if err := r.Delete(ctx, &cohort); err != nil && !kerrors.IsNotFound(err) {
		ctrl.LoggerFrom(ctx).Error(err, "failed to delete the root cohort", "cohort", klog.KObj(&cohort))
		return err
	}
	ctrl.LoggerFrom(ctx).Info("root cohort deleted: no job capacity", "cohort", klog.KObj(&cohort))
	return nil
}

// poolMembers maps a change of the quotas of a ClusterQueue, or of the root Cohort, to every Workspace with jobOptions
// of this controller, when there is a job capacity: they share the pool, whose quotas depend on all of them.
func (r *QueueReconciler) poolMembers(ctx context.Context, _ client.Object) []reconcile.Request {
	if len(r.Capacity) == 0 {
		return nil
	}
	var workspaces clv1alpha1.WorkspaceList
	if err := r.List(ctx, &workspaces); err != nil {
		ctrl.LoggerFrom(ctx).Error(err, "failed listing the workspaces")
		return nil
	}
	var requests []reconcile.Request
	for i := range workspaces.Items {
		if workspaces.Items[i].Spec.JobOptions != nil && r.TargetLabel.IsIncluded(workspaces.Items[i].Labels) {
			requests = append(requests, reconcile.Request{NamespacedName: types.NamespacedName{Name: workspaces.Items[i].Name}})
		}
	}
	return requests
}

// applyFailed sets the condition QueueReady of the given Workspace to False after the object of the given kind and name
// could not be applied (NameTooLong if nameErr is set, ApplyFailed otherwise), and returns the error of the apply, so
// that the Workspace is reconciled again.
func (r *QueueReconciler) applyFailed(ctx context.Context, workspace *clv1alpha1.Workspace, nameErr error,
	kind, name string, applyErr error) error {
	reason, message := QueueReasonApplyFailed, shortenConditionMessage(fmt.Sprintf(msgQueueApplyFailed, kind, name, applyErr.Error()))
	if nameErr != nil {
		reason, message = QueueReasonNameTooLong, nameErr.Error()
	}
	if err := r.setQueueReady(ctx, workspace, metav1.ConditionFalse, reason, message); err != nil {
		ctrl.LoggerFrom(ctx).Error(err, "failed to set the condition of the workspace", "condition", clv1alpha1.WorkspaceConditionQueueReady)
	}
	return applyErr
}

// setQueueReady sets the condition QueueReady of the given Workspace, only if it changes: lastTransitionTime changes
// only with the status, and observedGeneration is the generation of the Workspace (meta.SetStatusCondition). The
// controller watches its Workspaces with no generation filter, so a new timestamp at each reconcile would reconcile
// them for ever.
func (r *QueueReconciler) setQueueReady(ctx context.Context, workspace *clv1alpha1.Workspace, status metav1.ConditionStatus,
	reason, message string) error {
	original := workspace.DeepCopy()
	condition := metav1.Condition{
		Type:               clv1alpha1.WorkspaceConditionQueueReady,
		Status:             status,
		Reason:             reason,
		Message:            message,
		ObservedGeneration: workspace.Generation,
	}
	if !meta.SetStatusCondition(&workspace.Status.Conditions, condition) {
		return nil
	}
	return r.patchQueueReady(ctx, original, workspace, &condition)
}

// removeQueueReady removes the condition QueueReady of the given Workspace, if it has one.
func (r *QueueReconciler) removeQueueReady(ctx context.Context, workspace *clv1alpha1.Workspace) error {
	original := workspace.DeepCopy()
	if !meta.RemoveStatusCondition(&workspace.Status.Conditions, clv1alpha1.WorkspaceConditionQueueReady) {
		return nil
	}
	return r.patchQueueReady(ctx, original, workspace, nil)
}

// patchQueueReady writes the conditions of the given Workspace through its status subresource with a merge patch from
// its original state, as the instance and shared volume controllers write their statuses: the patch holds only the
// conditions, so the fields that the workspace controller writes are kept. The given condition is the one set (nil if
// it was removed), for the log.
func (r *QueueReconciler) patchQueueReady(ctx context.Context, original, workspace *clv1alpha1.Workspace, condition *metav1.Condition) error {
	log := ctrl.LoggerFrom(ctx)
	if err := r.Status().Patch(ctx, workspace, client.MergeFrom(original)); err != nil {
		log.Error(err, "failed to apply the condition of the workspace", "condition", clv1alpha1.WorkspaceConditionQueueReady)
		return err
	}
	if condition == nil {
		log.Info("condition removed", "condition", clv1alpha1.WorkspaceConditionQueueReady)
	} else {
		log.Info("condition set", "condition", condition.Type, "status", condition.Status, "reason", condition.Reason)
	}
	return nil
}

// shortenConditionMessage returns the given message, cut to maxConditionMessageLength characters.
func shortenConditionMessage(message string) string {
	runes := []rune(message)
	if len(runes) <= maxConditionMessageLength {
		return message
	}
	return string(runes[:maxConditionMessageLength-1]) + "…"
}

// enforceResourceFlavor creates the ResourceFlavor used by every job queue, if it is missing. It is never deleted.
// It is read with the API reader, since the controller does not watch the ResourceFlavors.
func (r *QueueReconciler) enforceResourceFlavor(ctx context.Context) error {
	flavor := forge.KueueResourceFlavor()
	var existing kueuev1beta2.ResourceFlavor
	err := r.APIReader.Get(ctx, types.NamespacedName{Name: flavor.Name}, &existing)
	if err == nil || !kerrors.IsNotFound(err) {
		return err
	}
	if err := r.Create(ctx, flavor, client.FieldOwner(forge.CrownJobFieldManager)); err != nil && !kerrors.IsAlreadyExists(err) {
		ctrl.LoggerFrom(ctx).Error(err, "failed to create the resource flavor", "resourceflavor", klog.KObj(flavor))
		return err
	}
	ctrl.LoggerFrom(ctx).Info("resource flavor created", "resourceflavor", klog.KObj(flavor))
	return nil
}

// enforceAbsence deletes the given Kueue object (the ClusterQueue or the WorkloadPriorityClass, both watched) of a
// Workspace without jobOptions, if it is controlled by the Workspace.
func (r *QueueReconciler) enforceAbsence(ctx context.Context, workspace *clv1alpha1.Workspace, obj client.Object, name string) error {
	log := ctrl.LoggerFrom(ctx).WithValues("kind", fmt.Sprintf("%T", obj), "name", name)

	if err := r.Get(ctx, types.NamespacedName{Name: name}, obj); err != nil {
		return client.IgnoreNotFound(err)
	}
	if !metav1.IsControlledBy(obj, workspace) {
		log.Info("object not controlled by the workspace, not deleting it")
		return nil
	}
	if !obj.GetDeletionTimestamp().IsZero() {
		return nil
	}

	if err := r.Delete(ctx, obj); err != nil && !kerrors.IsNotFound(err) {
		log.Error(err, "failed to delete the object")
		return err
	}
	log.Info("object deleted")
	return nil
}
