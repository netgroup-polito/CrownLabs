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

package template_test

import (
	"context"
	"testing"

	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/record"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	ctrlcommon "github.com/netgroup-polito/CrownLabs/operators/pkg/controller/common"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/controller/template"
)

func TestTemplateProtection(t *testing.T) {
	scheme := runtime.NewScheme()
	g := NewWithT(t)
	g.Expect(corev1.AddToScheme(scheme)).To(Succeed())
	g.Expect(clv1alpha2.AddToScheme(scheme)).To(Succeed())
	key := client.ObjectKey{Namespace: "workspace-lab", Name: "desktop"}

	for _, tc := range []struct {
		name                         string
		managed, protected, deleting bool
	}{
		{name: "unmanaged namespace"},
		{name: "unmanaged deletion", protected: true, deleting: true},
		{name: "add finalizer", managed: true},
		{name: "existing finalizer", managed: true, protected: true},
		{name: "wait for stopped Instances across namespaces", managed: true, protected: true, deleting: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := NewWithT(t)
			ctx := t.Context()
			ns := &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: key.Namespace}}
			if tc.managed {
				ns.Labels = map[string]string{"managed": "yes"}
			}
			tmpl := &clv1alpha2.Template{ObjectMeta: metav1.ObjectMeta{Name: key.Name, Namespace: key.Namespace}}
			if tc.protected {
				tmpl.Finalizers = []string{clv1alpha2.TemplateProtectionFinalizer}
			}
			first := &clv1alpha2.Instance{ObjectMeta: metav1.ObjectMeta{Name: "private", Namespace: "tenant-a"},
				Spec: clv1alpha2.InstanceSpec{Template: clv1alpha2.GenericRef{Name: key.Name, Namespace: key.Namespace}}}
			second := first.DeepCopy()
			second.Namespace = "tenant-b"
			second.Finalizers = []string{"example.org/wait"}
			unrelated := first.DeepCopy()
			unrelated.Name = "unrelated"
			unrelated.Spec.Template.Namespace = "other"
			otherTemplate := first.DeepCopy()
			otherTemplate.Name = "other-template"
			otherTemplate.Spec.Template.Name = "other"

			patches := 0
			cl := fake.NewClientBuilder().WithScheme(scheme).WithStatusSubresource(tmpl).
				WithObjects(ns, tmpl, first, second, unrelated, otherTemplate).
				WithInterceptorFuncs(interceptor.Funcs{
					Patch: func(ctx context.Context, c client.WithWatch, obj client.Object, patch client.Patch, opts ...client.PatchOption) error {
						patches++
						return c.Patch(ctx, obj, patch, opts...)
					},
				}).Build()
			if tc.deleting {
				g.Expect(cl.Delete(ctx, tmpl)).To(Succeed())
			}
			g.Expect(cl.Get(ctx, key, tmpl)).To(Succeed())
			version := tmpl.ResourceVersion
			r := template.Reconciler{Client: cl, TargetLabel: ctrlcommon.NewLabel("managed", "yes"),
				EventsRecorder: record.NewFakeRecorder(5)}
			run := func() {
				_, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: key})
				g.Expect(err).NotTo(HaveOccurred())
			}
			run()
			g.Expect(cl.Get(ctx, key, tmpl)).To(Succeed())
			g.Expect(cl.Get(ctx, client.ObjectKeyFromObject(unrelated), unrelated)).To(Succeed())
			if !tc.managed || (tc.protected && !tc.deleting) {
				g.Expect(patches).To(BeZero())
				g.Expect(tmpl.ResourceVersion).To(Equal(version))
				g.Expect(cl.Get(ctx, client.ObjectKeyFromObject(first), first)).To(Succeed())
				return
			}
			g.Expect(tmpl.Finalizers).To(ConsistOf(clv1alpha2.TemplateProtectionFinalizer))
			if !tc.deleting {
				return
			}
			blocked := meta.FindStatusCondition(tmpl.Status.Conditions, template.ConditionDeletionBlocked)
			g.Expect(blocked).NotTo(BeNil())
			g.Expect(blocked.Status).To(Equal(metav1.ConditionTrue))
			g.Expect(blocked.Reason).To(Equal(template.ReasonReferencedByInstances))
			g.Expect(blocked.Message).To(Equal("Instances referencing this template: 2."))
			g.Expect(blocked.Message).NotTo(ContainSubstring(first.Name))
			g.Expect(cl.Get(ctx, client.ObjectKeyFromObject(second), second)).To(Succeed())
			g.Expect(second.DeletionTimestamp).To(BeNil())
			g.Expect(cl.Delete(ctx, first)).To(Succeed())
			g.Expect(cl.Delete(ctx, second)).To(Succeed())
			run()
			g.Expect(cl.Get(ctx, key, tmpl)).To(Succeed())
			g.Expect(meta.FindStatusCondition(tmpl.Status.Conditions, template.ConditionDeletionBlocked).Message).To(ContainSubstring("1"))
			g.Expect(cl.Get(ctx, client.ObjectKeyFromObject(second), second)).To(Succeed())
			g.Expect(second.DeletionTimestamp).NotTo(BeNil())
			second.Finalizers = nil
			g.Expect(cl.Update(ctx, second)).To(Succeed())
			run()
			g.Expect(kerrors.IsNotFound(cl.Get(ctx, key, tmpl))).To(BeTrue())
		})
	}
}
