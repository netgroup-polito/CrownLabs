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

package webhook_test

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/controller/instance/webhook"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
)

type dummyObject struct{}

func (d *dummyObject) GetObjectKind() schema.ObjectKind { return nil }
func (d *dummyObject) DeepCopyObject() runtime.Object   { return &dummyObject{} }

var _ = Describe("InstanceDefaulter", func() {
	var (
		ctx      context.Context
		template *clv1alpha2.Template
		instance *clv1alpha2.Instance
	)

	BeforeEach(func() {
		ctx = context.Background()
		template = &clv1alpha2.Template{
			ObjectMeta: metav1.ObjectMeta{Name: testTemplate, Namespace: testWorkspaceNamespace},
			Spec: clv1alpha2.TemplateSpec{
				WorkspaceRef: clv1alpha2.GenericRef{Name: testWorkspace},
				EnvironmentList: []clv1alpha2.Environment{{
					Name:            testEnvironment,
					EnvironmentType: clv1alpha2.ClassVM,
					GuiMode:         clv1alpha2.GuiModeNative,
					Persistent:      true,
				}},
			},
		}
		instance = &clv1alpha2.Instance{
			ObjectMeta: metav1.ObjectMeta{Name: testNewInstance, Namespace: testTenantNamespace},
			Spec: clv1alpha2.InstanceSpec{
				Template:       clv1alpha2.GenericRef{Name: testTemplate, Namespace: testWorkspaceNamespace},
				Tenant:         clv1alpha2.GenericRef{Name: testTenant},
				StatusCheckURL: "https://example.com/status",
			},
		}
	})

	It("should apply the instance labels on creation", func() {
		fakeClient := fake.NewClientBuilder().WithScheme(scheme).WithObjects(template).Build()
		defaulter := &webhook.InstanceDefaulter{Client: fakeClient}

		Expect(defaulter.Default(ctx, instance)).To(Succeed())

		Expect(instance.GetLabels()).To(HaveKeyWithValue(forge.LabelManagedByKey, "instance"))
		Expect(instance.GetLabels()).To(HaveKeyWithValue(forge.LabelWorkspaceKey, testWorkspace))
		Expect(instance.GetLabels()).To(HaveKeyWithValue(forge.LabelTemplateKey, testTemplate))
		Expect(instance.GetLabels()).To(HaveKeyWithValue(forge.LabelPersistentKey, "true"))
		Expect(instance.GetLabels()).To(HaveKeyWithValue(forge.LabelNodeSelectorKey, "false"))
		Expect(instance.GetLabels()).To(HaveKeyWithValue(forge.GuiModeLabelKey(testEnvironment), string(clv1alpha2.GuiModeNative)))
		Expect(instance.GetLabels()).To(HaveKeyWithValue(forge.InstanceTerminationSelectorLabel, "true"))
	})

	It("should preserve user labels and recorded gui mode", func() {
		instance.SetLabels(map[string]string{
			"user/key":                             "user/value",
			forge.GuiModeLabelKey(testEnvironment): "Web",
		})
		fakeClient := fake.NewClientBuilder().WithScheme(scheme).WithObjects(template).Build()
		defaulter := &webhook.InstanceDefaulter{Client: fakeClient}

		Expect(defaulter.Default(ctx, instance)).To(Succeed())

		Expect(instance.GetLabels()).To(HaveKeyWithValue("user/key", "user/value"))
		Expect(instance.GetLabels()).To(HaveKeyWithValue(forge.GuiModeLabelKey(testEnvironment), "Web"))
		Expect(instance.GetLabels()).To(HaveKeyWithValue(forge.LabelWorkspaceKey, testWorkspace))
	})

	It("should skip label enforcement when the template is missing", func() {
		instance.Spec.Template.Name = testMissingTemplate
		fakeClient := fake.NewClientBuilder().WithScheme(scheme).WithObjects(template).Build()
		defaulter := &webhook.InstanceDefaulter{Client: fakeClient}

		Expect(defaulter.Default(ctx, instance)).To(Succeed())
		Expect(instance.GetLabels()).To(BeEmpty())
	})

	It("should return an error for a non-Instance object", func() {
		fakeClient := fake.NewClientBuilder().WithScheme(scheme).Build()
		defaulter := &webhook.InstanceDefaulter{Client: fakeClient}

		Expect(defaulter.Default(ctx, &dummyObject{})).ToNot(Succeed())
	})
})
