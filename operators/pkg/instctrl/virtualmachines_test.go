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
	"time"

	"github.com/go-logr/logr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/serializer"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/kubernetes/scheme"
	clientgotesting "k8s.io/client-go/testing"
	"k8s.io/utils/ptr"
	virtv1 "kubevirt.io/api/core/v1"
	cdiv1beta1 "kubevirt.io/containerized-data-importer-api/pkg/apis/core/v1beta1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	apicommon "github.com/netgroup-polito/CrownLabs/operators/api/common"
	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	clctx "github.com/netgroup-polito/CrownLabs/operators/pkg/clcontext"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/instctrl"
)

var _ = Describe("Generation of the virtual machine and virtual machine instances", func() {
	var (
		ctx           context.Context
		clientBuilder fake.ClientBuilder
		reconciler    instctrl.InstanceReconciler

		instance    clv1alpha2.Instance
		template    clv1alpha2.Template
		environment clv1alpha2.Environment
		tenant      clv1alpha2.Tenant
		index       int
		mountInfos  []corev1.VolumeMount

		objectName    types.NamespacedName
		objectNameEnv types.NamespacedName
		svc           corev1.Service
		secret        corev1.Secret
		vm            virtv1.VirtualMachine
		vmi           virtv1.VirtualMachineInstance

		ownerRef metav1.OwnerReference

		err error
	)

	const (
		instanceName      = "kubernetes-0000"
		instanceNamespace = "tenant-tester"
		templateName      = "kubernetes"
		templateNamespace = "workspace-netgroup"
		environmentName   = "control-plane"
		tenantName        = "tester"
		workspaceName     = "netgroup"
		webdavCredentials = "webdav-credentials"

		image       = "internal/registry/image:v1.0"
		cpu         = 2
		cpuReserved = 25
		memory      = "1250M"
		disk        = "20Gi"

		shVolName      = "shvol-abc123-instance-def456-mirror"
		shVolMountPath = "/mnt/path"
		shVolReadOnly  = true
	)

	BeforeEach(func() {
		ctx = ctrl.LoggerInto(context.Background(), logr.Discard())
		// The default managed-fields tracker cannot reflect KubeVirt's uint64 fields.
		tracker := clientgotesting.NewObjectTracker(scheme.Scheme, serializer.NewCodecFactory(scheme.Scheme).UniversalDecoder())
		clientBuilder = *fake.NewClientBuilder().WithScheme(scheme.Scheme).WithObjectTracker(tracker).WithObjects(
			// These objects are required by the EnforceCloudInitSecret function.
			&corev1.Secret{
				ObjectMeta: metav1.ObjectMeta{Name: webdavCredentials, Namespace: instanceNamespace},
				Data: map[string][]byte{
					instctrl.WebdavSecretUsernameKey: []byte("username"),
					instctrl.WebdavSecretPasswordKey: []byte("password"),
				},
			},
			&clv1alpha2.Template{ObjectMeta: metav1.ObjectMeta{Name: templateName, Namespace: templateNamespace}},
			&clv1alpha2.Tenant{ObjectMeta: metav1.ObjectMeta{Name: tenantName}},
		)

		instance = clv1alpha2.Instance{
			ObjectMeta: metav1.ObjectMeta{Name: instanceName, Namespace: instanceNamespace},
			Spec: clv1alpha2.InstanceSpec{
				Running:  true,
				Template: clv1alpha2.GenericRef{Name: templateName, Namespace: templateNamespace},
				Tenant:   clv1alpha2.GenericRef{Name: tenantName},
			},
			Status: clv1alpha2.InstanceStatus{
				Environments: []clv1alpha2.InstanceStatusEnv{
					{Phase: ""},
					{Phase: ""},
					{Phase: ""},
				},
			},
		}
		environment = clv1alpha2.Environment{
			Name:            environmentName,
			EnvironmentType: clv1alpha2.ClassVM,
			Image:           image,
			Resources: clv1alpha2.EnvironmentResources{
				ResourceSpec: apicommon.ResourceSpec{
					CPU:    cpu,
					Memory: resource.MustParse(memory),
					Disk:   resource.MustParse(disk),
				},
				ReservedCPUPercentage: cpuReserved,
			},
		}
		template = clv1alpha2.Template{
			ObjectMeta: metav1.ObjectMeta{Name: templateName, Namespace: templateNamespace},
			Spec: clv1alpha2.TemplateSpec{
				WorkspaceRef:    clv1alpha2.GenericRef{Name: workspaceName},
				EnvironmentList: []clv1alpha2.Environment{environment},
			},
		}
		index = 0
		tenant = clv1alpha2.Tenant{ObjectMeta: metav1.ObjectMeta{Name: tenantName}}

		mountInfos = []corev1.VolumeMount{
			forge.MyDriveMountInfo(tenantName),
			{
				Name:      shVolName,
				MountPath: shVolMountPath,
				ReadOnly:  shVolReadOnly,
			},
		}

		objectName = forge.NamespacedNameFromObject(&instance)
		objectNameEnv = forge.NamespacedNameWithSuffix(&instance, environmentName)

		svc = corev1.Service{}
		secret = corev1.Secret{}
		vm = virtv1.VirtualMachine{}
		vmi = virtv1.VirtualMachineInstance{}

		ownerRef = metav1.OwnerReference{
			APIVersion:         clv1alpha2.GroupVersion.String(),
			Kind:               "Instance",
			Name:               instance.GetName(),
			UID:                instance.GetUID(),
			BlockOwnerDeletion: ptr.To(true),
			Controller:         ptr.To(true),
		}
	})

	JustBeforeEach(func() {
		reconciler = instctrl.InstanceReconciler{
			Client:             clientBuilder.Build(),
			Scheme:             scheme.Scheme,
			NamespaceWhitelist: metav1.LabelSelector{MatchLabels: map[string]string{"crownlabs.polito.it/operator-selector": "test"}},
		}

		ctx, _ = clctx.TenantInto(ctx, &tenant)
		ctx, _ = clctx.InstanceInto(ctx, &instance)
		ctx, _ = clctx.TemplateInto(ctx, &template)
		ctx, _ = clctx.EnvironmentInto(ctx, &environment)
		ctx = clctx.EnvironmentIndexInto(ctx, index)
		ctx = clctx.VolumeMountInfosInto(ctx, mountInfos)

		err = reconciler.EnforceVMEnvironment(ctx)
	})

	It("Should enforce the cloud-init secret", func() {
		// Here, we only check the secret presence to assert the function execution, leaving the other assertions to the proper tests.
		Expect(reconciler.Get(ctx, objectName, &secret)).To(Succeed())
	})

	It("Should enforce the environment exposition objects", func() {
		// Here, we only check the service presence to assert the function execution, leaving the other assertions to the proper tests.
		Expect(reconciler.Get(ctx, objectNameEnv, &svc)).To(Succeed())
	})

	Context("Mount information configurations", func() {
		MountConfigCase := func(description string, mounts []corev1.VolumeMount) {
			Context(description, func() {
				BeforeEach(func() {
					environment.EnvironmentType = clv1alpha2.ClassVM
					mountInfos = mounts
				})

				Context("with non-persistent environment", func() {
					BeforeEach(func() {
						environment.Persistent = false
					})

					It("The VMI should have the expected volume mounts", func() {
						Expect(reconciler.Get(ctx, objectNameEnv, &vmi)).To(Succeed())
						Expect(vmi.Spec.Domain.Devices.Filesystems).To(HaveLen(len(mounts)))
						Expect(vmi.Spec.Volumes).To(HaveLen(len(mounts) + 2))
						// + 2 since there are the "root" (ContainerDisk) and "cloud-init" Volumes.

						// The exact values in Filesystems and Volumes are checked in forge.
					})
				})

				Context("with persistent environment", func() {
					BeforeEach(func() {
						environment.Persistent = true
					})

					It("The VM should have the expected volume mounts", func() {
						Expect(reconciler.Get(ctx, objectNameEnv, &vm)).To(Succeed())
						Expect(vm.Spec.Template.Spec.Domain.Devices.Filesystems).To(HaveLen(len(mounts)))
						Expect(vm.Spec.Template.Spec.Volumes).To(HaveLen(len(mounts) + 2))
						// + 2 since there are the "root" (Persistent) and "cloud-init" Volumes.

						// The exact values in Filesystems and Volumes are checked in forge.
					})
				})
			})
		}

		MountConfigCase("with no mount information", []corev1.VolumeMount{})
		MountConfigCase("with only MyDrive mount", []corev1.VolumeMount{
			forge.MyDriveMountInfo(tenantName),
		})
		MountConfigCase("with only shared volume mount", []corev1.VolumeMount{{
			Name:      shVolName,
			MountPath: shVolMountPath,
			ReadOnly:  shVolReadOnly,
		}})
		MountConfigCase("with both MyDrive and shared volume mounts", []corev1.VolumeMount{
			forge.MyDriveMountInfo(tenantName),
			{
				Name:      shVolName,
				MountPath: shVolMountPath,
				ReadOnly:  shVolReadOnly,
			},
		})
	})

	Context("The environment is not persistent", func() {
		BeforeEach(func() { environment.Persistent = false })

		When("the VMI it is not yet present", func() {
			When("the instance is running", func() {
				It("Should not return an error", func() { Expect(err).ToNot(HaveOccurred()) })

				It("The VMI should be present and have the common attributes", func() {
					Expect(reconciler.Get(ctx, objectNameEnv, &vmi)).To(Succeed())
					Expect(vmi.GetLabels()).To(Equal(forge.VirtualMachineLabels(&environment, forge.EnvironmentObjectLabels(nil, &instance, &environment), reconciler.NamespaceWhitelist.MatchLabels)))
					Expect(vmi.GetOwnerReferences()).To(ContainElement(ownerRef))
				})

				It("The VMI should be present and have the expected specs", func() {
					Expect(reconciler.Get(ctx, objectNameEnv, &vmi)).To(Succeed())
					// Here we overwrite the VMI resources, since they would have a different representation due to the
					// marshaling/unmarshaling process. Still, the correctness of the value is already checked with the
					// appropriate test case.
					vmi.Spec.Domain.Resources = forge.VirtualMachineResources(&environment)
					vmi.Spec.NodeSelector = map[string]string{}
					Expect(vmi.Spec).To(Equal(forge.VirtualMachineInstanceSpec(&instance, &template, &environment, mountInfos)))
				})

				It("Should leave the instance phase unset", func() {
					Expect(instance.Status.Environments).ToNot(BeEmpty())
					Expect(instance.Status.Environments[0].Phase).To(BeIdenticalTo(clv1alpha2.EnvironmentPhaseUnset))
				})

				It("The VMI should not be marked for native VNC", func() {
					Expect(reconciler.Get(ctx, objectNameEnv, &vmi)).To(Succeed())
					Expect(vmi.GetLabels()).ToNot(HaveKey(forge.LabelNativeVNCKey))
				})

				When("the environment is served by native VNC", func() {
					BeforeEach(func() { environment.GuiMode = clv1alpha2.GuiModeNative })

					It("The VMI should be marked for native VNC and scoped to the operator", func() {
						Expect(reconciler.Get(ctx, objectNameEnv, &vmi)).To(Succeed())
						Expect(vmi.GetLabels()).To(HaveKeyWithValue(forge.LabelNativeVNCKey, "true"))
						Expect(vmi.GetLabels()).To(HaveKeyWithValue("crownlabs.polito.it/operator-selector", "test"))
					})
				})
			})

			When("the instance is not running", func() {
				var notFoundError error

				BeforeEach(func() {
					instance.Spec.Running = false
					notFoundError = kerrors.NewNotFound(virtv1.Resource("virtualmachineinstances"), objectNameEnv.Name)
				})

				It("Should not return an error", func() { Expect(err).ToNot(HaveOccurred()) })

				It("The VMI should not be present", func() {
					Expect(reconciler.Get(ctx, objectNameEnv, &vmi)).To(MatchError(notFoundError))
				})

				It("Should set the instance phase to Off", func() {
					Expect(instance.Status.Environments).ToNot(BeEmpty())
					Expect(instance.Status.Environments[index].Phase).To(BeIdenticalTo(clv1alpha2.EnvironmentPhaseOff))
				})
			})
		})

		When("the VMI is already present", func() {
			var existing virtv1.VirtualMachineInstance

			BeforeEach(func() {
				existing = virtv1.VirtualMachineInstance{
					ObjectMeta: forge.NamespacedNameToObjectMeta(objectNameEnv),
					Status:     virtv1.VirtualMachineInstanceStatus{Phase: virtv1.Running},
				}
				existing.SetCreationTimestamp(metav1.NewTime(time.Now()))
				clientBuilder.WithObjects(&existing)
			})

			When("the instance is running", func() {
				It("Should not return an error", func() { Expect(err).ToNot(HaveOccurred()) })

				It("The VMI should still be present and have the common attributes", func() {
					Expect(reconciler.Get(ctx, objectNameEnv, &vmi)).To(Succeed())
					Expect(vmi.GetLabels()).To(Equal(forge.VirtualMachineLabels(&environment, forge.EnvironmentObjectLabels(nil, &instance, &environment), reconciler.NamespaceWhitelist.MatchLabels)))
					Expect(vmi.GetOwnerReferences()).To(ContainElement(ownerRef))
				})

				It("The VMI should still be present and have unmodified specs", func() {
					Expect(reconciler.Get(ctx, objectNameEnv, &vmi)).To(Succeed())
					Expect(vmi.Spec).To(Equal(existing.Spec))
				})

				It("Should set the correct instance phase", func() {
					Expect(instance.Status.Environments).ToNot(BeEmpty())
					Expect(instance.Status.Environments[index].Phase).To(BeIdenticalTo(clv1alpha2.EnvironmentPhaseRunning))
				})
			})

			When("the instance is not running", func() {
				BeforeEach(func() { instance.Spec.Running = false })

				It("Should not return an error", func() { Expect(err).ToNot(HaveOccurred()) })

				It("The VMI should still be present and have unmodified specs", func() {
					Expect(reconciler.Get(ctx, objectNameEnv, &vmi)).To(Succeed())
					Expect(vmi.Labels).To(Equal(existing.Labels))
					Expect(vmi.Spec).To(Equal(existing.Spec))
					Expect(vmi.Status).To(Equal(existing.Status))
				})

				It("Should set the instance phase to Off", func() {
					Expect(instance.Status.Environments).ToNot(BeEmpty())
					Expect(instance.Status.Environments[index].Phase).To(BeIdenticalTo(clv1alpha2.EnvironmentPhaseOff))
				})
			})
		})
	})

	Context("The environment is persistent", func() {
		BeforeEach(func() { environment.Persistent = true })

		Context("DataVolume enforcement", func() {
			BeforeEach(func() {
				environment.EnvironmentType = clv1alpha2.ClassVM
			})

			When("the DataVolume is not yet present", func() {
				It("Should create the DataVolume with the expected spec", func() {
					var dv cdiv1beta1.DataVolume

					Expect(err).ToNot(HaveOccurred())
					Expect(reconciler.Get(ctx, objectNameEnv, &dv)).To(Succeed())

					expectedSpec, specErr := forge.DataVolumeSpec(&environment)
					Expect(specErr).NotTo(HaveOccurred())
					Expect(dv.Spec).To(Equal(expectedSpec))
					Expect(dv.GetOwnerReferences()).To(ContainElement(ownerRef))
				})
			})

			When("the DataVolume is already present", func() {
				var existingDV cdiv1beta1.DataVolume

				BeforeEach(func() {
					existingDV = cdiv1beta1.DataVolume{
						ObjectMeta: forge.NamespacedNameToObjectMeta(objectNameEnv),
						Spec: cdiv1beta1.DataVolumeSpec{
							PVC: &corev1.PersistentVolumeClaimSpec{
								AccessModes: []corev1.PersistentVolumeAccessMode{corev1.ReadOnlyMany},
							},
						},
					}
					existingDV.SetCreationTimestamp(metav1.NewTime(time.Now()))
					clientBuilder.WithObjects(&existingDV)
				})

				It("Should keep the existing DataVolume spec", func() {
					var dv cdiv1beta1.DataVolume

					Expect(err).ToNot(HaveOccurred())
					Expect(reconciler.Get(ctx, objectNameEnv, &dv)).To(Succeed())
					Expect(dv.Spec).To(Equal(existingDV.Spec))
					Expect(dv.GetOwnerReferences()).To(ContainElement(ownerRef))
				})
			})

			When("the DataVolume is already controlled by a VirtualMachine", func() {
				BeforeEach(func() {
					existingDV := cdiv1beta1.DataVolume{
						ObjectMeta: forge.NamespacedNameToObjectMeta(objectNameEnv),
						Spec: cdiv1beta1.DataVolumeSpec{
							PVC: &corev1.PersistentVolumeClaimSpec{
								AccessModes: []corev1.PersistentVolumeAccessMode{corev1.ReadOnlyMany},
							},
						},
					}
					existingDV.SetCreationTimestamp(metav1.NewTime(time.Now()))
					existingDV.SetOwnerReferences([]metav1.OwnerReference{{
						APIVersion:         virtv1.GroupVersion.String(),
						Kind:               "VirtualMachine",
						Name:               objectNameEnv.Name,
						UID:                types.UID("vm-owner"),
						BlockOwnerDeletion: ptr.To(true),
						Controller:         ptr.To(true),
					}})
					clientBuilder.WithObjects(&existingDV)
				})

				It("Should replace the VirtualMachine controller owner with the Instance owner", func() {
					var dv cdiv1beta1.DataVolume

					Expect(err).ToNot(HaveOccurred())
					Expect(reconciler.Get(ctx, objectNameEnv, &dv)).To(Succeed())

					Expect(dv.GetOwnerReferences()).To(ContainElement(ownerRef))

					Expect(dv.GetOwnerReferences()).ToNot(ContainElement(metav1.OwnerReference{
						APIVersion:         virtv1.GroupVersion.String(),
						Kind:               "VirtualMachine",
						Name:               objectNameEnv.Name,
						UID:                types.UID("vm-owner"),
						BlockOwnerDeletion: ptr.To(true),
						Controller:         ptr.To(true),
					}))
				})
			})

			When("the environment image is invalid", func() {
				BeforeEach(func() {
					environment.EnvironmentType = clv1alpha2.ClassLocalVM
					environment.Image = "invalid-localvm-image"
				})

				It("Should return an error before creating the DataVolume", func() {
					var dv cdiv1beta1.DataVolume

					Expect(err).To(HaveOccurred())
					Expect(kerrors.IsNotFound(reconciler.Get(ctx, objectNameEnv, &dv))).To(BeTrue())
				})
			})
		})

		ContextBody := func(envType clv1alpha2.EnvironmentType) {
			BeforeEach(func() {
				environment.EnvironmentType = envType
			})

			When("the VM is not yet present", func() {
				It("Should not return an error", func() { Expect(err).ToNot(HaveOccurred()) })

				It("The VM should be present and have the common attributes", func() {
					Expect(reconciler.Get(ctx, objectNameEnv, &vm)).To(Succeed())
					Expect(vm.GetLabels()).To(Equal(forge.EnvironmentObjectLabels(nil, &instance, &environment)))
					Expect(vm.GetOwnerReferences()).To(ContainElement(ownerRef))
				})

				It("The VM should be present and have the expected specs", func() {
					Expect(reconciler.Get(ctx, objectNameEnv, &vm)).To(Succeed())
					// Here we overwrite the VM resources, since they would have a different representation due to the
					// marshaling/unmarshaling process. Still, the correctness of the value is already checked with the
					// appropriate test case. Additionally, we also overwrite the running value, which is checked in a
					// different It clause.
					vm.Spec.Template.Spec.Domain.Resources = forge.VirtualMachineResources(&environment)
					vm.Spec.Running = nil
					vm.Spec.Template.Spec.NodeSelector = map[string]string{}
					Expect(vm.Spec).To(Equal(forge.VirtualMachineSpec(&instance, &template, &environment, mountInfos, reconciler.NamespaceWhitelist.MatchLabels)))
				})

				It("The VM should be present and with the running flag set", func() {
					Expect(reconciler.Get(ctx, objectNameEnv, &vm)).To(Succeed())
					Expect(*vm.Spec.Running).To(BeTrue())
				})

				It("Should leave the instance phase unset", func() {
					Expect(instance.Status.Environments).ToNot(BeEmpty())
					Expect(instance.Status.Environments[index].Phase).To(BeIdenticalTo(clv1alpha2.EnvironmentPhaseUnset))
				})

				It("The VMI template should not be marked for native VNC", func() {
					Expect(reconciler.Get(ctx, objectNameEnv, &vm)).To(Succeed())
					Expect(vm.Spec.Template.ObjectMeta.Labels).ToNot(HaveKey(forge.LabelNativeVNCKey))
				})

				When("the environment is served by native VNC", func() {
					BeforeEach(func() { environment.GuiMode = clv1alpha2.GuiModeNative })

					It("The VMI template should be marked for native VNC and scoped to the operator", func() {
						Expect(reconciler.Get(ctx, objectNameEnv, &vm)).To(Succeed())
						Expect(vm.Spec.Template.ObjectMeta.Labels).To(HaveKeyWithValue(forge.LabelNativeVNCKey, "true"))
						Expect(vm.Spec.Template.ObjectMeta.Labels).To(HaveKeyWithValue("crownlabs.polito.it/operator-selector", "test"))
					})
				})
			})

			Context("MAC Address Persistence", func() {
				const expectedMAC = "aa:bb:cc:dd:ee:ff"

				BeforeEach(func() {
					existingVMI := virtv1.VirtualMachineInstance{
						ObjectMeta: forge.NamespacedNameToObjectMeta(objectNameEnv),
						Status: virtv1.VirtualMachineInstanceStatus{
							Phase: virtv1.Running,
							Interfaces: []virtv1.VirtualMachineInstanceNetworkInterface{
								{MAC: expectedMAC},
							},
						},
					}
					clientBuilder.WithObjects(&existingVMI)
				})

				It("Should enforce the existing VMI MAC into the VM Spec", func() {
					Expect(err).ToNot(HaveOccurred())
					Expect(reconciler.Get(ctx, objectNameEnv, &vm)).To(Succeed())
					Expect(vm.Spec.Template.Spec.Domain.Devices.Interfaces).ToNot(BeEmpty())
					Expect(vm.Spec.Template.Spec.Domain.Devices.Interfaces[0].MacAddress).To(Equal(expectedMAC))
				})
			})

			WhenVMAlreadyPresentCase := func(running bool) {
				BeforeEach(func() {
					existing := virtv1.VirtualMachine{
						ObjectMeta: forge.NamespacedNameToObjectMeta(objectNameEnv),
						Spec:       virtv1.VirtualMachineSpec{Running: ptr.To(running)},
						Status:     virtv1.VirtualMachineStatus{PrintableStatus: virtv1.VirtualMachineStatusRunning},
					}
					existing.SetCreationTimestamp(metav1.NewTime(time.Now()))
					clientBuilder.WithObjects(&existing)
				})

				It("Should not return an error", func() { Expect(err).ToNot(HaveOccurred()) })

				It("The VM should still be present and have the common attributes", func() {
					Expect(reconciler.Get(ctx, objectNameEnv, &vm)).To(Succeed())
					Expect(vm.GetLabels()).To(Equal(forge.EnvironmentObjectLabels(nil, &instance, &environment)))
					Expect(vm.GetOwnerReferences()).To(ContainElement(ownerRef))
				})

				It("The VM should still be present and have unmodified specs", func() {
					Expect(reconciler.Get(ctx, objectNameEnv, &vm)).To(Succeed())
					// Here we overwrite the running value, as it is checked in a different It clause.
					vm.Spec.Running = nil
					Expect(vmi.Spec).To(Equal(virtv1.VirtualMachineInstanceSpec{}))
				})

				It("Should set the correct instance phase", func() {
					Expect(instance.Status.Environments).ToNot(BeEmpty())
					Expect(instance.Status.Environments[index].Phase).To(BeIdenticalTo(clv1alpha2.EnvironmentPhaseRunning))
				})

				Context("The instance is running", func() {
					BeforeEach(func() { instance.Spec.Running = true })

					It("The VM should be present and with the running flag set", func() {
						Expect(reconciler.Get(ctx, objectNameEnv, &vm)).To(Succeed())
						Expect(*vm.Spec.Running).To(BeTrue())
					})
				})

				Context("The instance is not running", func() {
					BeforeEach(func() { instance.Spec.Running = false })

					It("The VM should be present and with the running flag not set", func() {
						Expect(reconciler.Get(ctx, objectNameEnv, &vm)).To(Succeed())
						Expect(*vm.Spec.Running).To(BeFalse())
					})
				})
			}

			When("the VM is already present and it is running", func() { WhenVMAlreadyPresentCase(true) })
			When("the VM is already present and it is not running", func() { WhenVMAlreadyPresentCase(false) })
		}

		Context("The environment type is VirtualMachine", func() { ContextBody(clv1alpha2.ClassVM) })
		Context("The environment type is CloudVM", func() { ContextBody(clv1alpha2.ClassCloudVM) })
	})
})
