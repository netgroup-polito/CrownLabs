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
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	kueuev1beta2 "sigs.k8s.io/kueue/apis/kueue/v1beta2"
	kueueac "sigs.k8s.io/kueue/client-go/applyconfiguration/kueue/v1beta2"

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

	// noCapacityQueue forges the ClusterQueue of the given workspace without a job capacity, as #1228 does.
	noCapacityQueue := func(ws *clv1alpha1.Workspace) *kueueac.ClusterQueueApplyConfiguration {
		return forge.KueueClusterQueue(ws, forge.KueueClusterQueueQuotas(&ws.Spec.JobOptions.QueueLimits, nil), false)
	}

	Describe("The forge.KueueClusterQueue function", func() {
		When("limits does not list memory", func() {
			It("Should cover cpu, memory, then the other keys sorted, with memory at the no-limit value", func() {
				Expect(sent(noCapacityQueue(&workspace))).To(Equal(clusterQueue(
					"cpu", "8", "memory", "100Ti", "amd.com/gpu", "1", "example.com/fpga", "2", "nvidia.com/gpu", "4")))
			})

			It("Should select the tenant namespaces, use BestEffortFIFO, and set no cohort and no preemption", func() {
				queue := noCapacityQueue(&workspace)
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
				Expect(sent(noCapacityQueue(&workspace))).To(Equal(clusterQueue(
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
				Expect(sent(noCapacityQueue(&workspace))).To(Equal(clusterQueue("cpu", "1", "memory", "6Gi")))
			})
		})

		When("limits is empty", func() {
			BeforeEach(func() { workspace.Spec.JobOptions.QueueLimits.Limits = nil })

			It("Should cover cpu and memory at the no-limit values", func() {
				Expect(sent(noCapacityQueue(&workspace))).To(Equal(clusterQueue("cpu", "10k", "memory", "100Ti")))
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

	Describe("The job capacity", func() {
		q := resource.MustParse
		quota := func(name, nominal string, borrowing ...string) forge.KueueResourceQuota {
			result := forge.KueueResourceQuota{Name: corev1.ResourceName(name), Nominal: q(nominal)}
			if len(borrowing) > 0 {
				b := q(borrowing[0])
				result.BorrowingLimit = &b
			}
			return result
		}
		// equalQuotas compares two lists of quotas by value (resource.Quantity keeps its format).
		equalQuotas := func(got, want []forge.KueueResourceQuota) {
			ExpectWithOffset(1, forge.KueueQuotasEqual(got, want)).To(BeTrue(), "got %s, want %s", forge.FormatKueueQuotas(got), forge.FormatKueueQuotas(want))
		}
		capacity := corev1.ResourceList{"cpu": q("4"), "nvidia.com/gpu": q("2")}
		// cmpQ compares a quantity (copied, so a map value can be given) with the given one.
		cmpQ := func(a resource.Quantity, b string) int { return a.Cmp(q(b)) }

		Describe("The forge.CrownJobResourceList function", func() {
			It("Should parse resource=quantity pairs", func() {
				parsed, err := forge.CrownJobResourceList("cpu=64, memory=256Gi,nvidia.com/gpu=8")
				Expect(err).ToNot(HaveOccurred())
				Expect(parsed).To(HaveLen(3))
				Expect(cmpQ(parsed[corev1.ResourceCPU], "64")).To(Equal(0))
				Expect(cmpQ(parsed[corev1.ResourceMemory], "256Gi")).To(Equal(0))
				Expect(cmpQ(parsed["nvidia.com/gpu"], "8")).To(Equal(0))
			})
			It("Should return no resource for an empty string", func() {
				parsed, err := forge.CrownJobResourceList("")
				Expect(err).ToNot(HaveOccurred())
				Expect(parsed).To(BeEmpty())
			})
			DescribeTable("Should refuse a bad value", func(raw, contains string) {
				_, err := forge.CrownJobResourceList(raw)
				Expect(err).To(MatchError(ContainSubstring(contains)))
			},
				Entry("a quantity that cannot be parsed", "cpu=four", `invalid quantity "four" of cpu`),
				Entry("a negative quantity", "cpu=-1", "negative quantity -1 of cpu"),
				Entry("a pair without =", "cpu", "invalid annotation format"),
			)
		})

		Describe("The forge.KueueClusterQueueQuotas function", func() {
			limits := clv1alpha1.QueueLimits{
				Limits:   map[string]resource.Quantity{"cpu": q("3"), "nvidia.com/gpu": q("2"), "example.com/fpga": q("1")},
				Requests: map[string]resource.Quantity{"cpu": q("1"), "example.com/fpga": q("1")},
			}
			It("Should give a capacity resource its requests as nominal and limits minus requests as borrowing limit", func() {
				equalQuotas(forge.KueueClusterQueueQuotas(&limits, capacity), []forge.KueueResourceQuota{
					quota("cpu", "1", "2"),
					// memory is not in this capacity: its no-limit quota, never borrowed.
					quota("memory", "100Ti", "0"),
					quota("example.com/fpga", "1", "0"),
					quota("nvidia.com/gpu", "0", "2"),
				})
			})
			It("Should leave a resource outside the capacity at its limits, with a borrowing limit of 0", func() {
				shared := corev1.ResourceList{"cpu": q("4"), "memory": q("16Gi")}
				equalQuotas(forge.KueueClusterQueueQuotas(&limits, shared), []forge.KueueResourceQuota{
					quota("cpu", "1", "2"),
					{Name: "memory", Nominal: q("0")},
					quota("example.com/fpga", "1", "0"),
					quota("nvidia.com/gpu", "2", "0"),
				})
			})
			It("Should forge, without a capacity, the quotas of #1228: the limits as nominal, no borrowing limit", func() {
				equalQuotas(forge.KueueClusterQueueQuotas(&limits, nil), []forge.KueueResourceQuota{
					{Name: "cpu", Nominal: q("3")}, {Name: "memory", Nominal: q("100Ti")},
					{Name: "example.com/fpga", Nominal: q("1")}, {Name: "nvidia.com/gpu", Nominal: q("2")},
				})
			})
		})

		Describe("The forge.KueueCohortQuotas function", func() {
			It("Should give the pool the capacity minus the requests, cpu and memory first, then the others sorted", func() {
				equalQuotas(forge.KueueCohortQuotas(corev1.ResourceList{"nvidia.com/gpu": q("2"), "memory": q("8Gi"), "cpu": q("4"), "amd.com/gpu": q("1")},
					corev1.ResourceList{"cpu": q("1500m"), "nvidia.com/gpu": q("2")}),
					[]forge.KueueResourceQuota{{Name: "cpu", Nominal: q("2500m")}, {Name: "memory", Nominal: q("8Gi")},
						{Name: "amd.com/gpu", Nominal: q("1")}, {Name: "nvidia.com/gpu", Nominal: q("0")}})
			})
			It("Should give 0, never a negative quota, when the requests exceed the capacity", func() {
				equalQuotas(forge.KueueCohortQuotas(corev1.ResourceList{"cpu": q("4")}, corev1.ResourceList{"cpu": q("5")}),
					[]forge.KueueResourceQuota{{Name: "cpu", Nominal: q("0")}})
			})
			It("Should count only the requests of the capacity resources (forge.KueueSharedRequests)", func() {
				shared := forge.KueueSharedRequests([]forge.KueueResourceQuota{quota("cpu", "1", "2"), quota("example.com/fpga", "1", "0")}, capacity)
				Expect(shared).To(HaveLen(1))
				Expect(cmpQ(shared[corev1.ResourceCPU], "1")).To(Equal(0))
			})
		})

		Describe("The forge.KueueRequestsAboveLimits function", func() {
			It("Should name the first resource whose requests exceed its limits, cpu and memory first", func() {
				name, requested, limit, found := forge.KueueRequestsAboveLimits(&clv1alpha1.QueueLimits{
					Limits:   map[string]resource.Quantity{"cpu": q("2"), "memory": q("4Gi"), "nvidia.com/gpu": q("1")},
					Requests: map[string]resource.Quantity{"nvidia.com/gpu": q("2"), "memory": q("8Gi")},
				})
				Expect(found).To(BeTrue())
				Expect(name).To(Equal(corev1.ResourceMemory))
				Expect(requested.String()).To(Equal("8Gi"))
				Expect(limit.String()).To(Equal("4Gi"))
			})
			It("Should find nothing when the requests are within the limits, or absent", func() {
				_, _, _, found := forge.KueueRequestsAboveLimits(&clv1alpha1.QueueLimits{
					Limits: map[string]resource.Quantity{"cpu": q("2")}, Requests: map[string]resource.Quantity{"cpu": q("2"), "memory": q("1Ti")},
				})
				Expect(found).To(BeFalse())
				_, _, _, found = forge.KueueRequestsAboveLimits(&clv1alpha1.QueueLimits{Limits: map[string]resource.Quantity{"cpu": q("2")}})
				Expect(found).To(BeFalse())
			})
			It("Should refuse a request of a resource other than cpu and memory that the limits do not list, unless it is 0", func() {
				name, _, limit, found := forge.KueueRequestsAboveLimits(&clv1alpha1.QueueLimits{
					Limits: map[string]resource.Quantity{"cpu": q("2")}, Requests: map[string]resource.Quantity{"nvidia.com/gpu": q("1")},
				})
				Expect(found).To(BeTrue())
				Expect(name).To(Equal(corev1.ResourceName("nvidia.com/gpu")))
				Expect(limit).To(BeNil())
				_, _, _, found = forge.KueueRequestsAboveLimits(&clv1alpha1.QueueLimits{
					Limits: map[string]resource.Quantity{"cpu": q("2")}, Requests: map[string]resource.Quantity{"nvidia.com/gpu": q("0")},
				})
				Expect(found).To(BeFalse())
			})
		})

		Describe("The forge.KueueRequestsMissing function", func() {
			shared := corev1.ResourceList{"cpu": q("64"), "memory": q("256Gi"), "nvidia.com/gpu": q("8")}
			type resources = map[string]resource.Quantity
			type names = []corev1.ResourceName

			DescribeTable("Should return what is reserved, and what of cpu and memory is left out",
				func(capacity corev1.ResourceList, requests resources, expectedReserved, expectedMissing names) {
					reserved, missing := forge.KueueRequestsMissing(&clv1alpha1.QueueLimits{Requests: requests}, capacity)
					Expect(reserved).To(Equal(expectedReserved))
					Expect(missing).To(Equal(expectedMissing))
				},
				Entry("only the GPUs", shared, resources{"nvidia.com/gpu": q("2")}, names{"nvidia.com/gpu"}, names{"cpu", "memory"}),
				Entry("the GPUs and cpu", shared, resources{"nvidia.com/gpu": q("2"), "cpu": q("8")}, names{"cpu", "nvidia.com/gpu"}, names{"memory"}),
				Entry("only cpu", shared, resources{"cpu": q("8")}, names{"cpu"}, names{"memory"}),
				Entry("a quantity of 0 reserves nothing", shared, resources{"nvidia.com/gpu": q("2"), "cpu": q("0"), "memory": q("8Gi")},
					names{"memory", "nvidia.com/gpu"}, names{"cpu"}),
				Entry("everything", shared, resources{"nvidia.com/gpu": q("2"), "cpu": q("8"), "memory": q("32Gi")}, nil, nil),
				Entry("cpu and memory: the jobs without a GPU borrow nothing", shared, resources{"cpu": q("8"), "memory": q("32Gi")}, nil, nil),
				Entry("nothing", shared, nil, nil, nil),
				Entry("only 0", shared, resources{"nvidia.com/gpu": q("0")}, nil, nil),
				Entry("only a resource that is not shared", shared, resources{"example.com/fpga": q("1")}, nil, nil),
				Entry("only the GPUs, and they are all that is shared", corev1.ResourceList{"nvidia.com/gpu": q("8")}, resources{"nvidia.com/gpu": q("2")}, nil, nil),
				Entry("only the GPUs, and no capacity", nil, resources{"nvidia.com/gpu": q("2")}, nil, nil),
			)
			It("Should return nothing without limits", func() {
				reserved, missing := forge.KueueRequestsMissing(nil, shared)
				Expect(reserved).To(BeEmpty())
				Expect(missing).To(BeEmpty())
			})
		})

		Describe("The forge.KueueRequestsNotFitting function", func() {
			others := corev1.ResourceList{"cpu": q("3"), "nvidia.com/gpu": q("2")}
			It("Should name a resource whose requests grow beyond what the others leave free", func() {
				name, requested, free, found := forge.KueueRequestsNotFitting(capacity, others,
					[]forge.KueueResourceQuota{quota("cpu", "1")}, []forge.KueueResourceQuota{quota("cpu", "1"), quota("nvidia.com/gpu", "1")})
				Expect(found).To(BeTrue())
				Expect(name).To(Equal(corev1.ResourceName("nvidia.com/gpu")))
				Expect(requested.String()).To(Equal("1"))
				Expect(free.String()).To(Equal("0"))
			})
			It("Should let requests that do not grow fit, even above the capacity", func() {
				_, _, _, found := forge.KueueRequestsNotFitting(capacity, corev1.ResourceList{"cpu": q("5")},
					[]forge.KueueResourceQuota{quota("cpu", "2")}, []forge.KueueResourceQuota{quota("cpu", "2")})
				Expect(found).To(BeFalse())
			})
			It("Should let requests that grow within what is free fit, and ignore resources outside the capacity", func() {
				_, _, _, found := forge.KueueRequestsNotFitting(capacity, others, nil,
					[]forge.KueueResourceQuota{quota("cpu", "1"), quota("memory", "100Ti"), quota("example.com/fpga", "9")})
				Expect(found).To(BeFalse())
			})
		})

		Describe("The forge.KueuePhase1 function", func() {
			It("Should keep, for each resource, the smaller nominal quota and the smaller borrowing limit", func() {
				equalQuotas(forge.KueuePhase1(
					[]forge.KueueResourceQuota{quota("cpu", "1", "2"), quota("nvidia.com/gpu", "2", "0")},
					[]forge.KueueResourceQuota{quota("cpu", "3", "0"), quota("nvidia.com/gpu", "1", "1")}),
					[]forge.KueueResourceQuota{quota("cpu", "1", "0"), quota("nvidia.com/gpu", "1", "0")})
			})
			It("Should count an unset borrowing limit as no limit", func() {
				equalQuotas(forge.KueuePhase1(
					[]forge.KueueResourceQuota{{Name: "cpu", Nominal: q("2")}, quota("memory", "1Gi", "1Gi")},
					[]forge.KueueResourceQuota{quota("cpu", "2", "1"), {Name: "memory", Nominal: q("1Gi")}}),
					[]forge.KueueResourceQuota{quota("cpu", "2", "1"), quota("memory", "1Gi", "1Gi")})
			})
			It("Should count a resource with no current quota as 0 for both, in the order of the desired quotas", func() {
				equalQuotas(forge.KueuePhase1(nil, []forge.KueueResourceQuota{{Name: "cpu", Nominal: q("4")}, quota("nvidia.com/gpu", "1", "1")}),
					[]forge.KueueResourceQuota{quota("cpu", "0", "0"), quota("nvidia.com/gpu", "0", "0")})
			})
		})

		Describe("The forge.KueueClusterQueue and forge.KueueCohort functions, with a capacity", func() {
			It("Should forge a member of the root Cohort crownlabs-jobs with the borrowing limits", func() {
				workspace.Spec.JobOptions.QueueLimits = clv1alpha1.QueueLimits{
					Limits: map[string]resource.Quantity{"cpu": q("3")}, Requests: map[string]resource.Quantity{"cpu": q("1")},
				}
				queue := sent(forge.KueueClusterQueue(&workspace, forge.KueueClusterQueueQuotas(&workspace.Spec.JobOptions.QueueLimits,
					corev1.ResourceList{"cpu": q("4")}), true))
				want := clusterQueue("cpu", "1", "memory", "100Ti")
				spec := want["spec"].(map[string]interface{})
				spec["cohortName"] = "crownlabs-jobs"
				resources := spec["resourceGroups"].([]interface{})[0].(map[string]interface{})["flavors"].([]interface{})[0].(map[string]interface{})["resources"].([]interface{})
				resources[0].(map[string]interface{})["borrowingLimit"] = "2"
				resources[1].(map[string]interface{})["borrowingLimit"] = "0"
				Expect(queue).To(Equal(want))
			})
			It("Should forge the root Cohort with the pool, the managed-by label and no owner", func() {
				Expect(sent(forge.KueueCohort([]forge.KueueResourceQuota{{Name: "cpu", Nominal: q("2")}}))).To(Equal(map[string]interface{}{
					"apiVersion": "kueue.x-k8s.io/v1beta2",
					"kind":       "Cohort",
					"metadata":   map[string]interface{}{"name": "crownlabs-jobs", "labels": managedBy},
					"spec": map[string]interface{}{"resourceGroups": []interface{}{map[string]interface{}{
						"coveredResources": []interface{}{"cpu"},
						"flavors": []interface{}{map[string]interface{}{"name": "crownlabs-default",
							"resources": []interface{}{map[string]interface{}{"name": "cpu", "nominalQuota": "2"}}}},
					}}},
				}))
			})
			It("Should leave out the borrowing limits: Kueue refuses one on a Cohort without a parent", func() {
				spec := sent(forge.KueueCohort([]forge.KueueResourceQuota{quota("cpu", "0", "0")}))["spec"]
				resources := spec.(map[string]interface{})["resourceGroups"].([]interface{})[0].(map[string]interface{})["flavors"].([]interface{})[0].(map[string]interface{})["resources"]
				Expect(resources).To(Equal([]interface{}{map[string]interface{}{"name": "cpu", "nominalQuota": "0"}}))
			})
			It("Should read back the quotas of the job flavor from typed resource groups (forge.KueueQuotasOf)", func() {
				b := q("2")
				groups := []kueuev1beta2.ResourceGroup{{CoveredResources: []corev1.ResourceName{"cpu"}, Flavors: []kueuev1beta2.FlavorQuotas{
					{Name: "other", Resources: []kueuev1beta2.ResourceQuota{{Name: "cpu", NominalQuota: q("9")}}},
					{Name: "crownlabs-default", Resources: []kueuev1beta2.ResourceQuota{{Name: "cpu", NominalQuota: q("1"), BorrowingLimit: &b}}},
				}}}
				equalQuotas(forge.KueueQuotasOf(groups), []forge.KueueResourceQuota{quota("cpu", "1", "2")})
			})
		})
	})
})
