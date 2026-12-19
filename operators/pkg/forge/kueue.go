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

// KueueClusterQueue forges the ClusterQueue of the job queue of the given Workspace, from the queueLimits of its
// jobOptions. It admits the jobs of the tenant namespaces, in BestEffortFIFO order, without cohort and without preemption.
func KueueClusterQueue(workspace *clv1alpha1.Workspace) *kueueac.ClusterQueueApplyConfiguration {
	var limits *clv1alpha1.QueueLimits
	if workspace.Spec.JobOptions != nil {
		limits = &workspace.Spec.JobOptions.QueueLimits
	}
	quotas := KueueQueueQuotas(limits)

	covered := make([]corev1.ResourceName, 0, len(quotas))
	resources := make([]*kueueac.ResourceQuotaApplyConfiguration, 0, len(quotas))
	for i := range quotas {
		covered = append(covered, quotas[i].Name)
		resources = append(resources, kueueac.ResourceQuota().WithName(quotas[i].Name).WithNominalQuota(quotas[i].Quota))
	}

	return kueueac.ClusterQueue(CrownJobQueueName(workspace.Name)).
		WithLabels(crownJobManagedByLabels()).
		WithOwnerReferences(workspaceOwnerReference(workspace)).
		WithSpec(kueueac.ClusterQueueSpec().
			WithNamespaceSelector(metav1ac.LabelSelector().WithMatchLabels(map[string]string{
				LabelTypeKey: CrownJobTenantNamespaceSelectorValue,
			})).
			WithQueueingStrategy(kueuev1beta2.BestEffortFIFO).
			WithResourceGroups(kueueac.ResourceGroup().
				WithCoveredResources(covered...).
				WithFlavors(kueueac.FlavorQuotas().
					WithName(CrownJobResourceFlavor).
					WithResources(resources...))))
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
