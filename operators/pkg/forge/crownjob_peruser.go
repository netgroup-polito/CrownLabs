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
	"sort"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"

	clv1alpha1 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha1"
	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
)

// The per-user limits (perUser) are held by the operator, outside Kueue: the Job of a CrownJob is created only while the
// jobs of its member (the tenant of its namespace) in the queue of the Workspace, waiting or running, plus this one, fit
// in the per-user limits in force (resources and maxActiveJobs). Kueue cannot do it with one queue per Workspace: it
// would admit two waiting jobs of the same member together. A job that does not fit is held, with no Job, and the held
// jobs of a member are released oldest first; a released job joins the queue of the Workspace at the back, since its
// Job is created then. What a job uses is the requests of its containers, without the sidecar that saves its log, as
// for the per-job bound (jobLimits).

// CrownJobPerUserRequests returns what a job counts for the per-user limits: the requests of the containers of its
// pod, without the sidecars.
func CrownJobPerUserRequests(spec *corev1.PodSpec) corev1.ResourceList {
	return podRequestsWithoutSidecars(spec)
}

// CrownJobPerUserUsage returns what a member has in the queue of a Workspace: the number of the given Jobs (those of the
// member with the queue of the Workspace) that are neither finished nor being deleted, except the one named exclude (the
// Job of the job being checked, created by an earlier attempt), and the sum of what they count for the per-user limits.
func CrownJobPerUserUsage(jobs []batchv1.Job, exclude string) (count int32, used corev1.ResourceList) {
	used = corev1.ResourceList{}
	for i := range jobs {
		job := &jobs[i]
		if job.Name == exclude || !job.DeletionTimestamp.IsZero() || jobFinished(job) {
			continue
		}
		count++
		used = addResourceList(used, CrownJobPerUserRequests(&job.Spec.Template.Spec))
	}
	return count, used
}

// jobFinished returns whether the given Job is complete or failed.
func jobFinished(job *batchv1.Job) bool {
	for i := range job.Status.Conditions {
		condition := &job.Status.Conditions[i]
		if (condition.Type == batchv1.JobComplete || condition.Type == batchv1.JobFailed) && condition.Status == corev1.ConditionTrue {
			return true
		}
	}
	return false
}

// CrownJobPerUserResult tells whether a job fits in the per-user limits; if not, either the first resource by name that
// does not fit, with what the member uses, what the job requests and the limit, or the limit of active jobs reached
// (Resource empty).
type CrownJobPerUserResult struct {
	Fits      bool
	Resource  corev1.ResourceName
	Used      resource.Quantity
	Requested resource.Quantity
	Limit     resource.Quantity
	// MaxActiveJobs is the limit of active jobs, when it is the one reached.
	MaxActiveJobs int32
}

// CrownJobPerUserFits returns whether a job fits in the per-user limits of the given limits, when its member already
// has the given number of jobs in the queue, using the given resources: the jobs plus this one must not exceed
// maxActiveJobs, and, for every resource that the job requests and that perUser.resources names, what the member uses
// plus the request must not exceed the limit.
func CrownJobPerUserFits(limits *clv1alpha1.QueueLimits, requests corev1.ResourceList, count int32, used corev1.ResourceList) CrownJobPerUserResult {
	if limits.PerUser == nil {
		return CrownJobPerUserResult{Fits: true}
	}
	if limits.PerUser.MaxActiveJobs != nil && count+1 > *limits.PerUser.MaxActiveJobs {
		return CrownJobPerUserResult{MaxActiveJobs: *limits.PerUser.MaxActiveJobs}
	}
	for _, name := range kueueCapacityOrder(requests) {
		requested := requests[name]
		limit, found := limits.PerUser.Resources[name.String()]
		if requested.Sign() <= 0 || !found {
			continue
		}
		after := used[name].DeepCopy()
		after.Add(requested)
		if after.Cmp(limit) > 0 {
			return CrownJobPerUserResult{Resource: name, Used: used[name].DeepCopy(), Requested: requested.DeepCopy(), Limit: limit.DeepCopy()}
		}
	}
	return CrownJobPerUserResult{Fits: true}
}

// CrownJobCheckPerUserAlone returns a CannotStartError if the per-user limits of the given limits do not allow the job
// even when its member has nothing else in the queue: it requests more of a resource than perUser.resources allows.
func CrownJobCheckPerUserAlone(workspace string, limits *clv1alpha1.QueueLimits, requests corev1.ResourceList) error {
	if result := CrownJobPerUserFits(limits, requests, 0, nil); !result.Fits && result.Resource != "" {
		return NewCannotStartError("The job asks for %s of %s, but one member of workspace %s may use at most %s of it at once.",
			result.Requested.String(), result.Resource, workspace, result.Limit.String())
	}
	return nil
}

// CrownJobHeldBefore returns whether the held CrownJob a is released before the held CrownJob b of the same member:
// the one created first, then by name.
func CrownJobHeldBefore(a, b *clv1alpha2.CrownJob) bool {
	if !a.CreationTimestamp.Equal(&b.CreationTimestamp) {
		return a.CreationTimestamp.Before(&b.CreationTimestamp)
	}
	return a.Name < b.Name
}

// CrownJobSortHeld sorts the held CrownJobs of a member in the order in which they are released.
func CrownJobSortHeld(crownJobs []clv1alpha2.CrownJob) {
	sort.SliceStable(crownJobs, func(i, j int) bool { return CrownJobHeldBefore(&crownJobs[i], &crownJobs[j]) })
}
