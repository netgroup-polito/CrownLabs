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
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	clocktesting "k8s.io/utils/clock/testing"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	kueuev1beta2 "sigs.k8s.io/kueue/apis/kueue/v1beta2"

	apicommon "github.com/netgroup-polito/CrownLabs/operators/api/common"
	clv1alpha1 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha1"
	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/controller/crownjob"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
)

var _ = Describe("The override windows", func() {
	q := resource.MustParse
	cpu := func(value string) map[string]resource.Quantity { return map[string]resource.Quantity{"cpu": q(value)} }
	// Monday 14 December 2026, 10:00 UTC; the window covers Saturday 19 December, 20:00-24:00 UTC.
	monday := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	saturdayStart := time.Date(2026, 12, 19, 20, 0, 0, 0, time.UTC)
	sundayMidnight := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	saturday := clv1alpha1.WeekDaySaturday

	windowed := func(name string, defaults, overrides clv1alpha1.QueueLimits) *clv1alpha1.Workspace {
		ws := workspace(name, &defaults)
		ws.Spec.JobOptions.OverrideWindows = []clv1alpha1.JobWindow{{Days: []clv1alpha1.WeekDay{saturday}, Start: "20:00", End: "24:00", Overrides: overrides}}
		return ws
	}

	reconcileAt := func(name string, now time.Time, capacity corev1.ResourceList) ctrl.Result {
		reconciler := queueReconciler
		reconciler.Clock = clocktesting.NewFakePassiveClock(now)
		reconciler.Capacity = capacity
		result, err := reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: types.NamespacedName{Name: name}})
		ExpectWithOffset(1, err).ToNot(HaveOccurred())
		return result
	}

	queueQuotas := func(name string) string {
		var cq kueuev1beta2.ClusterQueue
		if err := k8sClient.Get(ctx, types.NamespacedName{Name: forge.CrownJobQueueName(name)}, &cq); err != nil {
			ExpectWithOffset(1, kerrors.IsNotFound(err)).To(BeTrue())
			return "absent"
		}
		return forge.FormatKueueQuotas(forge.KueueQuotasOf(cq.Spec.ResourceGroups))
	}

	queueReady := func(name string) *metav1.Condition {
		var ws clv1alpha1.Workspace
		ExpectWithOffset(1, k8sClient.Get(ctx, types.NamespacedName{Name: name}, &ws)).To(Succeed())
		return meta.FindStatusCondition(ws.Status.Conditions, clv1alpha1.WorkspaceConditionQueueReady)
	}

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

	Describe("The job queue", func() {
		It("Should apply the limits in force, and come back right after the next start or end of a window", func() {
			DeferCleanup(cleanUp, "win-q")
			create(windowed("win-q", clv1alpha1.QueueLimits{Limits: cpu("1")}, clv1alpha1.QueueLimits{Limits: cpu("2")}))

			result := reconcileAt("win-q", monday, nil)
			Expect(queueQuotas("win-q")).To(Equal("cpu=1/- memory=100Ti/-"))
			Expect(result.RequeueAfter).To(Equal(saturdayStart.Sub(monday) + time.Second))

			result = reconcileAt("win-q", saturdayStart.Add(time.Second), nil)
			Expect(queueQuotas("win-q")).To(Equal("cpu=2/- memory=100Ti/-"))
			Expect(result.RequeueAfter).To(Equal(sundayMidnight.Sub(saturdayStart)))

			result = reconcileAt("win-q", sundayMidnight.Add(time.Second), nil)
			Expect(queueQuotas("win-q")).To(Equal("cpu=1/- memory=100Ti/-"))
			// The next start: Saturday 26 December, 20:00 (6 days and 20 hours, minus the second already gone, plus the margin).
			Expect(result.RequeueAfter).To(Equal(6*24*time.Hour + 20*time.Hour))
		})

		It("Should not requeue a job queue without windows", func() {
			DeferCleanup(cleanUp, "win-none")
			create(workspace("win-none", &clv1alpha1.QueueLimits{Limits: cpu("1")}))
			Expect(reconcileAt("win-none", monday, nil)).To(Equal(ctrl.Result{}))
		})

		It("Should keep the queue as it is when a window grows its requests beyond the free capacity (WindowDoesNotFit), and apply the defaults again at its end", func() {
			DeferCleanup(cleanUp, "win-a", "win-b")
			capacity := corev1.ResourceList{"cpu": q("4")}
			create(workspace("win-a", &clv1alpha1.QueueLimits{Limits: cpu("4"), Requests: cpu("3")}))
			create(windowed("win-b", clv1alpha1.QueueLimits{Limits: cpu("4"), Requests: cpu("1")}, clv1alpha1.QueueLimits{Requests: cpu("2")}))
			reconcileAt("win-a", monday, capacity)
			reconcileAt("win-b", monday, capacity)
			Expect(queueQuotas("win-b")).To(Equal("cpu=1/+3 memory=100Ti/+0"))

			reconcileAt("win-b", saturdayStart.Add(time.Second), capacity)
			Expect(queueQuotas("win-b")).To(Equal("cpu=1/+3 memory=100Ti/+0"))
			condition := queueReady("win-b")
			Expect(condition.Status).To(Equal(metav1.ConditionFalse))
			Expect(condition.Reason).To(Equal(crownjob.QueueReasonWindowDoesNotFit))
			Expect(condition.Message).To(Equal("The job queue requests 2 of cpu during overrideWindows[0] (Sat 20:00-24:00 UTC), " +
				"but only 1 of the job capacity (4) is not requested by the other job queues: the job queue keeps its current quotas."))

			reconcileAt("win-b", sundayMidnight.Add(time.Second), capacity)
			Expect(queueReady("win-b").Reason).To(Equal(crownjob.QueueReasonQueueCreated))
		})

		It("Should name the window whose requests leave out cpu and memory, which the job queues share (RequestsIncomplete)", func() {
			DeferCleanup(cleanUp, "win-part")
			capacity := corev1.ResourceList{"cpu": q("4"), "memory": q("8Gi"), "nvidia.com/gpu": q("2")}
			create(windowed("win-part", clv1alpha1.QueueLimits{
				Limits:   map[string]resource.Quantity{"cpu": q("4"), "memory": q("8Gi"), "nvidia.com/gpu": q("2")},
				Requests: map[string]resource.Quantity{"cpu": q("2"), "memory": q("4Gi"), "nvidia.com/gpu": q("1")},
			}, clv1alpha1.QueueLimits{Requests: map[string]resource.Quantity{"nvidia.com/gpu": q("2")}}))
			reconcileAt("win-part", monday, capacity)
			Expect(queueReady("win-part").Reason).To(Equal(crownjob.QueueReasonQueueCreated))

			reconcileAt("win-part", saturdayStart.Add(time.Second), capacity)
			Expect(queueQuotas("win-part")).To(Equal("cpu=2/+2 memory=4Gi/+4Gi nvidia.com/gpu=1/+1"))
			condition := queueReady("win-part")
			Expect(condition.Status).To(Equal(metav1.ConditionFalse))
			Expect(condition.Reason).To(Equal(crownjob.QueueReasonRequestsIncomplete))
			Expect(condition.Message).To(Equal("The job queue requests nvidia.com/gpu during overrideWindows[0] (Sat 20:00-24:00 UTC) but not cpu and memory, " +
				"which every job needs and the job queues share, so its jobs would not come first: the job queue keeps its current quotas."))

			reconcileAt("win-part", sundayMidnight.Add(time.Second), capacity)
			Expect(queueReady("win-part").Reason).To(Equal(crownjob.QueueReasonQueueCreated))
		})

		It("Should apply a window whose requests fit (the control)", func() {
			DeferCleanup(cleanUp, "win-a", "win-b")
			capacity := corev1.ResourceList{"cpu": q("4")}
			create(workspace("win-a", &clv1alpha1.QueueLimits{Limits: cpu("4"), Requests: cpu("2")}))
			create(windowed("win-b", clv1alpha1.QueueLimits{Limits: cpu("4"), Requests: cpu("1")}, clv1alpha1.QueueLimits{Requests: cpu("2")}))
			reconcileAt("win-a", monday, capacity)
			reconcileAt("win-b", saturdayStart.Add(time.Second), capacity)
			Expect(queueQuotas("win-b")).To(Equal("cpu=2/+2 memory=100Ti/+0"))
			Expect(queueReady("win-b").Reason).To(Equal(crownjob.QueueReasonQueueCreated))
		})
	})

	Describe("The jobs", Ordered, func() {
		const ws, tenantWin = "ws-win", "tenant-win"

		BeforeAll(func() {
			create(windowed(ws, clv1alpha1.QueueLimits{Limits: cpu("2"), JobLimits: &apicommon.JobLimits{MaxRunTime: "1h"}},
				clv1alpha1.QueueLimits{Limits: cpu("4"), JobLimits: &apicommon.JobLimits{MaxRunTime: "6h"}}))
			reconcileAt(ws, monday, nil)
			create(tenant(tenantWin, clv1alpha2.TenantWorkspaceEntry{Name: ws, Role: clv1alpha2.User}))
			editable := &clv1alpha2.TemplateJob{EnvironmentName: envName, Editable: true}
			createTemplate("tpl-win", ws, editable, 1, 50)
			createTemplate("tpl-win-big", ws, editable, 3, 100)
			createTemplate("tpl-win-huge", ws, editable, 5, 100)
			createInstance(tenantNamespace, "inst-win", "tpl-win", tenantWin, true)
			createInstance(tenantNamespace, "inst-win-big", "tpl-win-big", tenantWin, true)
			createInstance(tenantNamespace, "inst-win-huge", "tpl-win-huge", tenantWin, true)
		})

		reconcileJobAt := func(cj *clv1alpha2.CrownJob, now time.Time) ctrl.Result {
			reconciler := crownJobReconciler
			reconciler.Clock = clocktesting.NewFakePassiveClock(now)
			result, err := reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(cj)})
			ExpectWithOffset(1, err).ToNot(HaveOccurred())
			return result
		}
		noJob := func(cj *clv1alpha2.CrownJob) {
			_, err := getJob(cj.Name)
			ExpectWithOffset(1, kerrors.IsNotFound(err)).To(BeTrue(), "the Job must not exist")
		}
		waitingMessage := "Waiting for the next job window (Sat 20:00 UTC)."

		It("Should make a job whose time limit only a window allows wait for it, and create its Job then, with that time limit", func() {
			cj := newCrownJob("inst-win", []string{"true"}, "3h")
			result := reconcileJobAt(cj, monday)
			expectPhase(cj, clv1alpha2.CrownJobPhaseWaiting, crownjob.ReasonWaitingForWindow, waitingMessage)
			Expect(result.RequeueAfter).To(Equal(saturdayStart.Sub(monday) + time.Second))
			noJob(cj)
			drainEvents()

			reconcileJobAt(cj, saturdayStart.Add(time.Second))
			job, err := getJob(cj.Name)
			Expect(err).ToNot(HaveOccurred())
			Expect(*job.Spec.Template.Spec.ActiveDeadlineSeconds).To(Equal(int64(3 * 3600)))
			Expect(crownJobStatus(cj).Reason).To(Equal(crownjob.ReasonInQueue))
			drainEvents()
		})

		It("Should make a job whose resources only a window allows wait for it", func() {
			cj := newCrownJob("inst-win-big", []string{"true"}, "")
			reconcileJobAt(cj, monday)
			expectPhase(cj, clv1alpha2.CrownJobPhaseWaiting, crownjob.ReasonWaitingForWindow, waitingMessage)
			noJob(cj)
			drainEvents()
		})

		It("Should refuse a job that no set of limits allows (CannotStart), naming the limits in force", func() {
			cj := newCrownJob("inst-win", []string{"true"}, "8h")
			reconcileJobAt(cj, monday)
			expectPhase(cj, clv1alpha2.CrownJobPhaseFailed, crownjob.ReasonCannotStart,
				"The job asks for a time limit of 8h, but at most 1h is allowed. No job window of workspace ws-win allows it either.")
			noJob(cj)

			cj = newCrownJob("inst-win-huge", []string{"true"}, "")
			reconcileJobAt(cj, monday)
			expectPhase(cj, clv1alpha2.CrownJobPhaseFailed, crownjob.ReasonCannotStart,
				"The job asks for 5050m of cpu, but the job queue of workspace ws-win allows at most 2 at once: it could never start. "+
					"No job window of workspace ws-win allows it either.")
			noJob(cj)
			drainEvents()
		})

		It("Should apply the default bounds of one job to the limits of the windows too", func() {
			cj := newCrownJob("inst-win", []string{"true"}, "")
			reconciler := crownJobReconciler
			reconciler.Clock = clocktesting.NewFakePassiveClock(monday)
			reconciler.DefaultMaxResources = corev1.ResourceList{"cpu": q("500m")}
			_, err := reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(cj)})
			Expect(err).ToNot(HaveOccurred())
			expectPhase(cj, clv1alpha2.CrownJobPhaseFailed, crownjob.ReasonCannotStart,
				"The job asks for 1 of cpu, but one job of workspace ws-win may ask for at most 500m. No job window of workspace ws-win allows it either.")
			drainEvents()
		})

		It("Should create the Job of a job that the window in force allows", func() {
			cj := newCrownJob("inst-win-big", []string{"true"}, "")
			reconcileJobAt(cj, saturdayStart.Add(time.Minute))
			_, err := getJob(cj.Name)
			Expect(err).ToNot(HaveOccurred())
			drainEvents()
		})
	})
})
