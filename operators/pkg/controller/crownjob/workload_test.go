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

package crownjob_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	batchv1 "k8s.io/api/batch/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	kueuev1beta2 "sigs.k8s.io/kueue/apis/kueue/v1beta2"
	kueueconstants "sigs.k8s.io/kueue/pkg/controller/constants"

	"github.com/netgroup-polito/CrownLabs/operators/pkg/controller/crownjob"
)

var _ = Describe("Reading the Kueue Workload of a Job (quotaReached)", func() {
	const insufficient = "couldn't assign flavors to pod set main: insufficient unused quota for cpu in flavor crownlabs-default, 1 more needed"

	job := &batchv1.Job{ObjectMeta: metav1.ObjectMeta{Name: "train", Namespace: "tenant-wl", UID: "job-uid"}}
	otherJob := &batchv1.Job{ObjectMeta: metav1.ObjectMeta{Name: "train-old", Namespace: "tenant-wl", UID: "other-uid"}}

	// workload returns a Workload labeled with the UID of the Job, controlled by the given owner, with the given
	// QuotaReserved condition.
	workload := func(name string, owner *batchv1.Job, status metav1.ConditionStatus, message string) client.Object {
		return &kueuev1beta2.Workload{
			ObjectMeta: metav1.ObjectMeta{
				Name: name, Namespace: "tenant-wl",
				Labels:          map[string]string{kueueconstants.JobUIDLabel: string(job.UID)},
				OwnerReferences: []metav1.OwnerReference{*metav1.NewControllerRef(owner, batchv1.SchemeGroupVersion.WithKind("Job"))},
			},
			Status: kueuev1beta2.WorkloadStatus{Conditions: []metav1.Condition{{
				Type: kueuev1beta2.WorkloadQuotaReserved, Status: status, Reason: "Pending", Message: message, LastTransitionTime: metav1.Now(),
			}}},
		}
	}

	quotaReached := func(objects ...client.Object) bool {
		s := runtime.NewScheme()
		Expect(kueuev1beta2.AddToScheme(s)).To(Succeed())
		reconciler := crownjob.Reconciler{APIReader: fake.NewClientBuilder().WithScheme(s).WithObjects(objects...).Build()}
		return crownjob.QuotaReached(&reconciler, ctx, job)
	}

	It("Should be true for the Workload of the Job waiting for quota", func() {
		Expect(quotaReached(workload("job-train", job, metav1.ConditionFalse, insufficient))).To(BeTrue())
	})

	It("Should be false for a Workload labeled with the UID of the Job but controlled by another Job", func() {
		Expect(quotaReached(workload("job-train-old", otherJob, metav1.ConditionFalse, insufficient))).To(BeFalse())
	})

	It("Should be false when the Workload waits for another reason, has its quota, or does not exist", func() {
		Expect(quotaReached(workload("job-train", job, metav1.ConditionFalse, "the ClusterQueue crownlabs-ws is inactive"))).To(BeFalse())
		Expect(quotaReached(workload("job-train", job, metav1.ConditionTrue, "Quota reserved in ClusterQueue crownlabs-ws"))).To(BeFalse())
		Expect(quotaReached()).To(BeFalse())
	})
})
