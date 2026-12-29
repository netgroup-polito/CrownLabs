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

// Package template implements deletion protection for Templates referenced by Instances.
package template

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/tools/record"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	ctrlutil "sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	ctrlcommon "github.com/netgroup-polito/CrownLabs/operators/pkg/controller/common"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/utils"
)

// Reconciler protects managed Templates for the full lifetime of their Instances.
type Reconciler struct {
	client.Client
	TargetLabel    ctrlcommon.KVLabel
	EventsRecorder record.EventRecorder
}

// SetupWithManager also enqueues the old and new Template on Instance reference changes.
func (r *Reconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&clv1alpha2.Template{}).
		Watches(&corev1.Namespace{}, handler.EnqueueRequestsFromMapFunc(r.templatesInNamespace),
			builder.WithPredicates(predicate.LabelChangedPredicate{})).
		Watches(&clv1alpha2.Instance{}, handler.EnqueueRequestsFromMapFunc(
			func(_ context.Context, obj client.Object) []ctrl.Request {
				ref := obj.(*clv1alpha2.Instance).Spec.Template
				return []ctrl.Request{{NamespacedName: forge.NamespacedNameFromGenericRef(ref)}}
			}), builder.WithPredicates(predicate.GenerationChangedPredicate{})).
		Complete(r)
}

func (r *Reconciler) templatesInNamespace(ctx context.Context, ns client.Object) []ctrl.Request {
	if !r.TargetLabel.IsIncluded(ns.GetLabels()) {
		return nil
	}
	var templates clv1alpha2.TemplateList
	if err := r.List(ctx, &templates, client.InNamespace(ns.GetName())); err != nil {
		ctrl.LoggerFrom(ctx).Error(err, "listing Templates after namespace label change", "namespace", ns.GetName())
		return nil
	}
	var requests []ctrl.Request
	for i := range templates.Items {
		requests = append(requests, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(&templates.Items[i])})
	}
	return requests
}

// Reconcile releases a deleting Template only after the last referencing Instance disappears.
func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	var tmpl clv1alpha2.Template
	if err := r.Get(ctx, req.NamespacedName, &tmpl); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}
	if managed, err := utils.CheckNamespaceTargetLabel(ctx, r.Client, tmpl.Namespace, r.TargetLabel); err != nil || !managed {
		return ctrl.Result{}, err
	}
	if !tmpl.DeletionTimestamp.IsZero() {
		return ctrl.Result{}, r.handleDeletion(ctx, &tmpl)
	}

	original := tmpl.DeepCopy()
	// An optimistic lock includes resourceVersion even when the finalizers are unchanged.
	if ctrlutil.AddFinalizer(&tmpl, clv1alpha2.TemplateProtectionFinalizer) {
		return ctrl.Result{}, r.Patch(ctx, &tmpl, client.MergeFromWithOptions(original, client.MergeFromWithOptimisticLock{}))
	}
	return ctrl.Result{}, nil
}

func (r *Reconciler) handleDeletion(ctx context.Context, tmpl *clv1alpha2.Template) error {
	if !ctrlutil.ContainsFinalizer(tmpl, clv1alpha2.TemplateProtectionFinalizer) {
		return nil
	}
	// Count references across all tenant namespaces, including stopped Instances.
	var instances clv1alpha2.InstanceList
	if err := r.List(ctx, &instances); err != nil {
		return err
	}
	count := 0
	for i := range instances.Items {
		ref := instances.Items[i].Spec.Template
		if ref.Namespace == tmpl.Namespace && ref.Name == tmpl.Name {
			count++
		}
	}

	patch := client.MergeFromWithOptions(tmpl.DeepCopy(), client.MergeFromWithOptimisticLock{})
	if count == 0 {
		ctrlutil.RemoveFinalizer(tmpl, clv1alpha2.TemplateProtectionFinalizer)
		return r.Patch(ctx, tmpl, patch)
	}

	condition := metav1.Condition{
		Type:               ConditionDeletionBlocked,
		Status:             metav1.ConditionTrue,
		ObservedGeneration: tmpl.Generation,
		Reason:             ReasonReferencedByInstances,
		Message:            fmt.Sprintf(referencedByInstancesMsg, count),
	}
	if meta.SetStatusCondition(&tmpl.Status.Conditions, condition) {
		r.EventsRecorder.Event(tmpl, corev1.EventTypeWarning, condition.Type, condition.Message)
		return r.Status().Patch(ctx, tmpl, patch)
	}
	return nil
}
