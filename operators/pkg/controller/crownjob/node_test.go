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
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/controller/crownjob"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
)

var _ = Describe("An admitted job that no node has room for", func() {
	const (
		waitingForNode = "Your job is starting (waiting for a free node)."
		noNodeInTime   = "The job could not start: no node was free in time."
		timeLimit      = "Your job was stopped because it reached its time limit (1h, set-up included)."
	)
	sh := []string{"sh", "-c", "true"}

	BeforeEach(func() { drainEvents() })

	// scheduled returns the PodScheduled condition, as the scheduler writes it.
	scheduled := func(status corev1.ConditionStatus, reason, message string) []corev1.PodCondition {
		return []corev1.PodCondition{{Type: corev1.PodScheduled, Status: status, Reason: reason, Message: message}}
	}
	unschedulable := scheduled(corev1.ConditionFalse, corev1.PodReasonUnschedulable,
		"0/2 nodes are available: 2 Insufficient nvidia.com/gpu. preemption: 0/2 nodes are available: 2 No preemption victims found for incoming pod.")

	Describe("Its status while it waits", func() {
		DescribeTable("Reading the condition PodScheduled of its pod",
			func(conditions []corev1.PodCondition, reason, message string) {
				cj, job := startJob("inst", sh)
				createPod(job, &corev1.PodStatus{Phase: corev1.PodPending, Conditions: conditions})
				Expect(reconcileCrownJob(cj)).To(Equal(ctrl.Result{RequeueAfter: 30 * time.Second}))
				expectPhase(cj, clv1alpha2.CrownJobPhaseStarting, reason, message)
			},
			Entry("no node has room for it", unschedulable, crownjob.ReasonWaitingForNode, waitingForNode),
			Entry("it has a node", scheduled(corev1.ConditionTrue, "", ""), crownjob.ReasonAdmitted, "Your job is starting."),
			Entry("the scheduler has not tried yet", nil, crownjob.ReasonAdmitted, "Your job is starting."),
			Entry("the scheduler failed: not a lack of room", scheduled(corev1.ConditionFalse, corev1.PodReasonSchedulerError, "timeout"),
				crownjob.ReasonAdmitted, "Your job is starting."),
			Entry("another condition with the same reason", []corev1.PodCondition{{Type: corev1.PodReady, Status: corev1.ConditionFalse,
				Reason: corev1.PodReasonUnschedulable}}, crownjob.ReasonAdmitted, "Your job is starting."),
		)

		It("Should start as any other job once a node is free, with one event for each phase", func() {
			cj, job := startJob("inst", sh)
			pod := createPod(job, &corev1.PodStatus{Phase: corev1.PodPending, Conditions: unschedulable})
			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseStarting, crownjob.ReasonWaitingForNode, waitingForNode)
			Expect(crownJobStatus(cj).Deadline).To(BeNil())

			pod.Status.Conditions = scheduled(corev1.ConditionTrue, "", "")
			Expect(k8sClient.Status().Update(ctx, pod)).To(Succeed())
			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseStarting, crownjob.ReasonAdmitted, "Your job is starting.")

			pod.Status.Phase, pod.Status.StartTime = corev1.PodRunning, ptr.To(metav1.Now())
			Expect(k8sClient.Status().Update(ctx, pod)).To(Succeed())
			updateJobStatus(job, func(status *batchv1.JobStatus) {
				status.StartTime, status.Active, status.Ready = ptr.To(metav1.Now()), 1, ptr.To[int32](1)
			})
			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseRunning, crownjob.ReasonRunning, "Your job is running.")
			Expect(drainEvents()).To(Equal([]string{
				"Normal InQueue Your job is waiting in the queue of workspace ws.",
				"Normal WaitingForNode " + waitingForNode,
				"Normal Running Your job is running.",
			}))
		})
	})

	Describe("Its end, when the Job reaches its deadline", func() {
		const deadlineMessage = "Job was active longer than specified deadline"

		// waitForNode returns a job that waits for a node, as its status says, and its pod.
		waitForNode := func() (*clv1alpha2.CrownJob, *batchv1.Job, *corev1.Pod) {
			cj, job := startJob("inst", sh)
			pod := createPod(job, &corev1.PodStatus{Phase: corev1.PodPending, Conditions: unschedulable})
			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseStarting, crownjob.ReasonWaitingForNode, waitingForNode)
			drainEvents()
			return cj, job, pod
		}
		deletePod := func(pod *corev1.Pod) {
			ExpectWithOffset(1, k8sClient.Delete(ctx, pod, client.GracePeriodSeconds(0))).To(Succeed())
		}

		It("Should say that no node was free when the Job has deleted the pod", func() {
			cj, job, pod := waitForNode()
			// The Job controller first deletes the pod, with the condition FailureTarget, and then sets Failed.
			deletePod(pod)
			updateJobStatus(job, func(status *batchv1.JobStatus) {
				status.StartTime = ptr.To(metav1.Now())
				status.Conditions = []batchv1.JobCondition{jobCondition(batchv1.JobFailureTarget, batchv1.JobReasonDeadlineExceeded, deadlineMessage)}
			})
			Expect(reconcileCrownJob(cj)).To(Equal(ctrl.Result{RequeueAfter: 30 * time.Second}))
			expectPhase(cj, clv1alpha2.CrownJobPhaseStarting, crownjob.ReasonWaitingForNode, waitingForNode)
			Expect(drainEvents()).To(BeEmpty())

			failJob(job, batchv1.JobReasonDeadlineExceeded, deadlineMessage)
			Expect(reconcileCrownJob(cj)).To(Equal(ctrl.Result{}))
			expectPhase(cj, clv1alpha2.CrownJobPhaseFailed, crownjob.ReasonCannotStart, noNodeInTime)
			Expect(drainEvents()).To(Equal([]string{"Warning CannotStart " + noNodeInTime}))

			// A terminal phase never changes.
			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseFailed, crownjob.ReasonCannotStart, noNodeInTime)
		})

		It("Should say the same, and nothing about the output, when the pod is still there", func() {
			cj, job, _ := waitForNode()
			failJob(job, batchv1.JobReasonDeadlineExceeded, deadlineMessage)
			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseFailed, crownjob.ReasonCannotStart, noNodeInTime)
			Expect(drainEvents()).To(Equal([]string{"Warning CannotStart " + noNodeInTime}))
		})

		It("Should report the time limit when the pod got a node after the last look", func() {
			cj, job, pod := waitForNode()
			pod.Status.Phase, pod.Status.StartTime = corev1.PodRunning, ptr.To(metav1.Now())
			pod.Status.Conditions = scheduled(corev1.ConditionTrue, "", "")
			Expect(k8sClient.Status().Update(ctx, pod)).To(Succeed())
			failJob(job, batchv1.JobReasonDeadlineExceeded, deadlineMessage)
			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseFailed, crownjob.ReasonTimeLimit, timeLimit+" The output could not be saved.")
		})

		It("Should report the time limit when the pod had got a node, and is gone", func() {
			cj, job, pod := waitForNode()
			pod.Status.Conditions = scheduled(corev1.ConditionTrue, "", "")
			Expect(k8sClient.Status().Update(ctx, pod)).To(Succeed())
			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseStarting, crownjob.ReasonAdmitted, "Your job is starting.")
			deletePod(pod)
			failJob(job, batchv1.JobReasonDeadlineExceeded, deadlineMessage)
			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseFailed, crownjob.ReasonTimeLimit, timeLimit)
		})

		It("Should wait for a node no more when a new pod has one", func() {
			cj, job, pod := waitForNode()
			deletePod(pod)
			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseStarting, crownjob.ReasonWaitingForNode, waitingForNode)
			createPod(job, &corev1.PodStatus{Phase: corev1.PodPending, Conditions: scheduled(corev1.ConditionTrue, "", "")})
			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseStarting, crownjob.ReasonAdmitted, "Your job is starting.")
		})

		It("Should report any other failure as it is", func() {
			cj, job, pod := waitForNode()
			deletePod(pod)
			failJob(job, batchv1.JobReasonBackoffLimitExceeded, "Job has reached the specified backoff limit")
			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseFailed, crownjob.ReasonError, "The job failed: Job has reached the specified backoff limit.")
		})
	})

	Describe("Its time limit, when its pod starts late", func() {
		// The time limit of the jobs of "inst" is 1h, and the deadline of their Job is 10 minutes more.
		const hour, margin = int64(3600), int64(600)

		// startPod admits the Job, unless it is, and starts its pod the given seconds after the admission.
		startPod := func(job *batchv1.Job, delay int64, ready int32) *corev1.Pod {
			updateJobStatus(job, func(status *batchv1.JobStatus) {
				if status.StartTime == nil {
					status.StartTime = ptr.To(metav1.NewTime(time.Now().Add(-3 * time.Hour).Truncate(time.Second)))
				}
				status.Active, status.Ready = 1, ptr.To(ready)
			})
			return createPod(job, &corev1.PodStatus{Phase: corev1.PodPending, Conditions: scheduled(corev1.ConditionTrue, "", ""),
				StartTime: ptr.To(metav1.NewTime(job.Status.StartTime.Add(time.Duration(delay) * time.Second)))})
		}
		jobDeadline := func(job *batchv1.Job) int64 {
			current, err := getJob(job.Name)
			ExpectWithOffset(1, err).ToNot(HaveOccurred())
			return *current.Spec.ActiveDeadlineSeconds
		}

		DescribeTable("Moving the deadline of the Job after that of its pod",
			func(delay int64, ready int32, expected int64) {
				cj, job := startJob("inst", sh)
				Expect(jobDeadline(job)).To(Equal(hour + margin))
				pod := startPod(job, delay, ready)
				reconcileCrownJob(cj)
				Expect(jobDeadline(job)).To(Equal(expected))
				if ready > 0 {
					Expect(crownJobStatus(cj).Deadline.Time).To(BeTemporally("==", pod.Status.StartTime.Add(time.Hour)))
				}

				By("Reconciled again: the Job is not written again")
				before, err := getJob(job.Name)
				Expect(err).ToNot(HaveOccurred())
				reconcileCrownJob(cj)
				after, err := getJob(job.Name)
				Expect(err).ToNot(HaveOccurred())
				Expect(after.ResourceVersion).To(Equal(before.ResourceVersion))
			},
			Entry("a pod that starts at once, running", int64(2), int32(1), hour+margin),
			Entry("within half of the margin, running", margin/2, int32(1), hour+margin),
			Entry("later, running", margin/2+1, int32(1), margin/2+1+hour+margin),
			Entry("two hours later, running", 2*hour, int32(1), 2*hour+hour+margin),
			Entry("two hours later, and not ready yet (e.g., downloading its image)", 2*hour, int32(0), 2*hour+hour+margin),
		)

		It("Should not move it while the pod has not started", func() {
			cj, job := startJob("inst", sh)
			pod := startPod(job, 2*hour, 0)
			pod.Status.StartTime = nil
			Expect(k8sClient.Status().Update(ctx, pod)).To(Succeed())
			reconcileCrownJob(cj)
			Expect(jobDeadline(job)).To(Equal(hour + margin))
		})

		It("Should move it again for a pod that replaces the first one (e.g., after an eviction)", func() {
			cj, job := startJob("inst", sh)
			first := startPod(job, hour, 1)
			reconcileCrownJob(cj)
			Expect(jobDeadline(job)).To(Equal(hour + hour + margin))

			Expect(k8sClient.Delete(ctx, first, client.GracePeriodSeconds(0))).To(Succeed())
			startPod(job, 2*hour, 0)
			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseStarting, crownjob.ReasonAdmitted, "Your job is starting.")
			Expect(jobDeadline(job)).To(Equal(2*hour + hour + margin))
		})

		It("Should try again when the Job cannot be written", func() {
			cj, job := startJob("inst", sh)
			startPod(job, 2*hour, 1)
			reconciler := crownJobReconciler
			reconciler.Client = interceptor.NewClient(fakeWatchClient{k8sClient}, interceptor.Funcs{
				Patch: func(ctx context.Context, c client.WithWatch, obj client.Object, patch client.Patch, opts ...client.PatchOption) error {
					if _, ok := obj.(*batchv1.Job); ok {
						return errors.New("refused by the test")
					}
					return c.Patch(ctx, obj, patch, opts...)
				},
			})
			_, err := reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(cj)})
			Expect(err).To(MatchError(ContainSubstring("refused by the test")))
			Expect(jobDeadline(job)).To(Equal(hour + margin))
			Expect(crownJobStatus(cj).Deadline).To(BeNil())

			reconcileCrownJob(cj)
			Expect(jobDeadline(job)).To(Equal(2*hour + hour + margin))
			Expect(crownJobStatus(cj).Deadline).ToNot(BeNil())
		})

		It("Should have the margin that these specs expect", func() {
			Expect(forge.CrownJobDeadlineMargin).To(Equal(time.Duration(margin) * time.Second))
		})
	})
})
