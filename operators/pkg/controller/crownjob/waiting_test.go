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
	"errors"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	k8stesting "k8s.io/client-go/testing"
	clocktesting "k8s.io/utils/clock/testing"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	kueuev1beta2 "sigs.k8s.io/kueue/apis/kueue/v1beta2"
	kueuevisibilityv1beta2 "sigs.k8s.io/kueue/apis/visibility/v1beta2"
	kueuefake "sigs.k8s.io/kueue/client-go/clientset/versioned/fake"

	clv1alpha1 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha1"
	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/controller/crownjob"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
)

var _ = Describe("Why a job waits, and its queue position", func() {
	q := resource.MustParse
	cpu := func(value string) map[string]resource.Quantity { return map[string]resource.Quantity{"cpu": q(value)} }
	capacity := corev1.ResourceList{"cpu": q("4")}

	// suspended forges a waiting Job of the given workspace, which is not created, whose container requests the given cpu.
	suspended := func(ws, requested string) *batchv1.Job {
		job := &batchv1.Job{ObjectMeta: metav1.ObjectMeta{Name: "w", Namespace: tenantNamespace, UID: "job-uid",
			Labels: map[string]string{"kueue.x-k8s.io/queue-name": forge.CrownJobQueueName(ws)}}}
		job.Spec.Suspend = ptr.To(true)
		job.Spec.Template.Spec.Containers = []corev1.Container{{Name: "app",
			Resources: corev1.ResourceRequirements{Requests: corev1.ResourceList{"cpu": q(requested)}}}}
		return job
	}
	// reserve writes the reservation of the ClusterQueue of a workspace, as Kueue does in its status.
	reserve := func(ws, used string) {
		var cq kueuev1beta2.ClusterQueue
		ExpectWithOffset(1, k8sClient.Get(ctx, types.NamespacedName{Name: forge.CrownJobQueueName(ws)}, &cq)).To(Succeed())
		cq.Status.FlavorsReservation = []kueuev1beta2.FlavorUsage{{Name: forge.CrownJobResourceFlavor,
			Resources: []kueuev1beta2.ResourceUsage{{Name: corev1.ResourceCPU, Total: q(used)}}}}
		ExpectWithOffset(1, k8sClient.Status().Update(ctx, &cq)).To(Succeed())
	}
	reconcileQueue := func(ws string, jobCapacity corev1.ResourceList, now time.Time) {
		reconciler := queueReconciler
		reconciler.Capacity = jobCapacity
		reconciler.Clock = clocktesting.NewFakePassiveClock(now)
		_, err := reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: types.NamespacedName{Name: ws}})
		ExpectWithOffset(1, err).ToNot(HaveOccurred())
	}
	waiting := func(job *batchv1.Job, ws string, now time.Time) (string, string) {
		reconciler := crownJobReconciler
		reconciler.Clock = clocktesting.NewFakePassiveClock(now)
		return crownjob.WaitingStatus(&reconciler, ctx, job, ws)
	}
	monday := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	cleanUp := func(names ...string) {
		for _, name := range names {
			cq := &kueuev1beta2.ClusterQueue{ObjectMeta: metav1.ObjectMeta{Name: forge.CrownJobQueueName(name)}}
			ExpectWithOffset(1, client.IgnoreNotFound(k8sClient.Delete(ctx, cq))).To(Succeed())
			ws := &clv1alpha1.Workspace{ObjectMeta: metav1.ObjectMeta{Name: name}}
			ExpectWithOffset(1, client.IgnoreNotFound(k8sClient.Delete(ctx, ws))).To(Succeed())
		}
		cohort := &kueuev1beta2.Cohort{ObjectMeta: metav1.ObjectMeta{Name: forge.CrownJobCohortName}}
		ExpectWithOffset(1, client.IgnoreNotFound(k8sClient.Delete(ctx, cohort))).To(Succeed())
	}

	Describe("The waiting reasons, from the state of the queues", func() {
		BeforeEach(func() {
			DeferCleanup(cleanUp, "wait-a", "wait-b")
			// A may borrow all the pool and B's idle reservation; the pool is 4 - 1 - 1 = 2.
			create(workspace("wait-a", &clv1alpha1.QueueLimits{Limits: cpu("4"), Requests: cpu("1")}))
			create(workspace("wait-b", &clv1alpha1.QueueLimits{Limits: cpu("3"), Requests: cpu("1")}))
			reconcileQueue("wait-a", capacity, monday)
			reconcileQueue("wait-b", capacity, monday)
		})

		DescribeTable("Should name the reason and the numbers",
			func(usedA, usedB, requested, reason, message string) {
				reserve("wait-a", usedA)
				reserve("wait-b", usedB)
				gotReason, gotMessage := waiting(suspended("wait-b", requested), "wait-b", monday)
				Expect(gotReason).To(Equal(reason))
				Expect(gotMessage).To(Equal(message))
			},
			Entry("GuaranteeInUse: A borrowed B's reservation", "4", "0", "1", crownjob.ReasonGuaranteeInUse,
				"Other workspaces are using the share reserved for workspace wait-b: your job will start as soon as one of their jobs ends. No job is stopped."),
			Entry("CapacityReached: nothing is free, and B uses its reservation", "3", "1", "1", crownjob.ReasonCapacityReached,
				"All the resources for jobs are in use: your job will start when another job ends."),
			Entry("LargerThanFree", "2", "0", "3", crownjob.ReasonLargerThanFree,
				"Your job needs 3 of cpu at the same time, and only 2 is free now: smaller jobs may start before it."),
			Entry("QuotaReached: B at its limits", "0", "3", "1", crownjob.ReasonQuotaReached,
				"Job enqueued, waiting for a free execution slot."),
			Entry("InQueue: it fits, and waits for its turn", "0", "0", "1", crownjob.ReasonInQueue,
				"Your job is waiting in the queue of workspace wait-b."),
		)
	})

	It("Should read QuotaReached from the quota of a ClusterQueue without a Cohort, which borrows nothing", func() {
		DeferCleanup(cleanUp, "wait-alone")
		create(workspace("wait-alone", &clv1alpha1.QueueLimits{Limits: cpu("2")}))
		reconcileQueue("wait-alone", nil, monday)
		reserve("wait-alone", "2")
		reason, _ := waiting(suspended("wait-alone", "1"), "wait-alone", monday)
		Expect(reason).To(Equal(crownjob.ReasonQuotaReached))
		reserve("wait-alone", "1")
		reason, _ = waiting(suspended("wait-alone", "1"), "wait-alone", monday)
		Expect(reason).To(Equal(crownjob.ReasonInQueue))
	})

	It("Should read WaitingForWindow for a job above the limits in force that a window allows", func() {
		DeferCleanup(cleanUp, "wait-win")
		ws := workspace("wait-win", &clv1alpha1.QueueLimits{Limits: cpu("1")})
		ws.Spec.JobOptions.OverrideWindows = []clv1alpha1.JobWindow{{Days: []clv1alpha1.WeekDay{clv1alpha1.WeekDaySaturday},
			Start: "20:00", End: "24:00", Overrides: clv1alpha1.QueueLimits{Limits: cpu("2")}}}
		create(ws)
		reconcileQueue("wait-win", nil, monday)
		reason, message := waiting(suspended("wait-win", "2"), "wait-win", monday)
		Expect(reason).To(Equal(crownjob.ReasonWaitingForWindow))
		Expect(message).To(Equal("Your job needs 2 of cpu at the same time, which workspace wait-win allows only during a job window: " +
			"it can start from the next one (Sat 20:00 UTC)."))
	})

	It("Should fall back to InQueue when the ClusterQueue cannot be read", func() {
		reason, _ := waiting(suspended("ghost", "1"), "ghost", monday)
		Expect(reason).To(Equal(crownjob.ReasonInQueue))
	})

	Describe("The queue position", func() {
		// visibility returns a fake visibility client whose summary of the waiting Workloads holds the given Workloads,
		// each owned by the Job with the given UID, at the given position (from 0), or the given error.
		visibility := func(err error, owners map[types.UID]int32) *kueuefake.Clientset {
			clientset := kueuefake.NewClientset()
			clientset.PrependReactor("get", "clusterqueues", func(k8stesting.Action) (bool, runtime.Object, error) {
				if err != nil {
					return true, nil, err
				}
				summary := &kueuevisibilityv1beta2.PendingWorkloadsSummary{}
				for uid, position := range owners {
					summary.Items = append(summary.Items, kueuevisibilityv1beta2.PendingWorkload{
						ObjectMeta:             metav1.ObjectMeta{Name: "wl-" + string(uid), OwnerReferences: []metav1.OwnerReference{{UID: uid}}},
						PositionInClusterQueue: position,
					})
				}
				return true, summary, nil
			})
			return clientset
		}

		It("Should show the position of a waiting job from 1, and clear it once the job is admitted", func() {
			cj := newCrownJob("inst", []string{"true"}, "")
			reconcileCrownJob(cj)
			job, err := getJob(cj.Name)
			Expect(err).ToNot(HaveOccurred())

			reconciler := crownJobReconciler
			reconciler.Visibility = visibility(nil, map[types.UID]int32{"other": 0, job.UID: 1}).VisibilityV1beta2()
			_, err = reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(cj)})
			Expect(err).ToNot(HaveOccurred())
			Expect(crownJobStatus(cj).QueuePosition).To(Equal(ptr.To[int32](2)))

			admit(job)
			_, err = reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(cj)})
			Expect(err).ToNot(HaveOccurred())
			Expect(crownJobStatus(cj).Phase).To(Equal(clv1alpha2.CrownJobPhaseStarting))
			Expect(crownJobStatus(cj).QueuePosition).To(BeNil())
			drainEvents()
		})

		It("Should show no position when the job is not among the waiting Workloads, or when they cannot be read", func() {
			cj := newCrownJob("inst", []string{"true"}, "")
			reconcileCrownJob(cj)

			reconciler := crownJobReconciler
			reconciler.Visibility = visibility(nil, map[types.UID]int32{"other": 0}).VisibilityV1beta2()
			_, err := reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(cj)})
			Expect(err).ToNot(HaveOccurred())
			Expect(crownJobStatus(cj).QueuePosition).To(BeNil())

			reconciler.Visibility = visibility(errors.New(`clusterqueues.visibility.kueue.x-k8s.io "crownlabs-ws" is forbidden`), nil).VisibilityV1beta2()
			_, err = reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(cj)})
			Expect(err).ToNot(HaveOccurred(), "a visibility error does not fail the reconcile")
			Expect(crownJobStatus(cj).QueuePosition).To(BeNil())
			Expect(crownJobStatus(cj).Phase).To(Equal(clv1alpha2.CrownJobPhaseWaiting))
			drainEvents()
		})
	})

	It("Should map a change of a job queue to the CrownJobs whose Jobs wait in a job queue", func() {
		cj := newCrownJob("inst", []string{"true"}, "")
		reconcileCrownJob(cj)
		requests := crownjob.WaitingCrownJobs(&crownJobReconciler, ctx, &kueuev1beta2.ClusterQueue{})
		names := []string{}
		for _, request := range requests {
			names = append(names, request.Name)
		}
		Expect(names).To(ContainElement(cj.Name))

		job, err := getJob(cj.Name)
		Expect(err).ToNot(HaveOccurred())
		admit(job)
		requests = crownjob.WaitingCrownJobs(&crownJobReconciler, ctx, &kueuev1beta2.ClusterQueue{})
		names = []string{}
		for _, request := range requests {
			names = append(names, request.Name)
		}
		Expect(names).ToNot(ContainElement(cj.Name))
		drainEvents()
	})
})
