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
	"slices"
	"sync"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	batchv1 "k8s.io/api/batch/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"

	apicommon "github.com/netgroup-polito/CrownLabs/operators/api/common"
	clv1alpha1 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha1"
	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/controller/crownjob"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
)

// reversedClient lists the CrownJobs in the reverse order.
type reversedClient struct{ client.Client }

func (c reversedClient) List(ctx context.Context, list client.ObjectList, opts ...client.ListOption) error {
	err := c.Client.List(ctx, list, opts...)
	if crownJobs, ok := list.(*clv1alpha2.CrownJobList); ok {
		slices.Reverse(crownJobs.Items)
	}
	return err
}

var _ = Describe("The per-user limits", Ordered, func() {
	q := resource.MustParse
	const (
		wsCPU, wsJobs  = "ws-pu", "ws-pu-n"
		member, other  = "tenant-pu", "tenant-pu-other"
		limitCPU       = "1500m"
		jobCPU, bigCPU = "1", "2"
		smallCPU       = "500m"
	)

	BeforeAll(func() {
		create(workspace(wsCPU, &clv1alpha1.QueueLimits{
			Limits:  map[string]resource.Quantity{"cpu": q("8")},
			PerUser: &clv1alpha1.PerUserLimits{Resources: map[string]resource.Quantity{"cpu": q(limitCPU)}},
		}))
		create(workspace(wsJobs, &clv1alpha1.QueueLimits{
			Limits:  map[string]resource.Quantity{"cpu": q("8")},
			PerUser: &clv1alpha1.PerUserLimits{MaxActiveJobs: ptr.To[int32](1)},
		}))
		for _, ws := range []string{wsCPU, wsJobs} {
			_, err := queueReconciler.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKey{Name: ws}})
			Expect(err).ToNot(HaveOccurred())
		}
		entries := []clv1alpha2.TenantWorkspaceEntry{{Name: wsCPU, Role: clv1alpha2.User}, {Name: wsJobs, Role: clv1alpha2.User}}
		create(tenant(member, entries...))
		create(tenant(other, entries...))
		// The job of a template with resources asks for requests equal to limits: 1 cpu (or 2), with no sidecar counted.
		withCPU := func(cpu string) *clv1alpha2.TemplateJob {
			return &clv1alpha2.TemplateJob{EnvironmentName: envName, Editable: true,
				JobLimits: apicommon.JobLimits{Resources: map[string]resource.Quantity{"cpu": q(cpu)}}}
		}
		createTemplate("tpl-pu", wsCPU, withCPU(jobCPU), 1, 50)
		createTemplate("tpl-pu-big", wsCPU, withCPU(bigCPU), 1, 50)
		createTemplate("tpl-pu-small", wsCPU, withCPU(smallCPU), 1, 50)
		createTemplate("tpl-pu-n", wsJobs, withCPU(jobCPU), 1, 50)
		createInstance(tenantNamespace, "inst-pu", "tpl-pu", member, true)
		// A second instance of the same member: two jobs of two instances do not race on the finalizer of one instance.
		createInstance(tenantNamespace, "inst-pu-2", "tpl-pu", member, true)
		createInstance(tenantNamespace, "inst-pu-big", "tpl-pu-big", member, true)
		createInstance(tenantNamespace, "inst-pu-n", "tpl-pu-n", member, true)
		// The other member's namespace.
		createInstance(otherNamespace, "inst-pu", "tpl-pu", other, true)
	})

	// named creates a CrownJob with the given name, in the given namespace.
	named := func(namespace, name, instanceName string) *clv1alpha2.CrownJob {
		cj := &clv1alpha2.CrownJob{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace},
			Spec:       clv1alpha2.CrownJobSpec{Instance: instanceName, Args: []string{"true"}},
		}
		ExpectWithOffset(1, k8sClient.Create(ctx, cj)).To(Succeed())
		return cj
	}
	hasJob := func(cj *clv1alpha2.CrownJob) bool {
		var job batchv1.Job
		err := k8sClient.Get(ctx, client.ObjectKeyFromObject(cj), &job)
		if err != nil {
			ExpectWithOffset(1, kerrors.IsNotFound(err)).To(BeTrue())
			return false
		}
		return true
	}
	endJob := func(cj *clv1alpha2.CrownJob) {
		var job batchv1.Job
		ExpectWithOffset(1, k8sClient.Get(ctx, client.ObjectKeyFromObject(cj), &job)).To(Succeed())
		failJob(&job, "BackoffLimitExceeded", "Job has reached the specified backoff limit")
	}
	held := func(cj *clv1alpha2.CrownJob, message string) {
		status := crownJobStatus(cj)
		ExpectWithOffset(1, status.Phase).To(Equal(clv1alpha2.CrownJobPhaseWaiting))
		ExpectWithOffset(1, status.Reason).To(Equal(crownjob.ReasonUserLimitReached))
		ExpectWithOffset(1, status.Message).To(Equal(message))
		ExpectWithOffset(1, hasJob(cj)).To(BeFalse(), "a held job has no Job")
	}
	deleteAll := func(cjs ...*clv1alpha2.CrownJob) {
		for _, cj := range cjs {
			var job batchv1.Job
			if err := k8sClient.Get(ctx, client.ObjectKeyFromObject(cj), &job); err == nil {
				ExpectWithOffset(1, k8sClient.Delete(ctx, &job)).To(Succeed())
			}
			ExpectWithOffset(1, client.IgnoreNotFound(k8sClient.Delete(ctx, cj))).To(Succeed())
		}
		drainEvents()
	}
	fullMessage := "Waiting for another job of the same user to end (at most 1500m of cpu at a time)."

	It("Should create the Job of the first job, hold the others without a Job, and release the oldest one when a job ends", func() {
		a, b, c := named(tenantNamespace, "pu-a", "inst-pu"), named(tenantNamespace, "pu-b", "inst-pu"), named(tenantNamespace, "pu-c", "inst-pu")
		DeferCleanup(deleteAll, a, b, c)

		reconcileCrownJob(a)
		Expect(hasJob(a)).To(BeTrue())
		Expect(reconcileCrownJob(b)).To(Equal(ctrl.Result{RequeueAfter: 30 * time.Second}))
		held(b, fullMessage)
		reconcileCrownJob(c)
		held(c, fullMessage)

		// The first job ends: the youngest held job is reconciled first, and stays held behind the oldest one.
		endJob(a)
		reconcileCrownJob(c)
		held(c, "Waiting for job pu-b of the same user, sent before this one.")
		reconcileCrownJob(b)
		Expect(hasJob(b)).To(BeTrue())
		Expect(crownJobStatus(b).Reason).To(Equal(crownjob.ReasonInQueue))
		reconcileCrownJob(c)
		held(c, fullMessage)
	})

	It("Should not hold the job of another member (the control)", func() {
		a, o := named(tenantNamespace, "pu-own", "inst-pu"), named(otherNamespace, "pu-other", "inst-pu")
		DeferCleanup(deleteAll, a, o)
		reconcileCrownJob(a)
		reconcileCrownJob(o)
		Expect(hasJob(a)).To(BeTrue())
		Expect(hasJob(o)).To(BeTrue())
	})

	It("Should hold the jobs above maxActiveJobs, counting the jobs in the queue, and release the next one when a job ends", func() {
		a, b := named(tenantNamespace, "pun-a", "inst-pu-n"), named(tenantNamespace, "pun-b", "inst-pu-n")
		DeferCleanup(deleteAll, a, b)
		reconcileCrownJob(a)
		Expect(hasJob(a)).To(BeTrue())
		reconcileCrownJob(b)
		held(b, "Waiting for another job of the same user to end (at most 1 at a time).")
		endJob(a)
		reconcileCrownJob(b)
		Expect(hasJob(b)).To(BeTrue())
	})

	It("Should refuse a job that the per-user limits never allow alone (CannotStart)", func() {
		big := named(tenantNamespace, "pu-big", "inst-pu-big")
		DeferCleanup(deleteAll, big)
		reconcileCrownJob(big)
		expectPhase(big, clv1alpha2.CrownJobPhaseFailed, crownjob.ReasonCannotStart,
			"The job asks for 2 of cpu, but one member of workspace ws-pu may use at most 1500m of it at once.")
		Expect(hasJob(big)).To(BeFalse())
	})

	It("Should serialize the jobs of one member reconciled at once: one Job, the other held", func() {
		a, b := named(tenantNamespace, "pu-race-a", "inst-pu"), named(tenantNamespace, "pu-race-b", "inst-pu-2")
		DeferCleanup(deleteAll, a, b)
		barrier := &barrierReader{Reader: crownJobReconciler.APIReader, both: make(chan struct{}), timeout: 2 * time.Second,
			held: func(list client.ObjectList) bool { _, jobs := list.(*batchv1.JobList); return jobs }}
		var wg sync.WaitGroup
		for _, cj := range []*clv1alpha2.CrownJob{a, b} {
			wg.Add(1)
			go func(cj *clv1alpha2.CrownJob) {
				defer GinkgoRecover()
				defer wg.Done()
				reconciler := crownJobReconciler
				reconciler.APIReader = barrier
				_, err := reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(cj)})
				Expect(err).ToNot(HaveOccurred())
			}(cj)
		}
		wg.Wait()
		Expect([]bool{hasJob(a), hasJob(b)}).To(ConsistOf(true, false))
		// The one without a Job is held: it did not stop for another reason (e.g., a conflict).
		reasons := []string{crownJobStatus(a).Reason, crownJobStatus(b).Reason}
		Expect(reasons).To(ConsistOf(crownjob.ReasonInQueue, crownjob.ReasonUserLimitReached))
	})

	// atOnce reconciles two CrownJobs at the same time, and returns how many of their first reads of an Instance did not
	// meet the other one: none if they run side by side, one if the second CrownJob waits for the first.
	atOnce := func(timeout time.Duration, a, b *clv1alpha2.CrownJob) int {
		barrier := &barrierReader{Reader: crownJobReconciler.APIReader, both: make(chan struct{}), timeout: timeout,
			heldGet: func(obj client.Object) bool { _, instance := obj.(*clv1alpha2.Instance); return instance }}
		var wg sync.WaitGroup
		for _, cj := range []*clv1alpha2.CrownJob{a, b} {
			wg.Add(1)
			go func(cj *clv1alpha2.CrownJob) {
				defer GinkgoRecover()
				defer wg.Done()
				reconciler := crownJobReconciler
				reconciler.APIReader = barrier
				_, err := reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(cj)})
				Expect(err).ToNot(HaveOccurred())
			}(cj)
		}
		wg.Wait()
		return barrier.timeouts
	}

	It("Should handle the new jobs of one user one at a time: none of them finds the Instance changed by another", func() {
		// The finalizer of a new Instance comes with its first job.
		createInstance(tenantNamespace, "inst-pu-new", "tpl-pu-small", member, true)
		a, b := named(tenantNamespace, "pu-new-a", "inst-pu-new"), named(tenantNamespace, "pu-new-b", "inst-pu-new")
		DeferCleanup(deleteAll, a, b)
		Expect(atOnce(time.Second, a, b)).To(Equal(1))
		for _, cj := range []*clv1alpha2.CrownJob{a, b} {
			Expect(hasJob(cj)).To(BeTrue())
			Expect(crownJobStatus(cj).Reason).To(Equal(crownjob.ReasonInQueue))
		}
	})

	It("Should handle the new jobs of two users side by side (the control)", func() {
		a, o := named(tenantNamespace, "pu-side-a", "inst-pu"), named(otherNamespace, "pu-side-o", "inst-pu")
		DeferCleanup(deleteAll, a, o)
		Expect(atOnce(20*time.Second, a, o)).To(Equal(0))
		Expect(hasJob(a)).To(BeTrue())
		Expect(hasJob(o)).To(BeTrue())
	})

	Describe("The watch on the Jobs of the job queues", func() {
		queued := func(labels map[string]string) *batchv1.Job {
			return &batchv1.Job{ObjectMeta: metav1.ObjectMeta{Name: "j", Namespace: tenantNamespace, Labels: labels}}
		}
		inQueue := map[string]string{"kueue.x-k8s.io/queue-name": forge.CrownJobQueueName(wsCPU)}

		It("Should select the Jobs of a job queue when they are created, end or are deleted, and not on other changes", func() {
			running, ended := queued(inQueue), queued(inQueue)
			ended.Status.Conditions = []batchv1.JobCondition{{Type: batchv1.JobFailed, Status: "True"}}
			Expect(crownjob.MemberJobChanged.Create(event.CreateEvent{Object: running})).To(BeTrue())
			Expect(crownjob.MemberJobChanged.Delete(event.DeleteEvent{Object: running})).To(BeTrue())
			Expect(crownjob.MemberJobChanged.Update(event.UpdateEvent{ObjectOld: running, ObjectNew: ended})).To(BeTrue())
			Expect(crownjob.MemberJobChanged.Update(event.UpdateEvent{ObjectOld: running, ObjectNew: running})).To(BeFalse())
			Expect(crownjob.MemberJobChanged.Create(event.CreateEvent{Object: queued(map[string]string{"kueue.x-k8s.io/queue-name": "other"})})).To(BeFalse())
		})

		It("Should map a Job to the held CrownJobs of its namespace only, the oldest first", func() {
			a, b, c := named(tenantNamespace, "pu-map-a", "inst-pu"), named(tenantNamespace, "pu-map-b", "inst-pu"), named(tenantNamespace, "pu-map-c", "inst-pu")
			DeferCleanup(deleteAll, a, b, c)
			for _, cj := range []*clv1alpha2.CrownJob{a, b, c} {
				reconcileCrownJob(cj)
			}
			held(b, fullMessage)
			held(c, fullMessage)
			// The cache lists the CrownJobs in any order.
			reconciler := crownJobReconciler
			reconciler.Client = reversedClient{Client: crownJobReconciler.Client}
			Expect(crownjob.HeldCrownJobs(&reconciler, ctx, queued(inQueue))).To(Equal([]ctrl.Request{
				{NamespacedName: client.ObjectKeyFromObject(b)}, {NamespacedName: client.ObjectKeyFromObject(c)}}))
		})
	})
})
