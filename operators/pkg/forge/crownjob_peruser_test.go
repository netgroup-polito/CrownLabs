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
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"

	clv1alpha1 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha1"
	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
)

var _ = Describe("The per-user limits", func() {
	q := resource.MustParse
	cpuList := func(cpu string) corev1.ResourceList { return corev1.ResourceList{corev1.ResourceCPU: q(cpu)} }
	// job forges a Job whose container requests the given cpu, with a sidecar requesting 50m (not counted).
	job := func(name, cpu string, conditions ...batchv1.JobConditionType) batchv1.Job {
		j := batchv1.Job{ObjectMeta: metav1.ObjectMeta{Name: name}}
		j.Spec.Template.Spec.Containers = []corev1.Container{{Name: "app", Resources: corev1.ResourceRequirements{Requests: cpuList(cpu)}}}
		j.Spec.Template.Spec.InitContainers = []corev1.Container{{Name: "save-log", RestartPolicy: ptr.To(corev1.ContainerRestartPolicyAlways),
			Resources: corev1.ResourceRequirements{Requests: cpuList("50m")}}}
		for _, c := range conditions {
			j.Status.Conditions = append(j.Status.Conditions, batchv1.JobCondition{Type: c, Status: corev1.ConditionTrue})
		}
		return j
	}

	Describe("forge.CrownJobPerUserUsage", func() {
		It("Should count the Jobs neither finished nor being deleted, except the excluded one, without their sidecars", func() {
			deleting := job("deleting", "4")
			deleting.DeletionTimestamp = ptr.To(metav1.Now())
			count, used := forge.CrownJobPerUserUsage([]batchv1.Job{
				job("waiting", "1"), job("running", "500m"), job("done", "2", batchv1.JobComplete),
				job("failed", "2", batchv1.JobFailed), deleting, job("self", "8"),
			}, "self")
			Expect(count).To(Equal(int32(2)))
			Expect(used.Cpu().String()).To(Equal("1500m"))
		})
	})

	Describe("forge.CrownJobPerUserFits", func() {
		limits := &clv1alpha1.QueueLimits{PerUser: &clv1alpha1.PerUserLimits{Resources: map[string]resource.Quantity{"cpu": q("2")}}}
		It("Should fit when what the member uses plus the job is within the limit", func() {
			Expect(forge.CrownJobPerUserFits(limits, cpuList("1"), 1, cpuList("1")).Fits).To(BeTrue())
		})
		It("Should not fit above the limit, naming the resource and the values", func() {
			result := forge.CrownJobPerUserFits(limits, cpuList("1500m"), 1, cpuList("1"))
			Expect(result.Fits).To(BeFalse())
			Expect(result.Resource).To(Equal(corev1.ResourceCPU))
			Expect(result.Requested.String()).To(Equal("1500m"))
			Expect(result.Limit.String()).To(Equal("2"))
		})
		It("Should ignore the resources the limit does not name, and fit without perUser", func() {
			Expect(forge.CrownJobPerUserFits(limits, corev1.ResourceList{"memory": q("100Gi")}, 9, nil).Fits).To(BeTrue())
			Expect(forge.CrownJobPerUserFits(&clv1alpha1.QueueLimits{}, cpuList("100"), 9, nil).Fits).To(BeTrue())
		})
		It("Should count the jobs against maxActiveJobs, this one included", func() {
			jobs := &clv1alpha1.QueueLimits{PerUser: &clv1alpha1.PerUserLimits{MaxActiveJobs: ptr.To[int32](2)}}
			Expect(forge.CrownJobPerUserFits(jobs, cpuList("1"), 1, nil).Fits).To(BeTrue())
			result := forge.CrownJobPerUserFits(jobs, cpuList("1"), 2, nil)
			Expect(result.Fits).To(BeFalse())
			Expect(result.MaxActiveJobs).To(Equal(int32(2)))
		})
		It("Should refuse a job that the limit never allows alone (forge.CrownJobCheckPerUserAlone)", func() {
			Expect(forge.CrownJobCheckPerUserAlone("ws", limits, cpuList("3"))).To(MatchError(
				"The job asks for 3 of cpu, but one member of workspace ws may use at most 2 of it at once."))
			Expect(forge.CrownJobCheckPerUserAlone("ws", limits, cpuList("2"))).To(Succeed())
		})
	})

	Describe("forge.CrownJobSortHeld", func() {
		It("Should sort the held jobs oldest first, then by name", func() {
			at := func(name string, seconds int) clv1alpha2.CrownJob {
				return clv1alpha2.CrownJob{ObjectMeta: metav1.ObjectMeta{Name: name,
					CreationTimestamp: metav1.NewTime(time.Date(2026, 12, 14, 10, 0, seconds, 0, time.UTC))}}
			}
			held := []clv1alpha2.CrownJob{at("c", 2), at("b", 1), at("a", 2), at("z", 0)}
			forge.CrownJobSortHeld(held)
			names := []string{}
			for i := range held {
				names = append(names, held[i].Name)
			}
			Expect(names).To(Equal([]string{"z", "b", "a", "c"}))
		})
	})
})
