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

var _ = Describe("The per-user limits", Ordered, func() {
	q := resource.MustParse
	const (
		wsCPU, wsJobs  = "ws-pu", "ws-pu-n"
		member, other  = "tenant-pu", "tenant-pu-other"
		limitCPU       = "1"
		jobCPU, bigCPU = "1", "2"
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
	fullMessage := "In workspace ws-pu you already have 1 of cpu in the queue or running, and your own limit is 1: " +
		"your job will join the queue when one of your jobs ends."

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
		held(c, "Your job pu-b, sent before this one, is waiting for your own limit in workspace ws-pu: this job will join the queue after it.")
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
		held(b, "In workspace ws-pu-n you already have as many jobs in the queue or running as your own limit allows (1): "+
			"your job will join the queue when one of them ends.")
		endJob(a)
		reconcileCrownJob(b)
		Expect(hasJob(b)).To(BeTrue())
	})

	It("Should refuse a job that the per-user limits never allow alone (CannotStart)", func() {
		big := named(tenantNamespace, "pu-big", "inst-pu-big")
		DeferCleanup(deleteAll, big)
		reconcileCrownJob(big)
		expectPhase(big, clv1alpha2.CrownJobPhaseFailed, crownjob.ReasonCannotStart,
			"The job asks for 2 of cpu, but one member of workspace ws-pu may use at most 1 of it at once.")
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

		It("Should map a Job to the held CrownJobs of its namespace only", func() {
			a, b := named(tenantNamespace, "pu-map-a", "inst-pu"), named(tenantNamespace, "pu-map-b", "inst-pu")
			DeferCleanup(deleteAll, a, b)
			reconcileCrownJob(a)
			reconcileCrownJob(b)
			held(b, fullMessage)
			requests := crownjob.HeldCrownJobs(&crownJobReconciler, ctx, queued(inQueue))
			Expect(requests).To(HaveLen(1))
			Expect(requests[0].Name).To(Equal("pu-map-b"))
		})
	})
})
