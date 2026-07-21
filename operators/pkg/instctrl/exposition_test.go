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

package instctrl_test

import (
	"context"
	"fmt"

	"github.com/go-logr/logr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/record"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	gatewayv1 "sigs.k8s.io/gateway-api/apis/v1"

	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	clctx "github.com/netgroup-polito/CrownLabs/operators/pkg/clcontext"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/instctrl"
)

// FakeClientWrapped sets the ClusterIP on created Services to simulate the behavior
// of a real API server that assigns ClusterIPs.
type FakeClientWrapped struct {
	client.Client
	serviceClusterIP string
}

func (c FakeClientWrapped) Create(ctx context.Context, obj client.Object, opts ...client.CreateOption) error {
	if svc, ok := obj.(*corev1.Service); ok {
		svc.Spec.ClusterIP = c.serviceClusterIP
	}
	return c.Client.Create(ctx, obj, opts...)
}

var _ = Describe("Exposition helpers", func() {
	var (
		ctx           context.Context
		clientBuilder fake.ClientBuilder
		reconciler    instctrl.InstanceReconciler

		instance    clv1alpha2.Instance
		environment clv1alpha2.Environment
		template    clv1alpha2.Template
		index       int

		serviceName   types.NamespacedName
		httpRouteName types.NamespacedName

		clusterIP = "1.1.1.1"
	)

	BeforeEach(func() {
		ctx = ctrl.LoggerInto(context.Background(), logr.Discard())
		clientBuilder = *fake.NewClientBuilder().WithScheme(scheme.Scheme)

		environment = clv1alpha2.Environment{Name: "control-plane", EnvironmentType: clv1alpha2.ClassContainer}
		template = clv1alpha2.Template{ObjectMeta: metav1.ObjectMeta{Name: "kubernetes", Namespace: "kubernetes"}, Spec: clv1alpha2.TemplateSpec{EnvironmentList: []clv1alpha2.Environment{environment}}}
		instance = clv1alpha2.Instance{ObjectMeta: metav1.ObjectMeta{Name: "kubernetes-0000", Namespace: "tenant-tester", UID: "dcc6ead1-0040-451b-ba68-787ebfb68640"}, Spec: clv1alpha2.InstanceSpec{Template: clv1alpha2.GenericRef{Name: "kubernetes", Namespace: "kubernetes"}, Tenant: clv1alpha2.GenericRef{Name: "tester"}}, Status: clv1alpha2.InstanceStatus{Environments: []clv1alpha2.InstanceStatusEnv{{}, {}, {}}}}
		index = 0

		serviceName = forge.NamespacedNameWithSuffix(&instance, environment.Name)
		httpRouteName = forge.NamespacedNameWithSuffix(&instance, environment.Name)

		reconciler = instanceReconciler
		reconciler.Scheme = scheme.Scheme
		reconciler.EventsRecorder = record.NewFakeRecorder(1024)

		// Default fake client for tests; individual tests may override with WithObjects.
		reconciler.Client = FakeClientWrapped{Client: clientBuilder.Build(), serviceClusterIP: clusterIP}
	})

	JustBeforeEach(func() {
		// Inject context values common to many tests
		ctx, _ = clctx.InstanceInto(ctx, &instance)
		ctx, _ = clctx.EnvironmentInto(ctx, &environment)
		ctx, _ = clctx.TemplateInto(ctx, &template)
		ctx = clctx.EnvironmentIndexInto(ctx, index)
	})

	When("instance is running", func() {
		BeforeEach(func() { instance.Spec.Running = true })

		Describe("Service creation", func() {
			It("should create the Service and update instance status with the ClusterIP", func() {
				err := reconciler.EnforceInstanceExposition(ctx)
				Expect(err).ToNot(HaveOccurred())

				svc := corev1.Service{}
				Expect(reconciler.Client.Get(ctx, serviceName, &svc)).To(Succeed())
				Expect(instance.Status.Environments[index].IP).To(Equal(clusterIP))
			})

<<<<<<< HEAD
			It("should update instance status with empty string when Service is headless and no Pod exists", func() {
				reconciler.Client = FakeClientWrapped{Client: clientBuilder.Build(), serviceClusterIP: "None"}
=======
			It("should update instance status with the DNS name when the Service is headless", func() {
				reconciler.Client = FakeClientWrapped{Client: clientBuilder.Build(), serviceClusterIP: "None"}

				err := reconciler.EnforceInstanceExposition(ctx)
				Expect(err).ToNot(HaveOccurred())

				svc := corev1.Service{}
				Expect(reconciler.Client.Get(ctx, serviceName, &svc)).To(Succeed())
				Expect(instance.Status.Environments[index].IP).To(Equal(fmt.Sprintf("%s.%s", serviceName.Name, serviceName.Namespace)))
			})
		})

		Describe("HTTPRoute creation", func() {
			It("should return without creating resources when the environment index is out of range", func() {
				index = 10
				ctx = clctx.EnvironmentIndexInto(ctx, index)
>>>>>>> 4b3eb125 (removed static ingresses)

				err := reconciler.EnforceInstanceExposition(ctx)
				Expect(err).ToNot(HaveOccurred())

				svc := corev1.Service{}
				Expect(reconciler.Client.Get(ctx, serviceName, &svc)).To(Succeed())
				Expect(instance.Status.Environments[index].IP).To(Equal(""))
			})

<<<<<<< HEAD
			It("should update instance status with Pod IP when Service is headless and Pod exists (Container)", func() {
				// Mock pod for container environment
				pod := &corev1.Pod{
					ObjectMeta: metav1.ObjectMeta{
						Name:      fmt.Sprintf("%s-xxxxx", serviceName.Name),
						Namespace: serviceName.Namespace,
						Labels:    forge.EnvironmentSelectorLabels(&instance, &environment),
					},
					Status: corev1.PodStatus{
						PodIP: "10.244.50.60",
					},
				}
				reconciler.Client = FakeClientWrapped{Client: clientBuilder.WithObjects(pod).Build(), serviceClusterIP: "None"}
=======
			It("should not create the HTTPRoute when no Service is available", func() {
				reconciler.Client = FakeClientWrapped{Client: clientBuilder.WithObjects().Build(), serviceClusterIP: ""}
>>>>>>> 4b3eb125 (removed static ingresses)

				err := reconciler.EnforceInstanceExposition(ctx)
				Expect(err).ToNot(HaveOccurred())

				Expect(instance.Status.Environments[index].IP).To(Equal("10.244.50.60"))
			})

<<<<<<< HEAD
			It("should update instance status with Pod IP when Service is headless and VM pod exists", func() {
				// Mock environment as VM
				vmEnv := clv1alpha2.Environment{Name: "vm-env", EnvironmentType: clv1alpha2.ClassVM}
				vmInstance := instance
				vmInstance.Status.Environments = []clv1alpha2.InstanceStatusEnv{{}}
				vmServiceName := forge.NamespacedNameWithSuffix(&vmInstance, vmEnv.Name)
=======
			DescribeTable("should skip creating the HTTPRoute for GUI-less VMs and mark ExpositionAccepted false",
				func(envType clv1alpha2.EnvironmentType) {
					environment.EnvironmentType = envType
					environment.GuiEnabled = false
					ctx, _ = clctx.EnvironmentInto(ctx, &environment)

					err := reconciler.EnforceInstanceExposition(ctx)
					Expect(err).ToNot(HaveOccurred())

					Expect(reconciler.Client.Get(ctx, serviceName, &corev1.Service{})).To(Succeed())
					Expect(reconciler.Client.Get(ctx, httpRouteName, &gatewayv1.HTTPRoute{})).To(HaveOccurred())
					Expect(instance.Status.Environments[index].ExpositionAccepted).To(BeFalse())
				},
				Entry("ClassVM", clv1alpha2.ClassVM),
				Entry("ClassCloudVM", clv1alpha2.ClassCloudVM),
				Entry("ClassLocalVM", clv1alpha2.ClassLocalVM),
			)

			It("should create the HTTPRoute for VMs with a GUI", func() {
				err := reconciler.EnforceInstanceExposition(ctx)
				Expect(err).ToNot(HaveOccurred())

				Expect(reconciler.Client.Get(ctx, httpRouteName, &gatewayv1.HTTPRoute{})).To(Succeed())
				Expect(instance.Status.Environments[index].IP).To(Equal(clusterIP))
			})

			It("should leave the HTTPRoute present and mark ExpositionAccepted false if it is not yet accepted", func() {
				httpRoute := gatewayv1.HTTPRoute{ObjectMeta: forge.ObjectMetaWithSuffix(&instance, environment.Name)}
				reconciler.Client = FakeClientWrapped{Client: clientBuilder.WithObjects(&httpRoute).Build(), serviceClusterIP: clusterIP}
>>>>>>> 4b3eb125 (removed static ingresses)

				pod := &corev1.Pod{
					ObjectMeta: metav1.ObjectMeta{
						Name:      fmt.Sprintf("virt-launcher-%s-xxxxx", vmServiceName.Name),
						Namespace: vmServiceName.Namespace,
						Labels:    forge.EnvironmentSelectorLabels(&vmInstance, &vmEnv),
					},
					Status: corev1.PodStatus{
						PodIP: "10.244.100.200",
					},
				}
				reconciler.Client = FakeClientWrapped{Client: clientBuilder.WithObjects(pod).Build(), serviceClusterIP: "None"}

				vmCtx := ctrl.LoggerInto(context.Background(), logr.Discard())
				vmCtx, _ = clctx.InstanceInto(vmCtx, &vmInstance)
				vmCtx, _ = clctx.EnvironmentInto(vmCtx, &vmEnv)
				vmCtx, _ = clctx.TemplateInto(vmCtx, &template)
				vmCtx = clctx.EnvironmentIndexInto(vmCtx, 0)

				err := reconciler.EnforceInstanceExposition(vmCtx)
				Expect(err).ToNot(HaveOccurred())

<<<<<<< HEAD
				Expect(vmInstance.Status.Environments[0].IP).To(Equal("10.244.100.200"))
			})
		})

		Describe("HTTPRoute creation", func() {
			Context("Gateway API mode enabled", func() {
				BeforeEach(func() { reconciler.ExpositionConfig.GatewayAPIMode = true })

				It("should return without creating resources when the environment index is out of range", func() {
					index = 10
					ctx = clctx.EnvironmentIndexInto(ctx, index)

					err := reconciler.EnforceInstanceExposition(ctx)
					Expect(err).ToNot(HaveOccurred())

					Expect(reconciler.Client.Get(ctx, serviceName, &corev1.Service{})).To(HaveOccurred())
					Expect(reconciler.Client.Get(ctx, httpRouteName, &gatewayv1.HTTPRoute{})).To(HaveOccurred())
				})

				It("should not create the HTTPRoute when no Service is available", func() {
					reconciler.Client = FakeClientWrapped{Client: clientBuilder.WithObjects().Build(), serviceClusterIP: ""}

					err := reconciler.EnforceInstanceExposition(ctx)
					Expect(err).ToNot(HaveOccurred())

					Expect(reconciler.Client.Get(ctx, httpRouteName, &gatewayv1.HTTPRoute{})).To(HaveOccurred())
				})

				It("should create the HTTPRoute for VMs with a GUI", func() {
					err := reconciler.EnforceInstanceExposition(ctx)
					Expect(err).ToNot(HaveOccurred())

					Expect(reconciler.Client.Get(ctx, serviceName, &corev1.Service{})).To(Succeed())
					Expect(reconciler.Client.Get(ctx, httpRouteName, &gatewayv1.HTTPRoute{})).To(Succeed())
					Expect(instance.Status.Environments[index].IP).To(Equal(clusterIP))
				})

				DescribeTable("should skip creating the HTTPRoute for GUI-less VMs and mark ExpositionAccepted false",
					func(envType clv1alpha2.EnvironmentType) {
						environment.EnvironmentType = envType
						environment.GuiEnabled = false
						ctx, _ = clctx.EnvironmentInto(ctx, &environment)

						err := reconciler.EnforceInstanceExposition(ctx)
						Expect(err).ToNot(HaveOccurred())

						Expect(reconciler.Client.Get(ctx, serviceName, &corev1.Service{})).To(Succeed())
						Expect(reconciler.Client.Get(ctx, httpRouteName, &gatewayv1.HTTPRoute{})).To(HaveOccurred())
						Expect(instance.Status.Environments[index].ExpositionAccepted).To(BeFalse())
					},
					Entry("ClassVM", clv1alpha2.ClassVM),
					Entry("ClassCloudVM", clv1alpha2.ClassCloudVM),
					Entry("ClassLocalVM", clv1alpha2.ClassLocalVM),
				)

				It("should leave the HTTPRoute present and mark ExpositionAccepted false if it is not yet accepted", func() {
					httpRoute := gatewayv1.HTTPRoute{ObjectMeta: forge.ObjectMetaWithSuffix(&instance, environment.Name)}
					reconciler.Client = FakeClientWrapped{Client: clientBuilder.WithObjects(&httpRoute).Build(), serviceClusterIP: clusterIP}

					err := reconciler.EnforceInstanceExposition(ctx)
					Expect(err).ToNot(HaveOccurred())

					Expect(reconciler.Client.Get(ctx, httpRouteName, &gatewayv1.HTTPRoute{})).To(Succeed())
					Expect(instance.Status.Environments[index].ExpositionAccepted).To(BeFalse())
				})

				It("should set ExpositionAccepted to true if the HTTPRoute is accepted", func() {
					httpRoute := gatewayv1.HTTPRoute{ObjectMeta: forge.ObjectMetaWithSuffix(&instance, environment.Name)}
					httpRoute.Status.Parents = []gatewayv1.RouteParentStatus{{ControllerName: "gateway.networking.k8s.io/gateway-controller", ParentRef: gatewayv1.ParentReference{Name: "fake-gw", Namespace: ptr.To(gatewayv1.Namespace("fake-gw-ns"))}, Conditions: []metav1.Condition{{Type: string(gatewayv1.RouteConditionAccepted), Status: metav1.ConditionTrue}}}}
					reconciler.Client = FakeClientWrapped{Client: clientBuilder.WithObjects(&httpRoute).Build(), serviceClusterIP: clusterIP}

					err := reconciler.EnforceInstanceExposition(ctx)
					Expect(err).ToNot(HaveOccurred())

					Expect(reconciler.Client.Get(ctx, httpRouteName, &gatewayv1.HTTPRoute{})).To(Succeed())
					Expect(instance.Status.Environments[index].ExpositionAccepted).To(BeTrue())
				})

				It("should leave any Ingress if present if the HTTPRoute is not yet accepted", func() {
					ingress := netv1.Ingress{ObjectMeta: forge.ObjectMetaWithSuffix(&instance, environment.Name)}
					httpRoute := gatewayv1.HTTPRoute{ObjectMeta: forge.ObjectMetaWithSuffix(&instance, environment.Name)}
					reconciler.Client = FakeClientWrapped{Client: clientBuilder.WithObjects(&ingress, &httpRoute).Build(), serviceClusterIP: clusterIP}

					err := reconciler.EnforceInstanceExposition(ctx)
					Expect(err).ToNot(HaveOccurred())

					Expect(reconciler.Client.Get(ctx, httpRouteName, &gatewayv1.HTTPRoute{})).To(Succeed())
					Expect(reconciler.Client.Get(ctx, ingressName, &netv1.Ingress{})).To(Succeed())
					Expect(instance.Status.Environments[index].ExpositionAccepted).To(BeFalse())
				})

				It("should remove an Ingress if present if the HTTPRoute is accepted", func() {
					ingress := netv1.Ingress{ObjectMeta: forge.ObjectMetaWithSuffix(&instance, environment.Name)}
					httpRoute := gatewayv1.HTTPRoute{ObjectMeta: forge.ObjectMetaWithSuffix(&instance, environment.Name)}
					httpRoute.Status.Parents = []gatewayv1.RouteParentStatus{{ControllerName: "gateway.networking.k8s.io/gateway-controller", ParentRef: gatewayv1.ParentReference{Name: "fake-gw", Namespace: ptr.To(gatewayv1.Namespace("fake-gw-ns"))}, Conditions: []metav1.Condition{{Type: string(gatewayv1.RouteConditionAccepted), Status: metav1.ConditionTrue}}}}
					reconciler.Client = FakeClientWrapped{Client: clientBuilder.WithObjects(&ingress, &httpRoute).Build(), serviceClusterIP: clusterIP}

					err := reconciler.EnforceInstanceExposition(ctx)
					Expect(err).ToNot(HaveOccurred())

					Expect(reconciler.Client.Get(ctx, httpRouteName, &gatewayv1.HTTPRoute{})).To(Succeed())
					Expect(reconciler.Client.Get(ctx, ingressName, &netv1.Ingress{})).To(HaveOccurred())
					Expect(instance.Status.Environments[index].ExpositionAccepted).To(BeTrue())
				})

				It("should update the HTTPRoute spec if the parent gateway diverges from configuration", func() {
					customRules := []gatewayv1.HTTPRouteRule{
						forge.HTTPRouteRule("/custom/path", "custom-svc", 8080, &environment),
					}
					outdatedRoute := gatewayv1.HTTPRoute{
						ObjectMeta: forge.ObjectMetaWithSuffix(&instance, environment.Name),
						Spec: gatewayv1.HTTPRouteSpec{
							CommonRouteSpec: gatewayv1.CommonRouteSpec{
								ParentRefs: []gatewayv1.ParentReference{
									forge.ParentReference("old-gw", "old-gw-ns"),
								},
							},
							Rules: customRules,
						},
					}
					outdatedRoute.SetCreationTimestamp(metav1.Now())
					reconciler.Client = FakeClientWrapped{Client: clientBuilder.WithObjects(&outdatedRoute).Build(), serviceClusterIP: clusterIP}

					err := reconciler.EnforceInstanceExposition(ctx)
					Expect(err).ToNot(HaveOccurred())

					var updatedRoute gatewayv1.HTTPRoute
					Expect(reconciler.Client.Get(ctx, httpRouteName, &updatedRoute)).To(Succeed())
					Expect(updatedRoute.Spec.ParentRefs).To(HaveLen(1))
					Expect(string(updatedRoute.Spec.ParentRefs[0].Name)).To(Equal(reconciler.ExpositionConfig.GatewayName))
					Expect(string(*updatedRoute.Spec.ParentRefs[0].Namespace)).To(Equal(reconciler.ExpositionConfig.GatewayNamespace))
					// Verify that the whole spec is enforced using forge.HTTPRouteSpec
					expectedSpec := forge.HTTPRouteSpec(
						&forge.HTTPRouteTemplate{
							Path:        forge.ExpositionGUICleanPath(&instance, &environment),
							ServiceName: serviceName.Name,
						},
						&reconciler.ExpositionConfig,
						&environment,
						forge.GUIPortNumber,
					)
					Expect(updatedRoute.Spec).To(Equal(expectedSpec))
				})

				It("should not modify HTTPRoute spec if the parent gateway already matches configuration", func() {
					customRules := []gatewayv1.HTTPRouteRule{
						forge.HTTPRouteRule("/custom/path", "custom-svc", 8080, &environment),
					}
					matchingRoute := gatewayv1.HTTPRoute{
						ObjectMeta: forge.ObjectMetaWithSuffix(&instance, environment.Name),
						Spec: gatewayv1.HTTPRouteSpec{
							CommonRouteSpec: gatewayv1.CommonRouteSpec{
								ParentRefs: []gatewayv1.ParentReference{
									forge.ParentReference(reconciler.ExpositionConfig.GatewayName, reconciler.ExpositionConfig.GatewayNamespace),
								},
							},
							Rules: customRules,
						},
					}
					matchingRoute.SetCreationTimestamp(metav1.Now())
					reconciler.Client = FakeClientWrapped{Client: clientBuilder.WithObjects(&matchingRoute).Build(), serviceClusterIP: clusterIP}

					err := reconciler.EnforceInstanceExposition(ctx)
					Expect(err).ToNot(HaveOccurred())

					var resultRoute gatewayv1.HTTPRoute
					Expect(reconciler.Client.Get(ctx, httpRouteName, &resultRoute)).To(Succeed())
					Expect(resultRoute.Spec.ParentRefs).To(HaveLen(1))
					Expect(string(resultRoute.Spec.ParentRefs[0].Name)).To(Equal(reconciler.ExpositionConfig.GatewayName))
					Expect(string(*resultRoute.Spec.ParentRefs[0].Namespace)).To(Equal(reconciler.ExpositionConfig.GatewayNamespace))
					// Verify that existing rules are preserved since gateway matches
					Expect(resultRoute.Spec.Rules).To(Equal(customRules))
				})
			})
		})

		Describe("Ingress creation", func() {
			Context("Gateway API mode disabled", func() {
				BeforeEach(func() { reconciler.ExpositionConfig.GatewayAPIMode = false })

				It("should return without creating resources when the environment index is out of range", func() {
					index = 10
					ctx = clctx.EnvironmentIndexInto(ctx, index)

					err := reconciler.EnforceInstanceExposition(ctx)
					Expect(err).ToNot(HaveOccurred())

					Expect(reconciler.Client.Get(ctx, serviceName, &corev1.Service{})).To(HaveOccurred())
					Expect(reconciler.Client.Get(ctx, ingressName, &netv1.Ingress{})).To(HaveOccurred())
				})

				It("should not create the Ingress when no Service is available", func() {
					reconciler.Client = FakeClientWrapped{Client: clientBuilder.WithObjects().Build(), serviceClusterIP: ""}

					err := reconciler.EnforceInstanceExposition(ctx)
					Expect(err).ToNot(HaveOccurred())

					Expect(reconciler.Client.Get(ctx, ingressName, &netv1.Ingress{})).To(HaveOccurred())
				})

				It("should create the Ingress for VMs with a GUI", func() {
					err := reconciler.EnforceInstanceExposition(ctx)
					Expect(err).ToNot(HaveOccurred())

					Expect(reconciler.Client.Get(ctx, ingressName, &netv1.Ingress{})).To(Succeed())
					Expect(reconciler.Client.Get(ctx, serviceName, &corev1.Service{})).To(Succeed())
					Expect(instance.Status.Environments[index].IP).To(Equal(clusterIP))
					Expect(instance.Status.Environments[index].ExpositionAccepted).To(BeTrue())
				})

				DescribeTable("should skip creating the Ingress for GUI-less VMs and mark ExpositionAccepted false",
					func(envType clv1alpha2.EnvironmentType) {
						environment.EnvironmentType = envType
						environment.GuiEnabled = false
						ctx, _ = clctx.EnvironmentInto(ctx, &environment)

						err := reconciler.EnforceInstanceExposition(ctx)
						Expect(err).ToNot(HaveOccurred())

						Expect(reconciler.Client.Get(ctx, serviceName, &corev1.Service{})).To(Succeed())
						Expect(reconciler.Client.Get(ctx, ingressName, &netv1.Ingress{})).To(HaveOccurred())
						Expect(instance.Status.Environments[index].ExpositionAccepted).To(BeFalse())
					},
					Entry("ClassVM", clv1alpha2.ClassVM),
					Entry("ClassCloudVM", clv1alpha2.ClassCloudVM),
					Entry("ClassLocalVM", clv1alpha2.ClassLocalVM),
				)

				It("should delete the HTTPRoute if present and create the Ingress", func() {
					httpRoute := gatewayv1.HTTPRoute{ObjectMeta: forge.ObjectMetaWithSuffix(&instance, environment.Name)}
					reconciler.Client = FakeClientWrapped{Client: clientBuilder.WithObjects(&httpRoute).Build(), serviceClusterIP: clusterIP}

					err := reconciler.EnforceInstanceExposition(ctx)
					Expect(err).ToNot(HaveOccurred())

					Expect(reconciler.Client.Get(ctx, httpRouteName, &gatewayv1.HTTPRoute{})).To(HaveOccurred())
					Expect(reconciler.Client.Get(ctx, ingressName, &netv1.Ingress{})).To(Succeed())
				})

				It("should add authentication annotations when enabled", func() {
					reconciler.ExpositionConfig.EnableAuthentication = true

					err := reconciler.EnforceInstanceExposition(ctx)
					Expect(err).ToNot(HaveOccurred())

					ing := netv1.Ingress{}
					Expect(reconciler.Client.Get(ctx, ingressName, &ing)).To(Succeed())
					Expect(ing.Annotations).To(HaveKey("nginx.ingress.kubernetes.io/auth-url"))
					Expect(ing.Annotations).To(HaveKey("nginx.ingress.kubernetes.io/auth-signin"))
				})
			})
=======
				Expect(reconciler.Client.Get(ctx, httpRouteName, &gatewayv1.HTTPRoute{})).To(Succeed())
				Expect(instance.Status.Environments[index].ExpositionAccepted).To(BeFalse())
			})

			It("should set ExpositionAccepted to true if the HTTPRoute is accepted", func() {
				httpRoute := gatewayv1.HTTPRoute{ObjectMeta: forge.ObjectMetaWithSuffix(&instance, environment.Name)}
				httpRoute.Status.Parents = []gatewayv1.RouteParentStatus{{ControllerName: "gateway.networking.k8s.io/gateway-controller", ParentRef: gatewayv1.ParentReference{Name: "fake-gw", Namespace: ptr.To(gatewayv1.Namespace("fake-gw-ns"))}, Conditions: []metav1.Condition{{Type: string(gatewayv1.RouteConditionAccepted), Status: metav1.ConditionTrue}}}}
				reconciler.Client = FakeClientWrapped{Client: clientBuilder.WithObjects(&httpRoute).Build(), serviceClusterIP: clusterIP}

				err := reconciler.EnforceInstanceExposition(ctx)
				Expect(err).ToNot(HaveOccurred())

				Expect(reconciler.Client.Get(ctx, httpRouteName, &gatewayv1.HTTPRoute{})).To(Succeed())
				Expect(instance.Status.Environments[index].ExpositionAccepted).To(BeTrue())
			})
		})

		It("should not error when the HTTPRoute exists but has no status", func() {
			httpRoute := gatewayv1.HTTPRoute{ObjectMeta: forge.ObjectMetaWithSuffix(&instance, environment.Name)}
			reconciler.Client = FakeClientWrapped{Client: clientBuilder.WithObjects(&httpRoute).Build(), serviceClusterIP: clusterIP}

			err := reconciler.EnforceInstanceExposition(ctx)
			Expect(err).ToNot(HaveOccurred())

			Expect(instance.Status.Environments[index].ExpositionAccepted).To(BeFalse())
		})

		It("should not error when getHTTPRouteAcceptedStatus receives an HTTPRoute with empty status", func() {
			httpRoute := gatewayv1.HTTPRoute{ObjectMeta: forge.ObjectMetaWithSuffix(&instance, environment.Name)}
			reconciler.Client = FakeClientWrapped{Client: clientBuilder.WithObjects(&httpRoute).Build(), serviceClusterIP: clusterIP}

			err := reconciler.EnforceInstanceExposition(ctx)
			Expect(err).ToNot(HaveOccurred())

			Expect(instance.Status.Environments[index].ExpositionAccepted).To(BeFalse())
>>>>>>> 4b3eb125 (removed static ingresses)
		})
	})

	When("instance is not running", func() {
		BeforeEach(func() { instance.Spec.Running = false })

		It("should extend Status.Environments and clear the IP when the index is out of range", func() {
			index = 5
			ctx = clctx.EnvironmentIndexInto(ctx, index)

			err := reconciler.EnforceInstanceExposition(ctx)
			Expect(err).ToNot(HaveOccurred())

			Expect(len(instance.Status.Environments)).To(BeNumerically(">", index))
			Expect(instance.Status.Environments[index].IP).To(Equal(""))
			Expect(instance.Status.Environments[index].ExpositionAccepted).To(BeFalse())
		})

<<<<<<< HEAD
		It("should remove the Service, Ingress and HTTPRoute if present and clear status", func() {
=======
		It("should remove the Service and HTTPRoute if present and clear status", func() {
>>>>>>> 4b3eb125 (removed static ingresses)
			svc := corev1.Service{ObjectMeta: forge.ObjectMetaWithSuffix(&instance, environment.Name)}
			httpRoute := gatewayv1.HTTPRoute{ObjectMeta: forge.ObjectMetaWithSuffix(&instance, environment.Name)}
			reconciler.Client = FakeClientWrapped{Client: clientBuilder.WithObjects(&svc, &httpRoute).Build(), serviceClusterIP: clusterIP}

			err := reconciler.EnforceInstanceExposition(ctx)
			Expect(err).ToNot(HaveOccurred())

			Expect(reconciler.Client.Get(ctx, serviceName, &corev1.Service{})).To(HaveOccurred())
			Expect(reconciler.Client.Get(ctx, httpRouteName, &gatewayv1.HTTPRoute{})).To(HaveOccurred())
			Expect(instance.Status.Environments[index].IP).To(Equal(""))
			Expect(instance.Status.Environments[index].ExpositionAccepted).To(BeFalse())
		})
<<<<<<< HEAD
	})

	Context("Failure cases", func() {
		It("should not error when no resources exist and leave status untouched", func() {
			instance.Spec.Running = false
=======
>>>>>>> 4b3eb125 (removed static ingresses)

		It("should not error when no resources exist and leave status untouched", func() {
			err := reconciler.EnforceInstanceExposition(ctx)
			Expect(err).ToNot(HaveOccurred())

			Expect(instance.Status.Environments[index].IP).To(Equal(""))
		})
<<<<<<< HEAD

		It("should not error when the HTTPRoute exists but has no status", func() {
			reconciler.ExpositionConfig.GatewayAPIMode = true
			instance.Spec.Running = true
			httpRoute := gatewayv1.HTTPRoute{ObjectMeta: forge.ObjectMetaWithSuffix(&instance, environment.Name)}
			reconciler.Client = FakeClientWrapped{Client: clientBuilder.WithObjects(&httpRoute).Build(), serviceClusterIP: clusterIP}

			err := reconciler.EnforceInstanceExposition(ctx)
			Expect(err).ToNot(HaveOccurred())

			Expect(instance.Status.Environments[index].ExpositionAccepted).To(BeFalse())
		})

		It("should not error when getHTTPRouteAcceptedStatus receives an HTTPRoute with empty status", func() {
			reconciler.ExpositionConfig.GatewayAPIMode = true
			instance.Spec.Running = true
			httpRoute := gatewayv1.HTTPRoute{ObjectMeta: forge.ObjectMetaWithSuffix(&instance, environment.Name)}
			reconciler.Client = FakeClientWrapped{Client: clientBuilder.WithObjects(&httpRoute).Build(), serviceClusterIP: clusterIP}

			err := reconciler.EnforceInstanceExposition(ctx)
			Expect(err).ToNot(HaveOccurred())

			Expect(instance.Status.Environments[index].ExpositionAccepted).To(BeFalse())
		})
=======
>>>>>>> 4b3eb125 (removed static ingresses)
	})
})
