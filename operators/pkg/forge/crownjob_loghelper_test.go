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
	"encoding/json"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"

	apicommon "github.com/netgroup-polito/CrownLabs/operators/api/common"
	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
)

var _ = Describe("CrownJob log helper forging (the save-log sidecar)", func() {
	const (
		namespace  = "tenant-student"
		envName    = "app"
		toolsImage = "crownlabs/content-tools"
		imagesTag  = "v0.1.2"
		tokenPath  = "/var/run/secrets/kubernetes.io/serviceaccount"
	)

	var (
		crownJob    clv1alpha2.CrownJob
		podTemplate corev1.PodTemplateSpec
		opts        forge.CrownJobJobOpts
		job         *batchv1.Job
		err         error
	)

	// initContainer returns the named init container of the Job, or nil.
	initContainer := func(name string) *corev1.Container {
		for i := range job.Spec.Template.Spec.InitContainers {
			if job.Spec.Template.Spec.InitContainers[i].Name == name {
				return &job.Spec.Template.Spec.InitContainers[i]
			}
		}
		return nil
	}

	BeforeEach(func() {
		crownJob = clv1alpha2.CrownJob{ObjectMeta: metav1.ObjectMeta{Name: "train-1", Namespace: namespace, UID: "cj-uid"}}
		environment := clv1alpha2.Environment{
			Name: envName, Image: "harbor.example.com/standalone:v1", EnvironmentType: clv1alpha2.ClassStandalone, Persistent: true,
			Resources: clv1alpha2.EnvironmentResources{
				ResourceSpec:          apicommon.ResourceSpec{CPU: 1, Memory: resource.MustParse("1Gi"), Disk: resource.MustParse("2Gi")},
				ReservedCPUPercentage: 50,
			},
		}
		template := clv1alpha2.Template{
			ObjectMeta: metav1.ObjectMeta{Name: "tpl", Namespace: "workspace-ws"},
			Spec:       clv1alpha2.TemplateSpec{WorkspaceRef: clv1alpha2.GenericRef{Name: "ws"}, EnvironmentList: []clv1alpha2.Environment{environment}},
		}
		instance := clv1alpha2.Instance{
			ObjectMeta: metav1.ObjectMeta{Name: "inst", Namespace: namespace},
			Spec:       clv1alpha2.InstanceSpec{Template: clv1alpha2.GenericRef{Name: "tpl", Namespace: "workspace-ws"}, Running: true},
		}
		mountInfos := []corev1.VolumeMount{{Name: "shvol", MountPath: "/mnt/shared", ReadOnly: true}}
		podTemplate = forge.DeploymentSpec(&instance, &template, &environment, mountInfos,
			&forge.ContainerEnvOpts{ImagesTag: "v1", ContentToolsImg: "tools"}).Template
		opts = forge.CrownJobJobOpts{
			Workspace: "ws", EnvironmentName: envName, PodTemplate: &podTemplate,
			Args: []string{"python", "train.py"}, MaxRunTime: time.Hour,
			ContainerEnvOpts: forge.ContainerEnvOpts{ImagesTag: imagesTag, ContentToolsImg: toolsImage},
		}
	})

	JustBeforeEach(func() {
		job, err = forge.CrownJobBatchJob(&crownJob, &opts)
		Expect(err).ToNot(HaveOccurred())
	})

	It("Should add save-log as an init container with restartPolicy Always, right after run-folder", func() {
		initContainers := job.Spec.Template.Spec.InitContainers
		Expect(initContainers).To(HaveLen(2))
		Expect(initContainers[0].Name).To(Equal(forge.CrownJobRunFolderContainerName))
		Expect(initContainers[0].RestartPolicy).To(BeNil(), "run-folder is an ordinary init container")
		Expect(initContainers[1].Name).To(Equal("save-log"))
		Expect(initContainers[1].RestartPolicy).To(Equal(ptr.To(corev1.ContainerRestartPolicyAlways)))
		Expect(job.Spec.Template.Spec.Containers).To(HaveLen(1), "the log helper is not an app container")
	})

	It("Should run the save-log script of the content-tools image, with the tag of the sidecars, as its args", func() {
		helper := initContainer("save-log")
		Expect(helper.Image).To(Equal("crownlabs/content-tools:v0.1.2"))
		Expect(helper.Args).To(Equal([]string{"save-log"}))
		Expect(helper.Command).To(BeNil(), "the entrypoint of the image runs the script")
		Expect(helper.ImagePullPolicy).To(BeEmpty(), "the pull policy is the default, as for the other content-tools containers")
	})

	It("Should be built as the uploader of the content-tools image: the same image, and the script as args", func() {
		uploader := forge.ContentUploaderJobContainer("https://example.com/upload", "file", &opts.ContainerEnvOpts)
		helper := initContainer("save-log")
		Expect(helper.Image).To(Equal(uploader.Image))
		Expect(uploader.Args).To(Equal([]string{"upload"}))
		Expect(helper.SecurityContext).To(Equal(uploader.SecurityContext))
	})

	It("Should set POD_NAME and POD_NAMESPACE from the Downward API, CONTAINER_NAME to the app container and LOG_FILE to the absolute path of log.txt", func() {
		Expect(initContainer("save-log").Env).To(Equal([]corev1.EnvVar{
			{Name: forge.PodNameEnvName, ValueFrom: &corev1.EnvVarSource{FieldRef: &corev1.ObjectFieldSelector{FieldPath: "metadata.name"}}},
			{Name: "POD_NAMESPACE", ValueFrom: &corev1.EnvVarSource{FieldRef: &corev1.ObjectFieldSelector{FieldPath: "metadata.namespace"}}},
			{Name: "CONTAINER_NAME", Value: envName},
			{Name: "LOG_FILE", Value: forge.PersistentDefaultMountPath + "/runs/train-1/log.txt"},
		}))
		Expect(forge.PodNameEnvName).To(Equal("POD_NAME"))
	})

	It("Should request 50m CPU and 64Mi memory, equal to its limits", func() {
		expected := corev1.ResourceList{corev1.ResourceCPU: resource.MustParse("50m"), corev1.ResourceMemory: resource.MustParse("64Mi")}
		resources := initContainer("save-log").Resources
		Expect(resources.Requests).To(HaveLen(2))
		Expect(resources.Limits).To(HaveLen(2))
		for name, quantity := range expected {
			request, limit := resources.Requests[name], resources.Limits[name]
			Expect(request.Cmp(quantity)).To(BeZero(), "request of %s", name)
			Expect(limit.Cmp(quantity)).To(BeZero(), "limit of %s", name)
		}
		cpu, memory := resources.Requests[corev1.ResourceCPU], resources.Requests[corev1.ResourceMemory]
		Expect(cpu.String()).To(Equal("50m"))
		Expect(memory.String()).To(Equal("64Mi"))
		cpuLimit, memoryLimit := resources.Limits[corev1.ResourceCPU], resources.Limits[corev1.ResourceMemory]
		Expect(cpuLimit.String()).To(Equal("50m"))
		Expect(memoryLimit.String()).To(Equal("64Mi"))
	})

	It("Should mount the persistent disk at the path of the app container, and the token read-only", func() {
		app := job.Spec.Template.Spec.Containers[0]
		appDisk := corev1.VolumeMount{}
		for _, mount := range app.VolumeMounts {
			if mount.Name == forge.PersistentVolumeName {
				appDisk = mount
			}
		}
		Expect(appDisk.MountPath).To(Equal(forge.PersistentDefaultMountPath))
		Expect(initContainer("save-log").VolumeMounts).To(Equal([]corev1.VolumeMount{
			{Name: forge.PersistentVolumeName, MountPath: appDisk.MountPath},
			{Name: forge.CrownJobLogTokenVolumeName, MountPath: tokenPath, ReadOnly: true},
		}))
	})

	It("Should use the security context of the pod: no user or group of its own, and no capability", func() {
		helper := initContainer("save-log")
		Expect(helper.SecurityContext).To(Equal(forge.RestrictiveSecurityContext()))
		Expect(helper.SecurityContext.RunAsUser).To(BeNil())
		Expect(helper.SecurityContext.RunAsGroup).To(BeNil())
		Expect(job.Spec.Template.Spec.SecurityContext).To(Equal(forge.PodSecurityContext()))
	})

	It("Should run the pod as the log reader, with no automounted token, and mount the token only in save-log", func() {
		spec := job.Spec.Template.Spec
		Expect(spec.ServiceAccountName).To(Equal("crownjob-log-reader"))
		Expect(spec.DeprecatedServiceAccount).To(BeEmpty())
		Expect(spec.AutomountServiceAccountToken).To(Equal(ptr.To(false)))

		mountedIn := []string{}
		for _, list := range [][]corev1.Container{spec.InitContainers, spec.Containers} {
			for _, c := range list {
				for _, mount := range c.VolumeMounts {
					if mount.Name == forge.CrownJobLogTokenVolumeName || strings.HasPrefix(mount.MountPath, "/var/run/secrets") {
						mountedIn = append(mountedIn, c.Name)
					}
				}
			}
		}
		Expect(mountedIn).To(Equal([]string{"save-log"}))
	})

	It("Should project the token of the ServiceAccount, the CA of the API server and the namespace", func() {
		var volume *corev1.Volume
		for i := range job.Spec.Template.Spec.Volumes {
			if job.Spec.Template.Spec.Volumes[i].Name == forge.CrownJobLogTokenVolumeName {
				volume = &job.Spec.Template.Spec.Volumes[i]
			}
		}
		Expect(volume).ToNot(BeNil())
		Expect(volume.Projected).ToNot(BeNil())
		Expect(volume.Projected.Sources).To(Equal([]corev1.VolumeProjection{
			{ServiceAccountToken: &corev1.ServiceAccountTokenProjection{Path: "token", ExpirationSeconds: ptr.To[int64](3607)}},
			{ConfigMap: &corev1.ConfigMapProjection{
				LocalObjectReference: corev1.LocalObjectReference{Name: "kube-root-ca.crt"},
				Items:                []corev1.KeyToPath{{Key: "ca.crt", Path: "ca.crt"}},
			}},
			{DownwardAPI: &corev1.DownwardAPIProjection{Items: []corev1.DownwardAPIVolumeFile{{
				Path: "namespace", FieldRef: &corev1.ObjectFieldSelector{APIVersion: "v1", FieldPath: "metadata.namespace"},
			}}}},
		}))
		Expect(job.Spec.Template.Spec.Volumes).To(HaveLen(len(podTemplate.Spec.Volumes) + 1))
	})

	It("Should add the requests of the log helper to the effective requests of the pod", func() {
		app := job.Spec.Template.Spec.Containers[0]
		requests := forge.PodEffectiveRequests(&job.Spec.Template.Spec)
		Expect(app.Resources.Requests.Cpu().String()).To(Equal("500m"))
		Expect(app.Resources.Requests.Memory().String()).To(Equal("1Gi"))
		Expect(requests.Cpu().String()).To(Equal("550m"))
		Expect(requests.Memory().String()).To(Equal("1088Mi"))
	})

	It("Should leave the log helper out of the bound of one job: a Template at exactly the bound runs", func() {
		opts.Resources = map[string]resource.Quantity{"cpu": resource.MustParse("2"), "memory": resource.MustParse("4Gi")}
		job, err = forge.CrownJobBatchJob(&crownJob, &opts)
		Expect(err).ToNot(HaveOccurred())
		jobLimits := apicommon.JobLimits{Resources: map[string]resource.Quantity{
			"cpu": resource.MustParse("2"), "memory": resource.MustParse("4Gi"),
		}}
		Expect(forge.CrownJobCheckJobResources("ws", &jobLimits, &job.Spec.Template.Spec)).To(Succeed())
		requests := forge.PodEffectiveRequests(&job.Spec.Template.Spec)
		Expect(requests.Cpu().String()).To(Equal("2050m"), "the whole pod is above the bound, by the log helper")
	})

	Describe("The forge.CrownJobLogFile function", func() {
		It("Should return runs/<name>/log.txt", func() {
			Expect(forge.CrownJobLogFile("train-1")).To(Equal("runs/train-1/log.txt"))
		})
	})

	Describe("The permissions of the log helpers", func() {
		// sent returns what an apply of the given apply configuration sends to the API server, as a map.
		sent := func(applyConfiguration interface{}) map[string]interface{} {
			raw, err := json.Marshal(applyConfiguration)
			ExpectWithOffset(1, err).ToNot(HaveOccurred())
			obj := map[string]interface{}{}
			ExpectWithOffset(1, json.Unmarshal(raw, &obj)).To(Succeed())
			return obj
		}
		metadata := map[string]interface{}{
			"name": "crownjob-log-reader", "namespace": namespace,
			"labels": map[string]interface{}{"crownlabs.polito.it/managed-by": "crownjob"},
		}

		It("Should forge a ServiceAccount with the managed-by label", func() {
			Expect(sent(forge.CrownJobLogReaderServiceAccount(namespace))).To(Equal(map[string]interface{}{
				"apiVersion": "v1", "kind": "ServiceAccount", "metadata": metadata,
			}))
		})

		It("Should forge a Role that can only get and list pods, and get their logs", func() {
			Expect(sent(forge.CrownJobLogReaderRole(namespace))).To(Equal(map[string]interface{}{
				"apiVersion": "rbac.authorization.k8s.io/v1", "kind": "Role", "metadata": metadata,
				"rules": []interface{}{
					map[string]interface{}{"apiGroups": []interface{}{""}, "resources": []interface{}{"pods"}, "verbs": []interface{}{"get", "list"}},
					map[string]interface{}{"apiGroups": []interface{}{""}, "resources": []interface{}{"pods/log"}, "verbs": []interface{}{"get"}},
				},
			}))
		})

		It("Should forge a RoleBinding of that Role to that ServiceAccount", func() {
			Expect(sent(forge.CrownJobLogReaderRoleBinding(namespace))).To(Equal(map[string]interface{}{
				"apiVersion": "rbac.authorization.k8s.io/v1", "kind": "RoleBinding", "metadata": metadata,
				"roleRef": map[string]interface{}{"apiGroup": "rbac.authorization.k8s.io", "kind": "Role", "name": "crownjob-log-reader"},
				"subjects": []interface{}{
					map[string]interface{}{"kind": "ServiceAccount", "name": "crownjob-log-reader", "namespace": namespace},
				},
			}))
		})
	})
})
