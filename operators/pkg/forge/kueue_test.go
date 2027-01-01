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

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	kueuev1beta2 "sigs.k8s.io/kueue/apis/kueue/v1beta2"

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

	// sent returns the object that an apply sends to the API server: the apply configuration marshaled to JSON, read
	// back as a map, so that every field it holds is compared, and no other.
	sent := func(applyConfiguration interface{}) map[string]interface{} {
		raw, err := json.Marshal(applyConfiguration)
		ExpectWithOffset(1, err).ToNot(HaveOccurred())
		obj := map[string]interface{}{}
		ExpectWithOffset(1, json.Unmarshal(raw, &obj)).To(Succeed())
		return obj
	}

	workspaceOwner := map[string]interface{}{
		"apiVersion": "crownlabs.polito.it/v1alpha1", "kind": "Workspace", "name": "ws", "uid": "ws-uid",
		"controller": true, "blockOwnerDeletion": true,
	}
	managedBy := map[string]interface{}{"crownlabs.polito.it/managed-by": "crownjob"}

	// clusterQueue returns what the apply of the ClusterQueue of the workspace sends, with the given covered resources
	// and nominal quotas (pairs of name and quota).
	clusterQueue := func(quotas ...string) map[string]interface{} {
		covered := []interface{}{}
		resources := []interface{}{}
		for i := 0; i < len(quotas); i += 2 {
			covered = append(covered, quotas[i])
			resources = append(resources, map[string]interface{}{"name": quotas[i], "nominalQuota": quotas[i+1]})
		}
		return map[string]interface{}{
			"apiVersion": "kueue.x-k8s.io/v1beta2",
			"kind":       "ClusterQueue",
			"metadata": map[string]interface{}{
				"name": "crownlabs-ws", "labels": managedBy, "ownerReferences": []interface{}{workspaceOwner},
			},
			"spec": map[string]interface{}{
				"namespaceSelector": map[string]interface{}{"matchLabels": map[string]interface{}{"crownlabs.polito.it/type": "tenant"}},
				"queueingStrategy":  "BestEffortFIFO",
				"resourceGroups": []interface{}{map[string]interface{}{
					"coveredResources": covered,
					"flavors":          []interface{}{map[string]interface{}{"name": "crownlabs-default", "resources": resources}},
				}},
			},
		}
	}

	Describe("The forge.KueueClusterQueue function", func() {
		When("limits does not list memory", func() {
			It("Should cover cpu, memory, then the other keys sorted, with memory at the no-limit value", func() {
				Expect(sent(forge.KueueClusterQueue(&workspace))).To(Equal(clusterQueue(
					"cpu", "8", "memory", "100Ti", "amd.com/gpu", "1", "example.com/fpga", "2", "nvidia.com/gpu", "4")))
			})

			It("Should select the tenant namespaces, use BestEffortFIFO, and set no cohort and no preemption", func() {
				queue := forge.KueueClusterQueue(&workspace)
				Expect(*queue.Spec.QueueingStrategy).To(Equal(kueuev1beta2.BestEffortFIFO))
				Expect(queue.Spec.NamespaceSelector.MatchLabels).To(Equal(map[string]string{"crownlabs.polito.it/type": "tenant"}))
				Expect(queue.Spec.CohortName).To(BeNil())
				Expect(queue.Spec.Preemption).To(BeNil())
				Expect(sent(queue)["spec"]).To(HaveLen(3))
			})
		})

		When("limits lists neither cpu nor memory", func() {
			BeforeEach(func() {
				workspace.Spec.JobOptions.QueueLimits.Limits = map[string]resource.Quantity{"nvidia.com/gpu": resource.MustParse("2")}
			})

			It("Should still cover cpu and memory, at the no-limit values", func() {
				Expect(sent(forge.KueueClusterQueue(&workspace))).To(Equal(clusterQueue(
					"cpu", "10k", "memory", "100Ti", "nvidia.com/gpu", "2")))
			})
		})

		When("limits lists both cpu and memory", func() {
			BeforeEach(func() {
				workspace.Spec.JobOptions.QueueLimits.Limits = map[string]resource.Quantity{
					"memory": resource.MustParse("6Gi"), "cpu": resource.MustParse("1"),
				}
			})

			It("Should cover only cpu and memory, with the limits values", func() {
				Expect(sent(forge.KueueClusterQueue(&workspace))).To(Equal(clusterQueue("cpu", "1", "memory", "6Gi")))
			})
		})

		When("limits is empty", func() {
			BeforeEach(func() { workspace.Spec.JobOptions.QueueLimits.Limits = nil })

			It("Should cover cpu and memory at the no-limit values", func() {
				Expect(sent(forge.KueueClusterQueue(&workspace))).To(Equal(clusterQueue("cpu", "10k", "memory", "100Ti")))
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
			Expect(sent(forge.KueueWorkloadPriorityClass(&workspace))).To(Equal(map[string]interface{}{
				"apiVersion": "kueue.x-k8s.io/v1beta2",
				"kind":       "WorkloadPriorityClass",
				"metadata": map[string]interface{}{
					"name": "workspace-ws", "labels": managedBy, "ownerReferences": []interface{}{workspaceOwner},
				},
				// The class has no spec: only these fields.
				"value":       float64(100),
				"description": "The priority of the jobs of the CrownLabs workspace ws.",
			}))
		})

		It("Should use 100, the default of the CRD, when the jobOptions set no priority", func() {
			Expect(workspace.Spec.JobOptions.Priority).To(BeNil())
			Expect(forge.KueueWorkloadPriorityClass(&workspace).Value).To(Equal(ptr.To[int32](100)))
		})

		DescribeTable("Using the priority of the jobOptions as the value",
			func(priority int32) {
				workspace.Spec.JobOptions.Priority = ptr.To(priority)
				Expect(forge.KueueWorkloadPriorityClass(&workspace).Value).To(Equal(ptr.To(priority)))
			},
			Entry("0, which is not the same as no priority", int32(0)),
			Entry("500", int32(500)),
			Entry("10000, the maximum", int32(10000)),
		)
	})

	Describe("The forge.KueueLocalQueue function", func() {
		It("Should forge the LocalQueue in the given namespace, pointing to the ClusterQueue of the workspace", func() {
			Expect(sent(forge.KueueLocalQueue(&workspace, "tenant-student"))).To(Equal(map[string]interface{}{
				"apiVersion": "kueue.x-k8s.io/v1beta2",
				"kind":       "LocalQueue",
				"metadata": map[string]interface{}{
					"name": "crownlabs-ws", "namespace": "tenant-student", "labels": managedBy,
					"ownerReferences": []interface{}{workspaceOwner},
				},
				"spec": map[string]interface{}{"clusterQueue": "crownlabs-ws"},
			}))
		})
	})

	Describe("The forge.KueueResourceFlavor function", func() {
		It("Should forge the crownlabs-default ResourceFlavor with an empty spec and no owner", func() {
			flavor := forge.KueueResourceFlavor()
			Expect(flavor.Name).To(Equal("crownlabs-default"))
			Expect(flavor.Labels).To(Equal(map[string]string{"crownlabs.polito.it/managed-by": "crownjob"}))
			Expect(flavor.OwnerReferences).To(BeEmpty())
			Expect(flavor.Spec).To(Equal(kueuev1beta2.ResourceFlavorSpec{}))
		})
	})
})
