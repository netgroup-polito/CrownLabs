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
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	kueuev1beta2 "sigs.k8s.io/kueue/apis/kueue/v1beta2"

	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
)

var _ = Describe("The waiting reasons of the jobs", func() {
	q := resource.MustParse
	cpu := func(value string) corev1.ResourceList { return corev1.ResourceList{corev1.ResourceCPU: q(value)} }
	borrowing := func(value string) *resource.Quantity { b := q(value); return &b }
	cpuOf := func(list corev1.ResourceList) string { v := list[corev1.ResourceCPU]; return v.String() }

	// queue forges a ClusterQueue with the given cpu quota (nominal and borrowing limit, "" for none), cohort and
	// reservation.
	queue := func(name, nominal, borrowingLimit, cohort, reserved string) kueuev1beta2.ClusterQueue {
		quota := kueuev1beta2.ResourceQuota{Name: corev1.ResourceCPU, NominalQuota: q(nominal)}
		if borrowingLimit != "" {
			quota.BorrowingLimit = borrowing(borrowingLimit)
		}
		cq := kueuev1beta2.ClusterQueue{ObjectMeta: metav1.ObjectMeta{Name: name}}
		cq.Spec.CohortName = kueuev1beta2.CohortReference(cohort)
		cq.Spec.ResourceGroups = []kueuev1beta2.ResourceGroup{{CoveredResources: []corev1.ResourceName{corev1.ResourceCPU},
			Flavors: []kueuev1beta2.FlavorQuotas{{Name: "crownlabs-default", Resources: []kueuev1beta2.ResourceQuota{quota}}}}}
		cq.Status.FlavorsReservation = []kueuev1beta2.FlavorUsage{{Name: "crownlabs-default",
			Resources: []kueuev1beta2.ResourceUsage{{Name: corev1.ResourceCPU, Total: q(reserved)}}}}
		return cq
	}
	cohort := func(pool string) *kueuev1beta2.Cohort {
		c := &kueuev1beta2.Cohort{ObjectMeta: metav1.ObjectMeta{Name: "crownlabs-jobs"}}
		c.Spec.ResourceGroups = []kueuev1beta2.ResourceGroup{{CoveredResources: []corev1.ResourceName{corev1.ResourceCPU},
			Flavors: []kueuev1beta2.FlavorQuotas{{Name: "crownlabs-default", Resources: []kueuev1beta2.ResourceQuota{{Name: "cpu", NominalQuota: q(pool)}}}}}}
		return c
	}

	Describe("forge.KueueQueueStateOf", func() {
		It("Should compute what is free in the pool: the Cohort, plus the nominal quotas of the members, minus their reservations", func() {
			a, b := queue("a", "1", "3", "crownlabs-jobs", "4"), queue("b", "1", "2", "crownlabs-jobs", "0")
			state := forge.KueueQueueStateOf(&b, []kueuev1beta2.ClusterQueue{a, b}, cohort("2"))
			Expect(cpuOf(state.Free)).To(Equal("0"))
			Expect(cpuOf(state.Used)).To(Equal("0"))
			Expect(forge.FormatKueueQuotas(state.Quotas)).To(Equal("cpu=1/+2"))
		})
		It("Should leave a ClusterQueue outside the root Cohort alone, with a borrowing limit of 0 and nothing free in a pool", func() {
			alone := queue("a", "3", "", "", "1")
			state := forge.KueueQueueStateOf(&alone, nil, nil)
			Expect(state.Free).To(BeEmpty())
			Expect(forge.FormatKueueQuotas(state.Quotas)).To(Equal("cpu=3/+0"))
		})
		It("Should read the reservation of the flavor of the job queues only (forge.KueueReservation)", func() {
			cq := queue("a", "1", "", "", "2")
			cq.Status.FlavorsReservation = append(cq.Status.FlavorsReservation, kueuev1beta2.FlavorUsage{Name: "other",
				Resources: []kueuev1beta2.ResourceUsage{{Name: corev1.ResourceCPU, Total: q("9")}}})
			Expect(cpuOf(forge.KueueReservation(&cq))).To(Equal("2"))
		})
	})

	DescribeTable("forge.CrownJobWaitingReason",
		func(requested string, state forge.KueueQueueState, reason forge.CrownJobWaiting, aboveMaximum bool) {
			result := forge.CrownJobWaitingReason(cpu(requested), &state)
			Expect(result.Reason).To(Equal(reason))
			Expect(result.AboveMaximum).To(Equal(aboveMaximum))
		},
		// n = 1, b = 2 (the most at once: 3).
		Entry("1. u + q > n + b: QuotaReached", "1", forge.KueueQueueState{
			Quotas: []forge.KueueResourceQuota{{Name: "cpu", Nominal: q("1"), BorrowingLimit: borrowing("2")}}, Used: cpu("3"), Free: cpu("5")},
			forge.CrownJobWaitingQuotaReached, false),
		Entry("1. q > n + b alone: QuotaReached, above the maximum", "4", forge.KueueQueueState{
			Quotas: []forge.KueueResourceQuota{{Name: "cpu", Nominal: q("1"), BorrowingLimit: borrowing("2")}}, Used: cpu("0"), Free: cpu("5")},
			forge.CrownJobWaitingQuotaReached, true),
		Entry("2. free < q, u + q <= n: GuaranteeInUse", "1", forge.KueueQueueState{
			Quotas: []forge.KueueResourceQuota{{Name: "cpu", Nominal: q("1"), BorrowingLimit: borrowing("2")}}, Used: cpu("0"), Free: cpu("0")},
			forge.CrownJobWaitingGuaranteeInUse, false),
		Entry("3. free < q, free <= 0: CapacityReached", "1", forge.KueueQueueState{
			Quotas: []forge.KueueResourceQuota{{Name: "cpu", Nominal: q("1"), BorrowingLimit: borrowing("2")}}, Used: cpu("1"), Free: cpu("0")},
			forge.CrownJobWaitingCapacityReached, false),
		Entry("4. 0 < free < q: LargerThanFree", "2", forge.KueueQueueState{
			Quotas: []forge.KueueResourceQuota{{Name: "cpu", Nominal: q("1"), BorrowingLimit: borrowing("2")}}, Used: cpu("0"), Free: cpu("1")},
			forge.CrownJobWaitingLargerThanFree, false),
		Entry("5. it fits: InQueue", "1", forge.KueueQueueState{
			Quotas: []forge.KueueResourceQuota{{Name: "cpu", Nominal: q("1"), BorrowingLimit: borrowing("2")}}, Used: cpu("0"), Free: cpu("1")},
			forge.CrownJobWaitingInQueue, false),
		Entry("a resource outside the pool (no free value) is checked against its quota only", "1", forge.KueueQueueState{
			Quotas: []forge.KueueResourceQuota{{Name: "cpu", Nominal: q("2"), BorrowingLimit: borrowing("0")}}, Used: cpu("1")},
			forge.CrownJobWaitingInQueue, false),
		Entry("a borrowing limit unset is no limit", "5", forge.KueueQueueState{
			Quotas: []forge.KueueResourceQuota{{Name: "cpu", Nominal: q("1")}}, Used: cpu("0"), Free: cpu("6")},
			forge.CrownJobWaitingInQueue, false),
		Entry("a resource the queue does not cover is a quota of 0", "1", forge.KueueQueueState{},
			forge.CrownJobWaitingQuotaReached, true),
	)

	It("Should name the first resource, cpu and memory first, when several give the same reason", func() {
		state := forge.KueueQueueState{
			Quotas: []forge.KueueResourceQuota{
				{Name: "cpu", Nominal: q("1"), BorrowingLimit: borrowing("0")},
				{Name: "nvidia.com/gpu", Nominal: q("1"), BorrowingLimit: borrowing("0")},
			},
			Used: corev1.ResourceList{"cpu": q("1"), "nvidia.com/gpu": q("1")},
		}
		result := forge.CrownJobWaitingReason(corev1.ResourceList{"nvidia.com/gpu": q("1"), "cpu": q("1")}, &state)
		Expect(result.Reason).To(Equal(forge.CrownJobWaitingQuotaReached))
		Expect(result.Resource).To(Equal(corev1.ResourceCPU))
	})

	It("Should give the first reason that any resource gives, with its numbers", func() {
		state := forge.KueueQueueState{
			Quotas: []forge.KueueResourceQuota{
				{Name: "cpu", Nominal: q("1"), BorrowingLimit: borrowing("2")},
				{Name: "memory", Nominal: q("1Gi"), BorrowingLimit: borrowing("3Gi")},
			},
			Used: corev1.ResourceList{}, Free: corev1.ResourceList{"cpu": q("1"), "memory": q("0")},
		}
		result := forge.CrownJobWaitingReason(corev1.ResourceList{"cpu": q("2"), "memory": q("1Gi")}, &state)
		Expect(result.Reason).To(Equal(forge.CrownJobWaitingGuaranteeInUse))
		Expect(result.Resource).To(Equal(corev1.ResourceMemory))
	})
})
