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
	"context"
	"strings"
	"sync"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	kueuev1beta2 "sigs.k8s.io/kueue/apis/kueue/v1beta2"

	clv1alpha1 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha1"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/controller/crownjob"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
)

// barrierReader holds every List of ClusterQueues (or of the kind that held selects), and every Get that heldGet selects,
// until two of them have arrived, or until the timeout: two reconciles that are not serialized both read before either
// writes, while serialized ones never meet (the second one arrives after the first one ends, and waits for the timeout
// only). timeouts counts the reads that nobody met.
type barrierReader struct {
	client.Reader
	mu       sync.Mutex
	arrived  int
	timeouts int
	both     chan struct{}
	timeout  time.Duration
	held     func(client.ObjectList) bool
	heldGet  func(client.Object) bool
}

func (b *barrierReader) meet() {
	b.mu.Lock()
	b.arrived++
	if b.arrived == 2 {
		close(b.both)
	}
	b.mu.Unlock()
	select {
	case <-b.both:
	case <-time.After(b.timeout):
		b.mu.Lock()
		b.timeouts++
		b.mu.Unlock()
	}
}

func (b *barrierReader) Get(ctx context.Context, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
	err := b.Reader.Get(ctx, key, obj, opts...)
	if b.heldGet != nil && b.heldGet(obj) {
		b.meet()
	}
	return err
}

func (b *barrierReader) List(ctx context.Context, list client.ObjectList, opts ...client.ListOption) error {
	_, queues := list.(*kueuev1beta2.ClusterQueueList)
	if b.held != nil {
		queues = b.held(list)
	}
	if queues {
		b.meet()
	}
	return b.Reader.List(ctx, list, opts...)
}

var _ = Describe("The requests of the job queues", func() {
	q := resource.MustParse

	limits := func(limitsCPU, requestsCPU string) *clv1alpha1.QueueLimits {
		return &clv1alpha1.QueueLimits{
			Limits:   map[string]resource.Quantity{"cpu": q(limitsCPU)},
			Requests: map[string]resource.Quantity{"cpu": q(requestsCPU)},
		}
	}

	reconcileWith := func(name string, capacity corev1.ResourceList) {
		reconciler := queueReconciler
		reconciler.Capacity = capacity
		result, err := reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: types.NamespacedName{Name: name}})
		ExpectWithOffset(1, err).ToNot(HaveOccurred())
		ExpectWithOffset(1, result).To(Equal(ctrl.Result{}))
	}

	queueReady := func(name string) *metav1.Condition {
		var ws clv1alpha1.Workspace
		ExpectWithOffset(1, k8sClient.Get(ctx, types.NamespacedName{Name: name}, &ws)).To(Succeed())
		return meta.FindStatusCondition(ws.Status.Conditions, clv1alpha1.WorkspaceConditionQueueReady)
	}

	// queue returns the ClusterQueue of a workspace, as its quotas formatted, or "absent".
	queue := func(name string) string {
		var cq kueuev1beta2.ClusterQueue
		if err := k8sClient.Get(ctx, types.NamespacedName{Name: forge.CrownJobQueueName(name)}, &cq); err != nil {
			ExpectWithOffset(1, kerrors.IsNotFound(err)).To(BeTrue())
			return "absent"
		}
		return forge.FormatKueueQuotas(forge.KueueQuotasOf(cq.Spec.ResourceGroups))
	}

	setRequests := func(name, cpu string) {
		var ws clv1alpha1.Workspace
		ExpectWithOffset(1, k8sClient.Get(ctx, types.NamespacedName{Name: name}, &ws)).To(Succeed())
		ws.Spec.JobOptions.QueueLimits.Requests["cpu"] = q(cpu)
		ExpectWithOffset(1, k8sClient.Update(ctx, &ws)).To(Succeed())
	}

	cleanUp := func(names ...string) {
		for _, name := range names {
			cq := &kueuev1beta2.ClusterQueue{ObjectMeta: metav1.ObjectMeta{Name: forge.CrownJobQueueName(name)}}
			ExpectWithOffset(1, client.IgnoreNotFound(k8sClient.Delete(ctx, cq))).To(Succeed())
			ws := &clv1alpha1.Workspace{ObjectMeta: metav1.ObjectMeta{Name: name}}
			ExpectWithOffset(1, client.IgnoreNotFound(k8sClient.Delete(ctx, ws))).To(Succeed())
		}
		cohort := &kueuev1beta2.Cohort{ObjectMeta: metav1.ObjectMeta{Name: forge.CrownJobCohortName}}
		ExpectWithOffset(1, client.IgnoreNotFound(k8sClient.Delete(ctx, cohort))).To(Succeed())
	}

	expectReady := func(name string, status metav1.ConditionStatus, reason, message string) {
		condition := queueReady(name)
		ExpectWithOffset(1, condition).ToNot(BeNil())
		ExpectWithOffset(1, condition.Status).To(Equal(status))
		ExpectWithOffset(1, condition.Reason).To(Equal(reason))
		if message != "" {
			ExpectWithOffset(1, condition.Message).To(Equal(message))
		}
	}

	Describe("Requests above the limits", func() {
		It("Should not create the queue, and say why (RequestsAboveLimits), with or without a capacity", func() {
			DeferCleanup(cleanUp, "req-above", "req-above-cap")
			create(workspace("req-above", limits("3", "4")))
			reconcileWith("req-above", nil)
			Expect(queue("req-above")).To(Equal("absent"))
			expectReady("req-above", metav1.ConditionFalse, crownjob.QueueReasonRequestsAboveLimits,
				"The job queue requests 4 of cpu, more than its limits allow (3): the job queue was not created.")

			create(workspace("req-above-cap", limits("3", "4")))
			reconcileWith("req-above-cap", corev1.ResourceList{"cpu": q("8")})
			Expect(queue("req-above-cap")).To(Equal("absent"))
			expectReady("req-above-cap", metav1.ConditionFalse, crownjob.QueueReasonRequestsAboveLimits, "")
		})

		It("Should create the queue when the requests equal the limits (the control)", func() {
			DeferCleanup(cleanUp, "req-equal")
			create(workspace("req-equal", limits("3", "3")))
			reconcileWith("req-equal", corev1.ResourceList{"cpu": q("8")})
			Expect(queue("req-equal")).To(Equal("cpu=3/+0 memory=100Ti/+0"))
			expectReady("req-equal", metav1.ConditionTrue, crownjob.QueueReasonQueueCreated, "")
		})

		It("Should keep the quotas of an existing queue whose requests grow above the limits", func() {
			DeferCleanup(cleanUp, "req-grow")
			create(workspace("req-grow", limits("3", "1")))
			reconcileWith("req-grow", corev1.ResourceList{"cpu": q("8")})
			Expect(queue("req-grow")).To(Equal("cpu=1/+2 memory=100Ti/+0"))
			setRequests("req-grow", "5")
			reconcileWith("req-grow", corev1.ResourceList{"cpu": q("8")})
			Expect(queue("req-grow")).To(Equal("cpu=1/+2 memory=100Ti/+0"))
			expectReady("req-grow", metav1.ConditionFalse, crownjob.QueueReasonRequestsAboveLimits,
				"The job queue requests 5 of cpu, more than its limits allow (3): the job queue keeps its current quotas.")
		})

		It("Should refuse requests of a resource that the limits do not list, except cpu and memory", func() {
			DeferCleanup(cleanUp, "req-unlisted", "req-memory")
			ws := workspace("req-unlisted", limits("3", "1"))
			ws.Spec.JobOptions.QueueLimits.Requests["nvidia.com/gpu"] = q("1")
			create(ws)
			reconcileWith("req-unlisted", nil)
			expectReady("req-unlisted", metav1.ConditionFalse, crownjob.QueueReasonRequestsAboveLimits,
				"The job queue requests 1 of nvidia.com/gpu, more than its limits allow (not listed): the job queue was not created.")

			ws = workspace("req-memory", limits("3", "1"))
			ws.Spec.JobOptions.QueueLimits.Requests["memory"] = q("1Gi")
			create(ws)
			reconcileWith("req-memory", nil)
			expectReady("req-memory", metav1.ConditionTrue, crownjob.QueueReasonQueueCreated, "")
		})

		It("Should leave the precedence to NameTooLong", func() {
			name := strings.Repeat("r", 54)
			DeferCleanup(cleanUp, name)
			create(workspace(name, limits("3", "4")))
			reconcileWith(name, nil)
			expectReady(name, metav1.ConditionFalse, crownjob.QueueReasonNameTooLong, "")
		})
	})

	Describe("Requests without cpu or memory, which the job queues share", func() {
		capacity := corev1.ResourceList{"cpu": q("16"), "memory": q("64Gi"), "nvidia.com/gpu": q("4")}
		gpus := func(requests map[string]resource.Quantity) *clv1alpha1.QueueLimits {
			return &clv1alpha1.QueueLimits{
				Limits: map[string]resource.Quantity{"cpu": q("16"), "memory": q("64Gi"), "nvidia.com/gpu": q("4")}, Requests: requests,
			}
		}
		setAll := func(name string, requests map[string]resource.Quantity) {
			var ws clv1alpha1.Workspace
			ExpectWithOffset(1, k8sClient.Get(ctx, types.NamespacedName{Name: name}, &ws)).To(Succeed())
			ws.Spec.JobOptions.QueueLimits.Requests = requests
			ExpectWithOffset(1, k8sClient.Update(ctx, &ws)).To(Succeed())
		}
		complete := map[string]resource.Quantity{"cpu": q("8"), "memory": q("32Gi"), "nvidia.com/gpu": q("2")}

		It("Should not create the queue, and say why (RequestsIncomplete), until cpu and memory are listed too", func() {
			DeferCleanup(cleanUp, "part-new")
			create(workspace("part-new", gpus(map[string]resource.Quantity{"nvidia.com/gpu": q("2")})))
			reconcileWith("part-new", capacity)
			Expect(queue("part-new")).To(Equal("absent"))
			expectReady("part-new", metav1.ConditionFalse, crownjob.QueueReasonRequestsIncomplete,
				"The job queue requests nvidia.com/gpu but not cpu and memory, which every job needs and the job queues share, "+
					"so its jobs would not come first: the job queue was not created.")

			setAll("part-new", complete)
			reconcileWith("part-new", capacity)
			Expect(queue("part-new")).To(Equal("cpu=8/+8 memory=32Gi/+32Gi nvidia.com/gpu=2/+2"))
			expectReady("part-new", metav1.ConditionTrue, crownjob.QueueReasonQueueCreated, "")
		})

		It("Should keep the quotas of an existing queue", func() {
			DeferCleanup(cleanUp, "part-old")
			create(workspace("part-old", gpus(complete)))
			reconcileWith("part-old", capacity)
			setAll("part-old", map[string]resource.Quantity{"cpu": q("8"), "nvidia.com/gpu": q("3")})
			reconcileWith("part-old", capacity)
			Expect(queue("part-old")).To(Equal("cpu=8/+8 memory=32Gi/+32Gi nvidia.com/gpu=2/+2"))
			expectReady("part-old", metav1.ConditionFalse, crownjob.QueueReasonRequestsIncomplete,
				"The job queue requests cpu and nvidia.com/gpu but not memory, which every job needs and the job queues share, "+
					"so its jobs would not come first: the job queue keeps its current quotas.")
		})

		It("Should create the queue when only the GPUs are shared, or when nothing is (the control)", func() {
			DeferCleanup(cleanUp, "part-gpu", "part-none")
			create(workspace("part-gpu", gpus(map[string]resource.Quantity{"nvidia.com/gpu": q("2")})))
			reconcileWith("part-gpu", corev1.ResourceList{"nvidia.com/gpu": q("4")})
			Expect(queue("part-gpu")).To(Equal("cpu=16/+0 memory=64Gi/+0 nvidia.com/gpu=2/+2"))
			expectReady("part-gpu", metav1.ConditionTrue, crownjob.QueueReasonQueueCreated, "")

			create(workspace("part-none", gpus(map[string]resource.Quantity{"nvidia.com/gpu": q("2")})))
			reconcileWith("part-none", nil)
			expectReady("part-none", metav1.ConditionTrue, crownjob.QueueReasonQueueCreated, "")
		})
	})

	Describe("Requests that do not fit in the capacity", func() {
		capacity := corev1.ResourceList{"cpu": q("4")}

		It("Should not create a queue whose requests do not fit, and create it once they do", func() {
			DeferCleanup(cleanUp, "fit-a", "fit-b")
			create(workspace("fit-a", limits("4", "3")))
			create(workspace("fit-b", limits("4", "2")))
			reconcileWith("fit-a", capacity)
			reconcileWith("fit-b", capacity)
			Expect(queue("fit-b")).To(Equal("absent"))
			expectReady("fit-b", metav1.ConditionFalse, crownjob.QueueReasonRequestsDoNotFit,
				"The job queue requests 2 of cpu, but only 1 of the job capacity (4) is not requested by the other job queues: the job queue was not created.")

			setRequests("fit-b", "1")
			reconcileWith("fit-b", capacity)
			Expect(queue("fit-b")).To(Equal("cpu=1/+3 memory=100Ti/+0"))
			expectReady("fit-b", metav1.ConditionTrue, crownjob.QueueReasonQueueCreated, "")
		})

		It("Should count what the other queues request as they are (their ClusterQueues), not as their specs ask", func() {
			DeferCleanup(cleanUp, "fit-a", "fit-b", "fit-c")
			create(workspace("fit-a", limits("4", "1")))
			create(workspace("fit-b", limits("4", "1")))
			reconcileWith("fit-a", capacity)
			reconcileWith("fit-b", capacity)
			// A asks for 4, which does not fit: its ClusterQueue keeps 1.
			setRequests("fit-a", "4")
			reconcileWith("fit-a", capacity)
			expectReady("fit-a", metav1.ConditionFalse, crownjob.QueueReasonRequestsDoNotFit, "")
			// C asks for 2: 4 - 1 - 1 = 2 are free (with A's spec, 4 - 4 - 1 would leave none).
			create(workspace("fit-c", limits("4", "2")))
			reconcileWith("fit-c", capacity)
			expectReady("fit-c", metav1.ConditionTrue, crownjob.QueueReasonQueueCreated, "")
		})

		It("Should create both queues with a capacity of 5 (the control)", func() {
			DeferCleanup(cleanUp, "fit-a", "fit-b")
			create(workspace("fit-a", limits("4", "3")))
			create(workspace("fit-b", limits("4", "2")))
			reconcileWith("fit-a", corev1.ResourceList{"cpu": q("5")})
			reconcileWith("fit-b", corev1.ResourceList{"cpu": q("5")})
			expectReady("fit-a", metav1.ConditionTrue, crownjob.QueueReasonQueueCreated, "")
			expectReady("fit-b", metav1.ConditionTrue, crownjob.QueueReasonQueueCreated, "")
		})

		It("Should keep the quotas of an existing queue whose requests grow beyond the free capacity", func() {
			DeferCleanup(cleanUp, "fit-a", "fit-b")
			create(workspace("fit-a", limits("4", "3")))
			create(workspace("fit-b", limits("4", "1")))
			reconcileWith("fit-a", capacity)
			reconcileWith("fit-b", capacity)
			setRequests("fit-b", "2")
			reconcileWith("fit-b", capacity)
			Expect(queue("fit-b")).To(Equal("cpu=1/+3 memory=100Ti/+0"))
			expectReady("fit-b", metav1.ConditionFalse, crownjob.QueueReasonRequestsDoNotFit,
				"The job queue requests 2 of cpu, but only 1 of the job capacity (4) is not requested by the other job queues: the job queue keeps its current quotas.")
		})

		It("Should let the queues keep their quotas when the capacity is lowered below their requests", func() {
			DeferCleanup(cleanUp, "fit-a", "fit-b")
			create(workspace("fit-a", limits("4", "3")))
			create(workspace("fit-b", limits("4", "1")))
			reconcileWith("fit-a", capacity)
			reconcileWith("fit-b", capacity)
			reconcileWith("fit-a", corev1.ResourceList{"cpu": q("3")})
			reconcileWith("fit-b", corev1.ResourceList{"cpu": q("3")})
			Expect(queue("fit-a")).To(Equal("cpu=3/+1 memory=100Ti/+0"))
			Expect(queue("fit-b")).To(Equal("cpu=1/+3 memory=100Ti/+0"))
			expectReady("fit-a", metav1.ConditionTrue, crownjob.QueueReasonQueueCreated, "")
			expectReady("fit-b", metav1.ConditionTrue, crownjob.QueueReasonQueueCreated, "")

			// A larger request is refused, while the requests stay above the capacity.
			setRequests("fit-b", "2")
			reconcileWith("fit-b", corev1.ResourceList{"cpu": q("3")})
			expectReady("fit-b", metav1.ConditionFalse, crownjob.QueueReasonRequestsDoNotFit,
				"The job queue requests 2 of cpu, but only 0 of the job capacity (3) is not requested by the other job queues: the job queue keeps its current quotas.")
		})

		It("Should serialize two reconciles that would take the same free capacity: one queue fits, the other does not", func() {
			DeferCleanup(cleanUp, "race-a", "race-b")
			create(workspace("race-a", limits("4", "3")))
			create(workspace("race-b", limits("4", "3")))
			barrier := &barrierReader{Reader: queueReconciler.APIReader, both: make(chan struct{}), timeout: 2 * time.Second}

			var wg sync.WaitGroup
			for _, name := range []string{"race-a", "race-b"} {
				wg.Add(1)
				go func(name string) {
					defer GinkgoRecover()
					defer wg.Done()
					reconciler := queueReconciler
					reconciler.APIReader = barrier
					reconciler.Capacity = capacity
					_, err := reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: types.NamespacedName{Name: name}})
					Expect(err).ToNot(HaveOccurred())
				}(name)
			}
			wg.Wait()

			reasons := []string{queueReady("race-a").Reason, queueReady("race-b").Reason}
			Expect(reasons).To(ConsistOf(crownjob.QueueReasonQueueCreated, crownjob.QueueReasonRequestsDoNotFit))
			Expect([]string{queue("race-a"), queue("race-b")}).To(ConsistOf("cpu=3/+1 memory=100Ti/+0", "absent"))
		})
	})
})
