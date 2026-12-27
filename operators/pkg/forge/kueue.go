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
	"fmt"
	"sort"
	"strings"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/validation"
	metav1ac "k8s.io/client-go/applyconfigurations/meta/v1"
	kueuev1beta2 "sigs.k8s.io/kueue/apis/kueue/v1beta2"
	kueueac "sigs.k8s.io/kueue/client-go/applyconfiguration/kueue/v1beta2"

	clv1alpha1 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha1"
)

// The Kueue objects are forged with the Go types of Kueue (sigs.k8s.io/kueue/apis/kueue/v1beta2) and their apply
// configurations, so that a change of the Kueue API is checked by the compiler.

const (
	// CrownJobFieldManager -> the field manager used to apply the Kueue objects.
	CrownJobFieldManager = "crownlabs-crownjob"
	// CrownJobQueuePrefix -> the prefix of the name of the ClusterQueue and LocalQueue of a Workspace.
	CrownJobQueuePrefix = "crownlabs-"
	// CrownJobPriorityClassPrefix -> the prefix of the name of the WorkloadPriorityClass of the jobs of a Workspace.
	CrownJobPriorityClassPrefix = "workspace-"
	// CrownJobDefaultPriority -> the priority of the jobs of a Workspace whose jobOptions set none (the default of the CRD).
	CrownJobDefaultPriority int32 = 100
	// CrownJobResourceFlavor -> the name of the ResourceFlavor used by every job queue.
	CrownJobResourceFlavor = "crownlabs-default"
	// CrownJobCohortName -> the name of the root Cohort of the job queues, which holds the shared pool of the job
	// capacity. It exists only when the operator runs with a job capacity.
	CrownJobCohortName = "crownlabs-jobs"
	// CrownJobTenantNamespaceSelectorValue -> the value of the type label of the namespaces that can use a job queue.
	CrownJobTenantNamespaceSelectorValue = labelTypeTenantValue

	labelManagedByCrownJobValue = "crownjob"
)

var (
	// KueueNoLimitCPU -> the nominal quota of cpu in a job queue whose limits do not list it.
	// Kueue holds for ever a workload that requests a resource its ClusterQueue does not cover,
	// so cpu and memory are always covered, with a value that no job reaches.
	KueueNoLimitCPU = resource.MustParse("10000")
	// KueueNoLimitMemory -> the nominal quota of memory in a job queue whose limits do not list it (see KueueNoLimitCPU).
	KueueNoLimitMemory = resource.MustParse("100Ti")
)

// KueueQueueQuota is the nominal quota of one resource in the job queue of a Workspace.
type KueueQueueQuota struct {
	Name  corev1.ResourceName
	Quota resource.Quantity
}

// CrownJobResourceList parses the job capacity, or the default bounds of one job, written as resource=quantity,... (e.g.,
// cpu=64,memory=256Gi,nvidia.com/gpu=8), with MapFromKVString: an empty string is no resource. A quantity that cannot be
// parsed, or that is negative, is an error.
func CrownJobResourceList(raw string) (corev1.ResourceList, error) {
	pairs, err := MapFromKVString(raw)
	if err != nil {
		return nil, err
	}
	resources := corev1.ResourceList{}
	for name, value := range pairs {
		quantity, err := resource.ParseQuantity(value)
		if err != nil {
			return nil, fmt.Errorf("invalid quantity %q of %s: %w", value, name, err)
		}
		if quantity.Sign() < 0 {
			return nil, fmt.Errorf("negative quantity %s of %s", value, name)
		}
		resources[corev1.ResourceName(name)] = quantity
	}
	return resources, nil
}

// CrownJobQueueName returns the name of the ClusterQueue and of the LocalQueues of the given Workspace.
func CrownJobQueueName(workspace string) string {
	return CrownJobQueuePrefix + workspace
}

// CrownJobPriorityClassName returns the name of the WorkloadPriorityClass of the jobs of the given Workspace.
func CrownJobPriorityClassName(workspace string) string {
	return CrownJobPriorityClassPrefix + workspace
}

// CrownJobCheckWorkspaceName checks that the names of the job queue and of the priority class of the given Workspace can
// be label values, since each Job names both in a label: the name of the Workspace must not be too long.
func CrownJobCheckWorkspaceName(workspace string) error {
	for _, name := range []string{CrownJobQueueName(workspace), CrownJobPriorityClassName(workspace)} {
		if msgs := validation.IsValidLabelValue(name); len(msgs) > 0 {
			return NewCannotStartError("The name of the workspace %s is too long for its job queue (%s) and its job priority class (%s).",
				workspace, CrownJobQueueName(workspace), CrownJobPriorityClassName(workspace))
		}
	}
	return nil
}

// KueueQueueQuotas returns the resources covered by a job queue with the given limits, with their nominal quota:
// cpu and memory first (always covered, see KueueNoLimitCPU), then the other keys of limits, sorted.
func KueueQueueQuotas(limits *clv1alpha1.QueueLimits) []KueueQueueQuota {
	var limitQuotas map[string]resource.Quantity
	if limits != nil {
		limitQuotas = limits.Limits
	}

	quotaOrDefault := func(name corev1.ResourceName, def resource.Quantity) resource.Quantity {
		if quota, found := limitQuotas[name.String()]; found {
			return quota.DeepCopy()
		}
		return def.DeepCopy()
	}

	quotas := []KueueQueueQuota{
		{Name: corev1.ResourceCPU, Quota: quotaOrDefault(corev1.ResourceCPU, KueueNoLimitCPU)},
		{Name: corev1.ResourceMemory, Quota: quotaOrDefault(corev1.ResourceMemory, KueueNoLimitMemory)},
	}

	others := make([]string, 0, len(limitQuotas))
	for name := range limitQuotas {
		if name != corev1.ResourceCPU.String() && name != corev1.ResourceMemory.String() {
			others = append(others, name)
		}
	}
	sort.Strings(others)
	for _, name := range others {
		quotas = append(quotas, KueueQueueQuota{Name: corev1.ResourceName(name), Quota: limitQuotas[name].DeepCopy()})
	}

	return quotas
}

// KueueResourceFlavor forges the ResourceFlavor used by every job queue (with an empty spec).
func KueueResourceFlavor() *kueuev1beta2.ResourceFlavor {
	return &kueuev1beta2.ResourceFlavor{
		ObjectMeta: metav1.ObjectMeta{Name: CrownJobResourceFlavor, Labels: crownJobManagedByLabels()},
	}
}

// KueueResourceQuota is the quota of one resource in the ClusterQueue of a job queue, or in the root Cohort of the job
// queues (the shared pool).
type KueueResourceQuota struct {
	Name    corev1.ResourceName
	Nominal resource.Quantity
	// BorrowingLimit is nil when unset: no limit (the root Cohort never has one), or no Cohort at all.
	BorrowingLimit *resource.Quantity
}

// The job queues of the Workspaces share one pool of resources, the job capacity (--crownjob-capacity), through the
// root Cohort of Kueue CrownJobCohortName. For each resource of the capacity:
//   - the nominal quota of the Cohort is the shared pool: the capacity, minus the requests in force of all the job queues;
//   - the nominal quota of the ClusterQueue of each Workspace is its requests in force (0 if absent), and its borrowing
//     limit is its limits in force minus its requests (unset when the limits do not list cpu or memory). Its lending
//     limit is unset: an idle reservation is lent to the other Workspaces, and comes back as their jobs end (no job is
//     ever stopped).
//
// A resource outside the capacity is not shared: the nominal quota of each ClusterQueue is its limits, and it never
// borrows it. Without a capacity (the default), nothing is shared, and the ClusterQueues have no Cohort.

// KueueClusterQueueQuotas returns the quotas of the ClusterQueue of a job queue with the given limits in force (nil:
// none), for the given job capacity (empty: nothing is shared). The resources are those of KueueQueueQuotas, in the
// same order: without a capacity, the nominal quota of each is the most the jobs of the Workspace may use at once, and
// no borrowing limit is set.
func KueueClusterQueueQuotas(limits *clv1alpha1.QueueLimits, capacity corev1.ResourceList) []KueueResourceQuota {
	var listed, requests map[string]resource.Quantity
	if limits != nil {
		listed, requests = limits.Limits, limits.Requests
	}

	maxima := KueueQueueQuotas(limits)
	quotas := make([]KueueResourceQuota, 0, len(maxima))
	for i := range maxima {
		quota := KueueResourceQuota{Name: maxima[i].Name, Nominal: maxima[i].Quota.DeepCopy()}
		if len(capacity) > 0 {
			if _, shared := capacity[quota.Name]; shared {
				requested := requests[quota.Name.String()]
				quota.Nominal = requested.DeepCopy()
				if limit, found := listed[quota.Name.String()]; found {
					borrowing := limit.DeepCopy()
					borrowing.Sub(requested)
					quota.BorrowingLimit = &borrowing
				}
			} else {
				quota.BorrowingLimit = ptrQuantity(resource.Quantity{})
			}
		}
		quotas = append(quotas, quota)
	}
	return quotas
}

// KueueCohortQuotas returns the quotas of the root Cohort of the job queues, for the given job capacity, when the job
// queues together request the given resources (the nominal quotas of their ClusterQueues): for each resource of the
// capacity (cpu and memory first, then the others sorted), the capacity minus the requests, and 0 if they exceed it.
func KueueCohortQuotas(capacity, requested corev1.ResourceList) []KueueResourceQuota {
	quotas := make([]KueueResourceQuota, 0, len(capacity))
	for _, name := range kueueCapacityOrder(capacity) {
		pool := capacity[name].DeepCopy()
		pool.Sub(requested[name])
		if pool.Sign() < 0 {
			pool = resource.Quantity{}
		}
		quotas = append(quotas, KueueResourceQuota{Name: name, Nominal: pool})
	}
	return quotas
}

// KueueSharedRequests returns the requests of the given quotas of a ClusterQueue that are shared through the root
// Cohort: the nominal quotas of the resources of the given capacity.
func KueueSharedRequests(quotas []KueueResourceQuota, capacity corev1.ResourceList) corev1.ResourceList {
	requests := corev1.ResourceList{}
	for i := range quotas {
		if _, shared := capacity[quotas[i].Name]; shared {
			requests[quotas[i].Name] = quotas[i].Nominal.DeepCopy()
		}
	}
	return requests
}

// KueueRequestsAboveLimits returns the first resource (cpu, memory, then the others sorted) whose requests exceed its
// limits, among the given limits in force, with the two values; found is false when the requests are within the limits.
// The limits of cpu and memory are their no-limit values when not listed; any other resource that the limits do not
// list cannot be requested at all (the job queue does not cover it), and its limit is reported as not listed.
func KueueRequestsAboveLimits(limits *clv1alpha1.QueueLimits) (name corev1.ResourceName, requested resource.Quantity, limit *resource.Quantity, found bool) {
	if limits == nil || len(limits.Requests) == 0 {
		return "", resource.Quantity{}, nil, false
	}
	maxima := map[corev1.ResourceName]resource.Quantity{}
	for _, quota := range KueueQueueQuotas(limits) {
		maxima[quota.Name] = quota.Quota
	}
	requests := corev1.ResourceList{}
	for key, quantity := range limits.Requests {
		requests[corev1.ResourceName(key)] = quantity
	}
	for _, name := range kueueCapacityOrder(requests) {
		requested := requests[name]
		maximum, listed := maxima[name]
		if !listed {
			return name, requested.DeepCopy(), nil, requested.Sign() > 0
		}
		if requested.Cmp(maximum) > 0 {
			return name, requested.DeepCopy(), &maximum, true
		}
	}
	return "", resource.Quantity{}, nil, false
}

// KueueRequestsMissing returns the resources of the given capacity that the requests of the given limits in force list
// (reserved), and those of cpu and memory that they leave out (missing), although the job queues share them and every job
// asks for them; both are empty when nothing is missing. When a resource becomes free, Kueue admits the jobs that borrow
// nothing first, and a job borrows as soon as one of its resources is above the requests of its Workspace: with only its
// GPUs reserved, every job of a Workspace would borrow its cpu and memory, and the reservation would give no precedence.
func KueueRequestsMissing(limits *clv1alpha1.QueueLimits, capacity corev1.ResourceList) (reserved, missing []corev1.ResourceName) {
	if limits == nil {
		return nil, nil
	}
	for _, name := range kueueCapacityOrder(capacity) {
		requested := limits.Requests[name.String()]
		switch {
		case requested.Sign() > 0:
			reserved = append(reserved, name)
		case name == corev1.ResourceCPU || name == corev1.ResourceMemory:
			missing = append(missing, name)
		}
	}
	if len(reserved) == 0 || len(missing) == 0 {
		return nil, nil
	}
	return reserved, missing
}

// KueueRequestsNotFitting returns the first resource of the given capacity (cpu, memory, then the others sorted) whose
// requests grow from the current quotas of a ClusterQueue (nil: a new one) to the desired ones and do not fit: the
// other members of the root Cohort already request the given resources, and the capacity cannot hold both. It returns
// what the desired quotas request and what the others leave free; found is false when the requests fit. Requests that
// do not grow always fit: when the capacity is lowered below what the job queues request, they keep their quotas.
func KueueRequestsNotFitting(capacity, others corev1.ResourceList, current, desired []KueueResourceQuota) (name corev1.ResourceName,
	requested, free resource.Quantity, found bool) {
	nominal := func(quotas []KueueResourceQuota, name corev1.ResourceName) resource.Quantity {
		for i := range quotas {
			if quotas[i].Name == name {
				return quotas[i].Nominal
			}
		}
		return resource.Quantity{}
	}
	for _, name := range kueueCapacityOrder(capacity) {
		requested := nominal(desired, name)
		if requested.Cmp(nominal(current, name)) <= 0 {
			continue
		}
		free := capacity[name].DeepCopy()
		free.Sub(others[name])
		if free.Sign() < 0 {
			free = resource.Quantity{}
		}
		if requested.Cmp(free) > 0 {
			return name, requested.DeepCopy(), free, true
		}
	}
	return "", resource.Quantity{}, resource.Quantity{}, false
}

// KueuePhase1 returns the quotas to apply first when the current quotas of a ClusterQueue or of the root Cohort change
// to the desired ones: for each desired resource, the smaller of the current and the desired nominal quotas, and the
// same for the borrowing limits, where an unset one counts as no limit. A resource with no current quota counts as 0 for
// both. Applying them never raises what any job queue can use: the pool never holds more than the capacity.
func KueuePhase1(current, desired []KueueResourceQuota) []KueueResourceQuota {
	byName := map[corev1.ResourceName]KueueResourceQuota{}
	for i := range current {
		byName[current[i].Name] = current[i]
	}
	phase1 := make([]KueueResourceQuota, 0, len(desired))
	for i := range desired {
		now, found := byName[desired[i].Name]
		if !found {
			now = KueueResourceQuota{Name: desired[i].Name, BorrowingLimit: ptrQuantity(resource.Quantity{})}
		}
		quota := KueueResourceQuota{Name: desired[i].Name, Nominal: minQuantity(now.Nominal, desired[i].Nominal)}
		switch {
		case now.BorrowingLimit == nil && desired[i].BorrowingLimit == nil:
		case now.BorrowingLimit == nil:
			quota.BorrowingLimit = ptrQuantity(*desired[i].BorrowingLimit)
		case desired[i].BorrowingLimit == nil:
			quota.BorrowingLimit = ptrQuantity(*now.BorrowingLimit)
		default:
			quota.BorrowingLimit = ptrQuantity(minQuantity(*now.BorrowingLimit, *desired[i].BorrowingLimit))
		}
		phase1 = append(phase1, quota)
	}
	return phase1
}

// KueueQuotasEqual returns whether two lists of quotas are the same, in the same order.
func KueueQuotasEqual(a, b []KueueResourceQuota) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Name != b[i].Name || a[i].Nominal.Cmp(b[i].Nominal) != 0 || (a[i].BorrowingLimit == nil) != (b[i].BorrowingLimit == nil) ||
			(a[i].BorrowingLimit != nil && a[i].BorrowingLimit.Cmp(*b[i].BorrowingLimit) != 0) {
			return false
		}
	}
	return true
}

// KueueQuotasOf returns the quotas of the job flavor (CrownJobResourceFlavor) in the given resource groups of a
// ClusterQueue or of a Cohort, in order.
func KueueQuotasOf(groups []kueuev1beta2.ResourceGroup) []KueueResourceQuota {
	var quotas []KueueResourceQuota
	for i := range groups {
		for j := range groups[i].Flavors {
			if groups[i].Flavors[j].Name != CrownJobResourceFlavor {
				continue
			}
			for _, quota := range groups[i].Flavors[j].Resources {
				q := KueueResourceQuota{Name: quota.Name, Nominal: quota.NominalQuota.DeepCopy()}
				if quota.BorrowingLimit != nil {
					q.BorrowingLimit = ptrQuantity(*quota.BorrowingLimit)
				}
				quotas = append(quotas, q)
			}
		}
	}
	return quotas
}

// FormatKueueQuotas returns the given quotas as text, for the logs (e.g., "cpu=1/+2 memory=0/-": nominal/borrowing
// limit, "-" when unset).
func FormatKueueQuotas(quotas []KueueResourceQuota) string {
	parts := make([]string, 0, len(quotas))
	for i := range quotas {
		borrowing := "-"
		if quotas[i].BorrowingLimit != nil {
			borrowing = "+" + quotas[i].BorrowingLimit.String()
		}
		parts = append(parts, fmt.Sprintf("%s=%s/%s", quotas[i].Name, quotas[i].Nominal.String(), borrowing))
	}
	return strings.Join(parts, " ")
}

// KueueClusterQueue forges the ClusterQueue of the job queue of the given Workspace, with the given quotas (see
// KueueClusterQueueQuotas). It admits the jobs of the tenant namespaces, in BestEffortFIFO order; with inCohort, it is
// a member of the root Cohort of the job queues. It sets no preemption: Kueue's default, Never, applies.
func KueueClusterQueue(workspace *clv1alpha1.Workspace, quotas []KueueResourceQuota, inCohort bool) *kueueac.ClusterQueueApplyConfiguration {
	covered, resources := kueueResourceQuotas(quotas)
	spec := kueueac.ClusterQueueSpec().
		WithNamespaceSelector(metav1ac.LabelSelector().WithMatchLabels(map[string]string{
			LabelTypeKey: CrownJobTenantNamespaceSelectorValue,
		})).
		WithQueueingStrategy(kueuev1beta2.BestEffortFIFO).
		WithResourceGroups(kueueac.ResourceGroup().
			WithCoveredResources(covered...).
			WithFlavors(kueueac.FlavorQuotas().
				WithName(CrownJobResourceFlavor).
				WithResources(resources...)))
	if inCohort {
		spec = spec.WithCohortName(CrownJobCohortName)
	}

	return kueueac.ClusterQueue(CrownJobQueueName(workspace.Name)).
		WithLabels(crownJobManagedByLabels()).
		WithOwnerReferences(workspaceOwnerReference(workspace)).
		WithSpec(spec)
}

// KueueCohort forges the root Cohort of the job queues, with the nominal quotas of the given quotas (see
// KueueCohortQuotas): a Cohort without a parent has no borrowing limit (Kueue's webhook refuses one), so the borrowing
// limits of the quotas (e.g., the 0 of a resource new in phase 1, see KueuePhase1) are left out. It is not owned by any
// object: it is deleted when the operator runs without a job capacity.
func KueueCohort(quotas []KueueResourceQuota) *kueueac.CohortApplyConfiguration {
	nominal := make([]KueueResourceQuota, len(quotas))
	for i := range quotas {
		nominal[i] = KueueResourceQuota{Name: quotas[i].Name, Nominal: quotas[i].Nominal}
	}
	covered, resources := kueueResourceQuotas(nominal)
	return kueueac.Cohort(CrownJobCohortName).
		WithLabels(crownJobManagedByLabels()).
		WithSpec(kueueac.CohortSpec().
			WithResourceGroups(kueueac.ResourceGroup().
				WithCoveredResources(covered...).
				WithFlavors(kueueac.FlavorQuotas().
					WithName(CrownJobResourceFlavor).
					WithResources(resources...))))
}

// kueueResourceQuotas returns the covered resources and the resource quotas of the given quotas, in order.
func kueueResourceQuotas(quotas []KueueResourceQuota) ([]corev1.ResourceName, []*kueueac.ResourceQuotaApplyConfiguration) {
	covered := make([]corev1.ResourceName, 0, len(quotas))
	resources := make([]*kueueac.ResourceQuotaApplyConfiguration, 0, len(quotas))
	for i := range quotas {
		covered = append(covered, quotas[i].Name)
		quota := kueueac.ResourceQuota().WithName(quotas[i].Name).WithNominalQuota(quotas[i].Nominal)
		if quotas[i].BorrowingLimit != nil {
			quota = quota.WithBorrowingLimit(*quotas[i].BorrowingLimit)
		}
		resources = append(resources, quota)
	}
	return covered, resources
}

// kueueCapacityOrder returns the resources of the given capacity: cpu and memory first, then the others sorted.
func kueueCapacityOrder(capacity corev1.ResourceList) []corev1.ResourceName {
	var names []corev1.ResourceName
	for _, name := range []corev1.ResourceName{corev1.ResourceCPU, corev1.ResourceMemory} {
		if _, found := capacity[name]; found {
			names = append(names, name)
		}
	}
	others := make([]string, 0, len(capacity))
	for name := range capacity {
		if name != corev1.ResourceCPU && name != corev1.ResourceMemory {
			others = append(others, name.String())
		}
	}
	sort.Strings(others)
	for _, name := range others {
		names = append(names, corev1.ResourceName(name))
	}
	return names
}

// minQuantity returns a copy of the smaller of the two quantities.
func minQuantity(a, b resource.Quantity) resource.Quantity {
	if a.Cmp(b) <= 0 {
		return a.DeepCopy()
	}
	return b.DeepCopy()
}

// ptrQuantity returns a pointer to a copy of the given quantity.
func ptrQuantity(quantity resource.Quantity) *resource.Quantity {
	copied := quantity.DeepCopy()
	return &copied
}

// KueueWorkloadPriorityClass forges the WorkloadPriorityClass of the jobs of the given Workspace: its value is the
// priority of the jobOptions of the Workspace, or CrownJobDefaultPriority if they set none. It orders the jobs in the
// queues of Kueue only: the priority of their pods does not change.
func KueueWorkloadPriorityClass(workspace *clv1alpha1.Workspace) *kueueac.WorkloadPriorityClassApplyConfiguration {
	priority := CrownJobDefaultPriority
	if workspace.Spec.JobOptions != nil && workspace.Spec.JobOptions.Priority != nil {
		priority = *workspace.Spec.JobOptions.Priority
	}

	return kueueac.WorkloadPriorityClass(CrownJobPriorityClassName(workspace.Name)).
		WithLabels(crownJobManagedByLabels()).
		WithOwnerReferences(workspaceOwnerReference(workspace)).
		WithValue(priority).
		WithDescription(fmt.Sprintf("The priority of the jobs of the CrownLabs workspace %s.", workspace.Name))
}

// KueueLocalQueue forges the LocalQueue of the job queue of the given Workspace, in the given (tenant) namespace.
func KueueLocalQueue(workspace *clv1alpha1.Workspace, namespace string) *kueueac.LocalQueueApplyConfiguration {
	return kueueac.LocalQueue(CrownJobQueueName(workspace.Name), namespace).
		WithLabels(crownJobManagedByLabels()).
		WithOwnerReferences(workspaceOwnerReference(workspace)).
		WithSpec(kueueac.LocalQueueSpec().WithClusterQueue(kueuev1beta2.ClusterQueueReference(CrownJobQueueName(workspace.Name))))
}

// CrownJobManagedByLabels returns the labels of the objects that the CrownJob controllers apply: the managed-by label.
func CrownJobManagedByLabels() map[string]string {
	return crownJobManagedByLabels()
}

// crownJobManagedByLabels returns the labels of the objects that the CrownJob controllers apply: the managed-by label.
func crownJobManagedByLabels() map[string]string {
	return map[string]string{LabelManagedByKey: labelManagedByCrownJobValue}
}

// workspaceOwnerReference returns the controller reference to the given Workspace, which owns its Kueue objects.
func workspaceOwnerReference(workspace *clv1alpha1.Workspace) *metav1ac.OwnerReferenceApplyConfiguration {
	return metav1ac.OwnerReference().
		WithAPIVersion(clv1alpha1.GroupVersion.String()).
		WithKind("Workspace").
		WithName(workspace.Name).
		WithUID(workspace.UID).
		WithController(true).
		WithBlockOwnerDeletion(true)
}
