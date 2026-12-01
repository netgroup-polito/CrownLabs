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
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/klog/v2"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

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

	clusterQueue := &unstructured.Unstructured{}
	clusterQueue.SetGroupVersionKind(forge.KueueClusterQueueGVK)
	priorityClass := &unstructured.Unstructured{}
	priorityClass.SetGroupVersionKind(forge.KueueWorkloadPriorityClassGVK)

	return ctrl.NewControllerManagedBy(mgr).
		Named("crownjob-queue").
		For(&clv1alpha1.Workspace{}, builder.WithPredicates(pred)).
		Owns(clusterQueue, builder.WithPredicates(predicate.GenerationChangedPredicate{})).
		Owns(priorityClass).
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
		if err := r.enforceAbsence(ctx, &workspace, forge.KueueClusterQueueGVK, forge.CrownJobQueueName(workspace.Name)); err != nil {
			return ctrl.Result{}, err
		}
		if err := r.enforceAbsence(ctx, &workspace, forge.KueueWorkloadPriorityClassGVK, forge.CrownJobPriorityClassName(workspace.Name)); err != nil {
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
	if err := r.Patch(ctx, priorityClass, client.Apply, client.FieldOwner(forge.CrownJobFieldManager), client.ForceOwnership); err != nil {
		log.Error(err, "failed to apply the priority class", "workloadpriorityclass", klog.KObj(priorityClass))
		return ctrl.Result{}, r.applyFailed(ctx, &workspace, nameErr, priorityClass, err)
	}
	log.Info("priority class enforced", "workloadpriorityclass", klog.KObj(priorityClass), "value", priorityClass.Object["value"])

	clusterQueue := forge.KueueClusterQueue(&workspace)
	if err := r.Patch(ctx, clusterQueue, client.Apply, client.FieldOwner(forge.CrownJobFieldManager), client.ForceOwnership); err != nil {
		log.Error(err, "failed to apply the cluster queue", "clusterqueue", klog.KObj(clusterQueue))
		return ctrl.Result{}, r.applyFailed(ctx, &workspace, nameErr, clusterQueue, err)
	}
	log.Info("cluster queue enforced", "clusterqueue", klog.KObj(clusterQueue))

	if nameErr != nil {
		return ctrl.Result{}, r.setQueueReady(ctx, &workspace, metav1.ConditionFalse, QueueReasonNameTooLong, nameErr.Error())
	}
	// The reasons of the check of the guarantees of the job queues (the requests of all the queues within the job
	// capacity) come with the queue policies.
	return ctrl.Result{}, r.setQueueReady(ctx, &workspace, metav1.ConditionTrue, QueueReasonQueueCreated,
		fmt.Sprintf(msgQueueCreated, clusterQueue.GetName(), priorityClass.GetName()))
}

// applyFailed sets the condition QueueReady of the given Workspace to False after the given object could not be
// applied (NameTooLong if nameErr is set, ApplyFailed otherwise), and returns the error of the apply, so that the
// Workspace is reconciled again.
func (r *QueueReconciler) applyFailed(ctx context.Context, workspace *clv1alpha1.Workspace, nameErr error,
	obj *unstructured.Unstructured, applyErr error) error {
	reason, message := QueueReasonApplyFailed, shortenConditionMessage(fmt.Sprintf(msgQueueApplyFailed, obj.GetKind(), obj.GetName(), applyErr.Error()))
	if nameErr != nil {
		reason, message = QueueReasonNameTooLong, nameErr.Error()
	}
	if err := r.setQueueReady(ctx, workspace, metav1.ConditionFalse, reason, message); err != nil {
		ctrl.LoggerFrom(ctx).Error(err, "failed to set the condition of the workspace", "condition", clv1alpha1.WorkspaceConditionQueueReady)
	}
	return applyErr
}

// setQueueReady sets the condition QueueReady of the given Workspace, only if it changes: lastTransitionTime is kept
// while the status stays the same, and observedGeneration is the generation of the Workspace. The controller watches
// its Workspaces with no generation filter, so a new timestamp at each reconcile would reconcile them for ever.
func (r *QueueReconciler) setQueueReady(ctx context.Context, workspace *clv1alpha1.Workspace, status metav1.ConditionStatus,
	reason, message string) error {
	condition := metav1.Condition{
		Type:               clv1alpha1.WorkspaceConditionQueueReady,
		Status:             status,
		Reason:             reason,
		Message:            message,
		ObservedGeneration: workspace.Generation,
		LastTransitionTime: metav1.Now(),
	}
	if current := meta.FindStatusCondition(workspace.Status.Conditions, condition.Type); current != nil && current.Status == condition.Status {
		condition.LastTransitionTime = current.LastTransitionTime
		if current.Reason == condition.Reason && current.Message == condition.Message && current.ObservedGeneration == condition.ObservedGeneration {
			return nil
		}
	}
	return r.applyQueueReady(ctx, workspace, &condition)
}

// removeQueueReady removes the condition QueueReady of the given Workspace, if it has one: its status is applied with
// no condition from this field manager, so that the API server removes the one this manager set.
func (r *QueueReconciler) removeQueueReady(ctx context.Context, workspace *clv1alpha1.Workspace) error {
	if meta.FindStatusCondition(workspace.Status.Conditions, clv1alpha1.WorkspaceConditionQueueReady) == nil {
		return nil
	}
	return r.applyQueueReady(ctx, workspace, nil)
}

// applyQueueReady applies the condition QueueReady of the given Workspace (none if nil) with server-side apply on the
// status subresource (a condition sent to the main resource is not stored), with the field manager of the Kueue
// objects. The object applied holds only the condition (see forge.WorkspaceQueueReadyStatus): the workspace controller
// writes the rest of the status with an update, which keeps the condition of this manager.
func (r *QueueReconciler) applyQueueReady(ctx context.Context, workspace *clv1alpha1.Workspace, condition *metav1.Condition) error {
	log := ctrl.LoggerFrom(ctx)
	status, err := forge.WorkspaceQueueReadyStatus(workspace.Name, condition)
	if err != nil {
		return err
	}
	if err := r.Status().Patch(ctx, status, client.Apply, client.FieldOwner(forge.CrownJobFieldManager), client.ForceOwnership); err != nil {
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
func (r *QueueReconciler) enforceResourceFlavor(ctx context.Context) error {
	flavor := forge.KueueResourceFlavor()
	existing := &unstructured.Unstructured{}
	existing.SetGroupVersionKind(forge.KueueResourceFlavorGVK)
	err := r.Get(ctx, types.NamespacedName{Name: flavor.GetName()}, existing)
	if err == nil || !kerrors.IsNotFound(err) {
		return err
	}
	if err := r.Create(ctx, flavor, client.FieldOwner(forge.CrownJobFieldManager)); err != nil && !kerrors.IsAlreadyExists(err) {
		ctrl.LoggerFrom(ctx).Error(err, "failed to create the resource flavor", "resourceflavor", flavor.GetName())
		return err
	}
	ctrl.LoggerFrom(ctx).Info("resource flavor created", "resourceflavor", flavor.GetName())
	return nil
}

// enforceAbsence deletes the given Kueue object (the ClusterQueue or the WorkloadPriorityClass) of a Workspace without
// jobOptions, if it is controlled by the Workspace.
func (r *QueueReconciler) enforceAbsence(ctx context.Context, workspace *clv1alpha1.Workspace, gvk schema.GroupVersionKind, name string) error {
	log := ctrl.LoggerFrom(ctx).WithValues("kind", gvk.Kind, "name", name)

	obj := &unstructured.Unstructured{}
	obj.SetGroupVersionKind(gvk)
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
