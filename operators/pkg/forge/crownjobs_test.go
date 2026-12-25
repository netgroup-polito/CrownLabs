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
	"context"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/validation"
	"k8s.io/utils/ptr"

	apicommon "github.com/netgroup-polito/CrownLabs/operators/api/common"
	clv1alpha1 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha1"
	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/utils"
)

var _ = Describe("CrownJobs forging", func() {
	const (
		crownJobName  = "train-1"
		namespace     = "tenant-student"
		workspaceName = "ws"
		envName       = "app"
		image         = "harbor.example.com/standalone:v1"
		gpu           = "nvidia.com/gpu"
	)

	// expectCannotStart checks that the error is a CannotStartError with the given message.
	expectCannotStart := func(err error, message string) {
		var cannotStart *forge.CannotStartError
		ExpectWithOffset(1, errors.As(err, &cannotStart)).To(BeTrue(), "error %v is not a CannotStartError", err)
		ExpectWithOffset(1, err.Error()).To(Equal(message))
	}

	findContainer := func(containers []corev1.Container, name string) *corev1.Container {
		for i := range containers {
			if containers[i].Name == name {
				return &containers[i]
			}
		}
		return nil
	}

	findEnv := func(c *corev1.Container, name string) []corev1.EnvVar {
		var found []corev1.EnvVar
		for _, env := range c.Env {
			if env.Name == name {
				found = append(found, env)
			}
		}
		return found
	}

	Describe("The forge.CrownJobBatchJob function", func() {
		var (
			crownJob    clv1alpha2.CrownJob
			instance    clv1alpha2.Instance
			template    clv1alpha2.Template
			environment clv1alpha2.Environment
			podTemplate corev1.PodTemplateSpec
			opts        forge.CrownJobJobOpts
			job         *batchv1.Job
			err         error
		)

		BeforeEach(func() {
			crownJob = clv1alpha2.CrownJob{
				ObjectMeta: metav1.ObjectMeta{Name: crownJobName, Namespace: namespace, UID: "cj-uid"},
				Spec:       clv1alpha2.CrownJobSpec{Instance: "inst"},
			}
			environment = clv1alpha2.Environment{
				Name:            envName,
				Image:           image,
				EnvironmentType: clv1alpha2.ClassStandalone,
				Persistent:      true,
				Resources: clv1alpha2.EnvironmentResources{
					ResourceSpec: apicommon.ResourceSpec{
						CPU:    2,
						Memory: resource.MustParse("2Gi"),
						Disk:   resource.MustParse("10Gi"),
					},
					ReservedCPUPercentage: 50,
				},
				ContainerStartupOptions: &clv1alpha2.ContainerStartupOpts{
					StartupArgs:    []string{"--serve"},
					ContentPath:    "/home/user/work",
					EnforceWorkdir: false,
				},
			}
			template = clv1alpha2.Template{
				ObjectMeta: metav1.ObjectMeta{Name: "tpl", Namespace: "workspace-ws"},
				Spec: clv1alpha2.TemplateSpec{
					WorkspaceRef:    clv1alpha2.GenericRef{Name: workspaceName},
					EnvironmentList: []clv1alpha2.Environment{environment},
					NodeSelector:    &map[string]string{"zone": "a"},
				},
			}
			instance = clv1alpha2.Instance{
				ObjectMeta: metav1.ObjectMeta{Name: "inst", Namespace: namespace},
				Spec: clv1alpha2.InstanceSpec{
					Template: clv1alpha2.GenericRef{Name: "tpl", Namespace: "workspace-ws"},
					Tenant:   clv1alpha2.GenericRef{Name: "student"},
					Running:  true,
					// A content origin makes forge add the content-downloader init container.
					ContentUrls: map[string]clv1alpha2.InstanceContentUrls{envName: {Origin: "https://example.com/a.zip"}},
				},
			}
			mountInfos := []corev1.VolumeMount{{Name: "shvol", MountPath: "/mnt/shared", ReadOnly: true}}
			podTemplate = forge.DeploymentSpec(&instance, &template, &environment, mountInfos,
				&forge.ContainerEnvOpts{ImagesTag: "v1", ContentToolsImg: "tools"}).Template
			// Another container, as the instance pod of another version could hold.
			podTemplate.Spec.Containers = append(podTemplate.Spec.Containers, corev1.Container{Name: "sidecar", Image: "sidecar:v1"})
			// A value the job must override.
			forge.AddEnvVariableToContainer(&podTemplate.Spec.Containers[0], forge.CrownJobEnvJob, "false")
			// A label that is not of CrownLabs, kept as it is.
			podTemplate.Labels["app.kubernetes.io/name"] = "x"

			opts = forge.CrownJobJobOpts{
				Workspace:        workspaceName,
				EnvironmentName:  envName,
				PodTemplate:      &podTemplate,
				Args:             []string{"python", "train.py"},
				MaxRunTime:       6 * time.Hour,
				ContainerEnvOpts: forge.ContainerEnvOpts{ImagesTag: "v1", ContentToolsImg: "crownlabs/content-tools"},
			}
		})

		JustBeforeEach(func() {
			job, err = forge.CrownJobBatchJob(&crownJob, &opts)
		})

		Context("With args and no resources of the job", func() {
			It("Should not fail and should not modify the pod template of the instance", func() {
				Expect(err).ToNot(HaveOccurred())
				Expect(podTemplate.Spec.Containers).To(HaveLen(2))
				Expect(podTemplate.Spec.InitContainers).To(HaveLen(1))
				Expect(podTemplate.Labels).To(HaveKey(forge.LabelInstanceKey))
			})

			It("Should set name, namespace and the controller ownerReference to the CrownJob", func() {
				Expect(job.Name).To(Equal(crownJobName))
				Expect(job.Namespace).To(Equal(namespace))
				Expect(job.OwnerReferences).To(ConsistOf(metav1.OwnerReference{
					APIVersion: clv1alpha2.GroupVersion.String(), Kind: "CrownJob", Name: crownJobName, UID: "cj-uid",
					Controller: ptr.To(true), BlockOwnerDeletion: ptr.To(true),
				}))
			})

			It("Should set the Kueue queue and priority-class labels of the workspace, and the crownjob label", func() {
				Expect(job.Labels).To(Equal(map[string]string{
					"kueue.x-k8s.io/queue-name":     "crownlabs-ws",
					"kueue.x-k8s.io/priority-class": "workspace-ws",
					forge.LabelCrownJobKey:          crownJobName,
				}))
			})

			It("Should not set the Kueue labels on the pods", func() {
				Expect(job.Spec.Template.Labels).ToNot(HaveKey("kueue.x-k8s.io/queue-name"))
				Expect(job.Spec.Template.Labels).ToNot(HaveKey("kueue.x-k8s.io/priority-class"))
			})

			It("Should rewrite every crownlabs.polito.it/ pod label into job.crownlabs.polito.it/, and add crownjob and workspace", func() {
				Expect(job.Spec.Template.Labels).To(Equal(map[string]string{
					"job.crownlabs.polito.it/instance":    "inst",
					"job.crownlabs.polito.it/environment": envName,
					"job.crownlabs.polito.it/template":    "tpl",
					"job.crownlabs.polito.it/tenant":      "student",
					"job.crownlabs.polito.it/crownjob":    crownJobName,
					"job.crownlabs.polito.it/workspace":   workspaceName,
					"app.kubernetes.io/name":              "x",
				}))
				for key := range job.Spec.Template.Labels {
					Expect(key).ToNot(HavePrefix("crownlabs.polito.it/"))
				}
			})

			It("Should keep only the app container", func() {
				Expect(job.Spec.Template.Spec.Containers).To(HaveLen(1))
				Expect(job.Spec.Template.Spec.Containers[0].Name).To(Equal(envName))
				Expect(job.Spec.Template.Spec.Containers[0].Image).To(Equal(image))
			})

			It("Should drop every instance init container, and add only the run-folder one and the log helper", func() {
				Expect(job.Spec.Template.Spec.InitContainers).To(HaveLen(2))
				Expect(job.Spec.Template.Spec.InitContainers[0].Name).To(Equal(forge.CrownJobRunFolderContainerName))
				Expect(job.Spec.Template.Spec.InitContainers[1].Name).To(Equal(forge.CrownJobLogHelperContainerName))
				Expect(findContainer(job.Spec.Template.Spec.InitContainers, forge.ContentDownloaderName)).To(BeNil())
			})

			It("Should forge the run-folder init container with the app image, mkdir, the persistent mount and the app security context", func() {
				app := job.Spec.Template.Spec.Containers[0]
				runFolder := job.Spec.Template.Spec.InitContainers[0]
				Expect(runFolder.Image).To(Equal(app.Image))
				Expect(runFolder.Command).To(Equal([]string{"mkdir", "-p", "/home/user/work/runs/" + crownJobName}))
				Expect(runFolder.Args).To(BeEmpty())
				Expect(runFolder.VolumeMounts).To(ConsistOf(corev1.VolumeMount{Name: forge.PersistentVolumeName, MountPath: "/home/user/work"}))
				Expect(runFolder.SecurityContext).To(Equal(app.SecurityContext))
				Expect(runFolder.Resources.Requests.Cpu().String()).To(Equal("10m"))
				Expect(runFolder.Resources.Limits.Cpu().String()).To(Equal("100m"))
				Expect(runFolder.Resources.Requests.Memory().String()).To(Equal("16Mi"))
				Expect(runFolder.Resources.Limits.Memory().String()).To(Equal("64Mi"))
			})

			It("Should replace only the args, leaving the command unset and the working directory of the instance", func() {
				app := job.Spec.Template.Spec.Containers[0]
				Expect(podTemplate.Spec.Containers[0].Args).To(Equal([]string{"--serve"}))
				Expect(podTemplate.Spec.Containers[0].Command).To(BeNil())
				Expect(podTemplate.Spec.Containers[0].WorkingDir).To(BeEmpty())
				Expect(app.Args).To(Equal([]string{"python", "train.py"}))
				Expect(app.Command).To(BeNil())
				Expect(app.WorkingDir).To(BeEmpty())
			})

			It("Should remove every probe and every port", func() {
				Expect(podTemplate.Spec.Containers[0].ReadinessProbe).ToNot(BeNil())
				Expect(podTemplate.Spec.Containers[0].Ports).ToNot(BeEmpty())
				app := job.Spec.Template.Spec.Containers[0]
				Expect(app.ReadinessProbe).To(BeNil())
				Expect(app.LivenessProbe).To(BeNil())
				Expect(app.StartupProbe).To(BeNil())
				Expect(app.Ports).To(BeEmpty())
			})

			It("Should set the four job environment variables once each, overriding a value already present", func() {
				app := &job.Spec.Template.Spec.Containers[0]
				Expect(findEnv(app, forge.CrownJobEnvJob)).To(ConsistOf(corev1.EnvVar{Name: forge.CrownJobEnvJob, Value: "true"}))
				Expect(findEnv(app, forge.CrownJobEnvJobName)).To(ConsistOf(corev1.EnvVar{Name: forge.CrownJobEnvJobName, Value: crownJobName}))
				Expect(findEnv(app, forge.CrownJobEnvGPUs)).To(ConsistOf(corev1.EnvVar{Name: forge.CrownJobEnvGPUs, Value: "0"}))
				Expect(findEnv(app, forge.CrownJobEnvRunFolder)).To(ConsistOf(corev1.EnvVar{
					Name: forge.CrownJobEnvRunFolder, Value: "/home/user/work/runs/" + crownJobName}))
				// The variables of the instance are kept.
				Expect(findEnv(app, "CROWNLABS_CPU_LIMITS")).To(HaveLen(1))
			})

			It("Should keep the resources of the environment", func() {
				app := job.Spec.Template.Spec.Containers[0]
				Expect(app.Resources).To(Equal(podTemplate.Spec.Containers[0].Resources))
				Expect(app.Resources.Requests.Cpu().String()).To(Equal("1"))
			})

			It("Should set restartPolicy Never and the pod activeDeadlineSeconds to maxRunTime", func() {
				Expect(job.Spec.Template.Spec.RestartPolicy).To(Equal(corev1.RestartPolicyNever))
				Expect(job.Spec.Template.Spec.ActiveDeadlineSeconds).To(Equal(ptr.To[int64](6 * 3600)))
			})

			It("Should set the Job activeDeadlineSeconds to maxRunTime + 600 s", func() {
				Expect(job.Spec.ActiveDeadlineSeconds).To(Equal(ptr.To[int64](6*3600 + 600)))
			})

			It("Should create the Job suspended, with backoffLimit 0", func() {
				Expect(job.Spec.Suspend).To(Equal(ptr.To(true)))
				Expect(job.Spec.BackoffLimit).To(Equal(ptr.To[int32](0)))
			})

			It("Should set no ttlSecondsAfterFinished when no TTL is given", func() {
				Expect(job.Spec.TTLSecondsAfterFinished).To(BeNil())
			})

			It("Should set the podFailurePolicy: Ignore on DisruptionTarget first, then FailJob on app exit codes NotIn [0]", func() {
				Expect(job.Spec.PodFailurePolicy).To(Equal(&batchv1.PodFailurePolicy{Rules: []batchv1.PodFailurePolicyRule{
					{
						Action: batchv1.PodFailurePolicyActionIgnore,
						OnPodConditions: []batchv1.PodFailurePolicyOnPodConditionsPattern{{
							Type: corev1.DisruptionTarget, Status: corev1.ConditionTrue,
						}},
					},
					{
						Action: batchv1.PodFailurePolicyActionFailJob,
						OnExitCodes: &batchv1.PodFailurePolicyOnExitCodesRequirement{
							ContainerName: ptr.To(envName),
							Operator:      batchv1.PodFailurePolicyOnExitCodesOpNotIn,
							Values:        []int32{0},
						},
					},
				}}))
			})

			It("Should keep volumes (adding the token of the log helper), nodeSelector, security context and grace period", func() {
				spec := job.Spec.Template.Spec
				Expect(spec.Volumes[:len(spec.Volumes)-1]).To(Equal(podTemplate.Spec.Volumes))
				Expect(spec.Volumes).To(HaveLen(3))
				Expect(spec.Volumes[2].Name).To(Equal(forge.CrownJobLogTokenVolumeName))
				Expect(spec.NodeSelector).To(Equal(map[string]string{"zone": "a"}))
				Expect(spec.SecurityContext).To(Equal(forge.PodSecurityContext()))
				Expect(spec.ServiceAccountName).To(Equal(forge.CrownJobLogReaderName))
				Expect(spec.AutomountServiceAccountToken).To(Equal(ptr.To(false)))
				Expect(spec.EnableServiceLinks).To(Equal(ptr.To(false)))
				Expect(spec.TerminationGracePeriodSeconds).To(Equal(podTemplate.Spec.TerminationGracePeriodSeconds))
				Expect(spec.RuntimeClassName).To(BeNil())
				app := job.Spec.Template.Spec.Containers[0]
				Expect(app.VolumeMounts).To(Equal(podTemplate.Spec.Containers[0].VolumeMounts))
			})
		})

		Context("With a finished-job TTL", func() {
			BeforeEach(func() { opts.FinishedJobTTL = 10 * time.Minute })

			It("Should set ttlSecondsAfterFinished to the TTL, in seconds", func() {
				Expect(err).ToNot(HaveOccurred())
				Expect(job.Spec.TTLSecondsAfterFinished).To(Equal(ptr.To[int32](600)))
			})
		})

		Context("With a command and a working directory in the container of the instance", func() {
			BeforeEach(func() {
				podTemplate.Spec.Containers[0].Command = []string{"/entrypoint"}
				podTemplate.Spec.Containers[0].WorkingDir = "/opt"
			})

			When("the args are absent", func() {
				BeforeEach(func() { opts.Args = nil })

				It("Should keep the startupArgs, the command and the working directory of the instance", func() {
					Expect(err).ToNot(HaveOccurred())
					app := job.Spec.Template.Spec.Containers[0]
					Expect(app.Args).To(Equal([]string{"--serve"}))
					Expect(app.Command).To(Equal([]string{"/entrypoint"}))
					Expect(app.WorkingDir).To(Equal("/opt"))
				})
			})

			When("the args are empty ([])", func() {
				BeforeEach(func() { opts.Args = []string{} })

				It("Should set no args, and keep the command and the working directory of the instance", func() {
					Expect(err).ToNot(HaveOccurred())
					app := job.Spec.Template.Spec.Containers[0]
					Expect(app.Args).To(BeEmpty())
					Expect(app.Command).To(Equal([]string{"/entrypoint"}))
					Expect(app.WorkingDir).To(Equal("/opt"))
				})

				It("Should give a Job whose JSON has no args, so that Kubernetes uses the CMD of the image", func() {
					Expect(err).ToNot(HaveOccurred())
					raw, marshalErr := json.Marshal(job)
					Expect(marshalErr).ToNot(HaveOccurred())
					var decoded struct {
						Spec struct {
							Template struct {
								Spec struct {
									Containers []map[string]interface{} `json:"containers"`
								} `json:"spec"`
							} `json:"template"`
						} `json:"spec"`
					}
					Expect(json.Unmarshal(raw, &decoded)).To(Succeed())
					containers := decoded.Spec.Template.Spec.Containers
					Expect(containers).To(HaveLen(1))
					Expect(containers[0]).ToNot(HaveKey("args"))
					Expect(containers[0]).To(HaveKeyWithValue("command", []interface{}{"/entrypoint"}))
				})
			})

			When("the args are a list", func() {
				BeforeEach(func() { opts.Args = []string{"python", "train.py", ""} })

				It("Should set that list as it is, and keep the command and the working directory of the instance", func() {
					Expect(err).ToNot(HaveOccurred())
					app := job.Spec.Template.Spec.Containers[0]
					Expect(app.Args).To(Equal([]string{"python", "train.py", ""}))
					Expect(app.Command).To(Equal([]string{"/entrypoint"}))
					Expect(app.WorkingDir).To(Equal("/opt"))
				})

				It("Should copy the list", func() {
					Expect(err).ToNot(HaveOccurred())
					opts.Args[0] = "changed"
					Expect(job.Spec.Template.Spec.Containers[0].Args).To(Equal([]string{"python", "train.py", ""}))
				})
			})

			When("the instance sets no command and no working directory (as CrownLabs does)", func() {
				BeforeEach(func() {
					opts.Args = nil
					podTemplate.Spec.Containers[0].Command = nil
					podTemplate.Spec.Containers[0].WorkingDir = ""
				})

				It("Should leave the entrypoint of the image, with the args of the instance", func() {
					Expect(err).ToNot(HaveOccurred())
					app := job.Spec.Template.Spec.Containers[0]
					Expect(app.Command).To(BeNil())
					Expect(app.Args).To(Equal([]string{"--serve"}))
					Expect(app.WorkingDir).To(BeEmpty())
				})
			})
		})

		Context("With resources of the job, one of them also requested by the environment", func() {
			BeforeEach(func() {
				forge.InjectOtherResources(map[string]resource.Quantity{gpu: resource.MustParse("1")}, podTemplate.Spec.Containers[0].Resources.Requests)
				forge.InjectOtherResources(map[string]resource.Quantity{gpu: resource.MustParse("1")}, podTemplate.Spec.Containers[0].Resources.Limits)
				opts.Resources = map[string]resource.Quantity{gpu: resource.MustParse("2"), "example.com/fpga": resource.MustParse("1")}
			})

			It("Should replace the request and the limit of each listed resource, and keep the others", func() {
				Expect(err).ToNot(HaveOccurred())
				app := job.Spec.Template.Spec.Containers[0]
				for _, list := range []corev1.ResourceList{app.Resources.Requests, app.Resources.Limits} {
					Expect(list).To(HaveLen(4))
					// Replaced (2), not added to the value of the instance (which would give 3).
					Expect(list.Name(gpu, resource.DecimalSI).String()).To(Equal("2"))
					Expect(list.Name("example.com/fpga", resource.DecimalSI).String()).To(Equal("1"))
					Expect(list.Memory().String()).To(Equal("2Gi"))
				}
				// cpu is not listed: it keeps the request and the limit of the instance, which differ.
				Expect(app.Resources.Requests.Cpu().String()).To(Equal("1"))
				Expect(app.Resources.Limits.Cpu().String()).To(Equal("2"))
				// The instance's container is unchanged.
				Expect(podTemplate.Spec.Containers[0].Resources.Requests.Name(gpu, resource.DecimalSI).String()).To(Equal("1"))
			})

			It("Should set CROWNLABS_JOB_GPUS to the sum of the requested resources whose name ends with /gpu", func() {
				app := &job.Spec.Template.Spec.Containers[0]
				Expect(findEnv(app, forge.CrownJobEnvGPUs)).To(ConsistOf(corev1.EnvVar{Name: forge.CrownJobEnvGPUs, Value: "2"}))
			})

			When("A requested resource matches the runtime class mapping", func() {
				BeforeEach(func() { opts.RuntimeClasses = map[string]string{gpu: "nvidia"} })

				It("Should set the runtime class", func() {
					Expect(err).ToNot(HaveOccurred())
					Expect(job.Spec.Template.Spec.RuntimeClassName).To(Equal(ptr.To("nvidia")))
				})
			})

			When("Two requested resources match the same runtime class", func() {
				BeforeEach(func() { opts.RuntimeClasses = map[string]string{gpu: "nvidia", "example.com/fpga": "nvidia"} })

				It("Should set that runtime class", func() {
					Expect(err).ToNot(HaveOccurred())
					Expect(job.Spec.Template.Spec.RuntimeClassName).To(Equal(ptr.To("nvidia")))
				})
			})

			When("No requested resource matches the runtime class mapping", func() {
				BeforeEach(func() {
					opts.RuntimeClasses = map[string]string{"amd.com/gpu": "rocm"}
					podTemplate.Spec.RuntimeClassName = ptr.To("copied")
				})

				It("Should keep the copied runtime class", func() {
					Expect(err).ToNot(HaveOccurred())
					Expect(job.Spec.Template.Spec.RuntimeClassName).To(Equal(ptr.To("copied")))
				})
			})

			When("Two requested resources match different runtime classes", func() {
				BeforeEach(func() { opts.RuntimeClasses = map[string]string{gpu: "nvidia", "example.com/fpga": "fpga"} })

				It("Should fail with CannotStart", func() {
					Expect(job).To(BeNil())
					expectCannotStart(err, "The job asks for resources that need different runtimes (fpga, nvidia): it cannot run.")
				})
			})
		})

		Context("With cpu and memory among the resources of the job", func() {
			BeforeEach(func() {
				opts.Resources = map[string]resource.Quantity{"cpu": resource.MustParse("4"), "memory": resource.MustParse("8Gi")}
			})

			It("Should set them as both request and limit, in place of those of the instance", func() {
				Expect(err).ToNot(HaveOccurred())
				// The instance requests half of its cpu limit: the job requests what it is limited to.
				Expect(podTemplate.Spec.Containers[0].Resources.Requests.Cpu().String()).To(Equal("1"))
				Expect(podTemplate.Spec.Containers[0].Resources.Limits.Cpu().String()).To(Equal("2"))
				app := job.Spec.Template.Spec.Containers[0]
				Expect(app.Resources.Requests).To(Equal(app.Resources.Limits))
				Expect(app.Resources.Requests).To(HaveLen(2))
				Expect(app.Resources.Requests.Cpu().String()).To(Equal("4"))
				Expect(app.Resources.Requests.Memory().String()).To(Equal("8Gi"))
			})

			It("Should leave the resources of the run-folder init container as they are", func() {
				runFolder := job.Spec.Template.Spec.InitContainers[0]
				Expect(runFolder.Resources.Requests.Cpu().String()).To(Equal("10m"))
				Expect(runFolder.Resources.Limits.Memory().String()).To(Equal("64Mi"))
			})
		})

		Context("With a resource of the job when the container of the instance sets no resources", func() {
			BeforeEach(func() {
				podTemplate.Spec.Containers[0].Resources = corev1.ResourceRequirements{}
				opts.Resources = map[string]resource.Quantity{"cpu": resource.MustParse("1")}
			})

			It("Should set it as request and limit", func() {
				Expect(err).ToNot(HaveOccurred())
				app := job.Spec.Template.Spec.Containers[0]
				Expect(app.Resources.Requests).To(Equal(corev1.ResourceList{"cpu": resource.MustParse("1")}))
				Expect(app.Resources.Limits).To(Equal(corev1.ResourceList{"cpu": resource.MustParse("1")}))
			})
		})

		Context("With a name of 63 characters, as the API server generates from a long generateName", func() {
			// generateName "<instance>-" is cut to 58 characters, and 5 random ones are appended.
			longName := strings.Repeat("instance-0123456789-", 3)[:58] + "x7k2p"

			BeforeEach(func() { crownJob.Name = longName })

			It("Should forge a Job whose name and label values are valid", func() {
				Expect(err).ToNot(HaveOccurred())
				Expect(longName).To(HaveLen(forge.CrownJobMaxNameLength))
				// Kubernetes copies the name of a Job into a label value of its pods (job-name).
				Expect(job.Name).To(Equal(longName))
				Expect(validation.IsDNS1123Subdomain(job.Name)).To(BeEmpty())
				Expect(validation.IsValidLabelValue(job.Name)).To(BeEmpty())
				for _, labels := range []map[string]string{job.Labels, job.Spec.Template.Labels} {
					Expect(labels).To(ContainElement(longName))
					for key, value := range labels {
						Expect(validation.IsQualifiedName(key)).To(BeEmpty(), "label key %s", key)
						Expect(validation.IsValidLabelValue(value)).To(BeEmpty(), "label %s=%s", key, value)
					}
				}
			})

			It("Should use the whole name in the run folder and in CROWNLABS_JOB_NAME", func() {
				Expect(forge.CrownJobRunFolder(longName)).To(Equal("runs/" + longName))
				Expect(job.Spec.Template.Spec.InitContainers[0].Command).To(Equal([]string{"mkdir", "-p", "/home/user/work/runs/" + longName}))
				app := &job.Spec.Template.Spec.Containers[0]
				Expect(findEnv(app, forge.CrownJobEnvJobName)).To(ConsistOf(corev1.EnvVar{Name: forge.CrownJobEnvJobName, Value: longName}))
				Expect(findEnv(app, forge.CrownJobEnvRunFolder)).To(ConsistOf(corev1.EnvVar{
					Name: forge.CrownJobEnvRunFolder, Value: "/home/user/work/runs/" + longName}))
			})
		})

		Context("With zero requests of extended resources, as the Template editor of the dashboard writes them", func() {
			BeforeEach(func() {
				// The instance pod, as forge.SetContainerResourcesFromEnvironment forges it from the environment.
				zeros := map[string]resource.Quantity{"amd.com/gpu": resource.MustParse("0"), gpu: resource.MustParse("0")}
				app := &podTemplate.Spec.Containers[0]
				forge.InjectOtherResources(zeros, app.Resources.Requests)
				forge.InjectOtherResources(zeros, app.Resources.Limits)
				// A standard resource at zero, which is kept.
				app.Resources.Requests[corev1.ResourceEphemeralStorage] = resource.MustParse("0")
				app.Resources.Limits[corev1.ResourceEphemeralStorage] = resource.MustParse("0")
				// A zero in the job section too: the zeros are dropped after it is set.
				opts.Resources = map[string]resource.Quantity{"example.com/fpga": resource.MustParse("0")}
				opts.RuntimeClasses = map[string]string{gpu: "nvidia", "amd.com/gpu": "rocm", "example.com/fpga": "fpga"}
			})

			It("Should drop them from the requests and the limits, and keep the standard resources, even at zero", func() {
				Expect(err).ToNot(HaveOccurred())
				app := job.Spec.Template.Spec.Containers[0]
				for _, list := range []corev1.ResourceList{app.Resources.Requests, app.Resources.Limits} {
					Expect(list).To(HaveLen(3))
					Expect(list).To(HaveKey(corev1.ResourceCPU))
					Expect(list).To(HaveKey(corev1.ResourceMemory))
					Expect(list).To(HaveKey(corev1.ResourceEphemeralStorage))
					Expect(list.StorageEphemeral().IsZero()).To(BeTrue())
				}
				// The instance's container is unchanged.
				Expect(podTemplate.Spec.Containers[0].Resources.Requests).To(HaveKey(corev1.ResourceName("amd.com/gpu")))
				Expect(podTemplate.Spec.Containers[0].Resources.Limits).To(HaveKey(corev1.ResourceName(gpu)))
			})

			It("Should select no runtime class, and set CROWNLABS_JOB_GPUS to 0", func() {
				Expect(err).ToNot(HaveOccurred())
				Expect(job.Spec.Template.Spec.RuntimeClassName).To(BeNil())
				app := &job.Spec.Template.Spec.Containers[0]
				Expect(findEnv(app, forge.CrownJobEnvGPUs)).To(ConsistOf(corev1.EnvVar{Name: forge.CrownJobEnvGPUs, Value: "0"}))
			})

			When("The job section asks for one GPU that the instance requests at zero", func() {
				BeforeEach(func() { opts.Resources[gpu] = resource.MustParse("1") })

				It("Should keep that GPU, count it and select its runtime class, and drop the other zeros", func() {
					Expect(err).ToNot(HaveOccurred())
					app := &job.Spec.Template.Spec.Containers[0]
					for _, list := range []corev1.ResourceList{app.Resources.Requests, app.Resources.Limits} {
						Expect(list.Name(gpu, resource.DecimalSI).String()).To(Equal("1"))
						Expect(list).ToNot(HaveKey(corev1.ResourceName("amd.com/gpu")))
						Expect(list).ToNot(HaveKey(corev1.ResourceName("example.com/fpga")))
					}
					Expect(findEnv(app, forge.CrownJobEnvGPUs)).To(ConsistOf(corev1.EnvVar{Name: forge.CrownJobEnvGPUs, Value: "1"}))
					Expect(job.Spec.Template.Spec.RuntimeClassName).To(Equal(ptr.To("nvidia")))
				})
			})

			When("An extended resource is set in the limits only", func() {
				BeforeEach(func() {
					// Kubernetes sets a missing request to its limit: this asks for one, not for zero.
					podTemplate.Spec.Containers[0].Resources.Limits["amd.com/gpu"] = resource.MustParse("1")
					delete(podTemplate.Spec.Containers[0].Resources.Requests, "amd.com/gpu")
				})

				It("Should keep it", func() {
					Expect(err).ToNot(HaveOccurred())
					app := job.Spec.Template.Spec.Containers[0]
					Expect(app.Resources.Limits.Name("amd.com/gpu", resource.DecimalSI).String()).To(Equal("1"))
					Expect(app.Resources.Requests).ToNot(HaveKey(corev1.ResourceName("amd.com/gpu")))
					Expect(app.Resources.Limits).ToNot(HaveKey(corev1.ResourceName(gpu)))
				})
			})
		})

		Context("With 0 of an extended resource among the resources of the job, when the instance requests it", func() {
			BeforeEach(func() {
				one := map[string]resource.Quantity{gpu: resource.MustParse("1")}
				forge.InjectOtherResources(one, podTemplate.Spec.Containers[0].Resources.Requests)
				forge.InjectOtherResources(one, podTemplate.Spec.Containers[0].Resources.Limits)
				opts.Resources = map[string]resource.Quantity{gpu: resource.MustParse("0")}
				opts.RuntimeClasses = map[string]string{gpu: "nvidia"}
			})

			It("Should leave it out of the Job: the job does not ask for it, even if the instance does", func() {
				Expect(err).ToNot(HaveOccurred())
				// The instance asks for one GPU.
				Expect(podTemplate.Spec.Containers[0].Resources.Requests.Name(gpu, resource.DecimalSI).String()).To(Equal("1"))
				Expect(podTemplate.Spec.Containers[0].Resources.Limits.Name(gpu, resource.DecimalSI).String()).To(Equal("1"))
				app := &job.Spec.Template.Spec.Containers[0]
				for _, list := range []corev1.ResourceList{app.Resources.Requests, app.Resources.Limits} {
					Expect(list).ToNot(HaveKey(corev1.ResourceName(gpu)))
					Expect(list).To(HaveLen(2))
				}
				Expect(findEnv(app, forge.CrownJobEnvGPUs)).To(ConsistOf(corev1.EnvVar{Name: forge.CrownJobEnvGPUs, Value: "0"}))
				Expect(job.Spec.Template.Spec.RuntimeClassName).To(BeNil())
			})

			When("The resources of the job do not list it (the control)", func() {
				BeforeEach(func() { opts.Resources = nil })

				It("Should keep the request of the instance, count it and select its runtime class", func() {
					Expect(err).ToNot(HaveOccurred())
					app := &job.Spec.Template.Spec.Containers[0]
					Expect(app.Resources.Requests.Name(gpu, resource.DecimalSI).String()).To(Equal("1"))
					Expect(findEnv(app, forge.CrownJobEnvGPUs)).To(ConsistOf(corev1.EnvVar{Name: forge.CrownJobEnvGPUs, Value: "1"}))
					Expect(job.Spec.Template.Spec.RuntimeClassName).To(Equal(ptr.To("nvidia")))
				})
			})
		})

		Context("When the pod template has no container named like the environment", func() {
			BeforeEach(func() { opts.EnvironmentName = "other" })

			It("Should fail with CannotStart", func() {
				expectCannotStart(err, "The instance has no container named other.")
			})
		})

		Context("When the app container has no persistent volume mount", func() {
			BeforeEach(func() { podTemplate.Spec.Containers[0].VolumeMounts = nil })

			It("Should fail with CannotStart", func() {
				expectCannotStart(err, "The instance has no persistent disk mounted in its container app.")
			})
		})
	})

	Describe("The forge.CrownJobFinishedJobTTL function", func() {
		It("Should return the TTL in seconds, nil for no TTL, and stay within the int32 range", func() {
			Expect(forge.CrownJobFinishedJobTTL(10 * time.Minute)).To(Equal(ptr.To[int32](600)))
			Expect(forge.CrownJobFinishedJobTTL(9999 * 24 * time.Hour)).To(Equal(ptr.To[int32](863913600)))
			Expect(forge.CrownJobFinishedJobTTL(0)).To(BeNil())
			Expect(forge.CrownJobFinishedJobTTL(-time.Minute)).To(BeNil())
			Expect(forge.CrownJobFinishedJobTTL(500 * time.Millisecond)).To(BeNil())
			Expect(forge.CrownJobFinishedJobTTL(100 * 365 * 24 * time.Hour)).To(Equal(ptr.To[int32](math.MaxInt32)))
		})
	})

	Describe("The forge.CrownJobArgs function", func() {
		// nil (absent), [] and a list differ everywhere: absent keeps the args of the container (nil result), [] sets none.
		type argsCase struct {
			editable     bool
			templateArgs []string
			crownJobArgs []string
			expected     []string
			cannotStart  string
		}
		const fixed = "The arguments of this job are fixed by its template: the job cannot set its own arguments."
		expectArgs := func(args, expected []string) {
			if expected == nil {
				ExpectWithOffset(1, args).To(BeNil())
				return
			}
			ExpectWithOffset(1, args).ToNot(BeNil())
			ExpectWithOffset(1, args).To(Equal(expected))
		}

		DescribeTable("Choosing the args from the editable flag, the args of the Template and those of the CrownJob",
			func(c argsCase) {
				args, err := forge.CrownJobArgs(&clv1alpha2.TemplateJob{Editable: c.editable, Args: c.templateArgs}, c.crownJobArgs)
				if c.cannotStart != "" {
					expectCannotStart(err, c.cannotStart)
					Expect(args).To(BeNil())
					return
				}
				Expect(err).ToNot(HaveOccurred())
				expectArgs(args, c.expected)
			},
			Entry("Not editable, template absent, job absent: the args of the container", argsCase{}),
			Entry("Not editable, template [], job absent: no args", argsCase{templateArgs: []string{}, expected: []string{}}),
			Entry("Not editable, template list, job absent: the list of the template", argsCase{
				templateArgs: []string{"t"}, expected: []string{"t"}}),
			Entry("Not editable, template absent, job []: refused", argsCase{crownJobArgs: []string{}, cannotStart: fixed}),
			Entry("Not editable, template [], job []: refused", argsCase{templateArgs: []string{}, crownJobArgs: []string{}, cannotStart: fixed}),
			Entry("Not editable, template list, job []: refused", argsCase{templateArgs: []string{"t"}, crownJobArgs: []string{}, cannotStart: fixed}),
			Entry("Not editable, template absent, job list: refused", argsCase{crownJobArgs: []string{"c"}, cannotStart: fixed}),
			Entry("Not editable, template [], job list: refused", argsCase{templateArgs: []string{}, crownJobArgs: []string{"c"}, cannotStart: fixed}),
			Entry("Not editable, template list, job list: refused", argsCase{
				templateArgs: []string{"t"}, crownJobArgs: []string{"c"}, cannotStart: fixed}),
			Entry("Editable, template absent, job absent: the args of the container", argsCase{editable: true}),
			Entry("Editable, template [], job absent: the args of the container", argsCase{editable: true, templateArgs: []string{}}),
			Entry("Editable, template list, job absent: the args of the container (the template is not read)", argsCase{
				editable: true, templateArgs: []string{"t"}}),
			Entry("Editable, template absent, job []: no args", argsCase{editable: true, crownJobArgs: []string{}, expected: []string{}}),
			Entry("Editable, template [], job []: no args", argsCase{
				editable: true, templateArgs: []string{}, crownJobArgs: []string{}, expected: []string{}}),
			Entry("Editable, template list, job []: no args", argsCase{
				editable: true, templateArgs: []string{"t"}, crownJobArgs: []string{}, expected: []string{}}),
			Entry("Editable, template absent, job list: the list of the job", argsCase{
				editable: true, crownJobArgs: []string{"c"}, expected: []string{"c"}}),
			Entry("Editable, template [], job list: the list of the job", argsCase{
				editable: true, templateArgs: []string{}, crownJobArgs: []string{"c"}, expected: []string{"c"}}),
			Entry("Editable, template list, job list: the list of the job", argsCase{
				editable: true, templateArgs: []string{"t"}, crownJobArgs: []string{"c"}, expected: []string{"c"}}),
		)

		It("Should ignore the args of the Template when the job section is editable", func() {
			templateJob := &clv1alpha2.TemplateJob{Editable: true, Args: []string{"python", "default.py"}}
			args, err := forge.CrownJobArgs(templateJob, nil)
			Expect(err).ToNot(HaveOccurred())
			Expect(args).To(BeNil())
			args, err = forge.CrownJobArgs(templateJob, []string{"python", "mine.py"})
			Expect(err).ToNot(HaveOccurred())
			Expect(args).To(Equal([]string{"python", "mine.py"}))
		})
	})

	Describe("The forge.CrownJobMaxRunTime function", func() {
		type maxRunTimeCase struct {
			// workspace is the maxRunTime of the jobLimits of the Workspace: if empty, jobLimits is absent (nil), unless
			// resourcesOnly gives it resources and no maxRunTime.
			crownJob, template, workspace string
			resourcesOnly                 bool
			expected                      time.Duration
			cannotStart                   string
		}

		DescribeTable("Choosing the maximum run time",
			func(c maxRunTimeCase) {
				var jobLimits *apicommon.JobLimits
				switch {
				case c.workspace != "":
					jobLimits = &apicommon.JobLimits{MaxRunTime: c.workspace}
				case c.resourcesOnly:
					jobLimits = &apicommon.JobLimits{Resources: map[string]resource.Quantity{"cpu": resource.MustParse("1")}}
				}
				maxRunTime, err := forge.CrownJobMaxRunTime(context.Background(), c.crownJob, c.template, jobLimits, 2*time.Hour)
				if c.cannotStart != "" {
					expectCannotStart(err, c.cannotStart)
					return
				}
				Expect(err).ToNot(HaveOccurred())
				Expect(maxRunTime).To(Equal(c.expected))
			},
			Entry("None set (no jobLimits in the workspace): the operator default", maxRunTimeCase{expected: 2 * time.Hour}),
			Entry("No jobLimits in the workspace, only the template: the template", maxRunTimeCase{template: "3h", expected: 3 * time.Hour}),
			Entry("jobLimits without maxRunTime in the workspace, nothing else: the operator default", maxRunTimeCase{
				resourcesOnly: true, expected: 2 * time.Hour}),
			Entry("jobLimits without maxRunTime in the workspace, a template: the template", maxRunTimeCase{
				template: "1h", resourcesOnly: true, expected: time.Hour}),
			Entry("Only the workspace", maxRunTimeCase{workspace: "6h", expected: 6 * time.Hour}),
			Entry("Template below workspace", maxRunTimeCase{template: "1h", workspace: "6h", expected: time.Hour}),
			Entry("Template above workspace: the minimum", maxRunTimeCase{template: "1d", workspace: "6h", expected: 6 * time.Hour}),
			Entry("CrownJob below the template", maxRunTimeCase{crownJob: "30m", template: "1h", workspace: "6h", expected: 30 * time.Minute}),
			Entry("CrownJob equal to the template", maxRunTimeCase{crownJob: "60m", template: "1h", expected: time.Hour}),
			Entry("CrownJob above the template", maxRunTimeCase{crownJob: "2h", template: "1h", workspace: "6h",
				cannotStart: "The job asks for a time limit of 2h, but at most 1h is allowed."}),
			Entry("CrownJob above the workspace, no template", maxRunTimeCase{crownJob: "1d", workspace: "6h",
				cannotStart: "The job asks for a time limit of 1d, but at most 6h is allowed."}),
			Entry("CrownJob below the template but above the workspace", maxRunTimeCase{crownJob: "8h", template: "1d", workspace: "6h",
				cannotStart: "The job asks for a time limit of 8h, but at most 6h is allowed."}),
			Entry("CrownJob above the operator default, nothing else set", maxRunTimeCase{crownJob: "3h",
				cannotStart: "The job asks for a time limit of 3h, but at most 2h is allowed."}),
			Entry("CrownJob below the operator default, nothing else set", maxRunTimeCase{crownJob: "90m", expected: 90 * time.Minute}),
		)
	})

	Describe("The utils.ParseDurationWithDays and utils.FormatDurationWithDays functions", func() {
		DescribeTable("Parsing the shapes the API pattern admits (^[1-9][0-9]{0,3}[mhd]$), and its extremes",
			func(input string, expected time.Duration) {
				Expect(utils.ParseDurationWithDays(context.Background(), input)).To(Equal(expected))
			},
			Entry("1m", "1m", time.Minute),
			Entry("9999m", "9999m", 9999*time.Minute),
			Entry("1h", "1h", time.Hour),
			Entry("9999h", "9999h", 9999*time.Hour),
			Entry("1d", "1d", 24*time.Hour),
			Entry("9999d", "9999d", 9999*24*time.Hour),
		)

		DescribeTable("Refusing what is not a number followed by m, h or d (zero and more than four digits are refused by the API pattern)",
			func(input string) {
				_, err := utils.ParseDurationWithDays(context.Background(), input)
				Expect(err).To(HaveOccurred())
			},
			Entry("empty", ""),
			Entry("seconds", "30s"),
			Entry("no unit", "30"),
			Entry("negative", "-1h"),
			Entry("a Go duration with two units", "1h30m"),
			Entry("a value larger than int64", "99999999999999999999m"),
		)

		DescribeTable("Formatting with the largest unit that divides the duration",
			func(input time.Duration, expected string) {
				Expect(utils.FormatDurationWithDays(input)).To(Equal(expected))
			},
			Entry("days", 48*time.Hour, "2d"),
			Entry("hours", 6*time.Hour, "6h"),
			Entry("minutes", 90*time.Minute, "90m"),
			Entry("seconds are rounded up", 61*time.Second, "2m"),
		)
	})

	Describe("The forge.PodEffectiveRequests function", func() {
		It("Should take, per resource, the largest between each init container and the sum of the containers", func() {
			spec := corev1.PodSpec{
				InitContainers: []corev1.Container{
					{Resources: corev1.ResourceRequirements{Requests: corev1.ResourceList{"cpu": resource.MustParse("10m"), "memory": resource.MustParse("8Gi")}}},
				},
				Containers: []corev1.Container{
					{Resources: corev1.ResourceRequirements{Requests: corev1.ResourceList{"cpu": resource.MustParse("500m"), "memory": resource.MustParse("1Gi")}}},
					{Resources: corev1.ResourceRequirements{Requests: corev1.ResourceList{"cpu": resource.MustParse("250m"), gpu: resource.MustParse("1")}}},
				},
			}
			requests := forge.PodEffectiveRequests(&spec)
			Expect(requests).To(HaveLen(3))
			Expect(requests.Cpu().String()).To(Equal("750m"))
			Expect(requests.Memory().String()).To(Equal("8Gi"))
			Expect(requests.Name(gpu, resource.DecimalSI).String()).To(Equal("1"))
		})

		It("Should add the sidecars (restartPolicy Always) to the containers, and to the init containers after them", func() {
			always := ptr.To(corev1.ContainerRestartPolicyAlways)
			requests := func(cpu, memory string) corev1.ResourceRequirements {
				return corev1.ResourceRequirements{Requests: corev1.ResourceList{"cpu": resource.MustParse(cpu), "memory": resource.MustParse(memory)}}
			}
			spec := corev1.PodSpec{
				InitContainers: []corev1.Container{
					{Name: "first", Resources: requests("10m", "16Mi")},
					{Name: "sidecar-1", RestartPolicy: always, Resources: requests("50m", "64Mi")},
					{Name: "after-sidecar", Resources: requests("2", "100Mi")},
					{Name: "sidecar-2", RestartPolicy: always, Resources: requests("25m", "32Mi")},
				},
				Containers: []corev1.Container{{Name: "app", Resources: requests("500m", "1Gi")}},
			}
			effective := forge.PodEffectiveRequests(&spec)
			// cpu: max(500m + 50m + 25m, 10m, 2 + 50m) = 2050m; memory: max(1Gi + 64Mi + 32Mi, 16Mi, 100Mi + 64Mi) = 1120Mi.
			Expect(effective.Cpu().String()).To(Equal("2050m"))
			Expect(effective.Memory().String()).To(Equal("1120Mi"))
			Expect(effective).To(HaveLen(2))
		})
	})

	Describe("The forge.CrownJobCheckTemplateResources function", func() {
		quantities := func(pairs ...string) map[string]resource.Quantity {
			resources := map[string]resource.Quantity{}
			for i := 0; i < len(pairs); i += 2 {
				resources[pairs[i]] = resource.MustParse(pairs[i+1])
			}
			return resources
		}

		It("Should accept no resources, positive quantities, and 0 of an extended resource", func() {
			Expect(forge.CrownJobCheckTemplateResources("tpl", nil)).To(Succeed())
			Expect(forge.CrownJobCheckTemplateResources("tpl", quantities("cpu", "500m", "memory", "1Gi", gpu, "1"))).To(Succeed())
			Expect(forge.CrownJobCheckTemplateResources("tpl", quantities("cpu", "1", gpu, "0", "amd.com/gpu", "0"))).To(Succeed())
		})

		DescribeTable("Refusing a quantity that no job can have, with a message that names the template and the resource",
			func(resources map[string]resource.Quantity, message string) {
				expectCannotStart(forge.CrownJobCheckTemplateResources("tpl", resources), message)
			},
			Entry("a negative cpu", quantities("cpu", "-1"), "The template tpl sets a negative quantity of cpu for its jobs (-1)."),
			Entry("a negative memory", quantities("cpu", "1", "memory", "-1Gi"), "The template tpl sets a negative quantity of memory for its jobs (-1Gi)."),
			Entry("a negative extended resource", quantities(gpu, "-1"), "The template tpl sets a negative quantity of nvidia.com/gpu for its jobs (-1)."),
			Entry("0 of cpu", quantities("cpu", "0", "memory", "1Gi"),
				"The template tpl sets 0 of cpu for its jobs: only an extended resource (e.g., nvidia.com/gpu) can be 0."),
			Entry("0 of memory", quantities("cpu", "1", "memory", "0"),
				"The template tpl sets 0 of memory for its jobs: only an extended resource (e.g., nvidia.com/gpu) can be 0."),
			Entry("0 of another standard resource", quantities("ephemeral-storage", "0"),
				"The template tpl sets 0 of ephemeral-storage for its jobs: only an extended resource (e.g., nvidia.com/gpu) can be 0."),
			Entry("two of them: the first by name", quantities("memory", "0", "cpu", "-2"),
				"The template tpl sets a negative quantity of cpu for its jobs (-2)."),
		)
	})

	Describe("The forge.CrownJobJobLimits function", func() {
		defaults := corev1.ResourceList{gpu: resource.MustParse("1")}

		It("Should return the jobLimits as they are without defaults", func() {
			jobLimits := &apicommon.JobLimits{MaxRunTime: "1h"}
			Expect(forge.CrownJobJobLimits(jobLimits, nil)).To(BeIdenticalTo(jobLimits))
			Expect(forge.CrownJobJobLimits(nil, corev1.ResourceList{})).To(BeNil())
		})

		It("Should add the default of each resource that the jobLimits do not list, also when they are absent", func() {
			quantity := func(limits *apicommon.JobLimits, name string) string {
				value, found := limits.Resources[name]
				ExpectWithOffset(1, found).To(BeTrue(), name)
				return value.String()
			}
			Expect(quantity(forge.CrownJobJobLimits(nil, defaults), gpu)).To(Equal("1"))

			jobLimits := &apicommon.JobLimits{MaxRunTime: "1h", Resources: map[string]resource.Quantity{"cpu": resource.MustParse("8")}}
			bounds := forge.CrownJobJobLimits(jobLimits, defaults)
			Expect(bounds.MaxRunTime).To(Equal("1h"))
			Expect(bounds.Resources).To(HaveLen(2))
			Expect(quantity(bounds, "cpu")).To(Equal("8"))
			Expect(quantity(bounds, gpu)).To(Equal("1"))
			Expect(jobLimits.Resources).To(HaveLen(1), "the Workspace is not changed")
		})

		It("Should keep what the jobLimits list, above or below the default", func() {
			for _, value := range []string{"4", "0"} {
				jobLimits := &apicommon.JobLimits{Resources: map[string]resource.Quantity{gpu: resource.MustParse(value)}}
				bound := forge.CrownJobJobLimits(jobLimits, defaults).Resources[gpu]
				Expect(bound.String()).To(Equal(value))
			}
		})
	})

	Describe("The forge.CrownJobCheckJobResources function", func() {
		var (
			jobLimits apicommon.JobLimits
			spec      corev1.PodSpec
		)

		// podSpec forges the pod of a job: the run-folder init container, and the app container with the given resources.
		podSpec := func(requests, limits corev1.ResourceList) corev1.PodSpec {
			return corev1.PodSpec{
				InitContainers: []corev1.Container{{Name: forge.CrownJobRunFolderContainerName, Resources: corev1.ResourceRequirements{
					Requests: corev1.ResourceList{"cpu": resource.MustParse("10m"), "memory": resource.MustParse("16Mi")},
					Limits:   corev1.ResourceList{"cpu": resource.MustParse("100m"), "memory": resource.MustParse("64Mi")},
				}}},
				Containers: []corev1.Container{{Name: "app", Resources: corev1.ResourceRequirements{Requests: requests, Limits: limits}}},
			}
		}

		BeforeEach(func() {
			jobLimits = apicommon.JobLimits{Resources: map[string]resource.Quantity{
				"cpu": resource.MustParse("8"), "memory": resource.MustParse("32Gi"), gpu: resource.MustParse("1"),
			}}
			spec = podSpec(
				corev1.ResourceList{"cpu": resource.MustParse("4"), "memory": resource.MustParse("16Gi"), gpu: resource.MustParse("1")},
				corev1.ResourceList{"cpu": resource.MustParse("8"), "memory": resource.MustParse("16Gi"), gpu: resource.MustParse("1")})
		})

		It("Should accept a job within the bounds, and exactly at them", func() {
			Expect(forge.CrownJobCheckJobResources(workspaceName, &jobLimits, &spec)).To(Succeed())
			atTheBound := podSpec(
				corev1.ResourceList{"cpu": resource.MustParse("8"), "memory": resource.MustParse("32Gi"), gpu: resource.MustParse("1")},
				corev1.ResourceList{"cpu": resource.MustParse("8"), "memory": resource.MustParse("32Gi"), gpu: resource.MustParse("1")})
			Expect(forge.CrownJobCheckJobResources(workspaceName, &jobLimits, &atTheBound)).To(Succeed())
		})

		It("Should refuse a request above the bound", func() {
			spec = podSpec(corev1.ResourceList{"cpu": resource.MustParse("16")}, corev1.ResourceList{"cpu": resource.MustParse("16")})
			expectCannotStart(forge.CrownJobCheckJobResources(workspaceName, &jobLimits, &spec),
				"The job asks for 16 of cpu, but one job of workspace ws may ask for at most 8.")
		})

		It("Should refuse a limit above the bound, also when the request is within it", func() {
			spec = podSpec(corev1.ResourceList{"cpu": resource.MustParse("4")}, corev1.ResourceList{"cpu": resource.MustParse("9")})
			expectCannotStart(forge.CrownJobCheckJobResources(workspaceName, &jobLimits, &spec),
				"The job asks for 9 of cpu, but one job of workspace ws may ask for at most 8.")
		})

		It("Should refuse a request above the bound when the container sets no limit", func() {
			spec = podSpec(corev1.ResourceList{gpu: resource.MustParse("2")}, nil)
			expectCannotStart(forge.CrownJobCheckJobResources(workspaceName, &jobLimits, &spec),
				"The job asks for 2 of nvidia.com/gpu, but one job of workspace ws may ask for at most 1.")
		})

		It("Should count the request of the pod as Kueue does: an init container larger than the app container", func() {
			jobLimits.Resources = map[string]resource.Quantity{"memory": resource.MustParse("8Mi")}
			spec = podSpec(corev1.ResourceList{"memory": resource.MustParse("4Mi")}, corev1.ResourceList{"memory": resource.MustParse("4Mi")})
			expectCannotStart(forge.CrownJobCheckJobResources(workspaceName, &jobLimits, &spec),
				"The job asks for 16Mi of memory, but one job of workspace ws may ask for at most 8Mi.")
		})

		It("Should not bound a resource that jobLimits does not list, nor anything when it lists none or is absent (nil)", func() {
			spec = podSpec(corev1.ResourceList{"cpu": resource.MustParse("1"), "amd.com/gpu": resource.MustParse("64")}, nil)
			Expect(forge.CrownJobCheckJobResources(workspaceName, &jobLimits, &spec)).To(Succeed())
			huge := podSpec(corev1.ResourceList{"cpu": resource.MustParse("1000")}, corev1.ResourceList{"cpu": resource.MustParse("1000")})
			Expect(forge.CrownJobCheckJobResources(workspaceName, &apicommon.JobLimits{}, &huge)).To(Succeed())
			Expect(forge.CrownJobCheckJobResources(workspaceName, nil, &huge)).To(Succeed())
		})

		It("Should accept a bound of 0 for a job that does not ask for the resource, and refuse one that does", func() {
			jobLimits.Resources[gpu] = resource.MustParse("0")
			expectCannotStart(forge.CrownJobCheckJobResources(workspaceName, &jobLimits, &spec),
				"The job asks for 1 of nvidia.com/gpu, but one job of workspace ws may ask for at most 0.")
			spec = podSpec(corev1.ResourceList{"cpu": resource.MustParse("1")}, corev1.ResourceList{"cpu": resource.MustParse("1")})
			Expect(forge.CrownJobCheckJobResources(workspaceName, &jobLimits, &spec)).To(Succeed())
		})

		It("Should refuse a negative bound, with a message that names the workspace and the resource", func() {
			jobLimits.Resources["memory"] = resource.MustParse("-1Gi")
			expectCannotStart(forge.CrownJobCheckJobResources(workspaceName, &jobLimits, &spec),
				"The job queue of workspace ws sets a negative quantity of memory for one job (-1Gi).")
		})
	})

	Describe("The forge.CrownJobCheckQueueLimits function", func() {
		var limits clv1alpha1.QueueLimits

		BeforeEach(func() {
			limits = clv1alpha1.QueueLimits{Limits: map[string]resource.Quantity{"cpu": resource.MustParse("4"), gpu: resource.MustParse("2")}}
		})

		It("Should accept requests within limits, and memory that limits does not list", func() {
			Expect(forge.CrownJobCheckQueueLimits(workspaceName, &limits, corev1.ResourceList{
				"cpu": resource.MustParse("4"), "memory": resource.MustParse("64Gi"), gpu: resource.MustParse("2"),
			})).To(Succeed())
		})

		It("Should refuse a resource that the queue does not cover", func() {
			expectCannotStart(forge.CrownJobCheckQueueLimits(workspaceName, &limits, corev1.ResourceList{
				"cpu": resource.MustParse("1"), "amd.com/gpu": resource.MustParse("1"),
			}), "The job queue of workspace ws does not allow amd.com/gpu.")
		})

		It("Should refuse a request above limits", func() {
			expectCannotStart(forge.CrownJobCheckQueueLimits(workspaceName, &limits, corev1.ResourceList{
				"cpu": resource.MustParse("1"), gpu: resource.MustParse("3"),
			}), "The job asks for 3 of nvidia.com/gpu, but the job queue of workspace ws allows at most 2 at once: it could never start.")
		})

		It("Should refuse a GPU when limits lists none", func() {
			expectCannotStart(forge.CrownJobCheckQueueLimits(workspaceName, &clv1alpha1.QueueLimits{}, corev1.ResourceList{
				gpu: resource.MustParse("1"),
			}), "The job queue of workspace ws does not allow nvidia.com/gpu.")
		})

		It("Should ignore a zero request, of a resource that the queue covers or not", func() {
			Expect(forge.CrownJobCheckQueueLimits(workspaceName, &limits, corev1.ResourceList{
				"cpu": resource.MustParse("1"), "amd.com/gpu": resource.MustParse("0"), gpu: resource.MustParse("0"),
			})).To(Succeed())
		})

		It("Should still refuse a non-zero request of a resource that the queue does not cover, next to a zero one", func() {
			expectCannotStart(forge.CrownJobCheckQueueLimits(workspaceName, &limits, corev1.ResourceList{
				"amd.com/gpu": resource.MustParse("0"), "example.com/fpga": resource.MustParse("1"),
			}), "The job queue of workspace ws does not allow example.com/fpga.")
		})
	})

	Describe("The runtime class and the GPU count of the requested resources", func() {
		mapping := map[string]string{gpu: "nvidia", "amd.com/gpu": "rocm"}

		It("Should select a runtime class for non-zero requests only", func() {
			Expect(forge.CrownJobRuntimeClass(corev1.ResourceList{
				gpu: resource.MustParse("0"), "amd.com/gpu": resource.MustParse("0"),
			}, mapping)).To(BeEmpty())
			Expect(forge.CrownJobRuntimeClass(corev1.ResourceList{
				gpu: resource.MustParse("0"), "amd.com/gpu": resource.MustParse("1"),
			}, mapping)).To(Equal("rocm"))
		})

		It("Should count the requested GPUs, a zero adding nothing", func() {
			Expect(forge.CrownJobGPUCount(corev1.ResourceList{
				gpu: resource.MustParse("0"), "amd.com/gpu": resource.MustParse("0"),
			})).To(BeZero())
			Expect(forge.CrownJobGPUCount(corev1.ResourceList{
				gpu: resource.MustParse("0"), "amd.com/gpu": resource.MustParse("3"), "cpu": resource.MustParse("2"),
			})).To(Equal(int64(3)))
		})
	})
})
