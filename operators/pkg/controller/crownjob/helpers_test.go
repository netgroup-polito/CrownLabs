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
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/watch"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/controller/crownjob"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
)

var _ = Describe("Saving the log of the job pods with the save-log sidecar (P21)", func() {
	sh := []string{"sh", "-c", "seq 1 100"}

	BeforeEach(func() { drainEvents() })

	// createJobPod simulates the Job controller creating a pod of the Job, and the kubelet writing its status: the
	// run folder created, and the given states of the log helper (nil: no status yet) and of the app container.
	createJobPod := func(job *batchv1.Job, name string, helper *corev1.ContainerStatus, app corev1.ContainerStatus) *corev1.Pod {
		ExpectWithOffset(1, k8sClient.Get(ctx, client.ObjectKeyFromObject(job), job)).To(Succeed())
		pod := &corev1.Pod{
			ObjectMeta: metav1.ObjectMeta{
				Name: name, Namespace: job.Namespace,
				Labels: map[string]string{batchv1.ControllerUidLabel: string(job.UID), batchv1.JobNameLabel: job.Name},
			},
			Spec: *job.Spec.Template.Spec.DeepCopy(),
		}
		pod.Spec.NodeName = "node-1"
		ExpectWithOffset(1, k8sClient.Create(ctx, pod)).To(Succeed())
		initStatuses := []corev1.ContainerStatus{terminated(forge.CrownJobRunFolderContainerName, 0)}
		if helper != nil {
			initStatuses = append(initStatuses, *helper)
		}
		pod.Status = corev1.PodStatus{Phase: corev1.PodRunning, StartTime: ptr.To(metav1.Now()),
			InitContainerStatuses: initStatuses, ContainerStatuses: []corev1.ContainerStatus{app}}
		ExpectWithOffset(1, k8sClient.Status().Update(ctx, pod)).To(Succeed())
		return pod
	}

	completeJob := func(job *batchv1.Job) {
		updateJobStatus(job, func(status *batchv1.JobStatus) {
			if status.StartTime == nil {
				status.StartTime = ptr.To(metav1.Now())
			}
			status.Active = 0
			status.Ready = ptr.To[int32](0)
			status.Succeeded = 1
			status.CompletionTime = ptr.To(metav1.Now())
			status.Conditions = []batchv1.JobCondition{
				jobCondition(batchv1.JobSuccessCriteriaMet, "CompletionsReached", "Reached expected number of succeeded pods"),
				jobCondition(batchv1.JobComplete, "CompletionsReached", "Reached expected number of succeeded pods"),
			}
		})
	}

	helperStatus := func(status corev1.ContainerStatus) *corev1.ContainerStatus {
		status.Name = forge.CrownJobLogHelperContainerName
		return &status
	}
	saved := func(cj *clv1alpha2.CrownJob) string {
		return fmt.Sprintf(" The output is saved in runs/%s/log.txt.", cj.Name)
	}
	notSavedEvent := func(cj *clv1alpha2.CrownJob, detail string) string {
		return fmt.Sprintf("Warning LogsNotSaved The output of the job could not be saved completely in runs/%s/log.txt: %s.", cj.Name, detail)
	}

	Describe("Applying the log reader before the Job", func() {
		// reconcileRecording reconciles the CrownJob with a client that records, in order, the kind of every object it
		// creates, patches or applies; failKind, if set, makes the apply or the patch of that kind fail.
		reconcileRecording := func(cj *clv1alpha2.CrownJob, failKind string) ([]string, error) {
			var calls []string
			kindOf := func(c client.WithWatch, obj client.Object) string {
				gvk, err := c.GroupVersionKindFor(obj)
				ExpectWithOffset(2, err).ToNot(HaveOccurred())
				return gvk.Kind
			}
			recording := interceptor.NewClient(fakeWatchClient{k8sClient}, interceptor.Funcs{
				Create: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
					calls = append(calls, "create "+kindOf(c, obj))
					return c.Create(ctx, obj, opts...)
				},
				Patch: func(ctx context.Context, c client.WithWatch, obj client.Object, patch client.Patch, opts ...client.PatchOption) error {
					kind := kindOf(c, obj)
					calls = append(calls, "patch "+kind)
					if kind == failKind {
						return errors.New("refused by the test")
					}
					return c.Patch(ctx, obj, patch, opts...)
				},
				Apply: func(ctx context.Context, c client.WithWatch, obj runtime.ApplyConfiguration, opts ...client.ApplyOption) error {
					kind := *obj.(interface{ GetKind() *string }).GetKind()
					calls = append(calls, "apply "+kind)
					if kind == failKind {
						return errors.New("refused by the test")
					}
					return c.Apply(ctx, obj, opts...)
				},
			})
			reconciler := crownJobReconciler
			reconciler.Client = recording
			_, err := reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(cj)})
			return calls, err
		}

		It("Should apply the ServiceAccount, Role and RoleBinding of the log reader before it creates the Job", func() {
			cj := newCrownJob("inst", sh, "")
			calls, err := reconcileRecording(cj, "")
			Expect(err).ToNot(HaveOccurred())
			Expect(calls).To(ContainElements("apply ServiceAccount", "apply Role", "apply RoleBinding", "create Job"))
			index := map[string]int{}
			for i, call := range calls {
				index[call] = i
			}
			Expect(index["apply ServiceAccount"]).To(BeNumerically("<", index["create Job"]))
			Expect(index["apply Role"]).To(BeNumerically("<", index["create Job"]))
			Expect(index["apply RoleBinding"]).To(BeNumerically("<", index["create Job"]))

			var sa corev1.ServiceAccount
			Expect(k8sClient.Get(ctx, types.NamespacedName{Namespace: tenantNamespace, Name: forge.CrownJobLogReaderName}, &sa)).To(Succeed())
			Expect(sa.Labels).To(HaveKeyWithValue("crownlabs.polito.it/managed-by", "crownjob"))
			var role rbacv1.Role
			Expect(k8sClient.Get(ctx, types.NamespacedName{Namespace: tenantNamespace, Name: forge.CrownJobLogReaderName}, &role)).To(Succeed())
			Expect(role.Rules).To(Equal([]rbacv1.PolicyRule{
				{APIGroups: []string{""}, Resources: []string{"pods"}, Verbs: []string{"get", "list"}},
				{APIGroups: []string{""}, Resources: []string{"pods/log"}, Verbs: []string{"get"}},
			}))
			var rb rbacv1.RoleBinding
			Expect(k8sClient.Get(ctx, types.NamespacedName{Namespace: tenantNamespace, Name: forge.CrownJobLogReaderName}, &rb)).To(Succeed())
			Expect(rb.RoleRef).To(Equal(rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "Role", Name: forge.CrownJobLogReaderName}))
			Expect(rb.Subjects).To(Equal([]rbacv1.Subject{{Kind: rbacv1.ServiceAccountKind, Name: forge.CrownJobLogReaderName, Namespace: tenantNamespace}}))

			job, err := getJob(cj.Name)
			Expect(err).ToNot(HaveOccurred())
			Expect(job.Spec.Template.Spec.ServiceAccountName).To(Equal(forge.CrownJobLogReaderName))
			Expect(job.Spec.Template.Spec.InitContainers[1].Name).To(Equal(forge.CrownJobLogHelperContainerName))
			Expect(job.Spec.Template.Spec.InitContainers[1].Image).To(Equal(contentToolsImg + ":" + sidecarsTag))
			Expect(job.Spec.Template.Spec.InitContainers[1].Args).To(Equal([]string{"save-log"}))
		})

		It("Should create no Job while the ServiceAccount cannot be applied, and create it once it can", func() {
			cj := newCrownJob("inst", sh, "")
			calls, err := reconcileRecording(cj, "ServiceAccount")
			Expect(err).To(MatchError(ContainSubstring("refused by the test")))
			Expect(calls).ToNot(ContainElement("create Job"))
			_, err = getJob(cj.Name)
			Expect(kerrors.IsNotFound(err)).To(BeTrue())
			Expect(crownJobStatus(cj).RunFolder).To(BeEmpty())

			reconcileCrownJob(cj)
			_, err = getJob(cj.Name)
			Expect(err).ToNot(HaveOccurred())
			Expect(crownJobStatus(cj).Phase).To(Equal(clv1alpha2.CrownJobPhaseWaiting))
		})
	})

	Describe("The sentence about the log, read from save-log when the Job ends", func() {
		It("Should say that the output is saved when save-log ended with exit code 0, with no LogsNotSaved event", func() {
			cj, job := startJob("inst", sh)
			createJobPod(job, job.Name+"-a", helperStatus(terminated("", 0)), terminated(envName, 0))
			completeJob(job)
			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseSucceeded, crownjob.ReasonCompleted, "Your job finished successfully."+saved(cj))
			Expect(drainEvents()).To(ConsistOf("Normal InQueue Your job is waiting in the queue of workspace ws.",
				"Normal Completed Your job finished successfully."+saved(cj)))

			By("Reconciled again, also once the pod and the Job are gone: unchanged, with no event")
			pods := &corev1.PodList{}
			Expect(k8sClient.List(ctx, pods, client.InNamespace(tenantNamespace), client.MatchingLabels{batchv1.JobNameLabel: job.Name})).To(Succeed())
			for i := range pods.Items {
				Expect(k8sClient.Delete(ctx, &pods.Items[i], client.GracePeriodSeconds(0))).To(Succeed())
			}
			Expect(k8sClient.Delete(ctx, job, client.PropagationPolicy(metav1.DeletePropagationBackground))).To(Succeed())
			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseSucceeded, crownjob.ReasonCompleted, "Your job finished successfully."+saved(cj))
			Expect(drainEvents()).To(BeEmpty())
		})

		It("Should say that the output could not be saved, with a LogsNotSaved event, when save-log ended with exit code 1", func() {
			cj, job := startJob("inst", sh)
			createJobPod(job, job.Name+"-a", helperStatus(terminated("", 1)), terminated(envName, 3))
			failJob(job, "PodFailurePolicy", "Container "+envName+" for pod tenant-student/x failed with exit code 3 matching FailJob rule at index 1")
			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseFailed, crownjob.ReasonExitCode, "Your job ended with exit code 3. The output could not be saved.")
			Expect(drainEvents()).To(ConsistOf("Normal InQueue Your job is waiting in the queue of workspace ws.",
				notSavedEvent(cj, "the container save-log ended with exit code 1"),
				"Warning ExitCode Your job ended with exit code 3. The output could not be saved."))

			By("Reconciled again: the sentence is not appended twice, and no event is recorded again")
			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseFailed, crownjob.ReasonExitCode, "Your job ended with exit code 3. The output could not be saved.")
			Expect(drainEvents()).To(BeEmpty())
		})

		It("Should add no sentence, and no event, when the pod can no longer be read", func() {
			cj, job := startJob("inst", sh)
			completeJob(job)
			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseSucceeded, crownjob.ReasonCompleted, "Your job finished successfully.")
			Expect(drainEvents()).To(ConsistOf("Normal InQueue Your job is waiting in the queue of workspace ws.",
				"Normal Completed Your job finished successfully."))
		})

		// A helper that was stopped has saved what it had read: the last lines may be missing, not the whole output.
		const cut, lost = " The output is saved in runs/<name>/log.txt, but its last lines may be missing.", " The output could not be saved."
		DescribeTable("Should say what is missing when save-log did not end with exit code 0",
			func(helper *corev1.ContainerStatus, sentence, detail string) {
				cj, job := startJob("inst", sh)
				createJobPod(job, job.Name+"-a", helper, terminated(envName, 0))
				completeJob(job)
				reconcileCrownJob(cj)
				expectPhase(cj, clv1alpha2.CrownJobPhaseSucceeded, crownjob.ReasonCompleted,
					"Your job finished successfully."+strings.ReplaceAll(sentence, "<name>", cj.Name))
				Expect(drainEvents()).To(ContainElement(notSavedEvent(cj, detail)))
			},
			Entry("killed (137)", helperStatus(terminated("", 137)), cut, "the container save-log ended with exit code 137"),
			Entry("still running", helperStatus(running("")), cut, "the container save-log had not ended"),
			Entry("not started (128)", helperStatus(terminated("", 128)), lost, "the container save-log ended with exit code 128"),
			Entry("waiting", helperStatus(waiting("", "ContainerCreating")), lost, "the container save-log did not run"),
			Entry("no status", nil, lost, "the container save-log did not run"),
		)

		It("Should read save-log of the pod that ran last: a replacement pod decides", func() {
			cj, job := startJob("inst", sh)
			first := createJobPod(job, job.Name+"-a", helperStatus(terminated("", 137)), terminated(envName, 137))
			first.Status.Phase = corev1.PodFailed
			Expect(k8sClient.Status().Update(ctx, first)).To(Succeed())
			// The replacement is created later (the newest pod by creation time decides).
			time.Sleep(1100 * time.Millisecond)
			createJobPod(job, job.Name+"-b", helperStatus(terminated("", 0)), terminated(envName, 0))
			completeJob(job)
			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseSucceeded, crownjob.ReasonCompleted, "Your job finished successfully."+saved(cj))
			Expect(drainEvents()).ToNot(ContainElement(ContainSubstring("LogsNotSaved")))
		})

		It("Should add no sentence to a job deleted before it ended (its pods can no longer be read)", func() {
			cj, job := startJob("inst", sh)
			createJobPod(job, job.Name+"-a", helperStatus(running("")), running(envName))
			updateJobStatus(job, func(status *batchv1.JobStatus) {
				status.StartTime = ptr.To(metav1.Now())
				status.Active = 1
				status.Ready = ptr.To[int32](1)
			})
			reconcileCrownJob(cj)
			Expect(crownJobStatus(cj).Phase).To(Equal(clv1alpha2.CrownJobPhaseRunning))
			Expect(k8sClient.Delete(ctx, job, client.PropagationPolicy(metav1.DeletePropagationBackground))).To(Succeed())
			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseFailed, crownjob.ReasonError, "The job was deleted before it ended.")
			Expect(drainEvents()).ToNot(ContainElement(ContainSubstring("LogsNotSaved")))
		})

		It("Should keep the terminal phase, message and log sentence once the Job and its pod are gone after their TTL", func() {
			cj, job := startJob("inst", sh)
			pod := createJobPod(job, job.Name+"-a", helperStatus(terminated("", 0)), terminated(envName, 0))
			completeJob(job)
			reconcileCrownJob(cj)
			message := "Your job finished successfully." + saved(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseSucceeded, crownjob.ReasonCompleted, message)
			drainEvents()

			By("The TTL controller deletes the Job with foreground propagation: first the Job is only marked")
			Expect(k8sClient.Delete(ctx, job, client.PropagationPolicy(metav1.DeletePropagationForeground))).To(Succeed())
			marked, err := getJob(cj.Name)
			Expect(err).ToNot(HaveOccurred())
			Expect(marked.DeletionTimestamp).ToNot(BeNil())
			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseSucceeded, crownjob.ReasonCompleted, message)

			By("The pod goes, then the Job (envtest has no garbage collector)")
			Expect(k8sClient.Delete(ctx, pod, client.GracePeriodSeconds(0))).To(Succeed())
			marked.Finalizers = nil
			Expect(k8sClient.Update(ctx, marked)).To(Succeed())
			Eventually(func() bool { _, err := getJob(cj.Name); return kerrors.IsNotFound(err) }).Should(BeTrue())

			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseSucceeded, crownjob.ReasonCompleted, message)
			Expect(crownJobStatus(cj).RunFolder).To(Equal("runs/" + cj.Name))
			Expect(drainEvents()).To(BeEmpty())
			_, err = getJob(cj.Name)
			Expect(kerrors.IsNotFound(err)).To(BeTrue(), "the Job is never created again")
		})
	})
})

// fakeWatchClient lets interceptor.NewClient wrap a client without watch: the reconciler never watches.
type fakeWatchClient struct {
	client.Client
}

// Watch is never called by the reconciler.
func (fakeWatchClient) Watch(context.Context, client.ObjectList, ...client.ListOption) (watch.Interface, error) {
	return nil, errors.New("watch is not supported")
}
