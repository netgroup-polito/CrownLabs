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
	"encoding/json"
	"fmt"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	kueuev1beta2 "sigs.k8s.io/kueue/apis/kueue/v1beta2"

	clv1alpha1 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha1"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
)

// poolWrite is a write of the queue controller, with the shared pool right after it: the kind of the applied object and
// the cpu of the root Cohort plus the cpu that the members of the Cohort request (their nominal quotas). borrowing is
// set when an applied Cohort carries a borrowing limit, which Kueue's webhook refuses on a Cohort without a parent
// (envtest runs no webhook, and the next apply removes the field: only the write itself shows it).
type poolWrite struct {
	kind      string
	total     string
	borrowing bool
}

var _ = Describe("The shared job capacity", func() {
	q := resource.MustParse
	capacity := corev1.ResourceList{corev1.ResourceCPU: q("4")}

	cpuLimits := func(limits, requests string) *clv1alpha1.QueueLimits {
		ql := &clv1alpha1.QueueLimits{Limits: map[string]resource.Quantity{"cpu": q(limits)}}
		if requests != "" {
			ql.Requests = map[string]resource.Quantity{"cpu": q(requests)}
		}
		return ql
	}

	// cohortCPU returns the cpu of the root Cohort, and whether it exists.
	cohortCPU := func() (string, bool) {
		var cohort kueuev1beta2.Cohort
		if err := k8sClient.Get(ctx, types.NamespacedName{Name: forge.CrownJobCohortName}, &cohort); err != nil {
			ExpectWithOffset(1, kerrors.IsNotFound(err)).To(BeTrue())
			return "", false
		}
		for _, quota := range forge.KueueQuotasOf(cohort.Spec.ResourceGroups) {
			if quota.Name == corev1.ResourceCPU {
				return quota.Nominal.String(), true
			}
		}
		return "absent", true
	}

	// queueCPU returns the cpu quota of the ClusterQueue of a workspace, as nominal/+borrowing, and its cohort.
	queueCPU := func(ws string) (string, string) {
		var queue kueuev1beta2.ClusterQueue
		ExpectWithOffset(1, k8sClient.Get(ctx, types.NamespacedName{Name: forge.CrownJobQueueName(ws)}, &queue)).To(Succeed())
		for _, quota := range forge.KueueQuotasOf(queue.Spec.ResourceGroups) {
			if quota.Name == corev1.ResourceCPU {
				return forge.FormatKueueQuotas([]forge.KueueResourceQuota{quota}), string(queue.Spec.CohortName)
			}
		}
		return "absent", string(queue.Spec.CohortName)
	}

	// poolCPU returns the cpu of the root Cohort ("" if it does not exist); queueQuota, the cpu quota of the ClusterQueue
	// of a workspace (single values, for Expect).
	poolCPU := func() string { cpu, _ := cohortCPU(); return cpu }
	queueQuota := func(ws string) string { quota, _ := queueCPU(ws); return quota }

	// poolTotal returns the cpu of the root Cohort plus the cpu requested by its members (their nominal quotas).
	poolTotal := func(c client.Reader) string {
		total := resource.Quantity{}
		var cohort kueuev1beta2.Cohort
		if err := c.Get(ctx, types.NamespacedName{Name: forge.CrownJobCohortName}, &cohort); err == nil {
			for _, quota := range forge.KueueQuotasOf(cohort.Spec.ResourceGroups) {
				if quota.Name == corev1.ResourceCPU {
					total.Add(quota.Nominal)
				}
			}
		}
		var queues kueuev1beta2.ClusterQueueList
		ExpectWithOffset(2, c.List(ctx, &queues)).To(Succeed())
		for i := range queues.Items {
			if queues.Items[i].Spec.CohortName != forge.CrownJobCohortName {
				continue
			}
			for _, quota := range forge.KueueQuotasOf(queues.Items[i].Spec.ResourceGroups) {
				if quota.Name == corev1.ResourceCPU {
					total.Add(quota.Nominal)
				}
			}
		}
		return total.String()
	}

	// reconcileWithCapacity reconciles the given workspace with the given job capacity, recording every apply of the
	// controller with the pool right after it.
	reconcileWithCapacity := func(name string, capacity corev1.ResourceList) ([]poolWrite, error) {
		var writes []poolWrite
		recording := interceptor.NewClient(fakeWatchClient{k8sClient}, interceptor.Funcs{
			Apply: func(ctx context.Context, c client.WithWatch, obj runtime.ApplyConfiguration, opts ...client.ApplyOption) error {
				err := c.Apply(ctx, obj, opts...)
				// The priority class is applied at every reconcile, and has nothing to do with the pool.
				if kind := *obj.(interface{ GetKind() *string }).GetKind(); kind != "WorkloadPriorityClass" {
					sent, marshalErr := json.Marshal(obj)
					Expect(marshalErr).ToNot(HaveOccurred())
					writes = append(writes, poolWrite{kind: kind, total: poolTotal(c),
						borrowing: kind == "Cohort" && strings.Contains(string(sent), "borrowingLimit")})
				}
				return err
			},
		})
		reconciler := queueReconciler
		reconciler.Client = recording
		reconciler.Capacity = capacity
		_, err := reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: types.NamespacedName{Name: name}})
		return writes, err
	}

	// cleanUp deletes the ClusterQueues of the given workspaces and the root Cohort: there is no garbage collector in
	// envtest, and a member of the Cohort left behind would be counted by the next tests.
	cleanUp := func(names ...string) {
		for _, name := range names {
			queue := &kueuev1beta2.ClusterQueue{ObjectMeta: metav1.ObjectMeta{Name: forge.CrownJobQueueName(name)}}
			ExpectWithOffset(1, client.IgnoreNotFound(k8sClient.Delete(ctx, queue))).To(Succeed())
			ws := &clv1alpha1.Workspace{ObjectMeta: metav1.ObjectMeta{Name: name}}
			ExpectWithOffset(1, client.IgnoreNotFound(k8sClient.Delete(ctx, ws))).To(Succeed())
		}
		cohort := &kueuev1beta2.Cohort{ObjectMeta: metav1.ObjectMeta{Name: forge.CrownJobCohortName}}
		ExpectWithOffset(1, client.IgnoreNotFound(k8sClient.Delete(ctx, cohort))).To(Succeed())
	}

	It("Should create the root Cohort with the capacity minus the requests, and the ClusterQueue as its member", func() {
		DeferCleanup(cleanUp, "pool-a")
		create(workspace("pool-a", cpuLimits("3", "1")))
		writes, err := reconcileWithCapacity("pool-a", capacity)
		Expect(err).ToNot(HaveOccurred())

		Expect(poolCPU()).To(Equal("3"))
		quota, cohort := queueCPU("pool-a")
		Expect(quota).To(Equal("cpu=1/+2"))
		Expect(cohort).To(Equal("crownlabs-jobs"))
		// Created from nothing, in two phases: no applied Cohort carries a borrowing limit (phase 1 counts a new resource
		// as 0 for both quotas).
		Expect(writes[0]).To(Equal(poolWrite{kind: "Cohort", total: "0"}), "phase 1 created the Cohort at 0, with no borrowing limit")
		for _, write := range writes {
			Expect(write.borrowing).To(BeFalse(), fmt.Sprintf("%+v", writes))
		}
		for _, write := range writes {
			total := q(write.total)
			Expect(total.Cmp(q("4"))).To(BeNumerically("<=", 0), fmt.Sprintf("%+v", writes))
		}
	})

	It("Should count the requests of the other members of the Cohort, read from their ClusterQueues", func() {
		DeferCleanup(cleanUp, "pool-a", "pool-b")
		create(workspace("pool-a", cpuLimits("3", "1")))
		create(workspace("pool-b", cpuLimits("3", "1")))
		_, err := reconcileWithCapacity("pool-a", capacity)
		Expect(err).ToNot(HaveOccurred())
		_, err = reconcileWithCapacity("pool-b", capacity)
		Expect(err).ToNot(HaveOccurred())
		Expect(poolCPU()).To(Equal("2"))
		Expect(poolTotal(k8sClient)).To(Equal("4"))
	})

	It("Should lower the Cohort before raising the ClusterQueue when the requests grow, never holding more than the capacity", func() {
		DeferCleanup(cleanUp, "pool-a", "pool-b")
		create(workspace("pool-a", cpuLimits("3", "1")))
		create(workspace("pool-b", cpuLimits("3", "1")))
		_, err := reconcileWithCapacity("pool-a", capacity)
		Expect(err).ToNot(HaveOccurred())
		_, err = reconcileWithCapacity("pool-b", capacity)
		Expect(err).ToNot(HaveOccurred())

		var ws clv1alpha1.Workspace
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: "pool-a"}, &ws)).To(Succeed())
		ws.Spec.JobOptions.QueueLimits.Requests["cpu"] = q("2")
		Expect(k8sClient.Update(ctx, &ws)).To(Succeed())
		writes, err := reconcileWithCapacity("pool-a", capacity)
		Expect(err).ToNot(HaveOccurred())

		// The borrowing limit of the ClusterQueue goes down too (3 - 2 = 1): it is lowered in phase 1, with the Cohort.
		Expect(writes).To(Equal([]poolWrite{{kind: "Cohort", total: "3"}, {kind: "ClusterQueue", total: "3"}, {kind: "ClusterQueue", total: "4"}}))
		Expect(poolCPU()).To(Equal("1"))
		Expect(queueQuota("pool-a")).To(Equal("cpu=2/+1"))
	})

	It("Should lower the ClusterQueue before raising the Cohort when the requests shrink, never holding more than the capacity", func() {
		DeferCleanup(cleanUp, "pool-a")
		create(workspace("pool-a", cpuLimits("3", "2")))
		_, err := reconcileWithCapacity("pool-a", capacity)
		Expect(err).ToNot(HaveOccurred())
		Expect(poolCPU()).To(Equal("2"))

		var ws clv1alpha1.Workspace
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: "pool-a"}, &ws)).To(Succeed())
		ws.Spec.JobOptions.QueueLimits.Requests["cpu"] = q("1")
		Expect(k8sClient.Update(ctx, &ws)).To(Succeed())
		writes, err := reconcileWithCapacity("pool-a", capacity)
		Expect(err).ToNot(HaveOccurred())

		Expect(writes).To(Equal([]poolWrite{{kind: "ClusterQueue", total: "3"}, {kind: "ClusterQueue", total: "3"}, {kind: "Cohort", total: "4"}}))
		Expect(poolCPU()).To(Equal("3"))
		Expect(queueQuota("pool-a")).To(Equal("cpu=1/+2"))
	})

	It("Should write only the ClusterQueue, unchanged, when nothing changes", func() {
		DeferCleanup(cleanUp, "pool-a")
		create(workspace("pool-a", cpuLimits("3", "1")))
		_, err := reconcileWithCapacity("pool-a", capacity)
		Expect(err).ToNot(HaveOccurred())
		var before kueuev1beta2.Cohort
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: forge.CrownJobCohortName}, &before)).To(Succeed())

		writes, err := reconcileWithCapacity("pool-a", capacity)
		Expect(err).ToNot(HaveOccurred())
		Expect(writes).To(Equal([]poolWrite{{kind: "ClusterQueue", total: "4"}}))
		var after kueuev1beta2.Cohort
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: forge.CrownJobCohortName}, &after)).To(Succeed())
		Expect(after.ResourceVersion).To(Equal(before.ResourceVersion))
	})

	It("Should move an existing ClusterQueue without a Cohort into the Cohort, with its requests", func() {
		DeferCleanup(cleanUp, "pool-a")
		create(workspace("pool-a", cpuLimits("3", "1")))
		reconcileQueue := queueReconciler
		_, err := reconcileQueue.Reconcile(ctx, ctrl.Request{NamespacedName: types.NamespacedName{Name: "pool-a"}})
		Expect(err).ToNot(HaveOccurred())
		Expect(queueQuota("pool-a")).To(Equal("cpu=3/-"))

		_, err = reconcileWithCapacity("pool-a", capacity)
		Expect(err).ToNot(HaveOccurred())
		quota, cohort := queueCPU("pool-a")
		Expect(quota).To(Equal("cpu=1/+2"))
		Expect(cohort).To(Equal("crownlabs-jobs"))
		Expect(poolCPU()).To(Equal("3"))
	})

	When("the operator runs without a job capacity", func() {
		It("Should create no Cohort, and leave the ClusterQueue as #1228 does", func() {
			DeferCleanup(cleanUp, "pool-a")
			create(workspace("pool-a", cpuLimits("3", "1")))
			writes, err := reconcileWithCapacity("pool-a", nil)
			Expect(err).ToNot(HaveOccurred())
			Expect(writes).To(HaveLen(1))
			Expect(writes[0].kind).To(Equal("ClusterQueue"))
			_, found := cohortCPU()
			Expect(found).To(BeFalse())
			quota, cohort := queueCPU("pool-a")
			Expect(quota).To(Equal("cpu=3/-"))
			Expect(cohort).To(BeEmpty())
		})

		It("Should delete a root Cohort with the managed-by label of the job queues, and keep one without it", func() {
			DeferCleanup(cleanUp, "pool-a")
			create(workspace("pool-a", cpuLimits("3", "")))
			create(&kueuev1beta2.Cohort{ObjectMeta: metav1.ObjectMeta{Name: forge.CrownJobCohortName, Labels: forge.CrownJobManagedByLabels()}})
			_, err := reconcileWithCapacity("pool-a", nil)
			Expect(err).ToNot(HaveOccurred())
			_, found := cohortCPU()
			Expect(found).To(BeFalse())

			create(&kueuev1beta2.Cohort{ObjectMeta: metav1.ObjectMeta{Name: forge.CrownJobCohortName}})
			_, err = reconcileWithCapacity("pool-a", nil)
			Expect(err).ToNot(HaveOccurred())
			_, found = cohortCPU()
			Expect(found).To(BeTrue())
		})
	})
})
