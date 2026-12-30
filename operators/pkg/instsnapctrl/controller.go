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

// Package instsnapctrl contains the controllers for the instance snapshot feature.
package instsnapctrl

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"

	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/sets"
	"k8s.io/client-go/tools/record"
	virtv1 "kubevirt.io/api/core/v1"
	cdiv1beta1 "kubevirt.io/containerized-data-importer-api/pkg/apis/core/v1beta1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	ctrlutil "sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/utils"
)

// InstanceSnapshotReconciler reconciles an InstanceSnapshot object.
type InstanceSnapshotReconciler struct {
	client.Client
	Scheme         *runtime.Scheme
	EventsRecorder record.EventRecorder
}

// Reconcile reconciles the state of an InstanceSnapshot resource.
//
//nolint:gocyclo // This method coordinates the snapshot state machine and its dependent resources.
func (r *InstanceSnapshotReconciler) Reconcile(ctx context.Context, req ctrl.Request) (_ ctrl.Result, retErr error) {
	log := ctrl.LoggerFrom(ctx, "instancesnapshot", req.NamespacedName)

	key := req.NamespacedName
	var snapshot clv1alpha2.InstanceSnapshot
	// A missing snapshot may still have a protected orphan PVC.
	if err := client.IgnoreNotFound(r.Get(ctx, key, &snapshot)); err != nil {
		return ctrl.Result{}, err
	}
	var dv cdiv1beta1.DataVolume
	if snapshot.Name != "" {
		if snapshot.DeletionTimestamp.IsZero() && !ctrlutil.ContainsFinalizer(&snapshot, clv1alpha2.InstSnapCtrlFinalizerName) {
			// Patch metadata only: a full Update can change omitted or empty spec fields
			// during JSON serialization and violate the spec's immutability validation.
			original := snapshot.DeepCopy()
			ctrlutil.AddFinalizer(&snapshot, clv1alpha2.InstSnapCtrlFinalizerName)
			if err := r.Patch(ctx, &snapshot, client.MergeFromWithOptions(original, client.MergeFromWithOptimisticLock{})); err != nil {
				return ctrl.Result{}, err
			}
		}
		if err := client.IgnoreNotFound(r.Get(ctx, key, &dv)); err != nil {
			return ctrl.Result{}, err
		}
	}
	var pvc corev1.PersistentVolumeClaim
	if err := client.IgnoreNotFound(r.Get(ctx, key, &pvc)); err != nil {
		return ctrl.Result{}, err
	}
	original := snapshot.DeepCopy()
	inUse, err := r.protectArtifact(ctx, key, &snapshot, &dv, &pvc)
	if err != nil || snapshot.Name == "" {
		return ctrl.Result{}, err
	}

	if !snapshot.DeletionTimestamp.IsZero() && !inUse {
		if ctrlutil.ContainsFinalizer(&snapshot, clv1alpha2.InstSnapCtrlFinalizerName) {
			if err := r.cleanupDataVolume(ctx, &snapshot); err != nil {
				return ctrl.Result{}, err
			}
			original := snapshot.DeepCopy()
			ctrlutil.RemoveFinalizer(&snapshot, clv1alpha2.InstSnapCtrlFinalizerName)
			if err := r.Patch(ctx, &snapshot, client.MergeFromWithOptions(original, client.MergeFromWithOptimisticLock{})); err != nil {
				return ctrl.Result{}, err
			}
		}
		return ctrl.Result{}, nil
	}

	defer func() {
		if !reflect.DeepEqual(original.Status, snapshot.Status) {
			retErr = errors.Join(retErr, r.Status().Patch(ctx, &snapshot, client.MergeFromWithOptions(original, client.MergeFromWithOptimisticLock{})))
		}
	}()

	if snapshot.Status.Phase == clv1alpha2.SnapshotPhaseFailed || snapshot.Status.Phase == clv1alpha2.SnapshotPhaseCompleted {
		return ctrl.Result{}, nil // Already in a terminal state
	}

	// CDI transfers the PVC to the snapshot before deleting a successful DataVolume.
	if cloneTransferred(&snapshot, &pvc) {
		return ctrl.Result{}, r.completeSnapshot(ctx, &snapshot, &pvc)
	}
	// Record CDI completion for existing users, but never start another clone.
	if !snapshot.DeletionTimestamp.IsZero() && dv.Status.Phase != cdiv1beta1.Succeeded {
		return ctrl.Result{}, nil
	}
	if dv.Name != "" {
		return ctrl.Result{}, r.observeClone(ctx, &snapshot, &dv, &pvc)
	}
	if snapshot.Status.Phase == "" {
		snapshot.Status.Phase = clv1alpha2.SnapshotPhasePending
	}

	// Verify source Instance and its VM state.
	var instance clv1alpha2.Instance
	instanceNN := types.NamespacedName{
		Namespace: snapshot.Spec.Instance.Namespace,
		Name:      snapshot.Spec.Instance.Name,
	}
	if err := r.Get(ctx, instanceNN, &instance); err != nil {
		log.Error(err, "failed to get source instance", "instance", instanceNN)
		if kerrors.IsNotFound(err) {
			snapshot.Status.Phase = clv1alpha2.SnapshotPhaseFailed
			r.EventsRecorder.Eventf(&snapshot, corev1.EventTypeWarning, "SourceInstanceDeleted", "Source Instance %s deleted", instanceNN.String())
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}

	// Fetch the Template associated with the source Instance to verify it is single-env.
	var template clv1alpha2.Template
	templateNN := types.NamespacedName{
		Namespace: instance.Spec.Template.Namespace,
		Name:      instance.Spec.Template.Name,
	}
	if err := r.Get(ctx, templateNN, &template); err != nil {
		log.Error(err, "failed to get source instance template", "template", templateNN)
		if kerrors.IsNotFound(err) {
			snapshot.Status.Phase = clv1alpha2.SnapshotPhaseFailed
			r.EventsRecorder.Eventf(&snapshot, corev1.EventTypeWarning, "TemplateNotFound",
				"Template %s for source Instance not found", templateNN.String())
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}

	// Deny snapshot on templates that do not have exactly one environment.
	if len(template.Spec.EnvironmentList) != 1 {
		snapshot.Status.Phase = clv1alpha2.SnapshotPhaseFailed
		r.EventsRecorder.Eventf(&snapshot, corev1.EventTypeWarning, "MultiEnvTemplateNotAllowed",
			"Snapshots are only supported on single-environment templates (template %s has %d environments)",
			templateNN.String(), len(template.Spec.EnvironmentList))
		log.Info("snapshot denied: template does not have exactly one environment",
			"template", templateNN, "envCount", len(template.Spec.EnvironmentList))
		return ctrl.Result{}, nil
	}

	if instance.Spec.Running {
		err := fmt.Errorf("instance %s is running", instanceNN.String())
		log.Error(err, "cannot snapshot a running instance")
		return ctrl.Result{Requeue: true}, err
	}

	// Applying the same naming convention used by the instance controller to find the PVC of the instance.
	environmentNN := forge.NamespacedNameWithSuffix(&instance, snapshot.Spec.Environment)

	var vmi virtv1.VirtualMachineInstance
	err = r.Get(ctx, environmentNN, &vmi)
	if err == nil {
		err := fmt.Errorf("VMI %s is still running", environmentNN.String())
		log.Error(err, "cannot snapshot while VMI exists")
		return ctrl.Result{Requeue: true}, err
	} else if !kerrors.IsNotFound(err) {
		return ctrl.Result{}, err
	}

	// Fetch the source PVC to get its specifications
	var sourcePVC corev1.PersistentVolumeClaim
	if err := r.Get(ctx, environmentNN, &sourcePVC); err != nil {
		log.Error(err, "failed to get source PVC", "pvc", environmentNN)
		return ctrl.Result{}, err
	}

	dv = forge.SnapshotDataVolume(&snapshot, &sourcePVC)
	if err := ctrlutil.SetControllerReference(&snapshot, &dv, r.Scheme); err != nil {
		return ctrl.Result{}, err
	}

	if err := r.Create(ctx, &dv); err != nil {
		log.Error(err, "failed to create cloned DataVolume")
		return ctrl.Result{}, err
	}
	snapshot.Status.Artifact.DataVolumeRef = clv1alpha2.GenericRef{
		Name:      dv.Name,
		Namespace: dv.Namespace,
	}
	snapshot.Status.Artifact.VolumeSize = sourcePVC.Spec.Resources.Requests[corev1.ResourceStorage]
	return ctrl.Result{}, nil
}

func (r *InstanceSnapshotReconciler) observeClone(ctx context.Context, snapshot *clv1alpha2.InstanceSnapshot, dv *cdiv1beta1.DataVolume, pvc *corev1.PersistentVolumeClaim) error {
	dvNN := client.ObjectKeyFromObject(dv)
	// The DataVolume already exists, but this snapshot may not be the one that created it: adopting
	// it would publish, and on deletion destroy, a volume belonging to somebody else.
	if !metav1.IsControlledBy(dv, snapshot) {
		snapshot.Status.Phase = clv1alpha2.SnapshotPhaseFailed
		r.EventsRecorder.Eventf(snapshot, corev1.EventTypeWarning, "ArtifactNotOwned",
			"DataVolume %s already exists and is not controlled by this snapshot", dvNN.String())
		ctrl.LoggerFrom(ctx).Info("snapshot denied: the target DataVolume is not owned by this snapshot", "datavolume", dvNN)
		return nil
	}

	// Check DataVolume status
	switch dv.Status.Phase {
	case cdiv1beta1.Succeeded:
		if !metav1.IsControlledBy(pvc, dv) && !metav1.IsControlledBy(pvc, snapshot) {
			return fmt.Errorf("waiting for PVC %s owned by the snapshot or its DataVolume", dvNN)
		}
		if dv.Spec.PVC != nil {
			snapshot.Status.Artifact.VolumeSize = dv.Spec.PVC.Resources.Requests[corev1.ResourceStorage]
		}
		return r.completeSnapshot(ctx, snapshot, pvc)
	case cdiv1beta1.Failed:
		snapshot.Status.Phase = clv1alpha2.SnapshotPhaseFailed
		r.EventsRecorder.Eventf(snapshot, corev1.EventTypeWarning, "SnapshotFailed", "DataVolume clone failed")
		return nil
	default:
		// Not in a terminal state yet.
		snapshot.Status.Phase = clv1alpha2.SnapshotPhaseProcessing
	}

	return nil
}

func (r *InstanceSnapshotReconciler) completeSnapshot(ctx context.Context, snapshot *clv1alpha2.InstanceSnapshot, pvc *corev1.PersistentVolumeClaim) error {
	if pvc.Labels[forge.LabelSnapshotArtifactKey] != forge.LabelSnapshotArtifactValue {
		original := pvc.DeepCopy()
		metav1.SetMetaDataLabel(&pvc.ObjectMeta, forge.LabelSnapshotArtifactKey, forge.LabelSnapshotArtifactValue)
		if err := r.Patch(ctx, pvc, client.MergeFromWithOptions(original, client.MergeFromWithOptimisticLock{})); err != nil {
			return err
		}
	}
	snapshot.Status.Phase = clv1alpha2.SnapshotPhaseCompleted
	snapshot.Status.Artifact.DataVolumeRef = clv1alpha2.GenericRef{Name: pvc.Name, Namespace: pvc.Namespace}
	if snapshot.Status.Artifact.VolumeSize.IsZero() {
		snapshot.Status.Artifact.VolumeSize = pvc.Spec.Resources.Requests[corev1.ResourceStorage]
	}
	r.EventsRecorder.Eventf(snapshot, corev1.EventTypeNormal, "SnapshotCompleted", "Snapshot clone succeeded")
	return nil
}

func cloneTransferred(snapshot *clv1alpha2.InstanceSnapshot, pvc *corev1.PersistentVolumeClaim) bool {
	return metav1.IsControlledBy(pvc, snapshot) && pvc.Annotations["cdi.kubevirt.io/garbageCollected"] == "true"
}

// protectArtifact keeps the PVC finalizer in sync and reports whether a Template holds this snapshot.
func (r *InstanceSnapshotReconciler) protectArtifact(ctx context.Context, key client.ObjectKey, snapshot *clv1alpha2.InstanceSnapshot, dv *cdiv1beta1.DataVolume, pvc *corev1.PersistentVolumeClaim) (bool, error) {
	protected := ctrlutil.ContainsFinalizer(pvc, clv1alpha2.SnapshotPVCProtectionFinalizer)
	if snapshot.Name == "" && !protected {
		return false, nil
	}

	published := snapshot.Status.Phase == clv1alpha2.SnapshotPhaseCompleted &&
		forge.NamespacedNameFromGenericRef(snapshot.Status.Artifact.DataVolumeRef) == key
	ownsDV := metav1.IsControlledBy(dv, snapshot)
	owned := hasPVCOwner(pvc, snapshot, clv1alpha2.GroupVersion.WithKind("InstanceSnapshot"), published) ||
		(ownsDV && hasPVCOwner(pvc, dv, cdiv1beta1.SchemeGroupVersion.WithKind("DataVolume"), published))

	// An active clone can still create its PVC. Once CDI succeeds, the PVC must exist.
	usable := published && pvc.Name != ""
	if !published && snapshot.Status.Phase != clv1alpha2.SnapshotPhaseFailed {
		active := ownsDV && dv.Status.Phase != cdiv1beta1.Failed && dv.Status.Phase != cdiv1beta1.Succeeded
		usable = active || (ownsDV && dv.Status.Phase == cdiv1beta1.Succeeded && owned) || cloneTransferred(snapshot, pvc)
	}
	reference, err := r.templateUsingImage(ctx, key)
	if err != nil {
		return false, err
	}
	// Retaining the published image is independent of permission to modify a same-name PVC.
	inUse := reference != nil && usable
	if snapshot.Name != "" {
		setImageUsage(snapshot, inUse, reference != nil)
	}
	if inUse && !snapshot.DeletionTimestamp.IsZero() {
		r.EventsRecorder.Eventf(snapshot, corev1.EventTypeWarning, "DeletionBlocked",
			"Snapshot is still referenced by LocalVM Template %s", client.ObjectKeyFromObject(reference))
	}
	// Preserve an orphan until its last user disappears, but release failed
	// clone PVCs together with their snapshot.
	heldBySnapshot := snapshot.DeletionTimestamp.IsZero() && (owned || published)
	orphanInUse := snapshot.Name == "" && reference != nil
	keep := (owned || protected) && (heldBySnapshot || inUse || orphanInUse)
	if pvc.Name == "" || keep == protected {
		return inUse, nil
	}
	return inUse, r.patchPVCFinalizer(ctx, pvc, keep)
}

func (r *InstanceSnapshotReconciler) patchPVCFinalizer(ctx context.Context, pvc *corev1.PersistentVolumeClaim, keep bool) error {
	original := pvc.DeepCopy()
	if keep {
		if !pvc.DeletionTimestamp.IsZero() {
			return nil // Kubernetes only permits removing finalizers after DELETE.
		}
		ctrlutil.AddFinalizer(pvc, clv1alpha2.SnapshotPVCProtectionFinalizer)
	} else {
		ctrlutil.RemoveFinalizer(pvc, clv1alpha2.SnapshotPVCProtectionFinalizer)
	}
	return r.Patch(ctx, pvc, client.MergeFromWithOptions(original, client.MergeFromWithOptimisticLock{}))
}

func hasPVCOwner(pvc *corev1.PersistentVolumeClaim, owner metav1.Object, kind schema.GroupVersionKind, published bool) bool {
	if metav1.IsControlledBy(pvc, owner) {
		return true
	}
	// A published PVC can be a garbage-collection dependent without a controlling owner.
	return published && owner.GetUID() != "" && slices.ContainsFunc(pvc.OwnerReferences, func(ref metav1.OwnerReference) bool {
		// Owner references can use an older served version of the same CDI resource.
		gv, err := schema.ParseGroupVersion(ref.APIVersion)
		return err == nil && gv.Version != "" && gv.Group == kind.Group &&
			ref.Kind == kind.Kind && ref.UID == owner.GetUID() && ref.Name == owner.GetName()
	})
}

func (r *InstanceSnapshotReconciler) templateUsingImage(ctx context.Context, key client.ObjectKey) (*clv1alpha2.Template, error) {
	var templates clv1alpha2.TemplateList
	if err := r.List(ctx, &templates); err != nil {
		return nil, err
	}
	for i := range templates.Items {
		if localVMSourceImages(&templates.Items[i]).Has(key) {
			return &templates.Items[i], nil
		}
	}
	return nil, nil
}

func setImageUsage(snapshot *clv1alpha2.InstanceSnapshot, inUse, referenced bool) {
	condition := metav1.Condition{
		Type: "InUse", ObservedGeneration: snapshot.Generation,
		Status: metav1.ConditionFalse, Reason: "NoTemplateReference", Message: "No LocalVM template uses this image.",
	}
	if inUse {
		condition.Status = metav1.ConditionTrue
		condition.Reason = "ReferencedByTemplate"
		condition.Message = "A LocalVM template uses this image."
		if !snapshot.DeletionTimestamp.IsZero() {
			condition.Message = "Deletion pending until all LocalVM templates release this image."
		}
	} else if referenced {
		condition.Reason = "NoUsableArtifact"
		condition.Message = "No published disk or active clone is available for this template."
	}
	meta.SetStatusCondition(&snapshot.Status.Conditions, condition)
}

func (r *InstanceSnapshotReconciler) cleanupDataVolume(ctx context.Context, snapshot *clv1alpha2.InstanceSnapshot) error {
	ref := snapshot.Status.Artifact.DataVolumeRef
	if ref.Name == "" {
		return nil
	}

	// Only a DataVolume controlled by this very snapshot may be deleted: otherwise a tampered reference would
	// make the operator, which holds cluster-wide permissions, delete the disk of somebody else's VM.
	var dv cdiv1beta1.DataVolume
	if err := r.Get(ctx, types.NamespacedName{Namespace: ref.Namespace, Name: ref.Name}, &dv); err != nil {
		return client.IgnoreNotFound(err)
	}

	if !metav1.IsControlledBy(&dv, snapshot) {
		r.EventsRecorder.Eventf(snapshot, corev1.EventTypeWarning, "ArtifactNotOwned",
			"DataVolume %s/%s is not controlled by this snapshot: leaving it untouched", ref.Namespace, ref.Name)
		return nil
	}

	return client.IgnoreNotFound(r.Delete(ctx, &dv, client.Preconditions{UID: &dv.UID}))
}

func localVMSourceImages(template *clv1alpha2.Template) sets.Set[types.NamespacedName] {
	images := sets.New[types.NamespacedName]()
	for i := range template.Spec.EnvironmentList {
		env := &template.Spec.EnvironmentList[i]
		if env.EnvironmentType == clv1alpha2.ClassLocalVM {
			if key, err := forge.ParseLocalVMImage(env.Image); err == nil {
				images.Insert(key)
			}
		}
	}
	return images
}

// SetupWithManager registers the controller with the manager.
func (r *InstanceSnapshotReconciler) SetupWithManager(mgr ctrl.Manager, _ int) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&clv1alpha2.InstanceSnapshot{}).
		Owns(&cdiv1beta1.DataVolume{}).
		Watches(&corev1.PersistentVolumeClaim{}, &handler.EnqueueRequestForObject{}, builder.WithPredicates(predicate.NewPredicateFuncs(
			func(obj client.Object) bool {
				return ctrlutil.ContainsFinalizer(obj, clv1alpha2.SnapshotPVCProtectionFinalizer) ||
					obj.GetLabels()[forge.LabelSnapshotArtifactKey] == forge.LabelSnapshotArtifactValue
			}))).
		Watches(&clv1alpha2.Template{}, handler.EnqueueRequestsFromMapFunc(
			func(_ context.Context, obj client.Object) []ctrl.Request {
				var requests []ctrl.Request
				for source := range localVMSourceImages(obj.(*clv1alpha2.Template)) {
					requests = append(requests, ctrl.Request{NamespacedName: source})
				}
				return requests
			}), builder.WithPredicates(predicate.GenerationChangedPredicate{})).
		WithLogConstructor(utils.LogConstructor(mgr.GetLogger(), "InstanceSnapshot")).
		Complete(r)
}
