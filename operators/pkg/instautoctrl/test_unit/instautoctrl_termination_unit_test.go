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

package instautoctrl_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/instautoctrl"
)

var _ = Describe("Instance termination", func() {
	const (
		namespace = "termination"
		envName   = "desktop"
	)

	var (
		instance     *clv1alpha2.Instance
		template     *clv1alpha2.Template
		funcs        interceptor.Funcs
		kubeClient   client.Client
		reconciler   *instautoctrl.InstanceTerminationReconciler
		patchCalls   int
		updateCalls  int
		instanceKey  client.ObjectKey
		conflictErr  = kerrors.NewConflict(schema.GroupResource{Group: "crownlabs.polito.it", Resource: "instances"}, "instance", nil)
		storedObject = func() *clv1alpha2.Instance {
			var stored clv1alpha2.Instance
			ExpectWithOffset(1, kubeClient.Get(context.Background(), instanceKey, &stored)).To(Succeed())
			return &stored
		}
	)

	BeforeEach(func() {
		instance = &clv1alpha2.Instance{
			ObjectMeta: metav1.ObjectMeta{Name: "instance", Namespace: namespace},
			Spec: clv1alpha2.InstanceSpec{
				Template:    clv1alpha2.GenericRef{Name: "template", Namespace: namespace},
				Running:     true,
				ContentUrls: map[string]clv1alpha2.InstanceContentUrls{envName: {Destination: "https://example.test/submission"}},
			},
			Status: clv1alpha2.InstanceStatus{
				Phase:        clv1alpha2.EnvironmentPhaseReady,
				URL:          "https://instance.example.test/",
				Environments: []clv1alpha2.InstanceStatusEnv{{Name: envName, IP: "10.0.0.1"}},
			},
		}
		template = &clv1alpha2.Template{
			ObjectMeta: metav1.ObjectMeta{Name: "template", Namespace: namespace},
			Spec:       clv1alpha2.TemplateSpec{EnvironmentList: []clv1alpha2.Environment{{Name: envName, Persistent: true}}},
		}
		funcs = interceptor.Funcs{}
		patchCalls, updateCalls = 0, 0
		instanceKey = client.ObjectKeyFromObject(instance)
	})

	JustBeforeEach(func() {
		testScheme := runtime.NewScheme()
		Expect(scheme.AddToScheme(testScheme)).To(Succeed())
		Expect(clv1alpha2.AddToScheme(testScheme)).To(Succeed())

		objects := []client.Object{instance}
		if template != nil {
			objects = append(objects, template)
		}
		// Count the writes, then delegate to the per-test interceptors, if any.
		subResourcePatch, update := funcs.SubResourcePatch, funcs.Update
		kubeClient = fake.NewClientBuilder().WithScheme(testScheme).
			WithObjects(objects...).
			WithStatusSubresource(&clv1alpha2.Instance{}).
			WithInterceptorFuncs(interceptor.Funcs{
				SubResourcePatch: func(ctx context.Context, c client.Client, subresource string, obj client.Object, patch client.Patch, opts ...client.SubResourcePatchOption) error {
					patchCalls++
					if subResourcePatch != nil {
						return subResourcePatch(ctx, c, subresource, obj, patch, opts...)
					}
					return c.SubResource(subresource).Patch(ctx, obj, patch, opts...)
				},
				Update: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.UpdateOption) error {
					updateCalls++
					if update != nil {
						return update(ctx, c, obj, opts...)
					}
					return c.Update(ctx, obj, opts...)
				},
			}).Build()
		reconciler = &instautoctrl.InstanceTerminationReconciler{Client: kubeClient, StatusCheckRequestTimeout: 5 * time.Second}
	})

	expectStatusPreserved := func(stored *clv1alpha2.Instance) {
		ExpectWithOffset(1, stored.Status.Phase).To(Equal(clv1alpha2.EnvironmentPhaseReady))
		ExpectWithOffset(1, stored.Status.URL).To(Equal("https://instance.example.test/"))
		ExpectWithOffset(1, stored.Status.Environments).To(HaveLen(1))
		ExpectWithOffset(1, stored.Status.Environments[0].IP).To(Equal("10.0.0.1"))
	}

	Describe("TerminateInstance", func() {
		terminate := func() error {
			current := storedObject()
			return reconciler.TerminateInstance(context.Background(), current)
		}

		It("should record the termination, stop the instance and preserve the rest of the status", func() {
			Expect(terminate()).To(Succeed())

			stored := storedObject()
			Expect(stored.Spec.Running).To(BeFalse())
			Expect(stored.Labels).To(HaveKeyWithValue(forge.InstanceTerminationSelectorLabel, "false"))
			Expect(stored.Labels).To(HaveKeyWithValue(forge.InstanceSubmissionSelectorLabel, "true"))
			Expect(stored.Labels).To(HaveKeyWithValue(forge.EnvironmentNameLabel, envName))
			automation := stored.Status.Environments[0].Automation
			Expect(automation.TerminationTime.IsZero()).To(BeFalse())
			Expect(automation.LastCheckTime.Equal(&automation.TerminationTime)).To(BeTrue())
			expectStatusPreserved(stored)
		})

		When("the status patch conflicts", func() {
			BeforeEach(func() {
				funcs.SubResourcePatch = func(context.Context, client.Client, string, client.Object, client.Patch, ...client.SubResourcePatchOption) error {
					return conflictErr
				}
			})

			It("should return the conflict without stopping the instance", func() {
				err := terminate()
				Expect(kerrors.IsConflict(err)).To(BeTrue(), "unexpected error: %v", err)
				Expect(updateCalls).To(BeZero())

				stored := storedObject()
				Expect(stored.Spec.Running).To(BeTrue())
				Expect(stored.Status.Environments[0].Automation.TerminationTime.IsZero()).To(BeTrue())
			})
		})

		When("stopping the instance fails after the status patch", func() {
			BeforeEach(func() {
				funcs.Update = func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.UpdateOption) error {
					if updateCalls == 1 {
						return conflictErr
					}
					return c.Update(ctx, obj, opts...)
				}
			})

			It("should keep the termination time on the running instance, and converge when retried", func() {
				Expect(kerrors.IsConflict(terminate())).To(BeTrue())
				stored := storedObject()
				Expect(stored.Spec.Running).To(BeTrue())
				Expect(stored.Status.Environments[0].Automation.TerminationTime.IsZero()).To(BeFalse())

				Expect(terminate()).To(Succeed())
				stored = storedObject()
				Expect(stored.Spec.Running).To(BeFalse())
				Expect(stored.Labels).To(HaveKeyWithValue(forge.InstanceTerminationSelectorLabel, "false"))
				Expect(patchCalls).To(Equal(2))
				Expect(updateCalls).To(Equal(2))
			})
		})

		When("the instance template cannot be retrieved", func() {
			BeforeEach(func() { template = nil })

			It("should record the termination time, and return the not found error", func() {
				err := terminate()
				Expect(kerrors.IsNotFound(err)).To(BeTrue(), "unexpected error: %v", err)
				Expect(updateCalls).To(BeZero())

				stored := storedObject()
				Expect(stored.Spec.Running).To(BeTrue())
				Expect(stored.Status.Environments[0].Automation.LastCheckTime.IsZero()).To(BeFalse())
				expectStatusPreserved(stored)
			})
		})
	})

	Describe("CheckInstanceTermination", func() {
		var (
			statusCode int
			deadline   time.Time
			server     *httptest.Server
		)

		BeforeEach(func() {
			deadline = time.Now().Add(time.Hour).Truncate(time.Second).UTC()
			server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(statusCode)
				Expect(json.NewEncoder(w).Encode(instautoctrl.StatusCheckResponse{Deadline: deadline})).To(Succeed())
			}))
			DeferCleanup(server.Close)
			instance.Spec.StatusCheckURL = server.URL
		})

		check := func() (bool, error) {
			return reconciler.CheckInstanceTermination(context.Background(), storedObject())
		}

		When("the status check returns the deadline", func() {
			BeforeEach(func() { statusCode = http.StatusOK })

			It("should record the deadline and the check time, preserving the rest of the status", func() {
				terminate, err := check()
				Expect(err).NotTo(HaveOccurred())
				Expect(terminate).To(BeFalse())

				stored := storedObject()
				automation := stored.Status.Environments[0].Automation
				Expect(automation.TerminationTime.Time.Equal(deadline)).To(BeTrue(), "termination time %v, want %v", automation.TerminationTime, deadline)
				Expect(automation.LastCheckTime.IsZero()).To(BeFalse())
				expectStatusPreserved(stored)
			})
		})

		When("the status check reports the instance as not found", func() {
			BeforeEach(func() { statusCode = http.StatusNotFound })

			It("should require the termination, which records the check also if it fails", func() {
				terminate, err := check()
				Expect(err).NotTo(HaveOccurred())
				Expect(terminate).To(BeTrue())
				Expect(patchCalls).To(BeZero())

				Expect(kubeClient.Delete(context.Background(), &clv1alpha2.Template{
					ObjectMeta: metav1.ObjectMeta{Name: "template", Namespace: namespace},
				})).To(Succeed())
				Expect(kerrors.IsNotFound(reconciler.TerminateInstance(context.Background(), storedObject()))).To(BeTrue())
				Expect(storedObject().Status.Environments[0].Automation.LastCheckTime.IsZero()).To(BeFalse())
			})
		})
	})
})
