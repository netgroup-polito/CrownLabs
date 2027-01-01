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

	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/klog/v2"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	kueuev1beta2 "sigs.k8s.io/kueue/apis/kueue/v1beta2"

	clv1alpha1 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha1"
	ctrlcommon "github.com/netgroup-polito/CrownLabs/operators/pkg/controller/common"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/utils"
)

// QueueReconciler reconciles the job queue of a Workspace: the ResourceFlavor shared by every job queue, the
// WorkloadPriorityClass of the jobs of the Workspace and its ClusterQueue, and the condition QueueReady of the
// Workspace. The LocalQueues are applied by the CrownJob controller, right before each Job.
type QueueReconciler struct {
	client.Client
	// APIReader reads, without cache, the ResourceFlavor shared by every job queue, which the controller does not watch:
	// a read through the cache would start an informer of every ResourceFlavor of the cluster.
	APIReader   client.Reader
	TargetLabel ctrlcommon.KVLabel

	// This function, if configured, is deferred at the beginning of the Reconcile.
	// Specifically, it is meant to be set to GinkgoRecover during the tests,
	// in order to lead to a controlled failure in case the Reconcile panics.
	ReconcileDeferHook func()
}

// SetupWithManager registers a new controller for the job queues of the Workspaces. It is named explicitly,
// since the Workspace controller already takes the default name derived from the Workspace kind. The ClusterQueues
// and the WorkloadPriorityClasses are watched to restore them if changed or deleted; the ClusterQueues, not on the
// status updates written by Kueue.
func (r *QueueReconciler) SetupWithManager(mgr ctrl.Manager, concurrency int) error {
	pred, err := r.TargetLabel.GetPredicate()
	if err != nil {
		return fmt.Errorf("error creating predicate for the crownjob queue controller: %w", err)
	}

	return ctrl.NewControllerManagedBy(mgr).
		Named("crownjob-queue").
		For(&clv1alpha1.Workspace{}, builder.WithPredicates(pred)).
		Owns(&kueuev1beta2.ClusterQueue{}, builder.WithPredicates(predicate.GenerationChangedPredicate{})).
		Owns(&kueuev1beta2.WorkloadPriorityClass{}).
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

	clusterQueue := forge.KueueClusterQueue(&workspace)
	clusterQueueName := forge.CrownJobQueueName(workspace.Name)
	if err := r.Apply(ctx, clusterQueue, client.FieldOwner(forge.CrownJobFieldManager), client.ForceOwnership); err != nil {
		log.Error(err, "failed to apply the cluster queue", "clusterqueue", klog.KRef("", clusterQueueName))
		return ctrl.Result{}, r.applyFailed(ctx, &workspace, nameErr, "ClusterQueue", clusterQueueName, err)
	}
	log.Info("cluster queue enforced", "clusterqueue", klog.KRef("", clusterQueueName))

	if nameErr != nil {
		return ctrl.Result{}, r.setQueueReady(ctx, &workspace, metav1.ConditionFalse, QueueReasonNameTooLong, nameErr.Error())
	}
	// The reasons of the check of the guarantees of the job queues (the requests of all the queues within the job
	// capacity) come with the queue policies.
	return ctrl.Result{}, r.setQueueReady(ctx, &workspace, metav1.ConditionTrue, QueueReasonQueueCreated,
		fmt.Sprintf(msgQueueCreated, clusterQueueName, priorityClassName))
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
