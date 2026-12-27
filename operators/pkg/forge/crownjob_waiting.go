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

package forge

import (
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	kueuev1beta2 "sigs.k8s.io/kueue/apis/kueue/v1beta2"
)

// CrownJobWaiting tells why a job waits in the queue of its Workspace. The values are in the order in which the rules
// are checked: the first one that any requested resource gives is the reason of the job.
type CrownJobWaiting int

const (
	// CrownJobWaitingQuotaReached -> the Workspace uses so much that the job would take it above its limits in force.
	CrownJobWaitingQuotaReached CrownJobWaiting = iota
	// CrownJobWaitingGuaranteeInUse -> the job fits in the requests of the Workspace, which other Workspaces are using.
	CrownJobWaitingGuaranteeInUse
	// CrownJobWaitingCapacityReached -> nothing is free in the shared pool.
	CrownJobWaitingCapacityReached
	// CrownJobWaitingLargerThanFree -> something is free, but less than the job needs.
	CrownJobWaitingLargerThanFree
	// CrownJobWaitingInQueue -> the job fits: it waits for its turn.
	CrownJobWaitingInQueue
)

// KueueQueueState is what the waiting reason of a job is computed from: the quotas of the ClusterQueue of its Workspace
// (nominal n, borrowing limit b: unset is no limit; 0 for a ClusterQueue outside the root Cohort, which cannot borrow),
// what that ClusterQueue reserves (u), and what is free in the root Cohort for each resource of its pool (the pool, plus
// the nominal quotas of its members, minus what they reserve; absent outside the root Cohort).
type KueueQueueState struct {
	Quotas []KueueResourceQuota
	Used   corev1.ResourceList
	Free   corev1.ResourceList
}

// CrownJobWaitingResult is the waiting reason of a job, with the resource that gave it and the numbers to show.
type CrownJobWaitingResult struct {
	Reason    CrownJobWaiting
	Resource  corev1.ResourceName
	Requested resource.Quantity
	Free      resource.Quantity
	// AboveMaximum tells, for CrownJobWaitingQuotaReached, that the job alone is above the limits in force (q > n + b):
	// it can start only when the limits change (e.g., in an override window).
	AboveMaximum bool
}

// KueueReservation returns what the Workloads admitted in the given ClusterQueue reserve in the flavor of the job
// queues, by resource (its status, written by Kueue).
func KueueReservation(queue *kueuev1beta2.ClusterQueue) corev1.ResourceList {
	used := corev1.ResourceList{}
	for i := range queue.Status.FlavorsReservation {
		if queue.Status.FlavorsReservation[i].Name != CrownJobResourceFlavor {
			continue
		}
		resources := queue.Status.FlavorsReservation[i].Resources
		for j := range resources {
			used[resources[j].Name] = resources[j].Total.DeepCopy()
		}
	}
	return used
}

// KueueQueueStateOf returns the state of the given ClusterQueue of a job queue. With the root Cohort (cohort not nil)
// and its members (the ClusterQueues of the job queues in it, own included), what is free in the pool is computed for
// each resource of the Cohort; it can be negative, when the quotas were lowered below what running jobs reserve. A
// ClusterQueue outside the root Cohort is alone with its quotas, and borrows nothing.
func KueueQueueStateOf(own *kueuev1beta2.ClusterQueue, members []kueuev1beta2.ClusterQueue, cohort *kueuev1beta2.Cohort) *KueueQueueState {
	state := &KueueQueueState{Quotas: KueueQuotasOf(own.Spec.ResourceGroups), Used: KueueReservation(own), Free: corev1.ResourceList{}}
	if cohort == nil || own.Spec.CohortName != CrownJobCohortName {
		for i := range state.Quotas {
			if state.Quotas[i].BorrowingLimit == nil {
				state.Quotas[i].BorrowingLimit = ptrQuantity(resource.Quantity{})
			}
		}
		return state
	}

	for _, quota := range KueueQuotasOf(cohort.Spec.ResourceGroups) {
		state.Free[quota.Name] = quota.Nominal.DeepCopy()
	}
	for i := range members {
		if members[i].Spec.CohortName != CrownJobCohortName {
			continue
		}
		for _, quota := range KueueQuotasOf(members[i].Spec.ResourceGroups) {
			if free, shared := state.Free[quota.Name]; shared {
				free.Add(quota.Nominal)
				state.Free[quota.Name] = free
			}
		}
		for name, used := range KueueReservation(&members[i]) {
			if free, shared := state.Free[name]; shared {
				free.Sub(used)
				state.Free[name] = free
			}
		}
	}
	return state
}

// CrownJobWaitingReason returns why a job with the given requests waits in the queue of its Workspace, from the state
// of the queue alone: Kueue gives one message for several causes, and no condition at all to identical waiting jobs.
// For each requested resource (q > 0), with u, n, b and free as in KueueQueueState:
//  1. b set and u + q > n + b -> QuotaReached;
//  2. else, for a resource of the pool, if free < q and u + q <= n -> GuaranteeInUse;
//  3. else, if free < q and free <= 0 -> CapacityReached;
//  4. else, if free < q -> LargerThanFree;
//  5. else -> InQueue.
//
// The reason of the job is the first of 1-5 that any resource gives (the first resource, cpu and memory first, among
// equals). A resource the ClusterQueue does not cover counts as a quota of 0.
func CrownJobWaitingReason(requests corev1.ResourceList, state *KueueQueueState) CrownJobWaitingResult {
	quotas := map[corev1.ResourceName]KueueResourceQuota{}
	for i := range state.Quotas {
		quotas[state.Quotas[i].Name] = state.Quotas[i]
	}

	result := CrownJobWaitingResult{Reason: CrownJobWaitingInQueue}
	for _, name := range kueueCapacityOrder(requests) {
		requested := requests[name]
		if requested.Sign() <= 0 {
			continue
		}
		quota, covered := quotas[name]
		if !covered {
			quota = KueueResourceQuota{Name: name, BorrowingLimit: ptrQuantity(resource.Quantity{})}
		}
		after := state.Used[name].DeepCopy()
		after.Add(requested)
		free, shared := state.Free[name]

		current := CrownJobWaitingResult{Reason: CrownJobWaitingInQueue, Resource: name, Requested: requested.DeepCopy(), Free: free.DeepCopy()}
		var maximum resource.Quantity
		if quota.BorrowingLimit != nil {
			maximum = quota.Nominal.DeepCopy()
			maximum.Add(*quota.BorrowingLimit)
		}
		switch {
		case quota.BorrowingLimit != nil && after.Cmp(maximum) > 0:
			current.Reason = CrownJobWaitingQuotaReached
			current.AboveMaximum = requested.Cmp(maximum) > 0
		case !shared:
		case free.Cmp(requested) < 0 && after.Cmp(quota.Nominal) <= 0:
			current.Reason = CrownJobWaitingGuaranteeInUse
		case free.Cmp(requested) < 0 && free.Sign() <= 0:
			current.Reason = CrownJobWaitingCapacityReached
		case free.Cmp(requested) < 0:
			current.Reason = CrownJobWaitingLargerThanFree
		}
		if current.Reason < result.Reason {
			result = current
		}
	}
	return result
}
