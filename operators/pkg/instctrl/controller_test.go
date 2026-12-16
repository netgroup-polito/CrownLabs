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

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gstruct"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	virtv1 "kubevirt.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
	gatewayv1 "sigs.k8s.io/gateway-api/apis/v1"

	apicommon "github.com/netgroup-polito/CrownLabs/operators/api/common"
	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	clctx "github.com/netgroup-polito/CrownLabs/operators/pkg/clcontext"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
	. "github.com/netgroup-polito/CrownLabs/operators/pkg/utils/tests"
)

// The following are integration tests aiming to verify that the instance controller
// reconcile method correctly creates the various resources it has to manage,
// by running several combinations of configuration. This is not exaustive
// as a more granular coverage is achieved through the unit tests in this package.
var _ = Describe("The instance-controller Reconcile method", func() {
	ctx := context.Background()
	var (
		testName         string
		prettyName       string
		runInstance      bool
		instance         clv1alpha2.Instance
		pod              corev1.Pod
		environmentList  []clv1alpha2.Environment
		template         clv1alpha2.Template
		myDriveMirrorPVC corev1.PersistentVolumeClaim
		httpRoute        gatewayv1.HTTPRoute
		service          corev1.Service
		createTenant     bool
		createTemplate   bool
	)

	const (
		host              = "fakesite.com"
		InstanceURLPrefix = "/instance"
	)

	RunReconciler := func() error {
		_, err := instanceReconciler.Reconcile(ctx, reconcile.Request{
			NamespacedName: forge.NamespacedNameFromObject(&instance),
		})
		if err != nil {
			return err
		}
		return k8sClient.Get(ctx, forge.NamespacedNameFromObject(&instance), &instance)
	}

	BeforeEach(func() {
		createTenant = true
		createTemplate = true
		environmentList = []clv1alpha2.Environment{
			{
				Name:            "app-1",
				Image:           "some-image:v0",
				EnvironmentType: clv1alpha2.ClassStandalone,
				Persistent:      false,
				GuiMode:         clv1alpha2.GuiModeWeb,
				Resources: clv1alpha2.EnvironmentResources{
					ResourceSpec: apicommon.ResourceSpec{
						CPU:    1,
						Memory: resource.MustParse("1Gi"),
						Disk:   resource.MustParse("10Gi"),
					},
					ReservedCPUPercentage: 20,
				},
			},
			{
				Name:            "dev-1",
				Image:           "some-image-dev:v1",
				EnvironmentType: clv1alpha2.ClassStandalone,
				Persistent:      true,
				GuiMode:         clv1alpha2.GuiModeWeb,
				Resources: clv1alpha2.EnvironmentResources{
					ResourceSpec: apicommon.ResourceSpec{
						CPU:    1,
						Memory: resource.MustParse("1Gi"),
						Disk:   resource.MustParse("10Gi"),
					},
					ReservedCPUPercentage: 20,
				},
			},
		}
	})

	JustBeforeEach(func() {
		ns := corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: testName, Labels: whiteListMap}}
		pns := clv1alpha2.NameCreated{
			Name:    testName,
			Created: true,
		}
		tenant := clv1alpha2.Tenant{
			ObjectMeta: metav1.ObjectMeta{Name: testName},
			Spec: clv1alpha2.TenantSpec{
				Email: "test@email.me",
			},
		}
		template = clv1alpha2.Template{
			ObjectMeta: metav1.ObjectMeta{Name: testName, Namespace: testName},
			Spec: clv1alpha2.TemplateSpec{
				WorkspaceRef:    clv1alpha2.GenericRef{Name: testName},
				EnvironmentList: environmentList,
				Cleanup: clv1alpha2.CleanupOptions{
					DeleteAfterCreation:   "never",
					StopAfterInactivity:   "never",
					DeleteAfterInactivity: "never",
				},
			},
		}
		instance = clv1alpha2.Instance{
			ObjectMeta: metav1.ObjectMeta{Name: testName, Namespace: testName},
			Spec: clv1alpha2.InstanceSpec{
				Template:   clv1alpha2.GenericRef{Name: testName, Namespace: testName},
				Tenant:     clv1alpha2.GenericRef{Name: testName, Namespace: testName},
				Running:    runInstance,
				PrettyName: prettyName,
			},
		}
		pod = corev1.Pod{
			ObjectMeta: metav1.ObjectMeta{
				Name:      testName,
				Namespace: testName,
				Labels:    forge.InstanceSelectorLabels(&instance),
			},
			Spec: corev1.PodSpec{
				NodeSelector: map[string]string{"key": "value", "kubevirt.io/schedulable": "true"},
				NodeName:     testName,
				Containers: []corev1.Container{{
					Image: "some-image:v0",
					Name:  "some-container",
				}},
			},
		}
		myDriveMirrorPVC = corev1.PersistentVolumeClaim{
			ObjectMeta: metav1.ObjectMeta{
				Name:      forge.MyDrivePVCMirrorName(testName),
				Namespace: testName,
			},
			Spec: corev1.PersistentVolumeClaimSpec{
				AccessModes: []corev1.PersistentVolumeAccessMode{corev1.ReadWriteMany},
				Resources: corev1.VolumeResourceRequirements{
					Requests: corev1.ResourceList{
						corev1.ResourceStorage: *resource.NewScaledQuantity(1, resource.Giga),
					},
				},
			},
		}

		Expect(k8sClient.Create(ctx, &ns)).To(Succeed())
		if createTenant {
			Expect(k8sClient.Create(ctx, &tenant)).To(Succeed())
			tenant.Status.PersonalNamespace = pns
			Expect(k8sClient.Status().Update(ctx, &tenant)).To(Succeed())
			ctx, _ = clctx.TenantInto(ctx, &tenant)
		}
		if createTemplate {
			Expect(k8sClient.Create(ctx, &template)).To(Succeed())
			ctx, _ = clctx.TemplateInto(ctx, &template)
		}
		Expect(k8sClient.Create(ctx, &instance)).To(Succeed())
		ctx, _ = clctx.InstanceInto(ctx, &instance)

		Expect(k8sClient.Create(ctx, &myDriveMirrorPVC)).To(Succeed())
	})

	StandaloneContainerIt := func() {
		It("Should correctly reconcile the instance", func() {
			Expect(RunReconciler()).To(Succeed())

			expectedURL := fmt.Sprintf("https://%v%v/%v/", host, InstanceURLPrefix, instance.UID)
			Expect(instance.Status.URL).To(Equal(expectedURL))

			Expect(instance.Status.Environments).ToNot(BeEmpty())

			for _, env := range instance.Status.Environments {
				Expect(env.Phase).To(Equal(clv1alpha2.EnvironmentPhaseOff))
			}
			Expect(instance.Status.Phase).To(Equal(clv1alpha2.EnvironmentPhaseOff))

			By("Asserting the deployment has been created with no replicas", func() {
				var deploy appsv1.Deployment
				for _, env := range template.Spec.EnvironmentList {
					Expect(k8sClient.Get(ctx, forge.NamespacedNameWithSuffix(&instance, env.Name), &deploy)).To(Succeed())
					Expect(deploy.Spec.Replicas).To(PointTo(BeNumerically("==", 0)))
				}
			})

			By("Asserting the PVC has been created", func() {
				var pvc corev1.PersistentVolumeClaim
				for _, env := range template.Spec.EnvironmentList {
					if env.Persistent {
						Expect(k8sClient.Get(ctx, forge.NamespacedNameWithSuffix(&instance, env.Name), &pvc)).To(Succeed())
					}
				}
			})

			By("Asserting the exposition resources aren't present", func() {
				for _, env := range template.Spec.EnvironmentList {
					Expect(k8sClient.Get(ctx, forge.NamespacedNameWithSuffix(&instance, env.Name), &service)).To(FailBecauseNotFound())
					Expect(k8sClient.Get(ctx, forge.NamespacedNameWithSuffix(&instance, env.Name), &httpRoute)).To(FailBecauseNotFound())
				}
			})

			By("Setting the instance to running", func() {
				instance.Spec.Running = true
				Expect(k8sClient.Update(ctx, &instance)).To(Succeed())
				Expect(RunReconciler()).To(Succeed())
			})

			By("Asserting the right exposition resources exist", func() {
				for _, env := range template.Spec.EnvironmentList {
					Expect(k8sClient.Get(ctx, forge.NamespacedNameWithSuffix(&instance, env.Name), &service)).To(Succeed())
					Expect(k8sClient.Get(ctx, forge.NamespacedNameWithSuffix(&instance, env.Name), &httpRoute)).To(Succeed())
				}
			})

			By("Asserting the state is coherent", func() {
				Expect(instance.Status.Environments).ToNot(BeEmpty())
				for _, env := range instance.Status.Environments {
					Expect(env.Phase).To(Equal(clv1alpha2.EnvironmentPhaseStarting))
				}
				Expect(instance.Status.Phase).To(Equal(clv1alpha2.EnvironmentPhaseStarting))
			})

			By("Asserting the deployment has been created", func() {
				var deploy appsv1.Deployment
				for _, env := range template.Spec.EnvironmentList {
					Expect(k8sClient.Get(ctx, forge.NamespacedNameWithSuffix(&instance, env.Name), &deploy)).To(Succeed())
					Expect(deploy.Spec.Replicas).To(PointTo(BeNumerically("==", 1)))
				}
			})

			By("Asserting the root url is empty", func() {
				expectedURL := fmt.Sprintf("https://%v%v/%v/", host, InstanceURLPrefix, instance.UID)
				Expect(instance.Status.URL).To(Equal(expectedURL))
			})
		})
	}

	Context("The instance is standalone based", func() {
		When("the environment is persistent", func() {
			BeforeEach(func() {
				testName = "test-standalone-persistent"
				for i := range environmentList {
					environmentList[i].EnvironmentType = clv1alpha2.ClassStandalone
					environmentList[i].Persistent = true
				}
				runInstance = false
			})

			StandaloneContainerIt()
		})
		When("the environment is NOT persistent", func() {
			BeforeEach(func() {
				testName = "test-standalone-not-persistent"
				for i := range environmentList {
					environmentList[i].EnvironmentType = clv1alpha2.ClassStandalone
					environmentList[i].Persistent = false
				}
				runInstance = false
			})
			StandaloneContainerIt()
		})
	})

	Context("The instance is VM based", func() {
		When("the environment is persistent", func() {
			ContextBody := func(envType clv1alpha2.EnvironmentType, name string) {
				BeforeEach(func() {
					testName = name
					for i := range environmentList {
						environmentList[i].EnvironmentType = envType
						environmentList[i].Persistent = true
					}
					runInstance = false
				})

				It("Should correctly reconcile the instance", func() {
					Expect(RunReconciler()).To(Succeed())

					// Check the status phase is unset since it's retrieved from the VM (and the kubervirt operator is not available in the test env)
					Expect(instance.Status.Environments).ToNot(BeEmpty())
					for _, env := range instance.Status.Environments {
						Expect(env.Phase).To(Equal(clv1alpha2.EnvironmentPhaseUnset))
					}
					Expect(instance.Status.Phase).To(Equal(clv1alpha2.EnvironmentPhaseUnset))

					By("Asserting the VM has been created", func() {
						for _, env := range template.Spec.EnvironmentList {
							var vm virtv1.VirtualMachine
							if env.EnvironmentType == clv1alpha2.ClassVM || env.EnvironmentType == clv1alpha2.ClassCloudVM {

								Expect(k8sClient.Get(ctx, forge.NamespacedNameWithSuffix(&instance, env.Name), &vm)).To(Succeed())
								Expect(vm.Spec.Running).To(PointTo(BeFalse()))
							}
						}
					})

					By("Asserting the exposition resources aren't present", func() {
						for _, env := range template.Spec.EnvironmentList {
							Expect(k8sClient.Get(ctx, forge.NamespacedNameWithSuffix(&instance, env.Name), &service)).To(FailBecauseNotFound())
							Expect(k8sClient.Get(ctx, forge.NamespacedNameWithSuffix(&instance, env.Name), &httpRoute)).To(FailBecauseNotFound())
						}
					})

					By("Setting the instance to running", func() {
						instance.Spec.Running = true
						Expect(k8sClient.Update(ctx, &instance)).To(Succeed())
						Expect(RunReconciler()).To(Succeed())
					})

					By("Asserting the right exposition resources exist", func() {
						for _, env := range template.Spec.EnvironmentList {
							Expect(k8sClient.Get(ctx, forge.NamespacedNameWithSuffix(&instance, env.Name), &service)).To(Succeed())
							Expect(k8sClient.Get(ctx, forge.NamespacedNameWithSuffix(&instance, env.Name), &httpRoute)).To(Succeed())
						}
					})

					By("Asserting the state is coherent", func() {
						var vm virtv1.VirtualMachine
						for _, env := range template.Spec.EnvironmentList {
							if env.EnvironmentType == clv1alpha2.ClassVM || env.EnvironmentType == clv1alpha2.ClassCloudVM {
								Expect(k8sClient.Get(ctx, forge.NamespacedNameWithSuffix(&instance, env.Name), &vm)).To(Succeed())
								vm.Status.PrintableStatus = virtv1.VirtualMachineStatusRunning
								Expect(k8sClient.Update(ctx, &vm)).To(Succeed())
							}
						}
						Expect(RunReconciler()).To(Succeed())

						Expect(instance.Status.Environments).ToNot(BeEmpty())
						for _, env := range instance.Status.Environments {
							Expect(env.Phase).To(Equal(clv1alpha2.EnvironmentPhaseRunning))
						}
						Expect(instance.Status.Phase).To(Equal(clv1alpha2.EnvironmentPhaseRunning))
					})

					By("Asserting the VM spec has been changed", func() {
						var vm virtv1.VirtualMachine
						for _, env := range template.Spec.EnvironmentList {
							if env.EnvironmentType == clv1alpha2.ClassVM || env.EnvironmentType == clv1alpha2.ClassCloudVM {
								Expect(k8sClient.Get(ctx, forge.NamespacedNameWithSuffix(&instance, env.Name), &vm)).To(Succeed())
								Expect(vm.Spec.Running).To(PointTo(BeTrue()))
							}
						}

					})

					By("Asserting the root url was correctly assigned if the vm has gui enabled", func() {
						expectedURL := fmt.Sprintf("https://%v%v/%v/", host, InstanceURLPrefix, instance.UID)
						Expect(instance.Status.URL).To(Equal(expectedURL))
					})

				})
			}

			Context("The environment type is VirtualMachine", func() { ContextBody(clv1alpha2.ClassVM, "test-vm-persistent") })
			Context("The environment type is CloudVM", func() { ContextBody(clv1alpha2.ClassCloudVM, "test-cloudvm-persistent") })

		})

		When("the environment is NOT persistent", func() {
			BeforeEach(func() {
				testName = "test-vm-not-persistent"
				for i := range environmentList {
					environmentList[i].EnvironmentType = clv1alpha2.ClassVM
					environmentList[i].Persistent = false
				}
				runInstance = false
			})

			It("Should correctly reconcile the instance", func() {
				Expect(RunReconciler()).To(Succeed())
				Expect(instance.Status.Environments).ToNot(BeEmpty())
				for i := range instance.Status.Environments {
					Expect(instance.Status.Environments[i].Phase).To(Equal(clv1alpha2.EnvironmentPhaseOff))
				}
				Expect(instance.Status.Phase).To(Equal(clv1alpha2.EnvironmentPhaseOff))
				By("Asserting the VM has NOT been created", func() {
					var vmi virtv1.VirtualMachineInstance
					for i := range template.Spec.EnvironmentList {
						if template.Spec.EnvironmentList[i].EnvironmentType == clv1alpha2.ClassVM {
							Expect(k8sClient.Get(ctx, forge.NamespacedNameWithSuffix(&instance, template.Spec.EnvironmentList[i].Name), &vmi)).To(FailBecauseNotFound())
						}
					}
				})

				By("Asserting the exposition resources aren't present", func() {
					for i := range template.Spec.EnvironmentList {
						Expect(k8sClient.Get(ctx, forge.NamespacedNameWithSuffix(&instance, template.Spec.EnvironmentList[i].Name), &service)).To(FailBecauseNotFound())
						Expect(k8sClient.Get(ctx, forge.NamespacedNameWithSuffix(&instance, template.Spec.EnvironmentList[i].Name), &httpRoute)).To(FailBecauseNotFound())
					}
				})

				By("Setting the instance to running", func() {
					instance.Spec.Running = true
					Expect(k8sClient.Update(ctx, &instance)).To(Succeed())
					Expect(RunReconciler()).To(Succeed())
				})

				By("Asserting the right exposition resources exist", func() {
					for i := range template.Spec.EnvironmentList {
						Expect(k8sClient.Get(ctx, forge.NamespacedNameWithSuffix(&instance, template.Spec.EnvironmentList[i].Name), &service)).To(Succeed())
						Expect(k8sClient.Get(ctx, forge.NamespacedNameWithSuffix(&instance, template.Spec.EnvironmentList[i].Name), &httpRoute)).To(Succeed())
					}
				})

				By("Asserting the VM has been created", func() {
					var vmi virtv1.VirtualMachineInstance
					for _, env := range template.Spec.EnvironmentList {
						if env.EnvironmentType == clv1alpha2.ClassVM {
							Expect(k8sClient.Get(ctx, forge.NamespacedNameWithSuffix(&instance, env.Name), &vmi)).To(Succeed())
							vmi.Status.Phase = virtv1.Running
							Expect(k8sClient.Update(ctx, &vmi)).To(Succeed())
						}
					}

				})

				By("Asserting the state is coherent", func() {
					Expect(RunReconciler()).To(Succeed())
					Expect(instance.Status.Environments).ToNot(BeEmpty())
					for i := range instance.Status.Environments {
						Expect(instance.Status.Environments[i].Phase).To(Equal(clv1alpha2.EnvironmentPhaseRunning))
					}
					Expect(instance.Status.Phase).To(Equal(clv1alpha2.EnvironmentPhaseRunning))
				})
			})
		})

		When("the graphical desktop is configured", func() {
			SetGuiModes := func(name string, guiModes [2]clv1alpha2.GuiMode) {
				BeforeEach(func() {
					testName = name
					for i := range environmentList {
						environmentList[i].EnvironmentType = clv1alpha2.ClassVM
						environmentList[i].Persistent = false
						environmentList[i].GuiMode = guiModes[i]
					}
					runInstance = true
				})
			}

			Context("through guiMode Web", func() {
				SetGuiModes("test-vm-gui-web", [2]clv1alpha2.GuiMode{clv1alpha2.GuiModeWeb, clv1alpha2.GuiModeWeb})

				It("Should set the instance URL and no websocket endpoint", func() {
					Expect(RunReconciler()).To(Succeed())
					Expect(instance.Status.URL).To(Equal(fmt.Sprintf("https://%v%v/%v/", host, InstanceURLPrefix, instance.UID)))
					for i := range instance.Status.Environments {
						Expect(instance.Status.Environments[i].VNCEndpoint).To(BeEmpty())
					}
				})
			})

			Context("through guiMode Native", func() {
				SetGuiModes("test-vm-gui-native", [2]clv1alpha2.GuiMode{clv1alpha2.GuiModeNative, clv1alpha2.GuiModeNative})

				It("Should set the websocket endpoints and no instance URL", func() {
					Expect(RunReconciler()).To(Succeed())
					Expect(instance.Status.URL).To(BeEmpty())
					for i := range instance.Status.Environments {
						Expect(instance.Status.Environments[i].VNCEndpoint).To(Equal(
							fmt.Sprintf("wss://%v%v/%v/%v/", host, InstanceURLPrefix, instance.UID, instance.Status.Environments[i].Name)))
					}
				})
			})

			Context("through both guiModes", func() {
				SetGuiModes("test-vm-gui-mixed", [2]clv1alpha2.GuiMode{clv1alpha2.GuiModeWeb, clv1alpha2.GuiModeNative})

				It("Should set the instance URL and the websocket endpoint of the Native environment only", func() {
					Expect(RunReconciler()).To(Succeed())
					Expect(instance.Status.URL).To(Equal(fmt.Sprintf("https://%v%v/%v/", host, InstanceURLPrefix, instance.UID)))
					Expect(instance.Status.Environments[0].VNCEndpoint).To(BeEmpty())
					Expect(instance.Status.Environments[1].VNCEndpoint).To(Equal(
						fmt.Sprintf("wss://%v%v/%v/%v/", host, InstanceURLPrefix, instance.UID, instance.Status.Environments[1].Name)))
				})
			})
		})

		When("the template graphical desktop changes after the instance creation", func() {
			BeforeEach(func() {
				testName = "test-vm-gui-recorded"
				for i := range environmentList {
					environmentList[i].EnvironmentType = clv1alpha2.ClassVM
					environmentList[i].Persistent = false
					environmentList[i].GuiMode = clv1alpha2.GuiModeNative
				}
				runInstance = true
			})

			It("Should keep exposing the environments with the mode they were created with", func() {
				Expect(RunReconciler()).To(Succeed())

				By("Recording the graphical desktop mode on the instance", func() {
					for _, env := range template.Spec.EnvironmentList {
						Expect(instance.GetLabels()).To(HaveKeyWithValue(forge.GuiModeLabelKey(env.Name), string(clv1alpha2.GuiModeNative)))
					}
				})

				By("Switching the template to the Web mode", func() {
					for i := range template.Spec.EnvironmentList {
						template.Spec.EnvironmentList[i].GuiMode = clv1alpha2.GuiModeWeb
					}
					Expect(k8sClient.Update(ctx, &template)).To(Succeed())
				})

				By("Restarting the instance, which recreates the exposition resources", func() {
					instance.Spec.Running = false
					Expect(k8sClient.Update(ctx, &instance)).To(Succeed())
					Expect(RunReconciler()).To(Succeed())

					instance.Spec.Running = true
					Expect(k8sClient.Update(ctx, &instance)).To(Succeed())
					Expect(RunReconciler()).To(Succeed())
				})

				By("Asserting the exposition still targets QEMU's native VNC server", func() {
					for _, env := range template.Spec.EnvironmentList {
						Expect(instance.GetLabels()).To(HaveKeyWithValue(forge.GuiModeLabelKey(env.Name), string(clv1alpha2.GuiModeNative)))

						Expect(k8sClient.Get(ctx, forge.NamespacedNameWithSuffix(&instance, env.Name), &service)).To(Succeed())
						Expect(service.Spec.Ports).To(ContainElement(HaveField("Port", BeEquivalentTo(forge.NativeVNCPortNumber))))

						Expect(k8sClient.Get(ctx, forge.NamespacedNameWithSuffix(&instance, env.Name), &httpRoute)).To(Succeed())
						Expect(*httpRoute.Spec.Rules[0].BackendRefs[0].Port).To(BeEquivalentTo(forge.NativeVNCPortNumber))
					}
				})

				By("Asserting the status still points to the websocket endpoints", func() {
					Expect(instance.Status.URL).To(BeEmpty())
					for i := range instance.Status.Environments {
						Expect(instance.Status.Environments[i].VNCEndpoint).ToNot(BeEmpty())
					}
				})
			})
		})

		When("the environment has no guiMode", func() {
			BeforeEach(func() {
				testName = "test-vm-no-gui"
				for i := range environmentList {
					environmentList[i].EnvironmentType = clv1alpha2.ClassVM
					environmentList[i].Persistent = false
					environmentList[i].GuiMode = ""
				}
				runInstance = true
			})

			It("Should not set the instance URL", func() {
				Expect(RunReconciler()).To(Succeed())
				Expect(instance.Status.URL).To(BeEmpty())
			})
		})
	})

	PodStatusIt := func(t string, envtype clv1alpha2.EnvironmentType, persistent bool) {
		BeforeEach(func() {
			testName = t

			runInstance = false
			for i := range environmentList {
				environmentList[i].EnvironmentType = envtype
				environmentList[i].Persistent = persistent
			}

			pod.Spec.NodeName = testName
		})

		It("Should correctly reconcile the instance", func() {
			Expect(RunReconciler()).To(Succeed())

			Expect(instance.Status.NodeName).To(Equal(""))
			Expect(instance.Status.NodeSelector).To(BeNil())

			Expect(k8sClient.Create(ctx, &pod)).To(Succeed())
			instance.Spec.Running = true
			Expect(k8sClient.Update(ctx, &instance)).To(Succeed())

			Expect(RunReconciler()).To(Succeed())

			Expect(instance.Status.NodeName).To(Equal(testName))
			Expect(instance.Status.NodeSelector).To(Equal(map[string]string{"key": "value"}))

			instance.Spec.Running = false
			Expect(k8sClient.Update(ctx, &instance)).To(Succeed())
			Expect(RunReconciler()).To(Succeed())

			Expect(instance.Status.NodeName).To(Equal(""))
			Expect(instance.Status.NodeSelector).To(BeNil())
		})
	}

	Context("Put pod schedule status into instance", func() {
		When("The instance is a VM and is not persistent", func() {
			PodStatusIt("pod-stat-vm-np", clv1alpha2.ClassVM, false)
		})
		When("The instance is a VM and is persistent", func() {
			PodStatusIt("pod-stat-vm-p", clv1alpha2.ClassVM, true)
		})
		When("The instance is a container", func() {
			PodStatusIt("pod-stat-cont", clv1alpha2.ClassContainer, true)
		})
	})

	Context("Node selector field handling", func() {
		When("Pod doesn't have kubevirt.io/schedulable label", func() {
			BeforeEach(func() {
				testName = "pod-kubevirt-label"
				runInstance = false
				for i := range environmentList {
					environmentList[i].EnvironmentType = clv1alpha2.ClassVM
					environmentList[i].Persistent = true
				}
				pod.Spec.NodeName = testName

				pod.Spec.NodeSelector = make(map[string]string)
				pod.Spec.NodeSelector["key"] = "value"
			})

			It("Should do no operation", func() {
				Expect(RunReconciler()).To(Succeed())

				Expect(k8sClient.Create(ctx, &pod)).To(Succeed())

				instance.Spec.Running = true
				Expect(k8sClient.Update(ctx, &instance)).To(Succeed())
				Expect(RunReconciler()).To(Succeed())

				Expect(instance.Status.NodeSelector).To(Equal(map[string]string{"key": "value"}))
			})
		})
	})

	Context("PrettyName handling", func() {
		When("no name is set", func() {
			BeforeEach(func() {
				testName = "test-pretty-name-gen"
				prettyName = ""
			})

			It("should set a prettyName", func() {
				Expect(RunReconciler()).To(Succeed())
				Expect(instance.Spec.PrettyName).NotTo(BeEmpty())
			})
		})

		When("name is set", func() {
			const prettyNameTest = "Some pretty name!"
			BeforeEach(func() {
				testName = "test-pretty-name-set"
				prettyName = prettyNameTest
			})

			It("should not change the prettyName", func() {
				Expect(RunReconciler()).To(Succeed())
				Expect(instance.Spec.PrettyName).To(Equal(prettyNameTest))
			})
		})
	})

	Context("Instance off annotation handling", func() {
		BeforeEach(func() {
			testName = "test-instance-off-annotation"
			runInstance = true
		})

		It("should set annotation when running changes to false and remove it when changes to true", func() {
			Expect(RunReconciler()).To(Succeed())
			Expect(instance.Annotations).NotTo(HaveKey(forge.LastPoweredOffTimestampAnnotation))

			By("Setting instance running to false")
			instance.Spec.Running = false
			Expect(k8sClient.Update(ctx, &instance)).To(Succeed())
			Expect(RunReconciler()).To(Succeed())
			Expect(instance.Annotations).To(HaveKey(forge.LastPoweredOffTimestampAnnotation))
			firstTimestamp := instance.Annotations[forge.LastPoweredOffTimestampAnnotation]

			By("Reconciling again without changing state (should not change annotation)")
			Expect(RunReconciler()).To(Succeed())
			Expect(instance.Annotations).To(HaveKeyWithValue(forge.LastPoweredOffTimestampAnnotation, firstTimestamp))

			By("Setting instance running to true")
			instance.Spec.Running = true
			Expect(k8sClient.Update(ctx, &instance)).To(Succeed())
			Expect(RunReconciler()).To(Succeed())
			Expect(instance.Annotations).NotTo(HaveKey(forge.LastPoweredOffTimestampAnnotation))
		})
	})

	Context("In case of misconfiguration", func() {
		When("the template is missing", func() {
			BeforeEach(func() {
				testName = "test-missing-template"
				createTemplate = false
			})

			It("Should fail instance reconcile", func() {
				Expect(RunReconciler()).To(HaveOccurred())
			})
		})

		When("the tenant is missing", func() {
			BeforeEach(func() {
				testName = "test-missing-tenant"
				createTenant = false
			})

			It("Should fail instance reconcile", func() {
				Expect(RunReconciler()).To(HaveOccurred())
			})
		})

		When("the environment is a Cluster, which is not supported yet", func() {
			BeforeEach(func() {
				testName = "test-cluster-unsupported"
				environmentList = []clv1alpha2.Environment{{
					Name:            "wl-cluster",
					Image:           "crownlabs-clusterflavors/k8s-1-30-basic",
					EnvironmentType: clv1alpha2.ClassCluster,
					Resources: clv1alpha2.EnvironmentResources{
						ResourceSpec: apicommon.ResourceSpec{
							CPU:    1,
							Memory: resource.MustParse("1Gi"),
						},
						ReservedCPUPercentage: 20,
					},
					Cluster: &clv1alpha2.ClusterSpec{WorkersCount: 1},
				}}
			})

			It("Should fail instance reconcile", func() {
				Expect(RunReconciler()).To(MatchError(ContainSubstring(`environment type "Cluster" is not supported yet`)))
			})
		})
	})

	Context("Public Exposure functionality", func() {
		When("the template allows public exposure and instance has public exposure config", func() {
			BeforeEach(func() {
				testName = "test-public-exposure-enabled"
				runInstance = true
				// Public exposure only works with single environment templates
				environmentList = []clv1alpha2.Environment{
					{
						Name:            "app-1",
						Image:           "some-image:v0",
						EnvironmentType: clv1alpha2.ClassContainer,
						Persistent:      false,
						GuiMode:         clv1alpha2.GuiModeWeb,
						Resources: clv1alpha2.EnvironmentResources{
							ResourceSpec: apicommon.ResourceSpec{
								CPU:    1,
								Memory: resource.MustParse("1Gi"),
								Disk:   resource.MustParse("10Gi"),
							},
							ReservedCPUPercentage: 20,
						},
					},
				}
			})

			JustBeforeEach(func() {
				// Enable public exposure in template after creation
				var template clv1alpha2.Template
				Expect(k8sClient.Get(ctx, types.NamespacedName{Name: testName, Namespace: testName}, &template)).To(Succeed())
				template.Spec.AllowPublicExposure = true
				Expect(k8sClient.Update(ctx, &template)).To(Succeed())

				// Add public exposure config to instance
				instance.Spec.PublicExposure = &clv1alpha2.InstancePublicExposure{
					Ports: []clv1alpha2.PublicServicePort{
						{
							Name:       "http",
							Port:       8081,
							TargetPort: 80,
						},
					},
				}
				Expect(k8sClient.Update(ctx, &instance)).To(Succeed())
			})

			It("Should create LoadBalancer service for public exposure", func() {
				Expect(RunReconciler()).To(Succeed())

				serviceName := testName + "-pe"
				var lbService corev1.Service
				Expect(k8sClient.Get(ctx, types.NamespacedName{Name: serviceName, Namespace: testName}, &lbService)).To(Succeed())

				By("Asserting the LoadBalancer service has been created", func() {
					// Check service type
					Expect(lbService.Spec.Type).To(Equal(corev1.ServiceTypeLoadBalancer))

					// Check ports
					Expect(lbService.Spec.Ports).To(HaveLen(1))
					Expect(lbService.Spec.Ports[0].Name).To(Equal("http"))
					Expect(lbService.Spec.Ports[0].Port).To(Equal(int32(8081)))
					Expect(lbService.Spec.Ports[0].TargetPort.IntVal).To(Equal(int32(80)))

					// Check annotations for MetalLB
					Expect(lbService.Annotations).To(HaveKey("metallb.universe.tf/address-pool"))
					Expect(lbService.Annotations).To(HaveKey("metallb.universe.tf/allow-shared-ip"))
					Expect(lbService.Annotations).To(HaveKey("metallb.universe.tf/loadBalancerIPs"))

					// Check labels: fixed component label and common labels
					Expect(lbService.Labels).To(HaveKeyWithValue("crownlabs.polito.it/component", "pe"))
					Expect(lbService.Labels).To(HaveKeyWithValue("metallb.universe.tf/ip-pool", "public"))
				})

				By("Asserting the instance status is Provisioning (IP not yet assigned by LB)", func() {
					Expect(instance.Status.PublicExposure).NotTo(BeNil())
					Expect(instance.Status.PublicExposure.Phase).To(Equal(clv1alpha2.PublicExposurePhaseProvisioning))
					Expect(instance.Status.PublicExposure.ExternalIP).To(BeEmpty())
					Expect(instance.Status.PublicExposure.Ports).To(HaveLen(1))
				})

				By("Simulating MetalLB assigning an IP to the service", func() {
					lbService.Status.LoadBalancer = corev1.LoadBalancerStatus{
						Ingress: []corev1.LoadBalancerIngress{{IP: "172.18.0.240"}},
					}
					Expect(k8sClient.Status().Update(ctx, &lbService)).To(Succeed())
				})

				By("Reconciling again after IP assignment", func() {
					Expect(RunReconciler()).To(Succeed())
				})

				By("Asserting the instance status is Ready with the assigned IP", func() {
					Expect(instance.Status.PublicExposure).NotTo(BeNil())
					Expect(instance.Status.PublicExposure.Phase).To(Equal(clv1alpha2.PublicExposurePhaseReady))
					Expect(instance.Status.PublicExposure.ExternalIP).To(Equal("172.18.0.240"))
					Expect(instance.Status.PublicExposure.Ports).To(HaveLen(1))
				})
			})
		})

		When("the template does not allow public exposure", func() {
			BeforeEach(func() {
				testName = "test-public-exposure-disabled"
				runInstance = true
				for i := range environmentList {
					environmentList[i].EnvironmentType = clv1alpha2.ClassContainer
				}
			})

			JustBeforeEach(func() {
				// Add public exposure config to instance (should be ignored)
				instance.Spec.PublicExposure = &clv1alpha2.InstancePublicExposure{
					Ports: []clv1alpha2.PublicServicePort{
						{
							Name:       "http",
							Port:       8082,
							TargetPort: 80,
						},
					},
				}
				Expect(k8sClient.Update(ctx, &instance)).To(Succeed())
			})

			It("Should not create LoadBalancer service", func() {
				Expect(RunReconciler()).To(Succeed())

				By("Asserting the LoadBalancer service was not created", func() {
					serviceName := testName + "-public-exposure"
					var lbService corev1.Service
					Expect(k8sClient.Get(ctx, types.NamespacedName{Name: serviceName, Namespace: testName}, &lbService)).To(FailBecauseNotFound())
				})

				By("Asserting the instance status has no public exposure", func() {
					Expect(instance.Status.PublicExposure).To(BeNil())
				})
			})
		})

		When("the instance is not running", func() {
			BeforeEach(func() {
				testName = "test-public-exposure-not-running"
				runInstance = false
				for i := range environmentList {
					environmentList[i].EnvironmentType = clv1alpha2.ClassContainer
				}
			})

			JustBeforeEach(func() {
				// Enable public exposure in template
				var template clv1alpha2.Template
				Expect(k8sClient.Get(ctx, types.NamespacedName{Name: testName, Namespace: testName}, &template)).To(Succeed())
				template.Spec.AllowPublicExposure = true
				Expect(k8sClient.Update(ctx, &template)).To(Succeed())

				// Add public exposure config to instance
				instance.Spec.PublicExposure = &clv1alpha2.InstancePublicExposure{
					Ports: []clv1alpha2.PublicServicePort{
						{
							Name:       "http",
							Port:       8083,
							TargetPort: 80,
						},
					},
				}
				Expect(k8sClient.Update(ctx, &instance)).To(Succeed())
			})

			It("Should not create LoadBalancer service when not running", func() {
				Expect(RunReconciler()).To(Succeed())

				By("Asserting the LoadBalancer service was not created", func() {
					serviceName := testName + "-public-exposure"
					var lbService corev1.Service
					Expect(k8sClient.Get(ctx, types.NamespacedName{Name: serviceName, Namespace: testName}, &lbService)).To(FailBecauseNotFound())
				})

				By("Asserting the instance status has no public exposure", func() {
					Expect(instance.Status.PublicExposure).To(BeNil())
				})
			})
		})

		When("public exposure is removed from instance", func() {
			BeforeEach(func() {
				testName = "test-public-exposure-removal"
				runInstance = true
				// Public exposure only works with single environment templates
				environmentList = []clv1alpha2.Environment{
					{
						Name:            "app-1",
						Image:           "some-image:v0",
						EnvironmentType: clv1alpha2.ClassStandalone,
						Persistent:      false,
						GuiMode:         clv1alpha2.GuiModeWeb,
						Resources: clv1alpha2.EnvironmentResources{
							ResourceSpec: apicommon.ResourceSpec{
								CPU:    1,
								Memory: resource.MustParse("1Gi"),
								Disk:   resource.MustParse("10Gi"),
							},
							ReservedCPUPercentage: 20,
						},
					},
				}
			})

			It("Should remove LoadBalancer service when public exposure is disabled", func() {
				// enable public exposure
				var template clv1alpha2.Template
				Expect(k8sClient.Get(ctx, types.NamespacedName{Name: testName, Namespace: testName}, &template)).To(Succeed())
				template.Spec.AllowPublicExposure = true
				Expect(k8sClient.Update(ctx, &template)).To(Succeed())

				instance.Spec.PublicExposure = &clv1alpha2.InstancePublicExposure{
					Ports: []clv1alpha2.PublicServicePort{
						{
							Name:       "http",
							Port:       8084,
							TargetPort: 80,
						},
					},
				}
				Expect(k8sClient.Update(ctx, &instance)).To(Succeed())
				Expect(RunReconciler()).To(Succeed())

				// Verify service was created
				serviceName := testName + "-pe"
				var lbService corev1.Service
				Expect(k8sClient.Get(ctx, types.NamespacedName{Name: serviceName, Namespace: testName}, &lbService)).To(Succeed())

				// remove public exposure
				instance.Spec.PublicExposure = nil
				Expect(k8sClient.Update(ctx, &instance)).To(Succeed())
				Expect(RunReconciler()).To(Succeed())

				By("Asserting the LoadBalancer service was removed", func() {
					Expect(k8sClient.Get(ctx, types.NamespacedName{Name: serviceName, Namespace: testName}, &lbService)).To(FailBecauseNotFound())
				})

				By("Asserting the instance status was cleaned up", func() {
					Expect(instance.Status.PublicExposure).To(BeNil())
				})
			})
		})
	})

	Context("Gateway API exposition handling", func() {
		BeforeEach(func() {
			testName = "test-gwapi-exposition"
			runInstance = true
			for i := range environmentList {
				environmentList[i].EnvironmentType = clv1alpha2.ClassStandalone
			}
		})

		It("Should correctly create HTTPRoute and transition ExpositionAccepted when accepted by Gateway", func() {
			// Run reconciler for the first time
			Expect(RunReconciler()).To(Succeed())

			// Verify the Service and HTTPRoute are created.
			var svc corev1.Service
			var route gatewayv1.HTTPRoute
			for _, env := range template.Spec.EnvironmentList {
				Expect(k8sClient.Get(ctx, forge.NamespacedNameWithSuffix(&instance, env.Name), &svc)).To(Succeed())
				Expect(k8sClient.Get(ctx, forge.NamespacedNameWithSuffix(&instance, env.Name), &route)).To(Succeed())
			}

			// Verify ExpositionAccepted is initially false
			Expect(instance.Status.Environments).To(HaveLen(2))
			Expect(instance.Status.Environments[0].ExpositionAccepted).To(BeFalse())

			// Simulate Gateway Controller accepting the route
			for _, env := range template.Spec.EnvironmentList {
				var r gatewayv1.HTTPRoute
				Expect(k8sClient.Get(ctx, forge.NamespacedNameWithSuffix(&instance, env.Name), &r)).To(Succeed())
				r.Status.Parents = []gatewayv1.RouteParentStatus{{
					ControllerName: "gateway.networking.k8s.io/gateway-controller",
					ParentRef: gatewayv1.ParentReference{
						Name:      "fake-gw",
						Namespace: ptr.To(gatewayv1.Namespace("fake-gw-ns")),
					},
					Conditions: []metav1.Condition{{
						Type:               string(gatewayv1.RouteConditionAccepted),
						Status:             metav1.ConditionTrue,
						Reason:             "Accepted",
						LastTransitionTime: metav1.Now(),
					}},
				}}
				Expect(k8sClient.Status().Update(ctx, &r)).To(Succeed())
			}

			// Reconcile again after route acceptance
			Expect(RunReconciler()).To(Succeed())

			// Verify ExpositionAccepted is now true
			Expect(instance.Status.Environments[0].ExpositionAccepted).To(BeTrue())
		})
	})
})
