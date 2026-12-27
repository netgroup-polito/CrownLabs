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

package crownjob_test

import (
	"fmt"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	kueuev1beta2 "sigs.k8s.io/kueue/apis/kueue/v1beta2"
	kueueconstants "sigs.k8s.io/kueue/pkg/controller/constants"

	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/controller/crownjob"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
)

var crownJobCounter = 0

// newCrownJob creates a CrownJob with a unique name in the tenant namespace.
func newCrownJob(instanceName string, args []string, maxRunTime string) *clv1alpha2.CrownJob {
	crownJobCounter++
	cj := &clv1alpha2.CrownJob{
		ObjectMeta: metav1.ObjectMeta{Name: fmt.Sprintf("cj-%d", crownJobCounter), Namespace: tenantNamespace},
		Spec: clv1alpha2.CrownJobSpec{
			Instance:   instanceName,
			Args:       args,
			MaxRunTime: maxRunTime,
		},
	}
	ExpectWithOffset(1, k8sClient.Create(ctx, cj)).To(Succeed())
	return cj
}

func reconcileCrownJob(cj *clv1alpha2.CrownJob) ctrl.Result {
	result, err := crownJobReconciler.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(cj)})
	ExpectWithOffset(1, err).ToNot(HaveOccurred())
	return result
}

func crownJobStatus(cj *clv1alpha2.CrownJob) clv1alpha2.CrownJobStatus {
	var current clv1alpha2.CrownJob
	ExpectWithOffset(1, k8sClient.Get(ctx, client.ObjectKeyFromObject(cj), &current)).To(Succeed())
	return current.Status
}

func expectPhase(cj *clv1alpha2.CrownJob, phase clv1alpha2.CrownJobPhase, reason, message string) {
	status := crownJobStatus(cj)
	ExpectWithOffset(1, status.Phase).To(Equal(phase))
	ExpectWithOffset(1, status.Reason).To(Equal(reason))
	ExpectWithOffset(1, status.Message).To(Equal(message))
}

func getJob(name string) (*batchv1.Job, error) {
	var job batchv1.Job
	err := k8sClient.Get(ctx, types.NamespacedName{Namespace: tenantNamespace, Name: name}, &job)
	return &job, err
}

// drainEvents returns the events recorded since the last call.
func drainEvents() []string {
	var events []string
	for {
		select {
		case event := <-recorder.Events:
			events = append(events, event)
		default:
			return events
		}
	}
}

// admit simulates Kueue admitting the Job: it un-suspends it.
func admit(job *batchv1.Job) {
	ExpectWithOffset(1, k8sClient.Get(ctx, client.ObjectKeyFromObject(job), job)).To(Succeed())
	job.Spec.Suspend = ptr.To(false)
	ExpectWithOffset(1, k8sClient.Update(ctx, job)).To(Succeed())
}

// updateJobStatus simulates the Job controller (envtest has none).
func updateJobStatus(job *batchv1.Job, mutate func(status *batchv1.JobStatus)) {
	ExpectWithOffset(1, k8sClient.Get(ctx, client.ObjectKeyFromObject(job), job)).To(Succeed())
	mutate(&job.Status)
	ExpectWithOffset(1, k8sClient.Status().Update(ctx, job)).To(Succeed())
}

func jobCondition(conditionType batchv1.JobConditionType, reason, message string) batchv1.JobCondition {
	now := metav1.Now()
	return batchv1.JobCondition{Type: conditionType, Status: corev1.ConditionTrue, Reason: reason, Message: message,
		LastProbeTime: now, LastTransitionTime: now}
}

// failJob sets the status of a failed Job, as the Job controller does (FailureTarget, then Failed). The start time of a Job
// that already has one stays: the API server refuses another one.
func failJob(job *batchv1.Job, reason, message string) {
	updateJobStatus(job, func(status *batchv1.JobStatus) {
		if status.StartTime == nil {
			status.StartTime = ptr.To(metav1.Now())
		}
		status.Failed = 1
		status.Conditions = []batchv1.JobCondition{
			jobCondition(batchv1.JobFailureTarget, reason, message),
			jobCondition(batchv1.JobFailed, reason, message),
		}
	})
}

// createPod simulates the Job controller creating the pod of the Job, and the kubelet writing its status.
func createPod(job *batchv1.Job, status *corev1.PodStatus) *corev1.Pod {
	ExpectWithOffset(1, k8sClient.Get(ctx, client.ObjectKeyFromObject(job), job)).To(Succeed())
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name: job.Name + "-pod", Namespace: job.Namespace,
			Labels: map[string]string{batchv1.ControllerUidLabel: string(job.UID), batchv1.JobNameLabel: job.Name},
		},
		Spec: *job.Spec.Template.Spec.DeepCopy(),
	}
	ExpectWithOffset(1, k8sClient.Create(ctx, pod)).To(Succeed())
	pod.Status = *status
	ExpectWithOffset(1, k8sClient.Status().Update(ctx, pod)).To(Succeed())
	return pod
}

func waiting(name, reason string) corev1.ContainerStatus {
	return corev1.ContainerStatus{Name: name, Image: image, State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: reason}}}
}

func terminated(name string, exitCode int32) corev1.ContainerStatus {
	return corev1.ContainerStatus{Name: name, Image: image, ImageID: "sha256:1",
		State: corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{ExitCode: exitCode}}}
}

func running(name string) corev1.ContainerStatus {
	return corev1.ContainerStatus{Name: name, Image: image, ImageID: "sha256:1", Ready: true, Started: ptr.To(true),
		State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{StartedAt: metav1.Now()}}}
}

// startJob creates a CrownJob, reconciles it until its Job exists, and admits the Job.
func startJob(instanceName string, args []string) (*clv1alpha2.CrownJob, *batchv1.Job) {
	cj := newCrownJob(instanceName, args, "")
	reconcileCrownJob(cj)
	job, err := getJob(cj.Name)
	ExpectWithOffset(1, err).ToNot(HaveOccurred())
	admit(job)
	return cj, job
}

var _ = Describe("The CrownJob controller", func() {
	sh := []string{"sh", "-c", "echo hello > $CROWNLABS_RUN_FOLDER/out.txt"}

	BeforeEach(func() { drainEvents() })

	Describe("Validating a CrownJob before its Job exists", func() {
		type cannotStartCase struct {
			instance   string
			name       string
			args       []string
			maxRunTime string
			message    string
		}

		DescribeTable("Refusing a job that can never start: Failed, CannotStart, an event, and no Job",
			func(c cannotStartCase) {
				crownJobCounter++
				name := c.name
				if name == "" {
					name = fmt.Sprintf("cj-%d", crownJobCounter)
				}
				cj := &clv1alpha2.CrownJob{
					ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: tenantNamespace},
					Spec:       clv1alpha2.CrownJobSpec{Instance: c.instance, Args: c.args, MaxRunTime: c.maxRunTime},
				}
				Expect(k8sClient.Create(ctx, cj)).To(Succeed())

				Expect(reconcileCrownJob(cj)).To(Equal(ctrl.Result{}))
				expectPhase(cj, clv1alpha2.CrownJobPhaseFailed, crownjob.ReasonCannotStart, c.message)
				Expect(crownJobStatus(cj).RunFolder).To(BeEmpty())
				Expect(drainEvents()).To(ConsistOf("Warning CannotStart " + c.message))

				_, err := getJob(cj.Name)
				Expect(kerrors.IsNotFound(err)).To(BeTrue(), "the Job must not exist")
			},
			Entry("1. a name longer than 63 characters", cannotStartCase{
				instance: "inst", args: []string{"true"}, name: strings.Repeat("a", 64),
				message: "The job name is too long: it can have at most 63 characters."}),
			Entry("2. a missing instance", cannotStartCase{
				instance: "ghost", args: []string{"true"},
				message: "The instance ghost does not exist."}),
			Entry("2. an instance that exists only in another namespace (a tenant cannot copy another tenant's disk)", cannotStartCase{
				instance: "inst-elsewhere", args: []string{"true"},
				message: "The instance inst-elsewhere does not exist."}),
			Entry("2. a missing template", cannotStartCase{
				instance: "inst-ghosttpl", args: []string{"true"},
				message: "The template ghost of the instance inst-ghosttpl does not exist."}),
			Entry("2. a template without a job section", cannotStartCase{
				instance: "inst-nojob", args: []string{"true"},
				message: "Jobs cannot be started from the template tpl-nojob."}),
			Entry("3. a template without a workspace", cannotStartCase{
				instance: "inst-nows", args: []string{"true"},
				message: "The template tpl-nows does not belong to a workspace."}),
			Entry("3. a missing workspace", cannotStartCase{
				instance: "inst-ghostws", args: []string{"true"},
				message: "The workspace ghost does not exist."}),
			Entry("3. a workspace whose name is too long for the names of its job queue and of its priority class", cannotStartCase{
				instance: "inst-longws", args: []string{"true"},
				message: "The name of the workspace " + longWorkspace + " is too long for its job queue (crownlabs-" + longWorkspace +
					") and its job priority class (workspace-" + longWorkspace + ")."}),
			Entry("3. a workspace without jobOptions", cannotStartCase{
				instance: "inst-noqueue", args: []string{"true"},
				message: "The workspace ws-noqueue has no job queue."}),
			Entry("4. a missing tenant", cannotStartCase{
				instance: "inst-ghosttenant", args: []string{"true"},
				message: "The tenant ghost does not exist."}),
			Entry("4. a tenant that is only a candidate of the workspace", cannotStartCase{
				instance: "inst-candidate", args: []string{"true"},
				message: "The tenant candidate is not a member of the workspace ws."}),
			Entry("5. args, when the template is not editable and has args", cannotStartCase{
				instance: "inst-fixed", args: []string{"true"}, message: "The arguments of this job are fixed by its template: the job cannot set its own arguments."}),
			Entry("5. args, when the template is not editable and has args []", cannotStartCase{
				instance: "inst-fixed-empty", args: []string{"true"}, message: "The arguments of this job are fixed by its template: the job cannot set its own arguments."}),
			Entry("5. args, when the template is not editable and has no args", cannotStartCase{
				instance: "inst-image", args: []string{"true"}, message: "The arguments of this job are fixed by its template: the job cannot set its own arguments."}),
			Entry("5. empty args ([]), when the template is not editable and has args", cannotStartCase{
				instance: "inst-fixed", args: []string{}, message: "The arguments of this job are fixed by its template: the job cannot set its own arguments."}),
			Entry("5. empty args ([]), when the template is not editable and has args []", cannotStartCase{
				instance: "inst-fixed-empty", args: []string{}, message: "The arguments of this job are fixed by its template: the job cannot set its own arguments."}),
			Entry("5. empty args ([]), when the template is not editable and has no args", cannotStartCase{
				instance: "inst-image", args: []string{}, message: "The arguments of this job are fixed by its template: the job cannot set its own arguments."}),
			Entry("6. a maxRunTime above the template's", cannotStartCase{
				instance: "inst", args: []string{"true"}, maxRunTime: "2h",
				message: "The job asks for a time limit of 2h, but at most 1h is allowed."}),
			Entry("7. a negative quantity in the resources of the template job", cannotStartCase{
				instance: "inst-negative", args: []string{"true"},
				message: "The template tpl-negative sets a negative quantity of nvidia.com/gpu for its jobs (-1)."}),
			Entry("7. 0 of cpu in the resources of the template job", cannotStartCase{
				instance: "inst-zerocpu", args: []string{"true"},
				message: "The template tpl-zerocpu sets 0 of cpu for its jobs: only an extended resource (e.g., nvidia.com/gpu) can be 0."}),
			Entry("7. a request above what one job of the workspace may ask for", cannotStartCase{
				instance: "inst-perjob-over", args: []string{"true"},
				message: "The job asks for 3 of cpu, but one job of workspace ws-perjob may ask for at most 2."}),
			Entry("7. a limit above what one job of the workspace may ask for, with a request within it", cannotStartCase{
				instance: "inst-perjob-limit", args: []string{"true"},
				message: "The job asks for 4 of cpu, but one job of workspace ws-perjob may ask for at most 2."}),
			Entry("7. a negative quantity in the resources of the queue limits of the workspace", cannotStartCase{
				instance: "inst-negbound", args: []string{"true"},
				message: "The job queue of workspace ws-negative sets a negative quantity of cpu for one job (-1)."}),
			Entry("7. a resource the queue does not cover", cannotStartCase{
				instance: "inst-amd", args: []string{"true"},
				message: "The job queue of workspace ws does not allow amd.com/gpu."}),
			Entry("7. a request above limits", cannotStartCase{
				instance: "inst-bigcpu", args: []string{"true"},
				// The whole pod counts, the log helper included (50m): as Kueue counts it.
				message: "The job asks for 8050m of cpu, but the job queue of workspace ws allows at most 4 at once: it could never start."}),
			Entry("7. resources mapped to two different runtime classes", cannotStartCase{
				instance: "inst-conflict", args: []string{"true"},
				message: "The job asks for resources that need different runtimes (fpga, nvidia): it cannot run."}),
		)

		It("Should refuse a job above the default bound of a resource that the jobLimits of its Workspace do not list", func() {
			reconciler := crownJobReconciler
			reconcile := func(cj *clv1alpha2.CrownJob, defaults corev1.ResourceList) {
				reconciler.DefaultMaxResources = defaults
				_, err := reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(cj)})
				ExpectWithOffset(1, err).ToNot(HaveOccurred())
			}
			cj := newCrownJob("inst-gpu", []string{"true"}, "")
			reconcile(cj, corev1.ResourceList{gpu: resource.MustParse("0")})
			expectPhase(cj, clv1alpha2.CrownJobPhaseFailed, crownjob.ReasonCannotStart,
				"The job asks for 1 of nvidia.com/gpu, but one job of workspace ws may ask for at most 0.")

			// Within the default, and above it where the jobLimits of the Workspace list the resource.
			cj = newCrownJob("inst-gpu", []string{"true"}, "")
			reconcile(cj, corev1.ResourceList{gpu: resource.MustParse("1")})
			Expect(crownJobStatus(cj).Phase).To(Equal(clv1alpha2.CrownJobPhaseWaiting))
			cj = newCrownJob("inst-perjob-at", []string{"true"}, "")
			reconcile(cj, corev1.ResourceList{"cpu": resource.MustParse("1")})
			Expect(crownJobStatus(cj).Phase).To(Equal(clv1alpha2.CrownJobPhaseWaiting))
			drainEvents()
		})

		It("Should refuse when a Job with the same name, not owned by the CrownJob, already exists", func() {
			crownJobCounter++
			name := fmt.Sprintf("cj-%d", crownJobCounter)
			Expect(k8sClient.Create(ctx, &batchv1.Job{
				ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: tenantNamespace},
				Spec: batchv1.JobSpec{Suspend: ptr.To(true), Template: corev1.PodTemplateSpec{Spec: corev1.PodSpec{
					RestartPolicy: corev1.RestartPolicyNever, Containers: []corev1.Container{{Name: "c", Image: "busybox"}},
				}}},
			})).To(Succeed())
			cj := &clv1alpha2.CrownJob{
				ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: tenantNamespace},
				Spec:       clv1alpha2.CrownJobSpec{Instance: "inst", Args: []string{"true"}},
			}
			Expect(k8sClient.Create(ctx, cj)).To(Succeed())
			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseFailed, crownjob.ReasonCannotStart,
				fmt.Sprintf("Another job named %s already exists in this namespace.", name))
		})

		// leftoverJob creates a Job with the given name, owner and finalizers, before the CrownJob with that name.
		leftoverJob := func(name string, owner *metav1.OwnerReference, finalizers ...string) *batchv1.Job {
			job := &batchv1.Job{
				ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: tenantNamespace, Finalizers: finalizers},
				Spec: batchv1.JobSpec{Suspend: ptr.To(true), Template: corev1.PodTemplateSpec{Spec: corev1.PodSpec{
					RestartPolicy: corev1.RestartPolicyNever, Containers: []corev1.Container{{Name: "c", Image: "busybox"}},
				}}},
			}
			if owner != nil {
				job.OwnerReferences = []metav1.OwnerReference{*owner}
			}
			ExpectWithOffset(1, k8sClient.Create(ctx, job)).To(Succeed())
			return job
		}
		// nextName returns the name of the next CrownJob that newCrownJob creates.
		nextName := func() string { return fmt.Sprintf("cj-%d", crownJobCounter+1) }
		ownedBy := func(name string) *metav1.OwnerReference {
			return &metav1.OwnerReference{APIVersion: clv1alpha2.GroupVersion.String(), Kind: "CrownJob", Name: name,
				UID: "11111111-2222-3333-4444-555555555555", Controller: ptr.To(true), BlockOwnerDeletion: ptr.To(true)}
		}
		deleteJob := func(job *batchv1.Job) {
			ExpectWithOffset(1, k8sClient.Delete(ctx, job, client.PropagationPolicy(metav1.DeletePropagationBackground))).To(Succeed())
		}
		const nameInUse = "An earlier job with the same name is still being deleted: your job will start after it."

		// expectWaitsFor checks that the CrownJob waits for the given Job, whose name it has, without touching it.
		expectWaitsFor := func(cj *clv1alpha2.CrownJob, leftover *batchv1.Job) {
			for range 2 {
				ExpectWithOffset(1, reconcileCrownJob(cj)).To(Equal(ctrl.Result{RequeueAfter: time.Second}))
				expectPhase(cj, clv1alpha2.CrownJobPhaseWaiting, crownjob.ReasonNameInUse, nameInUse)
				ExpectWithOffset(1, crownJobStatus(cj).RunFolder).To(BeEmpty())
				job, err := getJob(cj.Name)
				ExpectWithOffset(1, err).ToNot(HaveOccurred())
				ExpectWithOffset(1, job.UID).To(Equal(leftover.UID))
			}
		}
		// expectStarts checks that the CrownJob gets its own Job, once the other one is gone.
		expectStarts := func(cj *clv1alpha2.CrownJob) {
			ExpectWithOffset(1, reconcileCrownJob(cj)).To(Equal(ctrl.Result{RequeueAfter: 30 * time.Second}))
			expectPhase(cj, clv1alpha2.CrownJobPhaseWaiting, crownjob.ReasonInQueue, "Your job is waiting in the queue of workspace ws.")
			job, err := getJob(cj.Name)
			ExpectWithOffset(1, err).ToNot(HaveOccurred())
			ExpectWithOffset(1, metav1.GetControllerOf(job).UID).To(Equal(crownJobUID(cj)))
		}

		It("Should wait with NameInUse for the Job of a deleted CrownJob with the same name, then create its own", func() {
			drainEvents()
			leftover := leftoverJob(nextName(), ownedBy(nextName()))
			cj := newCrownJob("inst", sh, "")
			expectWaitsFor(cj, leftover)
			Expect(drainEvents()).To(ConsistOf("Normal NameInUse " + nameInUse))

			By("The garbage collector deletes it")
			deleteJob(leftover)
			expectStarts(cj)
		})

		It("Should wait with NameInUse for a Job that is being deleted, whatever its owner", func() {
			leftover := leftoverJob(nextName(), nil, "test.crownlabs.polito.it/keep")
			deleteJob(leftover)
			cj := newCrownJob("inst", sh, "")
			expectWaitsFor(cj, leftover)

			By("Its finalizer is removed")
			Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(leftover), leftover)).To(Succeed())
			leftover.Finalizers = nil
			Expect(k8sClient.Update(ctx, leftover)).To(Succeed())
			expectStarts(cj)
		})

		DescribeTable("Should refuse a Job with the same name that is not going to disappear",
			func(change func(owner *metav1.OwnerReference)) {
				name := nextName()
				owner := ownedBy(name)
				change(owner)
				leftoverJob(name, owner)
				cj := newCrownJob("inst", sh, "")
				Expect(reconcileCrownJob(cj)).To(Equal(ctrl.Result{}))
				expectPhase(cj, clv1alpha2.CrownJobPhaseFailed, crownjob.ReasonCannotStart,
					fmt.Sprintf("Another job named %s already exists in this namespace.", name))
			},
			Entry("a CrownJob with another name", func(owner *metav1.OwnerReference) { owner.Name = "another" }),
			Entry("another kind with the same name", func(owner *metav1.OwnerReference) { owner.Kind = "CronJob" }),
			Entry("a CrownJob of another API", func(owner *metav1.OwnerReference) { owner.APIVersion = "example.com/v1" }),
			Entry("an owner that is not its controller", func(owner *metav1.OwnerReference) { owner.Controller = nil }),
		)

		It("Should end CannotStart when the instance is gone once the name is free", func() {
			createInstance(tenantNamespace, "inst-name-gone", "tpl", tenantName, true)
			leftover := leftoverJob(nextName(), ownedBy(nextName()))
			cj := newCrownJob("inst-name-gone", sh, "")
			expectWaitsFor(cj, leftover)
			inst, err := getInstance("inst-name-gone")
			Expect(err).ToNot(HaveOccurred())
			Expect(k8sClient.Delete(ctx, inst)).To(Succeed())
			expectWaitsFor(cj, leftover)
			deleteJob(leftover)
			Expect(reconcileCrownJob(cj)).To(Equal(ctrl.Result{}))
			expectPhase(cj, clv1alpha2.CrownJobPhaseFailed, crownjob.ReasonCannotStart, "The instance inst-name-gone does not exist.")
		})

		It("Should never change a CannotStart phase, even once the cause is gone", func() {
			cj := newCrownJob("inst-late-terminal", sh, "")
			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseFailed, crownjob.ReasonCannotStart, "The instance inst-late-terminal does not exist.")

			createInstance(tenantNamespace, "inst-late-terminal", "tpl", tenantName, true)
			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseFailed, crownjob.ReasonCannotStart, "The instance inst-late-terminal does not exist.")
			_, err := getJob(cj.Name)
			Expect(kerrors.IsNotFound(err)).To(BeTrue())
		})

		DescribeTable("Checking the job environment of an existing Template (also one created before the CEL rules)",
			func(env clv1alpha2.Environment, message string) {
				template := &clv1alpha2.Template{ObjectMeta: metav1.ObjectMeta{Name: "tpl-x"}, Spec: clv1alpha2.TemplateSpec{
					EnvironmentList: []clv1alpha2.Environment{env}, Job: &clv1alpha2.TemplateJob{EnvironmentName: envName}}}
				_, err := crownjob.JobEnvironment(template)
				Expect(err).To(MatchError(message))
			},
			Entry("not persistent", clv1alpha2.Environment{Name: envName, EnvironmentType: clv1alpha2.ClassContainer},
				"Jobs need a persistent environment, and the environment work of the template tpl-x is not."),
			Entry("a virtual machine", clv1alpha2.Environment{Name: envName, EnvironmentType: clv1alpha2.ClassVM, Persistent: true},
				"Jobs need an environment of type Container or Standalone, and the environment work of the template tpl-x is of type VirtualMachine."),
			Entry("missing", clv1alpha2.Environment{Name: "other", EnvironmentType: clv1alpha2.ClassContainer, Persistent: true},
				"The template tpl-x has no environment named work."),
		)
	})

	Describe("Waiting for the Deployment of the instance", func() {
		It("Should wait with InstanceNotReady (not terminal), then create the Job once the Deployment appears", func() {
			createInstance(tenantNamespace, "inst-late", "tpl", tenantName, false)
			cj := newCrownJob("inst-late", sh, "")

			Expect(reconcileCrownJob(cj)).To(Equal(ctrl.Result{RequeueAfter: 15 * time.Second}))
			expectPhase(cj, clv1alpha2.CrownJobPhaseWaiting, crownjob.ReasonInstanceNotReady,
				"The instance inst-late is not ready yet: the job will be created when it is.")
			_, err := getJob(cj.Name)
			Expect(kerrors.IsNotFound(err)).To(BeTrue())

			var inst clv1alpha2.Instance
			Expect(k8sClient.Get(ctx, types.NamespacedName{Namespace: tenantNamespace, Name: "inst-late"}, &inst)).To(Succeed())
			createDeployment(&inst, "tpl")

			// The Deployment exists, its disk not yet: still not ready.
			Expect(reconcileCrownJob(cj)).To(Equal(ctrl.Result{RequeueAfter: 15 * time.Second}))
			expectPhase(cj, clv1alpha2.CrownJobPhaseWaiting, crownjob.ReasonInstanceNotReady,
				"The instance inst-late is not ready yet: the job will be created when it is.")
			_, err = getJob(cj.Name)
			Expect(kerrors.IsNotFound(err)).To(BeTrue())
			createDisk(&inst, corev1.ReadWriteMany)

			Expect(reconcileCrownJob(cj)).To(Equal(ctrl.Result{RequeueAfter: 30 * time.Second}))
			expectPhase(cj, clv1alpha2.CrownJobPhaseWaiting, crownjob.ReasonInQueue, "Your job is waiting in the queue of workspace ws.")
			_, err = getJob(cj.Name)
			Expect(err).ToNot(HaveOccurred())
			// Waiting -> Waiting is not a phase change.
			Expect(drainEvents()).To(ConsistOf("Normal InstanceNotReady The instance inst-late is not ready yet: the job will be created when it is."))
		})
	})

	Describe("Writing the run folder whenever the Job exists", func() {
		It("Should write the run folder again when its status write was lost, and the Job exists", func() {
			cj, _ := startJob("inst", sh)
			Expect(crownJobStatus(cj).RunFolder).To(Equal("runs/" + cj.Name))

			By("Clearing status.runFolder through the status subresource, as a lost write would leave it")
			var current clv1alpha2.CrownJob
			Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cj), &current)).To(Succeed())
			original := current.DeepCopy()
			current.Status.RunFolder = ""
			Expect(k8sClient.Status().Patch(ctx, &current, client.MergeFrom(original))).To(Succeed())
			Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cj), &current)).To(Succeed())
			Expect(current.Status.RunFolder).To(BeEmpty())
			cleared := current.ResourceVersion

			reconcileCrownJob(cj)
			Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cj), &current)).To(Succeed())
			Expect(current.Status.RunFolder).To(Equal("runs/"+cj.Name), "written back by the reconcile that finds the Job")
			Expect(current.ResourceVersion).ToNot(Equal(cleared))
		})

		It("Should keep the run folder empty for a job refused before its Job exists", func() {
			cj := newCrownJob("ghost", sh, "")
			Expect(reconcileCrownJob(cj)).To(Equal(ctrl.Result{}))
			expectPhase(cj, clv1alpha2.CrownJobPhaseFailed, crownjob.ReasonCannotStart, "The instance ghost does not exist.")
			Expect(crownJobStatus(cj).RunFolder).To(BeEmpty())
			reconcileCrownJob(cj)
			Expect(crownJobStatus(cj).RunFolder).To(BeEmpty(), "no folder was made: still empty after another reconcile")
			_, err := getJob(cj.Name)
			Expect(kerrors.IsNotFound(err)).To(BeTrue())
		})

		It("Should not write the status again when the run folder is already right", func() {
			cj, _ := startJob("inst", sh)
			reconcileCrownJob(cj) // the admitted Job: the phase settles first
			var current clv1alpha2.CrownJob
			Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cj), &current)).To(Succeed())
			Expect(current.Status.RunFolder).To(Equal("runs/" + cj.Name))
			before := current.ResourceVersion

			reconcileCrownJob(cj)
			Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cj), &current)).To(Succeed())
			Expect(current.ResourceVersion).To(Equal(before), "no status write")
			Expect(current.Status.RunFolder).To(Equal("runs/" + cj.Name))
		})
	})

	Describe("Creating the Job", func() {
		It("Should create the Job and the LocalQueue with the expected fields, and wait in the queue", func() {
			cj := newCrownJob("inst", sh, "30m")
			Expect(reconcileCrownJob(cj)).To(Equal(ctrl.Result{RequeueAfter: 30 * time.Second}))

			status := crownJobStatus(cj)
			Expect(status.Phase).To(Equal(clv1alpha2.CrownJobPhaseWaiting))
			Expect(status.Reason).To(Equal(crownjob.ReasonInQueue))
			Expect(status.Message).To(Equal("Your job is waiting in the queue of workspace ws."))
			Expect(status.RunFolder).To(Equal("runs/" + cj.Name))
			Expect(status.QueuePosition).To(BeNil())
			Expect(drainEvents()).To(ConsistOf("Normal InQueue Your job is waiting in the queue of workspace ws."))

			job, err := getJob(cj.Name)
			Expect(err).ToNot(HaveOccurred())
			Expect(job.Labels).To(HaveKeyWithValue(kueueconstants.QueueLabel, "crownlabs-ws"))
			Expect(job.Labels).To(HaveKeyWithValue(forge.LabelCrownJobKey, cj.Name))
			Expect(job.Labels).To(HaveKeyWithValue(kueueconstants.WorkloadPriorityClassLabel, "workspace-ws"))
			Expect(job.OwnerReferences).To(HaveLen(1))
			Expect(job.OwnerReferences[0].UID).To(Equal(crownJobUID(cj)))
			Expect(ptr.Deref(job.OwnerReferences[0].Controller, false)).To(BeTrue())
			Expect(job.Spec.Suspend).To(Equal(ptr.To(true)))
			Expect(job.Spec.BackoffLimit).To(Equal(ptr.To[int32](0)))
			Expect(job.Spec.ActiveDeadlineSeconds).To(Equal(ptr.To[int64](30*60 + 600)))
			Expect(job.Spec.PodFailurePolicy.Rules).To(HaveLen(2))
			Expect(job.Spec.TTLSecondsAfterFinished).To(Equal(ptr.To[int32](600)))

			pod := job.Spec.Template
			Expect(pod.Spec.ActiveDeadlineSeconds).To(Equal(ptr.To[int64](30 * 60)))
			Expect(pod.Spec.RestartPolicy).To(Equal(corev1.RestartPolicyNever))
			Expect(pod.Labels).To(HaveKeyWithValue("job.crownlabs.polito.it/instance", "inst"))
			Expect(pod.Labels).To(HaveKeyWithValue("job.crownlabs.polito.it/workspace", workspaceName))
			Expect(pod.Labels).ToNot(HaveKey(forge.LabelInstanceKey))
			Expect(pod.Labels).ToNot(HaveKey(kueueconstants.QueueLabel))
			Expect(pod.Spec.Containers).To(HaveLen(1))
			Expect(pod.Spec.Containers[0].Args).To(Equal(sh))
			Expect(pod.Spec.Containers[0].Command).To(BeNil())
			Expect(pod.Spec.Containers[0].WorkingDir).To(BeEmpty())
			Expect(pod.Spec.Containers[0].ReadinessProbe).To(BeNil())
			Expect(pod.Spec.InitContainers).To(HaveLen(2))
			Expect(pod.Spec.InitContainers[0].Command).To(Equal([]string{"mkdir", "-p", "/media/data/runs/" + cj.Name}))
			Expect(pod.Spec.InitContainers[1].Name).To(Equal(forge.CrownJobLogHelperContainerName))
			Expect(pod.Spec.InitContainers[1].RestartPolicy).To(Equal(ptr.To(corev1.ContainerRestartPolicyAlways)))
			Expect(pod.Spec.ServiceAccountName).To(Equal(forge.CrownJobLogReaderName))
			Expect(pod.Spec.RuntimeClassName).To(BeNil())

			localQueue := &kueuev1beta2.LocalQueue{}
			Expect(k8sClient.Get(ctx, types.NamespacedName{Namespace: tenantNamespace, Name: "crownlabs-ws"}, localQueue)).To(Succeed())
			Expect(localQueue.Spec.ClusterQueue).To(BeEquivalentTo("crownlabs-ws"))
			Expect(localQueue.GetOwnerReferences()).To(HaveLen(1))
			Expect(localQueue.GetOwnerReferences()[0].Kind).To(Equal("Workspace"))
			Expect(localQueue.GetOwnerReferences()[0].Name).To(Equal(workspaceName))

			// The Workload kind is not installed in envtest (the read fails with NoMatch): the job stays InQueue, without errors.
			var workloads kueuev1beta2.WorkloadList
			Expect(meta.IsNoMatchError(k8sClient.List(ctx, &workloads, client.InNamespace(tenantNamespace)))).To(BeTrue())
			Expect(reconcileCrownJob(cj)).To(Equal(ctrl.Result{RequeueAfter: 30 * time.Second}))
			expectPhase(cj, clv1alpha2.CrownJobPhaseWaiting, crownjob.ReasonInQueue, "Your job is waiting in the queue of workspace ws.")
		})

		It("Should name the WorkloadPriorityClass of the workspace of the job, which holds its priority", func() {
			cj := newCrownJob("inst-prio", sh, "")
			reconcileCrownJob(cj)
			job, err := getJob(cj.Name)
			Expect(err).ToNot(HaveOccurred())
			Expect(job.Labels).To(HaveKeyWithValue(kueueconstants.WorkloadPriorityClassLabel, "workspace-ws-prio"))
			Expect(job.Labels).To(HaveKeyWithValue(kueueconstants.QueueLabel, "crownlabs-ws-prio"))

			class := &kueuev1beta2.WorkloadPriorityClass{}
			Expect(k8sClient.Get(ctx, types.NamespacedName{Name: job.Labels[kueueconstants.WorkloadPriorityClassLabel]}, class)).To(Succeed())
			Expect(class.Value).To(BeEquivalentTo(500))
		})

		It("Should set the resources of the template job, the GPU count and the runtime class", func() {
			cj := newCrownJob("inst-gpu", sh, "")
			reconcileCrownJob(cj)
			job, err := getJob(cj.Name)
			Expect(err).ToNot(HaveOccurred())
			app := job.Spec.Template.Spec.Containers[0]
			Expect(app.Resources.Requests).To(HaveKeyWithValue(corev1.ResourceName(gpu), resource.MustParse("1")))
			Expect(app.Resources.Limits).To(HaveKeyWithValue(corev1.ResourceName(gpu), resource.MustParse("1")))
			Expect(app.Env).To(ContainElement(corev1.EnvVar{Name: forge.CrownJobEnvGPUs, Value: "1"}))
			Expect(job.Spec.Template.Spec.RuntimeClassName).To(Equal(ptr.To("nvidia")))
		})

		It("Should ignore zero requests of extended resources: the job passes the queue check, and its Job has none", func() {
			// The instance's container requests 0 amd.com/gpu, which the queue does not cover, and 0 nvidia.com/gpu, which
			// is mapped to a runtime class.
			var deployment appsv1.Deployment
			Expect(k8sClient.Get(ctx, forge.NamespacedNameWithSuffix(instance(tenantNamespace, "inst-zerogpu", "", ""), envName), &deployment)).To(Succeed())
			instanceResources := deployment.Spec.Template.Spec.Containers[0].Resources
			for _, list := range []corev1.ResourceList{instanceResources.Requests, instanceResources.Limits} {
				Expect(list).To(HaveKeyWithValue(corev1.ResourceName("amd.com/gpu"), resource.MustParse("0")))
				Expect(list).To(HaveKeyWithValue(corev1.ResourceName(gpu), resource.MustParse("0")))
			}

			cj := newCrownJob("inst-zerogpu", sh, "")
			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseWaiting, crownjob.ReasonInQueue, "Your job is waiting in the queue of workspace ws.")
			job, err := getJob(cj.Name)
			Expect(err).ToNot(HaveOccurred())
			app := job.Spec.Template.Spec.Containers[0]
			for _, list := range []corev1.ResourceList{app.Resources.Requests, app.Resources.Limits} {
				Expect(list).ToNot(HaveKey(corev1.ResourceName("amd.com/gpu")))
				Expect(list).ToNot(HaveKey(corev1.ResourceName(gpu)))
				Expect(list).To(HaveKey(corev1.ResourceCPU))
				Expect(list).To(HaveKey(corev1.ResourceMemory))
			}
			Expect(app.Env).To(ContainElement(corev1.EnvVar{Name: forge.CrownJobEnvGPUs, Value: "0"}))
			Expect(job.Spec.Template.Spec.RuntimeClassName).To(BeNil())
		})

		It("Should replace the cpu and memory of the instance with those of the template job, with requests equal to limits", func() {
			// The control: without job.resources, the Job keeps the request (500m) and the limit (1) of the instance.
			control := newCrownJob("inst", sh, "")
			reconcileCrownJob(control)
			job, err := getJob(control.Name)
			Expect(err).ToNot(HaveOccurred())
			app := job.Spec.Template.Spec.Containers[0]
			Expect(app.Resources.Requests.Cpu().String()).To(Equal("500m"))
			Expect(app.Resources.Limits.Cpu().String()).To(Equal("1"))
			Expect(app.Resources.Requests.Memory().String()).To(Equal("1Gi"))

			cj := newCrownJob("inst-resources", sh, "")
			reconcileCrownJob(cj)
			job, err = getJob(cj.Name)
			Expect(err).ToNot(HaveOccurred())
			app = job.Spec.Template.Spec.Containers[0]
			Expect(app.Resources.Requests).To(Equal(corev1.ResourceList{"cpu": resource.MustParse("2"), "memory": resource.MustParse("3Gi")}))
			Expect(app.Resources.Limits).To(Equal(app.Resources.Requests))
		})

		It("Should accept a job that asks for exactly what one job of its workspace may ask for", func() {
			cj := newCrownJob("inst-perjob-at", sh, "")
			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseWaiting, crownjob.ReasonInQueue, "Your job is waiting in the queue of workspace ws-perjob.")
			job, err := getJob(cj.Name)
			Expect(err).ToNot(HaveOccurred())
			app := job.Spec.Template.Spec.Containers[0]
			Expect(app.Resources.Requests).To(Equal(corev1.ResourceList{"cpu": resource.MustParse("2"), "memory": resource.MustParse("3Gi")}))
			Expect(app.Resources.Limits).To(Equal(app.Resources.Requests))
		})

		// The instance's container has no command, no working directory, and the startupArgs ["--from-the-image"]. A nil
		// expected value means that the job keeps them; []string{} means no args.
		type argsCase struct {
			instance string
			args     []string
			expected []string
		}
		DescribeTable("Choosing the args of the job, from the template and from the args of the CrownJob (absent, [] or a list)",
			func(c argsCase) {
				cj := newCrownJob(c.instance, c.args, "")
				// The args went through the API server: absent and [] must still differ.
				var stored clv1alpha2.CrownJob
				Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(cj), &stored)).To(Succeed())
				if c.args == nil {
					Expect(stored.Spec.Args).To(BeNil())
				} else {
					Expect(stored.Spec.Args).ToNot(BeNil())
					Expect(stored.Spec.Args).To(Equal(c.args))
				}

				reconcileCrownJob(cj)
				expectPhase(cj, clv1alpha2.CrownJobPhaseWaiting, crownjob.ReasonInQueue, "Your job is waiting in the queue of workspace ws.")
				job, err := getJob(cj.Name)
				Expect(err).ToNot(HaveOccurred())
				app := job.Spec.Template.Spec.Containers[0]

				var deployment appsv1.Deployment
				Expect(k8sClient.Get(ctx, types.NamespacedName{Namespace: tenantNamespace, Name: c.instance + "-" + envName}, &deployment)).To(Succeed())
				instanceApp := deployment.Spec.Template.Spec.Containers[0]
				Expect(instanceApp.Args).To(Equal([]string{"--from-the-image"}))
				// The command (the entrypoint of the image) and the working directory are never changed.
				Expect(app.Command).To(Equal(instanceApp.Command))
				Expect(app.WorkingDir).To(Equal(instanceApp.WorkingDir))
				switch {
				case c.expected == nil:
					Expect(app.Args).To(Equal(instanceApp.Args))
				case len(c.expected) == 0:
					// Stored through the API server: the Job has no args, so Kubernetes uses the CMD of the image.
					Expect(app.Args).To(BeEmpty())
				default:
					Expect(app.Args).To(Equal(c.expected))
				}
			},
			Entry("not editable, template args absent, job args absent: the args of the instance", argsCase{instance: "inst-image"}),
			Entry("not editable, template args [], job args absent: no args", argsCase{instance: "inst-fixed-empty", expected: []string{}}),
			Entry("not editable, template args a list, job args absent: the args of the template", argsCase{
				instance: "inst-fixed", expected: []string{"./run.sh"}}),
			Entry("editable, template args absent, job args absent: the args of the instance", argsCase{instance: "inst"}),
			Entry("editable, template args a list, job args absent: the args of the instance (the template is not read)", argsCase{
				instance: "inst-default"}),
			Entry("editable, template args absent, job args []: no args", argsCase{instance: "inst", args: []string{}, expected: []string{}}),
			Entry("editable, template args a list, job args []: no args", argsCase{
				instance: "inst-default", args: []string{}, expected: []string{}}),
			Entry("editable, template args absent, job args a list: the args of the job", argsCase{
				instance: "inst", args: []string{"python", "train.py"}, expected: []string{"python", "train.py"}}),
			Entry("editable, template args a list, job args a list: the args of the job", argsCase{
				instance: "inst-default", args: []string{"python", "train.py"}, expected: []string{"python", "train.py"}}),
		)

		It("Should run a CrownJob whose generated name has 63 characters, with valid names and label values", func() {
			// The API server cuts generateName to 58 characters and appends 5 random ones.
			cj := &clv1alpha2.CrownJob{
				ObjectMeta: metav1.ObjectMeta{GenerateName: strings.Repeat("instance-0123456789-", 4), Namespace: tenantNamespace},
				Spec:       clv1alpha2.CrownJobSpec{Instance: "inst", Args: sh},
			}
			Expect(k8sClient.Create(ctx, cj)).To(Succeed())
			Expect(cj.Name).To(HaveLen(63))

			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseWaiting, crownjob.ReasonInQueue, "Your job is waiting in the queue of workspace ws.")
			Expect(crownJobStatus(cj).RunFolder).To(Equal("runs/" + cj.Name))
			job, err := getJob(cj.Name)
			Expect(err).ToNot(HaveOccurred())
			Expect(job.Labels).To(HaveKeyWithValue(forge.LabelCrownJobKey, cj.Name))
			Expect(job.Spec.Template.Labels).To(HaveKeyWithValue(forge.LabelCrownJobKey, cj.Name))
			Expect(job.Spec.Template.Spec.InitContainers[0].Command).To(Equal([]string{"mkdir", "-p", "/media/data/runs/" + cj.Name}))
		})

		It("Should ignore a CrownJob whose namespace does not have the target label", func() {
			cj := &clv1alpha2.CrownJob{
				ObjectMeta: metav1.ObjectMeta{Name: "untargeted", Namespace: untargetedNamespace},
				Spec:       clv1alpha2.CrownJobSpec{Instance: "inst", Args: []string{"true"}},
			}
			Expect(k8sClient.Create(ctx, cj)).To(Succeed())
			Expect(reconcileCrownJob(cj)).To(Equal(ctrl.Result{}))
			Expect(crownJobStatus(cj)).To(Equal(clv1alpha2.CrownJobStatus{}))
			var job batchv1.Job
			err := k8sClient.Get(ctx, types.NamespacedName{Namespace: untargetedNamespace, Name: "untargeted"}, &job)
			Expect(kerrors.IsNotFound(err)).To(BeTrue())
		})
	})

	Describe("Reading the state of the Job", func() {
		It("Should go through Waiting, Starting (downloading the image), Running and Succeeded, with an event per phase", func() {
			cj, job := startJob("inst", sh)

			Expect(reconcileCrownJob(cj)).To(Equal(ctrl.Result{RequeueAfter: 30 * time.Second}))
			expectPhase(cj, clv1alpha2.CrownJobPhaseStarting, crownjob.ReasonAdmitted, "Your job is starting.")

			pod := createPod(job, &corev1.PodStatus{
				Phase:                 corev1.PodPending,
				Conditions:            []corev1.PodCondition{{Type: corev1.PodReadyToStartContainers, Status: corev1.ConditionTrue}},
				InitContainerStatuses: []corev1.ContainerStatus{waiting(forge.CrownJobRunFolderContainerName, "PodInitializing")},
				ContainerStatuses:     []corev1.ContainerStatus{waiting(envName, "PodInitializing")},
			})
			// Containers waiting to be created are not a download by themselves (P10: the image was already on the node).
			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseStarting, crownjob.ReasonAdmitted, "Your job is starting.")
			createPodEvent(pod, forge.CrownJobRunFolderContainerName, "Pulling", "Pulling image \""+image+"\"", time.Now())
			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseStarting, crownjob.ReasonAdmitted, "Your job is starting (downloading the image).")

			// A failing pull is retried by the kubelet, and may never succeed: it does not read as "downloading".
			pod.Status.InitContainerStatuses = []corev1.ContainerStatus{waiting(forge.CrownJobRunFolderContainerName, "ImagePullBackOff")}
			Expect(k8sClient.Status().Update(ctx, pod)).To(Succeed())
			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseStarting, crownjob.ReasonAdmitted, "Your job is starting (the image cannot be downloaded: retrying).")

			startTime := metav1.NewTime(time.Now().Add(-time.Minute).Truncate(time.Second))
			pod.Status = corev1.PodStatus{
				Phase:      corev1.PodRunning,
				StartTime:  &startTime,
				Conditions: []corev1.PodCondition{{Type: corev1.PodReadyToStartContainers, Status: corev1.ConditionTrue}},
				InitContainerStatuses: []corev1.ContainerStatus{terminated(forge.CrownJobRunFolderContainerName, 0),
					running(forge.CrownJobLogHelperContainerName)},
				ContainerStatuses: []corev1.ContainerStatus{running(envName)},
			}
			Expect(k8sClient.Status().Update(ctx, pod)).To(Succeed())
			// Still starting, until the Job counts the pod as ready.
			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseStarting, crownjob.ReasonAdmitted, "Your job is starting.")

			updateJobStatus(job, func(status *batchv1.JobStatus) {
				status.StartTime = ptr.To(metav1.Now())
				status.Active = 1
				status.Ready = ptr.To[int32](1)
			})
			Expect(reconcileCrownJob(cj)).To(Equal(ctrl.Result{}))
			expectPhase(cj, clv1alpha2.CrownJobPhaseRunning, crownjob.ReasonRunning, "Your job is running.")
			Expect(crownJobStatus(cj).Deadline.Time).To(BeTemporally("==", startTime.Add(time.Hour)))

			// The running pod stops being ready while it is killed (e.g., at its time limit): still Running, not Starting.
			updateJobStatus(job, func(status *batchv1.JobStatus) { status.Ready = ptr.To[int32](0) })
			Expect(reconcileCrownJob(cj)).To(Equal(ctrl.Result{RequeueAfter: 30 * time.Second}))
			expectPhase(cj, clv1alpha2.CrownJobPhaseRunning, crownjob.ReasonRunning, "Your job is running.")
			Expect(crownJobStatus(cj).Deadline.Time).To(BeTemporally("==", startTime.Add(time.Hour)))
			updateJobStatus(job, func(status *batchv1.JobStatus) { status.Ready = ptr.To[int32](1) })
			Expect(reconcileCrownJob(cj)).To(Equal(ctrl.Result{}))

			// The app ends, then the log helper, then the pod: the kubelet makes a pod terminal once all its containers stopped.
			pod.Status.Phase = corev1.PodSucceeded
			pod.Status.InitContainerStatuses = []corev1.ContainerStatus{terminated(forge.CrownJobRunFolderContainerName, 0),
				terminated(forge.CrownJobLogHelperContainerName, 0)}
			pod.Status.ContainerStatuses = []corev1.ContainerStatus{terminated(envName, 0)}
			Expect(k8sClient.Status().Update(ctx, pod)).To(Succeed())
			updateJobStatus(job, func(status *batchv1.JobStatus) {
				status.Active = 0
				status.Ready = ptr.To[int32](0)
				status.Succeeded = 1
				status.CompletionTime = ptr.To(metav1.Now())
				status.Conditions = []batchv1.JobCondition{
					jobCondition(batchv1.JobSuccessCriteriaMet, "CompletionsReached", "Reached expected number of succeeded pods"),
					jobCondition(batchv1.JobComplete, "CompletionsReached", "Reached expected number of succeeded pods"),
				}
			})
			Expect(reconcileCrownJob(cj)).To(Equal(ctrl.Result{}))
			finished := "Your job finished successfully. The output is saved in runs/" + cj.Name + "/log.txt."
			expectPhase(cj, clv1alpha2.CrownJobPhaseSucceeded, crownjob.ReasonCompleted, finished)

			Expect(drainEvents()).To(Equal([]string{
				"Normal InQueue Your job is waiting in the queue of workspace ws.",
				"Normal Admitted Your job is starting.",
				"Normal Running Your job is running.",
				"Normal Completed " + finished,
			}))

			// A terminal phase never changes: not even when the Job disappears.
			Expect(k8sClient.Delete(ctx, job, client.PropagationPolicy(metav1.DeletePropagationBackground))).To(Succeed())
			Expect(reconcileCrownJob(cj)).To(Equal(ctrl.Result{}))
			expectPhase(cj, clv1alpha2.CrownJobPhaseSucceeded, crownjob.ReasonCompleted, finished)
			Expect(drainEvents()).To(BeEmpty())
		})

		It("Should go back to Starting when a new pod replaces the running one (e.g., after an eviction)", func() {
			cj, job := startJob("inst", sh)
			startTime := metav1.NewTime(time.Now().Add(-time.Minute).Truncate(time.Second))
			createPod(job, &corev1.PodStatus{Phase: corev1.PodRunning, StartTime: &startTime,
				InitContainerStatuses: []corev1.ContainerStatus{terminated(forge.CrownJobRunFolderContainerName, 0)},
				ContainerStatuses:     []corev1.ContainerStatus{running(envName)}})
			updateJobStatus(job, func(status *batchv1.JobStatus) {
				status.StartTime = ptr.To(metav1.Now())
				status.Active = 1
				status.Ready = ptr.To[int32](1)
			})
			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseRunning, crownjob.ReasonRunning, "Your job is running.")

			// The replacement pod is created later (the newest pod is the one that matters), and has not started yet.
			time.Sleep(1100 * time.Millisecond)
			replacement := &corev1.Pod{
				ObjectMeta: metav1.ObjectMeta{Name: job.Name + "-replacement", Namespace: job.Namespace,
					Labels: map[string]string{batchv1.ControllerUidLabel: string(job.UID), batchv1.JobNameLabel: job.Name}},
				Spec: *job.Spec.Template.Spec.DeepCopy(),
			}
			Expect(k8sClient.Create(ctx, replacement)).To(Succeed())
			updateJobStatus(job, func(status *batchv1.JobStatus) { status.Ready = ptr.To[int32](0) })

			Expect(reconcileCrownJob(cj)).To(Equal(ctrl.Result{RequeueAfter: 30 * time.Second}))
			expectPhase(cj, clv1alpha2.CrownJobPhaseStarting, crownjob.ReasonAdmitted, "Your job is starting.")
			Expect(crownJobStatus(cj).Deadline).To(BeNil())
		})

		It("Should report the deletion of the Job before it ended", func() {
			cj := newCrownJob("inst", sh, "")
			reconcileCrownJob(cj)
			job, err := getJob(cj.Name)
			Expect(err).ToNot(HaveOccurred())
			// Background propagation, as kubectl does: without a policy, a Job is deleted with "orphan", whose finalizer
			// only the garbage collector (absent in envtest) removes.
			Expect(k8sClient.Delete(ctx, job, client.PropagationPolicy(metav1.DeletePropagationBackground))).To(Succeed())
			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseFailed, crownjob.ReasonError, "The job was deleted before it ended.")
		})

		type failureCase struct {
			jobReason, jobMessage string
			pod                   *corev1.PodStatus
			reason, message       string
		}

		DescribeTable("Mapping a failed Job to a reason and a message",
			func(c failureCase) {
				cj, job := startJob("inst", sh)
				if c.pod != nil {
					createPod(job, c.pod)
				}
				failJob(job, c.jobReason, c.jobMessage)

				Expect(reconcileCrownJob(cj)).To(Equal(ctrl.Result{}))
				message := strings.ReplaceAll(c.message, "<name>", cj.Name)
				expectPhase(cj, clv1alpha2.CrownJobPhaseFailed, c.reason, message)
				Expect(drainEvents()).To(ContainElement("Warning " + c.reason + " " + message))

				// A terminal phase never changes.
				reconcileCrownJob(cj)
				expectPhase(cj, clv1alpha2.CrownJobPhaseFailed, c.reason, message)
			},
			Entry("the Job reached its activeDeadlineSeconds (no pod left)", failureCase{
				jobReason: batchv1.JobReasonDeadlineExceeded, jobMessage: "Job was active longer than specified deadline",
				reason: crownjob.ReasonTimeLimit, message: "Your job was stopped because it reached its time limit (1h, set-up included)."}),
			Entry("the pod reached its activeDeadlineSeconds (its container killed with 137)", failureCase{
				jobReason: batchv1.JobReasonPodFailurePolicy, jobMessage: "Container app for pod x failed with exit code 137 matching FailJob rule at index 1",
				pod: &corev1.PodStatus{Phase: corev1.PodFailed, Reason: "DeadlineExceeded", Message: "Pod was active on the node longer than the specified deadline",
					InitContainerStatuses: []corev1.ContainerStatus{terminated(forge.CrownJobRunFolderContainerName, 0), terminated(forge.CrownJobLogHelperContainerName, 0)},
					ContainerStatuses:     []corev1.ContainerStatus{terminated(envName, 137)}},
				reason: crownjob.ReasonTimeLimit, message: "Your job was stopped because it reached its time limit (1h, set-up included). The output is saved in runs/<name>/log.txt."}),
			Entry("the pod was evicted (its container killed with 137): not an exit code of the job (P2-5)", failureCase{
				jobReason: batchv1.JobReasonPodFailurePolicy, jobMessage: "Container app for pod x failed with exit code 137 matching FailJob rule at index 1",
				pod: &corev1.PodStatus{Phase: corev1.PodFailed, Reason: "Evicted", Message: "The node was low on resource: memory.",
					InitContainerStatuses: []corev1.ContainerStatus{terminated(forge.CrownJobRunFolderContainerName, 0), terminated(forge.CrownJobLogHelperContainerName, 137)},
					ContainerStatuses:     []corev1.ContainerStatus{terminated(envName, 137)}},
				reason: crownjob.ReasonCannotStart, message: "The job could not start: Evicted: The node was low on resource: memory. The output is saved in runs/<name>/log.txt, but its last lines may be missing."}),
			Entry("the pod was rejected by the kubelet", failureCase{
				jobReason: batchv1.JobReasonBackoffLimitExceeded, jobMessage: "Job has reached the specified backoff limit",
				pod: &corev1.PodStatus{Phase: corev1.PodFailed, Reason: "UnexpectedAdmissionError",
					Message: "Allocate failed due to requested number of devices unavailable for nvidia.com/gpu"},
				// No container ran: the log helper has no status, and the output could not be saved.
				reason:  crownjob.ReasonCannotStart,
				message: "The job could not start: UnexpectedAdmissionError: Allocate failed due to requested number of devices unavailable for nvidia.com/gpu. The output could not be saved."}),
			Entry("the app container ended with a non-zero exit code", failureCase{
				jobReason: batchv1.JobReasonPodFailurePolicy, jobMessage: "Container app for pod x failed with exit code 3 matching FailJob rule at index 1",
				pod: &corev1.PodStatus{Phase: corev1.PodFailed,
					InitContainerStatuses: []corev1.ContainerStatus{terminated(forge.CrownJobRunFolderContainerName, 0), terminated(forge.CrownJobLogHelperContainerName, 0)},
					ContainerStatuses:     []corev1.ContainerStatus{terminated(envName, 3)}},
				reason: crownjob.ReasonExitCode, message: "Your job ended with exit code 3. The output is saved in runs/<name>/log.txt."}),
			Entry("the run folder could not be created", failureCase{
				jobReason: batchv1.JobReasonBackoffLimitExceeded, jobMessage: "Job has reached the specified backoff limit",
				// The log helper starts after the run folder: it never ran.
				pod: &corev1.PodStatus{Phase: corev1.PodFailed,
					InitContainerStatuses: []corev1.ContainerStatus{terminated(forge.CrownJobRunFolderContainerName, 1), waiting(forge.CrownJobLogHelperContainerName, "PodInitializing")},
					ContainerStatuses:     []corev1.ContainerStatus{waiting(envName, "PodInitializing")}},
				reason: crownjob.ReasonCannotStart, message: "The folder runs/<name> could not be created on the disk of the instance (exit code 1). The output could not be saved."}),
			Entry("anything else (no pod left)", failureCase{
				jobReason: batchv1.JobReasonBackoffLimitExceeded, jobMessage: "Job has reached the specified backoff limit",
				reason: crownjob.ReasonError, message: "The job failed: Job has reached the specified backoff limit."}),
		)
	})
})

func crownJobUID(cj *clv1alpha2.CrownJob) types.UID {
	var current clv1alpha2.CrownJob
	ExpectWithOffset(1, k8sClient.Get(ctx, client.ObjectKeyFromObject(cj), &current)).To(Succeed())
	return current.UID
}
