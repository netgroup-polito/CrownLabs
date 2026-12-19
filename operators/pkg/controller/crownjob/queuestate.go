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

package crownjob

import (
	"context"
	"fmt"
	"sync"
	"time"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/klog/v2"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
	kueuev1beta2 "sigs.k8s.io/kueue/apis/kueue/v1beta2"

	clv1alpha1 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha1"
	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
)

// waitingStatus returns the reason and the message of a Job waiting in the queue of its Workspace, computed from the
// state of the queue: its ClusterQueue (quotas and reservation), the other members of the root Cohort and the Cohort
// (see forge.CrownJobWaitingReason). Kueue's own message is the same for several causes, and Kueue writes no condition
// at all on identical waiting Workloads, so it is read only if the state of the queue cannot be (see quotaReached).
func (r *Reconciler) waitingStatus(ctx context.Context, job *batchv1.Job, workspace string) (reason, message string) {
	state, err := r.queueState(ctx, workspace)
	if err != nil {
		if !kerrors.IsNotFound(err) {
			ctrl.LoggerFrom(ctx).Error(err, "failed reading the state of the job queue")
		}
		if r.quotaReached(ctx, job) {
			return ReasonQuotaReached, msgQuotaReached
		}
		return ReasonInQueue, fmt.Sprintf(msgInQueue, workspace)
	}

	requests := forge.PodEffectiveRequests(&job.Spec.Template.Spec)
	result := forge.CrownJobWaitingReason(requests, state)
	switch result.Reason {
	case forge.CrownJobWaitingQuotaReached:
		if result.AboveMaximum {
			if start, found := r.nextWindowAllowing(ctx, workspace, requests); found {
				return ReasonWaitingForWindow, fmt.Sprintf(msgWindowResources, result.Requested.String(), result.Resource,
					workspace, forge.FormatJobWindowTime(start))
			}
		}
		return ReasonQuotaReached, msgQuotaReached
	case forge.CrownJobWaitingGuaranteeInUse:
		return ReasonGuaranteeInUse, fmt.Sprintf(msgGuaranteeInUse, workspace)
	case forge.CrownJobWaitingCapacityReached:
		return ReasonCapacityReached, msgCapacityReached
	case forge.CrownJobWaitingLargerThanFree:
		return ReasonLargerThanFree, fmt.Sprintf(msgLargerThanFree, result.Requested.String(), result.Resource, result.Free.String())
	case forge.CrownJobWaitingInQueue:
	}
	return ReasonInQueue, fmt.Sprintf(msgInQueue, workspace)
}

// queueState returns the state of the job queue of the given Workspace: the quotas of its ClusterQueue and what its
// Workloads reserve, and, in the root Cohort, what is free in the pool. The ClusterQueues are read from the cache of
// this controller, which watches them; the root Cohort from the cache of the manager, which the queue controller fills.
func (r *Reconciler) queueState(ctx context.Context, workspace string) (*forge.KueueQueueState, error) {
	var own kueuev1beta2.ClusterQueue
	if err := r.Get(ctx, types.NamespacedName{Name: forge.CrownJobQueueName(workspace)}, &own); err != nil {
		return nil, err
	}
	if own.Spec.CohortName != forge.CrownJobCohortName {
		return forge.KueueQueueStateOf(&own, nil, nil), nil
	}
	var members kueuev1beta2.ClusterQueueList
	if err := r.List(ctx, &members, client.MatchingLabels(forge.CrownJobManagedByLabels())); err != nil {
		return nil, err
	}
	var cohort kueuev1beta2.Cohort
	if err := r.Get(ctx, types.NamespacedName{Name: forge.CrownJobCohortName}, &cohort); err != nil {
		return nil, err
	}
	return forge.KueueQueueStateOf(&own, members.Items, &cohort), nil
}

// nextWindowAllowing returns the next start of an override window of the Workspace whose limits allow the given
// requests, and false if there is none.
func (r *Reconciler) nextWindowAllowing(ctx context.Context, workspaceName string, requests corev1.ResourceList) (time.Time, bool) {
	var workspace clv1alpha1.Workspace
	if found, err := r.read(ctx, types.NamespacedName{Name: workspaceName}, &workspace); err != nil || !found || workspace.Spec.JobOptions == nil {
		return time.Time{}, false
	}
	return forge.JobNextTimeAllowing(workspace.Spec.JobOptions, r.now(), func(limits *clv1alpha1.QueueLimits) bool {
		return forge.CrownJobCheckQueueLimits(workspaceName, limits, requests) == nil
	})
}

// visibilityFailures holds the ClusterQueues whose waiting Workloads could not be read from the visibility API of
// Kueue: the failure is logged once, until a read succeeds again.
var visibilityFailures sync.Map

// queuePosition returns the position of the given waiting Job in the queue of its Workspace, from the visibility API of
// Kueue (the summary of the waiting Workloads of its ClusterQueue, mapped to the Job by the owner of each Workload),
// starting from 1: nil if the Job is not among the waiting Workloads, or if they cannot be read. It is shown as is,
// with no promise: a job that needs more than what is free can stay first while smaller jobs start before it.
func (r *Reconciler) queuePosition(ctx context.Context, job *batchv1.Job, workspace string) *int32 {
	if r.Visibility == nil {
		return nil
	}
	name := forge.CrownJobQueueName(workspace)
	summary, err := r.Visibility.ClusterQueues().GetPendingWorkloadsSummary(ctx, name, metav1.GetOptions{})
	if err != nil {
		if _, logged := visibilityFailures.LoadOrStore(name, struct{}{}); !logged {
			ctrl.LoggerFrom(ctx).Error(err, "failed reading the waiting workloads of the job queue: the queue positions are not shown",
				"clusterqueue", klog.KRef("", name))
		}
		return nil
	}
	visibilityFailures.Delete(name)
	for i := range summary.Items {
		for _, owner := range summary.Items[i].OwnerReferences {
			if owner.UID == job.UID {
				return ptr.To(summary.Items[i].PositionInClusterQueue + 1)
			}
		}
	}
	return nil
}

// crownJobKind -> the kind of the CrownJob, as in the owner references of its Jobs.
const crownJobKind = "CrownJob"

// waitingCrownJobs maps a change of a job queue (its status included) to every CrownJob whose Job waits in a job queue:
// what is free is shared, so a change of one job queue can change the reason and the position of a job in another.
func (r *Reconciler) waitingCrownJobs(ctx context.Context, _ client.Object) []reconcile.Request {
	var jobs batchv1.JobList
	if err := r.List(ctx, &jobs); err != nil {
		ctrl.LoggerFrom(ctx).Error(err, "failed listing the jobs of the job queues")
		return nil
	}
	var requests []reconcile.Request
	for i := range jobs.Items {
		job := &jobs.Items[i]
		owner := metav1.GetControllerOf(job)
		if !inJobQueue(job) || !ptr.Deref(job.Spec.Suspend, false) || jobEnded(job) || owner == nil ||
			owner.Kind != crownJobKind || owner.APIVersion != clv1alpha2.GroupVersion.String() {
			continue
		}
		requests = append(requests, reconcile.Request{NamespacedName: types.NamespacedName{Namespace: job.Namespace, Name: owner.Name}})
	}
	return requests
}
