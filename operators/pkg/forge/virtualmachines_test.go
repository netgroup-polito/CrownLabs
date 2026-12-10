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

package forge_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/intstr"
	virtv1 "kubevirt.io/api/core/v1"
	cdiv1beta1 "kubevirt.io/containerized-data-importer-api/pkg/apis/core/v1beta1"

	apicommon "github.com/netgroup-polito/CrownLabs/operators/api/common"
	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
)

var _ = Describe("VirtualMachines and VirtualMachineInstances forging", func() {
	const (
		tenantName        = "tester"
		instanceName      = "kubernetes-0000"
		templateName      = "test-template"
		instanceNamespace = "tenant-tester"
		image             = "internal/registry/image:v1.0"
		cpu               = 2
		localVMImage      = "golden-images/debian-nginx-raw-block"
		invalidLocalImage = "golden-images/debian/nginx/raw-block"
		cpuReserved       = 25
		memory            = "1250M"
		disk              = "20Gi"
		shVolName         = "shvol-abc123-instance-def456-mirror"
		shVolMountPath    = "/mnt/path"
		shVolReadOnly     = true
	)

	var (
		instance    clv1alpha2.Instance
		template    clv1alpha2.Template
		environment clv1alpha2.Environment
		mountInfos  []corev1.VolumeMount

		mountInfoMyDrive = forge.MyDriveMountInfo(tenantName)
		mountInfoShVol   = corev1.VolumeMount{
			Name:      shVolName,
			MountPath: shVolMountPath,
			ReadOnly:  shVolReadOnly,
		}
	)

	BeforeEach(func() {
		instance = clv1alpha2.Instance{
			ObjectMeta: metav1.ObjectMeta{Name: instanceName, Namespace: instanceNamespace},
		}
		environment = clv1alpha2.Environment{
			Image: image,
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
			ObjectMeta: metav1.ObjectMeta{Name: templateName, Namespace: instanceNamespace},
			Spec: clv1alpha2.TemplateSpec{
				EnvironmentList: []clv1alpha2.Environment{environment},
			},
		}
		mountInfos = []corev1.VolumeMount{
			mountInfoMyDrive,
			mountInfoShVol,
		}
	})

	Describe("The forge.VirtualMachineSpec function", func() {
		var spec virtv1.VirtualMachineSpec
		operatorSelectorLabels := map[string]string{"crownlabs.polito.it/operator-selector": "test"}

		JustBeforeEach(func() {
			spec = forge.VirtualMachineSpec(&instance, &template, &environment, mountInfos, operatorSelectorLabels)
		})

		It("Should set the correct template labels", func() {
			Expect(spec.Template.ObjectMeta.GetLabels()).To(Equal(forge.VirtualMachineLabels(&environment, forge.EnvironmentSelectorLabels(&instance, &environment), operatorSelectorLabels)))
		})
		It("Should set the correct template spec", func() {
			Expect(spec.Template.Spec).To(Equal(forge.VirtualMachineInstanceSpec(&instance, &template, &environment, mountInfos)))
		})
	})

	Describe("The forge.DataVolumeSpec function", func() {
		It("Should forge the correct standalone DataVolumeSpec", func() {
			dvSpec, err := forge.DataVolumeSpec(&environment)

			Expect(err).NotTo(HaveOccurred())
			Expect(dvSpec.PVC).NotTo(BeNil())

			Expect(dvSpec.PVC.AccessModes).To(ContainElement(corev1.ReadWriteOnce))
			Expect(*dvSpec.PVC.VolumeMode).To(Equal(corev1.PersistentVolumeBlock))
			Expect(dvSpec.PVC.Resources.Requests[corev1.ResourceStorage]).To(Equal(environment.Resources.Disk))
		})

		When("the environment is a CloudVM", func() {
			BeforeEach(func() { environment.EnvironmentType = clv1alpha2.ClassCloudVM })

			It("Should use block volume mode", func() {
				dvSpec, err := forge.DataVolumeSpec(&environment)

				Expect(err).NotTo(HaveOccurred())
				Expect(dvSpec.PVC).NotTo(BeNil())
				Expect(*dvSpec.PVC.VolumeMode).To(Equal(corev1.PersistentVolumeBlock))
			})
		})

		When("the environment is a LocalVM", func() {
			BeforeEach(func() {
				environment.EnvironmentType = clv1alpha2.ClassLocalVM
				environment.Image = localVMImage
			})

			It("Should use block volume mode", func() {
				dvSpec, err := forge.DataVolumeSpec(&environment)

				Expect(err).NotTo(HaveOccurred())
				Expect(dvSpec.PVC).NotTo(BeNil())
				Expect(*dvSpec.PVC.VolumeMode).To(Equal(corev1.PersistentVolumeBlock))
			})

			It("Should propagate source validation errors", func() {
				environment.Image = invalidLocalImage

				dvSpec, err := forge.DataVolumeSpec(&environment)

				Expect(err).To(HaveOccurred())
				Expect(dvSpec).To(Equal(cdiv1beta1.DataVolumeSpec{}))
			})
		})
	})

	Describe("The forge.ParseLocalVMImage function", func() {
		type ParseLocalVMImageCase struct {
			Image    string
			Expected types.NamespacedName
			Fails    bool
		}

		DescribeTable("Correctly resolves the PVC referenced by a LocalVM image",
			func(c ParseLocalVMImageCase) {
				source, err := forge.ParseLocalVMImage(c.Image)

				if c.Fails {
					Expect(err).To(HaveOccurred())
					Expect(source).To(BeZero())
					return
				}

				Expect(err).NotTo(HaveOccurred())
				Expect(source).To(Equal(c.Expected))
			},
			Entry("When the image is well formed", ParseLocalVMImageCase{
				Image:    localVMImage,
				Expected: types.NamespacedName{Namespace: "golden-images", Name: "debian-nginx-raw-block"},
			}),
			Entry("When the image has no separator", ParseLocalVMImageCase{
				Image: "debian-nginx-raw-block", Fails: true,
			}),
			Entry("When the image has more than one separator", ParseLocalVMImageCase{
				Image: invalidLocalImage, Fails: true,
			}),
			Entry("When the namespace is empty", ParseLocalVMImageCase{
				Image: "/debian-nginx-raw-block", Fails: true,
			}),
			Entry("When the PVC name is empty", ParseLocalVMImageCase{
				Image: "golden-images/", Fails: true,
			}),
			Entry("When the image is empty", ParseLocalVMImageCase{
				Image: "", Fails: true,
			}),
		)
	})

	Describe("The forge.DataVolumeSourceForge function", func() {
		It("Should forge the correct LocalVM PVC source", func() {
			environment.EnvironmentType = clv1alpha2.ClassLocalVM
			environment.Image = localVMImage

			source, err := forge.DataVolumeSourceForge(&environment)

			Expect(err).NotTo(HaveOccurred())
			Expect(source).To(Equal(&cdiv1beta1.DataVolumeSource{
				PVC: &cdiv1beta1.DataVolumeSourcePVC{
					Namespace: "golden-images",
					Name:      "debian-nginx-raw-block",
				},
			}))
		})

		It("Should fail on malformed LocalVM image names", func() {
			environment.EnvironmentType = clv1alpha2.ClassLocalVM
			environment.Image = invalidLocalImage

			source, err := forge.DataVolumeSourceForge(&environment)

			Expect(err).To(HaveOccurred())
			Expect(source).To(BeNil())
		})
	})

	Describe("The forge.VirtualMachineInstanceSpec function", func() {
		var spec virtv1.VirtualMachineInstanceSpec

		JustBeforeEach(func() {
			spec = forge.VirtualMachineInstanceSpec(&instance, &template, &environment, mountInfos)
		})

		It("Should set the correct domain", func() {
			Expect(spec.Domain).To(Equal(forge.VirtualMachineDomain(&environment, mountInfos)))
		})
		It("Should set the cloud-init volumes", func() {
			Expect(spec.Volumes).To(ContainElement(forge.VolumeCloudInit(forge.CanonicalName(instance.GetName()))))
		})
		It("Should set the external volumes", func() {
			Expect(spec.Volumes).To(ContainElements(forge.AttachableVolumes(mountInfos)))
		})
		It("Should set the correct readiness probe", func() {
			Expect(spec.ReadinessProbe).To(Equal(forge.VirtualMachineReadinessProbe(&environment)))
		})
		It("Should set the correct networks", func() {
			Expect(spec.Networks).To(ContainElement(*virtv1.DefaultPodNetwork()))
		})
		It("Should set the correct termination grace period", func() {
			Expect(*spec.TerminationGracePeriodSeconds).To(BeNumerically("==", 60))
		})

		When("the environment is not persistent", func() {
			BeforeEach(func() { environment.Persistent = false })
			It("Should set the container-disk volume", func() {
				Expect(spec.Volumes).To(ContainElement(forge.VolumeContainerDisk(image)))
			})
		})

		When("the environment is persistent", func() {
			BeforeEach(func() { environment.Persistent = true })
			It("Should set the persistent-disk volume", func() {
				Expect(spec.Volumes).To(ContainElement(forge.VolumePersistentDisk(forge.NamespacedNameWithSuffix(&instance, environment.Name).Name)))
			})
		})
	})

	Describe("The forge.VirtualMachineDomain function", func() {
		var domain virtv1.DomainSpec

		JustBeforeEach(func() {
			domain = forge.VirtualMachineDomain(&environment, mountInfos)
		})

		It("Should set the correct CPU value", func() {
			Expect(domain.CPU.Cores).To(BeNumerically("==", cpu))
		})
		It("Should set the correct memory value", func() {
			Expect(*domain.Memory.Guest).To(Equal(resource.MustParse(memory)))
		})
		It("Should set the correct resources", func() {
			Expect(domain.Resources).To(Equal(forge.VirtualMachineResources(&environment)))
		})
		It("Should set the correct devices", func() {
			Expect(domain.Devices.Disks).To(ContainElement(forge.VolumeDiskTarget("root")))
			Expect(domain.Devices.Disks).To(ContainElement(forge.VolumeDiskTarget("cloud-init")))
			Expect(domain.Devices.Filesystems).To(Equal(forge.VirtualMachineFilesystems(mountInfos)))
			Expect(domain.Devices.Interfaces).To(ContainElement(*virtv1.DefaultBridgeNetworkInterface()))
			Expect(domain.Devices.Video).To(BeNil())
			Expect(domain.Devices.Inputs).To(BeEmpty())
		})

		When("the environment is served by native VNC", func() {
			BeforeEach(func() {
				environment.EnvironmentType = clv1alpha2.ClassVM
				environment.GuiMode = clv1alpha2.GuiModeNative
			})

			It("Should set the masquerade network interface", func() {
				// Every port is forwarded to the guest except the native VNC one, so that
				// QEMU's VNC server can be reached directly on the pod.
				expectedIface := virtv1.DefaultMasqueradeNetworkInterface()
				expectedIface.PortRanges = []virtv1.PortRange{
					{Protocol: "TCP", Start: 1, End: forge.NativeVNCPortNumber - 1},
					{Protocol: "TCP", Start: forge.NativeVNCPortNumber + 1, End: 65535},
					{Protocol: "UDP", Start: 1, End: forge.NativeVNCPortNumber - 1},
					{Protocol: "UDP", Start: forge.NativeVNCPortNumber + 1, End: 65535},
				}
				Expect(domain.Devices.Interfaces).To(ContainElement(*expectedIface))
			})
			It("Should set the virtio video device", func() {
				Expect(domain.Devices.Video).To(Equal(&virtv1.VideoDevice{Type: "virtio"}))
			})
			It("Should set the virtio tablet", func() {
				Expect(domain.Devices.Inputs).To(ConsistOf(virtv1.Input{Name: "tablet", Type: virtv1.InputTypeTablet, Bus: virtv1.InputBusVirtio}))
			})
		})
	})

	Describe("The forge.Volumes function", func() {
		It("Correctly returns the expected volumes array", func() {
			actual := forge.Volumes(&instance, &environment, mountInfos)
			expected := []virtv1.Volume{
				forge.VolumeRootDisk(&instance, &environment),
				forge.VolumeCloudInit(forge.CanonicalName(instance.GetName())),
				forge.VirtPVCVolume(&mountInfoMyDrive),
				forge.VirtPVCVolume(&mountInfoShVol),
			}
			Expect(actual).To(ConsistOf(expected))
		})
	})

	Describe("The forge.VolumeRootDisk function", func() {
		var volume virtv1.Volume

		JustBeforeEach(func() {
			volume = forge.VolumeRootDisk(&instance, &environment)
		})

		When("the environment is not persistent", func() {
			BeforeEach(func() { environment.Persistent = false })
			It("Should forge the container-disk volume", func() {
				Expect(volume).To(Equal(forge.VolumeContainerDisk(image)))
			})
		})

		When("the environment is persistent", func() {
			BeforeEach(func() { environment.Persistent = true })
			It("Should forge the persistent-disk volume", func() {
				Expect(volume).To(Equal(forge.VolumePersistentDisk(forge.NamespacedNameWithSuffix(&instance, environment.Name).Name)))
			})
		})
	})

	Describe("The forge.VolumePersistentDisk function", func() {
		var volume virtv1.Volume
		const name = "data-volume-name"

		JustBeforeEach(func() {
			volume = forge.VolumePersistentDisk(name)
		})

		It("Should set the correct volume name", func() { Expect(volume.Name).To(Equal("root")) })
		It("Should set the correct volume type", func() { Expect(volume.DataVolume).ToNot(BeNil()) })
		It("Should set the correct volume image", func() { Expect(volume.DataVolume.Name).To(BeIdenticalTo(name)) })
	})

	Describe("The forge.VolumeContainerDisk function", func() {
		var volume virtv1.Volume

		JustBeforeEach(func() {
			volume = forge.VolumeContainerDisk(image)
		})

		It("Should set the correct volume name", func() { Expect(volume.Name).To(BeIdenticalTo("root")) })
		It("Should set the correct volume type", func() { Expect(volume.ContainerDisk).ToNot(BeNil()) })
		It("Should set the correct volume image", func() { Expect(volume.ContainerDisk.Image).To(BeIdenticalTo(image)) })
		It("Should set the correct volume image pull secret", func() { Expect(volume.ContainerDisk.ImagePullSecret).To(BeIdenticalTo("registry-credentials")) })
		It("Should set the correct volume image pull policy", func() { Expect(volume.ContainerDisk.ImagePullPolicy).To(BeIdenticalTo(corev1.PullIfNotPresent)) })
	})

	Describe("The forge.VolumeCloudInit function", func() {
		var volume virtv1.Volume
		const name = "cloud-init-secret"

		JustBeforeEach(func() {
			volume = forge.VolumeCloudInit(name)
		})

		It("Should set the correct volume name", func() { Expect(volume.Name).To(BeIdenticalTo("cloud-init")) })
		It("Should set the correct volume type", func() { Expect(volume.CloudInitNoCloud).ToNot(BeNil()) })
		It("Should set the correct volume secret reference", func() {
			Expect(volume.CloudInitNoCloud.UserDataSecretRef.Name).To(BeIdenticalTo(name))
		})
	})

	Describe("The forge.VolumeDiskTargets function", func() {
		It("Correctly returns the expected disks array", func() {
			actual := forge.VolumeDiskTargets(&environment)
			expected := []virtv1.Disk{
				forge.VolumeDiskTarget("root"),
				forge.VolumeDiskTarget("cloud-init"),
			}
			Expect(actual).To(ConsistOf(expected))
		})
	})

	Describe("The forge.VolumeDiskTarget function", func() {
		var disk virtv1.Disk
		const name = "disk-name"

		JustBeforeEach(func() {
			disk = forge.VolumeDiskTarget(name)
		})

		It("Should set the correct disk name", func() { Expect(disk.Name).To(BeIdenticalTo(name)) })
		It("Should set the correct disk type", func() { Expect(disk.DiskDevice).ToNot(BeNil()) })
		It("Should set the correct disk target", func() { Expect(disk.DiskDevice.Disk.Bus).To(BeIdenticalTo(virtv1.DiskBus("virtio"))) })
	})

	Describe("The forge.VirtualMachineResources functions", func() {
		Describe("The accessory functions", func() {
			It("VirtualMachineCPURequests should correctly compute CPU requests", func() {
				Expect(forge.VirtualMachineCPURequests(&environment)).To(
					Equal(*resource.NewScaledQuantity(500, resource.Milli)))
			})

			It("VirtualMachineCPULimits should correctly compute CPU limits", func() {
				Expect(forge.VirtualMachineCPULimits(&environment)).To(
					Equal(*resource.NewScaledQuantity(2500, resource.Milli)))
			})

			It("VirtualMachineMemoryRequirements should correctly compute the memory requirements", func() {
				Expect(forge.VirtualMachineMemoryRequirements(&environment)).To(
					Equal(*resource.NewScaledQuantity(1750, resource.Mega)))
			})
		})

		Describe("The VirtualMachineResources function", func() {
			var requirements virtv1.ResourceRequirements

			JustBeforeEach(func() {
				requirements = forge.VirtualMachineResources(&environment)
			})

			It("Should set the CPU requests", func() {
				Expect(*requirements.Requests.Cpu()).To(Equal(forge.VirtualMachineCPURequests(&environment)))
			})
			It("Should set the CPU limits", func() {
				Expect(*requirements.Limits.Cpu()).To(Equal(forge.VirtualMachineCPULimits(&environment)))
			})
			It("Should set the memory requests", func() {
				Expect(*requirements.Requests.Memory()).To(Equal(forge.VirtualMachineMemoryRequirements(&environment)))
			})
			It("Should set the memory limits", func() {
				Expect(*requirements.Limits.Memory()).To(Equal(forge.VirtualMachineMemoryRequirements(&environment)))
			})
		})
	})

	Describe("The forge.VirtualMachineReadinessProbe function", func() {
		type VMReadinessProbeCase struct {
			Environment clv1alpha2.Environment
			Port        int
		}

		DescribeTable("Correctly returns the expected readiness probe",
			func(c VMReadinessProbeCase) {
				output := forge.VirtualMachineReadinessProbe(&c.Environment)

				Expect(output.Handler).To(Equal(virtv1.Handler{
					TCPSocket: &corev1.TCPSocketAction{
						Port: intstr.FromInt(c.Port),
					},
				}))

			},
			Entry("When the environment has the Web GUI", VMReadinessProbeCase{
				Environment: clv1alpha2.Environment{GuiMode: clv1alpha2.GuiModeWeb},
				Port:        forge.GUIPortNumber,
			}),
			Entry("When the environment has no graphical desktop", VMReadinessProbeCase{
				Environment: clv1alpha2.Environment{},
				Port:        forge.SSHPortNumber,
			}),
			Entry("When the environment has only the deprecated guiEnabled", VMReadinessProbeCase{
				Environment: clv1alpha2.Environment{GuiEnabled: true},
				Port:        forge.SSHPortNumber,
			}),
		)

		It("Should return no probe when the environment is served by native VNC", func() {
			environment := clv1alpha2.Environment{EnvironmentType: clv1alpha2.ClassVM, GuiMode: clv1alpha2.GuiModeNative}
			Expect(forge.VirtualMachineReadinessProbe(&environment)).To(BeNil())
		})
	})

})
