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
	"encoding/json"
	"errors"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/utils/ptr"

	clv1alpha1 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha1"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
)

var _ = Describe("Kueue objects forging", func() {
	var workspace clv1alpha1.Workspace

	BeforeEach(func() {
		workspace = clv1alpha1.Workspace{
			ObjectMeta: metav1.ObjectMeta{Name: "ws", UID: "ws-uid"},
			Spec: clv1alpha1.WorkspaceSpec{JobOptions: &clv1alpha1.JobOptions{QueueLimits: clv1alpha1.QueueLimits{
				Limits: map[string]resource.Quantity{
					"nvidia.com/gpu":   resource.MustParse("4"),
					"cpu":              resource.MustParse("8"),
					"amd.com/gpu":      resource.MustParse("1"),
					"example.com/fpga": resource.MustParse("2"),
				},
			}}},
		}
	})

	workspaceOwner := metav1.OwnerReference{
		APIVersion: "crownlabs.polito.it/v1alpha1", Kind: "Workspace", Name: "ws", UID: "ws-uid",
		Controller: ptr.To(true), BlockOwnerDeletion: ptr.To(true),
	}

	resourceGroup := func(queue *unstructured.Unstructured) map[string]interface{} {
		groups, found, err := unstructured.NestedSlice(queue.Object, "spec", "resourceGroups")
		Expect(err).ToNot(HaveOccurred())
		Expect(found).To(BeTrue())
		Expect(groups).To(HaveLen(1))
		return groups[0].(map[string]interface{})
	}

	flavorResources := func(group map[string]interface{}) []interface{} {
		flavors := group["flavors"].([]interface{})
		Expect(flavors).To(HaveLen(1))
		flavor := flavors[0].(map[string]interface{})
		Expect(flavor["name"]).To(Equal("crownlabs-default"))
		return flavor["resources"].([]interface{})
	}

	Describe("The forge.KueueClusterQueue function", func() {
		When("limits does not list memory", func() {
			It("Should cover cpu, memory, then the other keys sorted, with memory at the no-limit value", func() {
				queue := forge.KueueClusterQueue(&workspace)
				Expect(queue.GroupVersionKind()).To(Equal(forge.KueueClusterQueueGVK))
				Expect(queue.GetAPIVersion()).To(Equal("kueue.x-k8s.io/v1beta2"))
				Expect(queue.GetName()).To(Equal("crownlabs-ws"))
				Expect(queue.GetNamespace()).To(BeEmpty())
				Expect(queue.GetOwnerReferences()).To(ConsistOf(workspaceOwner))
				Expect(queue.GetLabels()).To(Equal(map[string]string{"crownlabs.polito.it/managed-by": "crownjob"}))

				group := resourceGroup(queue)
				Expect(group["coveredResources"]).To(Equal([]interface{}{"cpu", "memory", "amd.com/gpu", "example.com/fpga", "nvidia.com/gpu"}))
				Expect(flavorResources(group)).To(Equal([]interface{}{
					map[string]interface{}{"name": "cpu", "nominalQuota": "8"},
					map[string]interface{}{"name": "memory", "nominalQuota": "100Ti"},
					map[string]interface{}{"name": "amd.com/gpu", "nominalQuota": "1"},
					map[string]interface{}{"name": "example.com/fpga", "nominalQuota": "2"},
					map[string]interface{}{"name": "nvidia.com/gpu", "nominalQuota": "4"},
				}))
			})

			It("Should select the tenant namespaces, use BestEffortFIFO, and set no cohort and no preemption", func() {
				spec, _, err := unstructured.NestedMap(forge.KueueClusterQueue(&workspace).Object, "spec")
				Expect(err).ToNot(HaveOccurred())
				Expect(spec).To(HaveKeyWithValue("namespaceSelector", map[string]interface{}{
					"matchLabels": map[string]interface{}{"crownlabs.polito.it/type": "tenant"},
				}))
				Expect(spec).To(HaveKeyWithValue("queueingStrategy", "BestEffortFIFO"))
				Expect(spec).ToNot(HaveKey("cohortName"))
				Expect(spec).ToNot(HaveKey("preemption"))
				Expect(spec).To(HaveLen(3))
			})
		})

		When("limits lists neither cpu nor memory", func() {
			BeforeEach(func() {
				workspace.Spec.JobOptions.QueueLimits.Limits = map[string]resource.Quantity{"nvidia.com/gpu": resource.MustParse("2")}
			})

			It("Should still cover cpu and memory, at the no-limit values", func() {
				group := resourceGroup(forge.KueueClusterQueue(&workspace))
				Expect(group["coveredResources"]).To(Equal([]interface{}{"cpu", "memory", "nvidia.com/gpu"}))
				Expect(flavorResources(group)).To(Equal([]interface{}{
					map[string]interface{}{"name": "cpu", "nominalQuota": "10k"},
					map[string]interface{}{"name": "memory", "nominalQuota": "100Ti"},
					map[string]interface{}{"name": "nvidia.com/gpu", "nominalQuota": "2"},
				}))
			})
		})

		When("limits lists both cpu and memory", func() {
			BeforeEach(func() {
				workspace.Spec.JobOptions.QueueLimits.Limits = map[string]resource.Quantity{
					"memory": resource.MustParse("6Gi"), "cpu": resource.MustParse("1"),
				}
			})

			It("Should cover only cpu and memory, with the limits values", func() {
				group := resourceGroup(forge.KueueClusterQueue(&workspace))
				Expect(group["coveredResources"]).To(Equal([]interface{}{"cpu", "memory"}))
				Expect(flavorResources(group)).To(Equal([]interface{}{
					map[string]interface{}{"name": "cpu", "nominalQuota": "1"},
					map[string]interface{}{"name": "memory", "nominalQuota": "6Gi"},
				}))
			})
		})

		When("limits is empty", func() {
			BeforeEach(func() { workspace.Spec.JobOptions.QueueLimits.Limits = nil })

			It("Should cover cpu and memory at the no-limit values", func() {
				group := resourceGroup(forge.KueueClusterQueue(&workspace))
				Expect(group["coveredResources"]).To(Equal([]interface{}{"cpu", "memory"}))
			})
		})
	})

	Describe("The forge.CrownJobQueueName and forge.CrownJobPriorityClassName functions", func() {
		It("Should prefix the name of the workspace", func() {
			Expect(forge.CrownJobQueueName("ws")).To(Equal("crownlabs-ws"))
			Expect(forge.CrownJobPriorityClassName("ws")).To(Equal("workspace-ws"))
		})

		It("Should use prefixes of the same length, so that one length check of the workspace name covers both names", func() {
			Expect(forge.CrownJobPriorityClassPrefix).To(HaveLen(len(forge.CrownJobQueuePrefix)))
		})
	})

	Describe("The forge.CrownJobCheckWorkspaceName function", func() {
		It("Should accept a workspace name of at most 53 characters: both names then fit in a label value", func() {
			name := strings.Repeat("w", 53)
			Expect(forge.CrownJobQueueName(name)).To(HaveLen(63))
			Expect(forge.CrownJobPriorityClassName(name)).To(HaveLen(63))
			Expect(forge.CrownJobCheckWorkspaceName(name)).To(Succeed())
			Expect(forge.CrownJobCheckWorkspaceName("ws")).To(Succeed())
		})

		It("Should refuse a longer workspace name, with a message that names the job queue and the priority class", func() {
			name := strings.Repeat("w", 54)
			err := forge.CrownJobCheckWorkspaceName(name)
			var cannotStart *forge.CannotStartError
			Expect(errors.As(err, &cannotStart)).To(BeTrue())
			Expect(err).To(MatchError("The name of the workspace " + name + " is too long for its job queue (crownlabs-" + name +
				") and its job priority class (workspace-" + name + ")."))
		})
	})

	Describe("The forge.KueueWorkloadPriorityClass function", func() {
		It("Should forge the class workspace-<name>, owned by the workspace, with the managed-by label and a description", func() {
			class := forge.KueueWorkloadPriorityClass(&workspace)
			Expect(class.GroupVersionKind()).To(Equal(forge.KueueWorkloadPriorityClassGVK))
			Expect(class.GetName()).To(Equal("workspace-ws"))
			Expect(class.GetNamespace()).To(BeEmpty())
			Expect(class.GetLabels()).To(Equal(map[string]string{"crownlabs.polito.it/managed-by": "crownjob"}))
			Expect(class.GetOwnerReferences()).To(ConsistOf(workspaceOwner))
			Expect(class.Object["description"]).To(Equal("The priority of the jobs of the CrownLabs workspace ws."))
			// The class has no spec: only these fields, and the value.
			Expect(class.Object).To(HaveLen(5))
		})

		It("Should use 100, the default of the CRD, when the jobOptions set no priority", func() {
			Expect(workspace.Spec.JobOptions.Priority).To(BeNil())
			Expect(forge.KueueWorkloadPriorityClass(&workspace).Object["value"]).To(Equal(int64(100)))
		})

		DescribeTable("Using the priority of the jobOptions as the value",
			func(priority int32) {
				workspace.Spec.JobOptions.Priority = ptr.To(priority)
				Expect(forge.KueueWorkloadPriorityClass(&workspace).Object["value"]).To(Equal(int64(priority)))
			},
			Entry("0, which is not the same as no priority", int32(0)),
			Entry("500", int32(500)),
			Entry("10000, the maximum", int32(10000)),
		)
	})

	Describe("The forge.KueueLocalQueue function", func() {
		It("Should forge the LocalQueue in the given namespace, pointing to the ClusterQueue of the workspace", func() {
			queue := forge.KueueLocalQueue(&workspace, "tenant-student")
			Expect(queue.GroupVersionKind()).To(Equal(forge.KueueLocalQueueGVK))
			Expect(queue.GetName()).To(Equal("crownlabs-ws"))
			Expect(queue.GetNamespace()).To(Equal("tenant-student"))
			Expect(queue.GetOwnerReferences()).To(ConsistOf(workspaceOwner))
			Expect(queue.Object["spec"]).To(Equal(map[string]interface{}{"clusterQueue": "crownlabs-ws"}))
		})
	})

	Describe("The forge.KueueResourceFlavor function", func() {
		It("Should forge the crownlabs-default ResourceFlavor with an empty spec and no owner", func() {
			flavor := forge.KueueResourceFlavor()
			Expect(flavor.GroupVersionKind()).To(Equal(forge.KueueResourceFlavorGVK))
			Expect(flavor.GetName()).To(Equal("crownlabs-default"))
			Expect(flavor.GetOwnerReferences()).To(BeEmpty())
			Expect(flavor.Object["spec"]).To(Equal(map[string]interface{}{}))
		})
	})

	Describe("The forge.WorkspaceQueueReadyStatus function", func() {
		It("Should forge only apiVersion, kind, metadata.name and status.conditions, with the given condition", func() {
			transition := metav1.NewTime(time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC))
			obj, err := forge.WorkspaceQueueReadyStatus("ws", &metav1.Condition{
				Type: clv1alpha1.WorkspaceConditionQueueReady, Status: metav1.ConditionFalse, Reason: "NameTooLong",
				Message: "too long", ObservedGeneration: 3, LastTransitionTime: transition,
			})
			Expect(err).ToNot(HaveOccurred())
			Expect(obj.Object).To(Equal(map[string]interface{}{
				"apiVersion": "crownlabs.polito.it/v1alpha1",
				"kind":       "Workspace",
				"metadata":   map[string]interface{}{"name": "ws"},
				"status": map[string]interface{}{"conditions": []interface{}{map[string]interface{}{
					"type": "QueueReady", "status": "False", "reason": "NameTooLong", "message": "too long",
					"observedGeneration": int64(3), "lastTransitionTime": "2026-11-30T10:00:00Z",
				}}},
			}))
			raw, err := json.Marshal(obj)
			Expect(err).ToNot(HaveOccurred())
			for _, field := range []string{`"spec"`, `"namespace"`, `"ready"`, `"subscription"`} {
				Expect(string(raw)).ToNot(ContainSubstring(field))
			}
		})

		It("Should forge an empty list of conditions when the condition is nil, so that an apply removes it", func() {
			obj, err := forge.WorkspaceQueueReadyStatus("ws", nil)
			Expect(err).ToNot(HaveOccurred())
			Expect(obj.GetName()).To(Equal("ws"))
			Expect(obj.Object["status"]).To(Equal(map[string]interface{}{"conditions": []interface{}{}}))
			Expect(obj.Object).To(HaveLen(4))
		})
	})
})
