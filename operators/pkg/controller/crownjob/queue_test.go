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
	"fmt"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	kueuev1beta2 "sigs.k8s.io/kueue/apis/kueue/v1beta2"

	clv1alpha1 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha1"
	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/controller/crownjob"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
)

var _ = Describe("The CrownJob queue controller", func() {
	// These tests use their own Workspaces, since the order of the top-level containers is random.

	reconcileWorkspace := func(name string) {
		result, err := queueReconciler.Reconcile(ctx, ctrl.Request{NamespacedName: types.NamespacedName{Name: name}})
		ExpectWithOffset(1, err).ToNot(HaveOccurred())
		ExpectWithOffset(1, result).To(Equal(ctrl.Result{}))
	}

	getKueueObject := func(obj client.Object, name string) error {
		return k8sClient.Get(ctx, types.NamespacedName{Name: name}, obj)
	}

	clusterQueue := func(name string) (*kueuev1beta2.ClusterQueue, error) {
		queue := &kueuev1beta2.ClusterQueue{}
		return queue, getKueueObject(queue, name)
	}

	priorityClass := func(name string) (*kueuev1beta2.WorkloadPriorityClass, error) {
		class := &kueuev1beta2.WorkloadPriorityClass{}
		return class, getKueueObject(class, name)
	}

	nominalQuotas := func(queue *kueuev1beta2.ClusterQueue) map[string]string {
		ExpectWithOffset(1, queue.Spec.ResourceGroups).To(HaveLen(1))
		ExpectWithOffset(1, queue.Spec.ResourceGroups[0].Flavors).To(HaveLen(1))
		quotas := map[string]string{}
		for _, r := range queue.Spec.ResourceGroups[0].Flavors[0].Resources {
			quotas[r.Name.String()] = r.NominalQuota.String()
		}
		return quotas
	}

	It("Should create, update and delete the ClusterQueue with jobOptions, and never delete the ResourceFlavor", func() {
		ws := workspace("ws-queue", &clv1alpha1.QueueLimits{Limits: map[string]resource.Quantity{
			"cpu": resource.MustParse("2"), gpu: resource.MustParse("1"),
		}})
		create(ws)

		By("Creating the ClusterQueue and the ResourceFlavor")
		reconcileWorkspace("ws-queue")
		queue, err := clusterQueue("crownlabs-ws-queue")
		Expect(err).ToNot(HaveOccurred())
		Expect(queue.GetOwnerReferences()).To(HaveLen(1))
		Expect(queue.GetOwnerReferences()[0].Name).To(Equal("ws-queue"))
		Expect(queue.GetManagedFields()).To(ContainElement(HaveField("Manager", forge.CrownJobFieldManager)))
		Expect(nominalQuotas(queue)).To(Equal(map[string]string{"cpu": "2", "memory": "100Ti", gpu: "1"}))
		Expect(queue.Spec.ResourceGroups[0].CoveredResources).To(Equal([]corev1.ResourceName{"cpu", "memory", gpu}))
		Expect(queue.Spec.QueueingStrategy).To(Equal(kueuev1beta2.BestEffortFIFO))
		// Fields defaulted by the CRD are kept: no preemption (Never) and no cohort.
		Expect(queue.Spec.CohortName).To(BeEmpty())

		flavor := &kueuev1beta2.ResourceFlavor{}
		Expect(getKueueObject(flavor, "crownlabs-default")).To(Succeed())

		By("Updating the ClusterQueue when limits changes")
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(ws), ws)).To(Succeed())
		ws.Spec.JobOptions.QueueLimits.Limits = map[string]resource.Quantity{"cpu": resource.MustParse("3"), "memory": resource.MustParse("6Gi")}
		Expect(k8sClient.Update(ctx, ws)).To(Succeed())
		reconcileWorkspace("ws-queue")
		queue, err = clusterQueue("crownlabs-ws-queue")
		Expect(err).ToNot(HaveOccurred())
		Expect(nominalQuotas(queue)).To(Equal(map[string]string{"cpu": "3", "memory": "6Gi"}))

		By("Deleting the ClusterQueue when jobOptions is removed, keeping the ResourceFlavor")
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(ws), ws)).To(Succeed())
		ws.Spec.JobOptions = nil
		Expect(k8sClient.Update(ctx, ws)).To(Succeed())
		reconcileWorkspace("ws-queue")
		_, err = clusterQueue("crownlabs-ws-queue")
		Expect(kerrors.IsNotFound(err)).To(BeTrue())
		Expect(getKueueObject(flavor, "crownlabs-default")).To(Succeed())

		By("Re-creating the ClusterQueue when jobOptions is set again")
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(ws), ws)).To(Succeed())
		ws.Spec.JobOptions = &clv1alpha1.JobOptions{QueueLimits: clv1alpha1.QueueLimits{Limits: map[string]resource.Quantity{"cpu": resource.MustParse("1")}}}
		Expect(k8sClient.Update(ctx, ws)).To(Succeed())
		reconcileWorkspace("ws-queue")
		queue, err = clusterQueue("crownlabs-ws-queue")
		Expect(err).ToNot(HaveOccurred())
		Expect(nominalQuotas(queue)).To(Equal(map[string]string{"cpu": "1", "memory": "100Ti"}))
	})

	It("Should create neither a ClusterQueue nor a WorkloadPriorityClass for a Workspace without jobOptions", func() {
		create(workspace("ws-queue-none", nil))
		reconcileWorkspace("ws-queue-none")
		_, err := clusterQueue("crownlabs-ws-queue-none")
		Expect(kerrors.IsNotFound(err)).To(BeTrue())
		_, err = priorityClass("workspace-ws-queue-none")
		Expect(kerrors.IsNotFound(err)).To(BeTrue())
	})

	It("Should create, update, restore and delete the WorkloadPriorityClass of a Workspace with jobOptions", func() {
		ws := workspace("ws-class", &clv1alpha1.QueueLimits{Limits: map[string]resource.Quantity{"cpu": resource.MustParse("2")}})
		create(ws)
		// A class of another name, which the controller must never touch.
		other := &kueuev1beta2.WorkloadPriorityClass{ObjectMeta: metav1.ObjectMeta{Name: "workspace-ws-class-other"}, Value: 7}
		create(other)
		otherVersion := other.GetResourceVersion()

		By("Creating the class with the ClusterQueue: the default priority, owned by the Workspace")
		reconcileWorkspace("ws-class")
		_, err := clusterQueue("crownlabs-ws-class")
		Expect(err).ToNot(HaveOccurred())
		class, err := priorityClass("workspace-ws-class")
		Expect(err).ToNot(HaveOccurred())
		Expect(class.Value).To(BeEquivalentTo(100))
		Expect(class.Description).To(Equal("The priority of the jobs of the CrownLabs workspace ws-class."))
		Expect(class.GetLabels()).To(HaveKeyWithValue("crownlabs.polito.it/managed-by", "crownjob"))
		Expect(class.GetOwnerReferences()).To(HaveLen(1))
		Expect(class.GetOwnerReferences()[0].Kind).To(Equal("Workspace"))
		Expect(class.GetOwnerReferences()[0].Name).To(Equal("ws-class"))
		Expect(class.GetOwnerReferences()[0].UID).To(Equal(ws.UID))
		Expect(ptr.Deref(class.GetOwnerReferences()[0].Controller, false)).To(BeTrue())
		Expect(class.GetManagedFields()).To(ContainElement(HaveField("Manager", forge.CrownJobFieldManager)))
		uid := class.GetUID()

		By("Changing its value when the priority of the Workspace changes, in place")
		for _, priority := range []int32{500, 0} {
			Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(ws), ws)).To(Succeed())
			ws.Spec.JobOptions.Priority = ptr.To(priority)
			Expect(k8sClient.Update(ctx, ws)).To(Succeed())
			reconcileWorkspace("ws-class")
			class, err = priorityClass("workspace-ws-class")
			Expect(err).ToNot(HaveOccurred())
			Expect(class.Value).To(Equal(priority))
			Expect(class.GetUID()).To(Equal(uid))
		}

		By("Undoing a change made by hand")
		class.Value = 9999
		class.Description = "changed by hand"
		Expect(k8sClient.Update(ctx, class)).To(Succeed())
		reconcileWorkspace("ws-class")
		class, err = priorityClass("workspace-ws-class")
		Expect(err).ToNot(HaveOccurred())
		Expect(class.Value).To(BeEquivalentTo(0))
		Expect(class.Description).To(Equal("The priority of the jobs of the CrownLabs workspace ws-class."))

		By("Restoring it after a deletion by hand")
		Expect(k8sClient.Delete(ctx, class)).To(Succeed())
		_, err = priorityClass("workspace-ws-class")
		Expect(kerrors.IsNotFound(err)).To(BeTrue())
		reconcileWorkspace("ws-class")
		class, err = priorityClass("workspace-ws-class")
		Expect(err).ToNot(HaveOccurred())
		Expect(class.Value).To(BeEquivalentTo(0))
		Expect(class.GetUID()).ToNot(Equal(uid))

		By("Deleting it, with the ClusterQueue, when jobOptions is removed")
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(ws), ws)).To(Succeed())
		ws.Spec.JobOptions = nil
		Expect(k8sClient.Update(ctx, ws)).To(Succeed())
		reconcileWorkspace("ws-class")
		_, err = priorityClass("workspace-ws-class")
		Expect(kerrors.IsNotFound(err)).To(BeTrue())
		_, err = clusterQueue("crownlabs-ws-class")
		Expect(kerrors.IsNotFound(err)).To(BeTrue())

		By("Never touching the class of another name")
		Expect(getKueueObject(other, "workspace-ws-class-other")).To(Succeed())
		Expect(other.GetResourceVersion()).To(Equal(otherVersion))
		Expect(other.Value).To(BeEquivalentTo(7))
	})

	It("Should not delete a WorkloadPriorityClass with the same name that the Workspace does not control", func() {
		create(workspace("ws-class-foreign", nil))
		foreign := &kueuev1beta2.WorkloadPriorityClass{ObjectMeta: metav1.ObjectMeta{Name: "workspace-ws-class-foreign"}, Value: 42}
		create(foreign)

		reconcileWorkspace("ws-class-foreign")
		class, err := priorityClass("workspace-ws-class-foreign")
		Expect(err).ToNot(HaveOccurred())
		Expect(class.Value).To(BeEquivalentTo(42))
	})

	It("Should ignore a Workspace without the target label", func() {
		ws := workspace("ws-queue-untargeted", &clv1alpha1.QueueLimits{Limits: map[string]resource.Quantity{"cpu": resource.MustParse("1")}})
		ws.Labels = nil
		create(ws)
		reconcileWorkspace("ws-queue-untargeted")
		_, err := clusterQueue("crownlabs-ws-queue-untargeted")
		Expect(kerrors.IsNotFound(err)).To(BeTrue())
	})

	It("Should not delete a ClusterQueue with the same name that the Workspace does not control", func() {
		create(workspace("ws-queue-foreign", nil))
		foreign := &kueuev1beta2.ClusterQueue{ObjectMeta: metav1.ObjectMeta{Name: "crownlabs-ws-queue-foreign"}}
		create(foreign)

		reconcileWorkspace("ws-queue-foreign")
		_, err := clusterQueue("crownlabs-ws-queue-foreign")
		Expect(err).ToNot(HaveOccurred())
	})

	Describe("The condition QueueReady of a Workspace", func() {
		cpuLimits := func(cpu string) *clv1alpha1.QueueLimits {
			return &clv1alpha1.QueueLimits{Limits: map[string]resource.Quantity{"cpu": resource.MustParse(cpu)}}
		}

		// queueReady returns the Workspace with the given name, read from the API server, and its condition QueueReady.
		queueReady := func(name string) (*metav1.Condition, *clv1alpha1.Workspace) {
			var ws clv1alpha1.Workspace
			ExpectWithOffset(1, k8sClient.Get(ctx, types.NamespacedName{Name: name}, &ws)).To(Succeed())
			return meta.FindStatusCondition(ws.Status.Conditions, clv1alpha1.WorkspaceConditionQueueReady), &ws
		}

		// reconcileRecording reconciles the Workspace with a client that records, in order, every write of the controller:
		// "apply <kind>" for each server-side apply, "patch status <type>" and "update status" for the status subresource,
		// "patch <type>" and "update" for the main resource. The reads are not recorded.
		reconcileRecording := func(name string) ([]string, error) {
			var calls []string
			recording := interceptor.NewClient(fakeWatchClient{k8sClient}, interceptor.Funcs{
				Apply: func(ctx context.Context, c client.WithWatch, obj runtime.ApplyConfiguration, opts ...client.ApplyOption) error {
					calls = append(calls, "apply "+*obj.(interface{ GetKind() *string }).GetKind())
					return c.Apply(ctx, obj, opts...)
				},
				SubResourcePatch: func(ctx context.Context, c client.Client, sub string, obj client.Object, patch client.Patch, opts ...client.SubResourcePatchOption) error {
					calls = append(calls, "patch "+sub+" "+string(patch.Type()))
					return c.SubResource(sub).Patch(ctx, obj, patch, opts...)
				},
				SubResourceUpdate: func(ctx context.Context, c client.Client, sub string, obj client.Object, opts ...client.SubResourceUpdateOption) error {
					calls = append(calls, "update "+sub)
					return c.SubResource(sub).Update(ctx, obj, opts...)
				},
				Patch: func(ctx context.Context, c client.WithWatch, obj client.Object, patch client.Patch, opts ...client.PatchOption) error {
					calls = append(calls, "patch "+string(patch.Type()))
					return c.Patch(ctx, obj, patch, opts...)
				},
				Update: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.UpdateOption) error {
					calls = append(calls, "update")
					return c.Update(ctx, obj, opts...)
				},
			})
			reconciler := queueReconciler
			reconciler.Client = recording
			_, err := reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: types.NamespacedName{Name: name}})
			return calls, err
		}

		It("Should set it to True (QueueCreated) with a merge patch of the status subresource, after applying the class and then the queue", func() {
			create(workspace("ws-ready", cpuLimits("2")))
			calls, err := reconcileRecording("ws-ready")
			Expect(err).ToNot(HaveOccurred())
			Expect(calls).To(Equal([]string{
				"apply WorkloadPriorityClass", "apply ClusterQueue", "patch status application/merge-patch+json",
			}))

			condition, ws := queueReady("ws-ready")
			Expect(condition).ToNot(BeNil())
			Expect(condition.Status).To(Equal(metav1.ConditionTrue))
			Expect(condition.Reason).To(Equal(crownjob.QueueReasonQueueCreated))
			Expect(condition.Message).To(Equal("The job queue (ClusterQueue crownlabs-ws-ready) and the job priority class " +
				"(WorkloadPriorityClass workspace-ws-ready) of the workspace were applied."))
			Expect(condition.ObservedGeneration).To(Equal(ws.Generation))
			Expect(condition.LastTransitionTime.IsZero()).To(BeFalse())
			Expect(ws.Status.Conditions).To(HaveLen(1))
		})

		It("Should keep it, and leave the rest of the status alone, when the workspace controller updates the status", func() {
			create(workspace("ws-ready-update", cpuLimits("2")))
			reconcileWorkspace("ws-ready-update")
			before, ws := queueReady("ws-ready-update")
			Expect(before).ToNot(BeNil())

			By("Another client writing the rest of the status with an update, as the workspace controller does")
			ws.Status.Namespace = clv1alpha2.NameCreated{Name: "workspace-ws-ready-update", Created: true}
			ws.Status.Ready = true
			Expect(k8sClient.Status().Update(ctx, ws, client.FieldOwner("workspace-controller-test"))).To(Succeed())
			after, ws := queueReady("ws-ready-update")
			Expect(after).To(Equal(before))
			Expect(ws.Status.Namespace).To(Equal(clv1alpha2.NameCreated{Name: "workspace-ws-ready-update", Created: true}))
			Expect(ws.Status.Ready).To(BeTrue())

			By("A reconcile with no change, more than a second later: nothing is written, lastTransitionTime is kept")
			time.Sleep(1100 * time.Millisecond)
			reconcileWorkspace("ws-ready-update")
			again, unchanged := queueReady("ws-ready-update")
			Expect(again).To(Equal(before))
			Expect(unchanged.ResourceVersion).To(Equal(ws.ResourceVersion))

			By("A new generation: the condition is applied again, with the same status and lastTransitionTime")
			unchanged.Spec.JobOptions.Priority = ptr.To[int32](300)
			Expect(k8sClient.Update(ctx, unchanged)).To(Succeed())
			reconcileWorkspace("ws-ready-update")
			applied, ws := queueReady("ws-ready-update")
			Expect(applied.ObservedGeneration).To(Equal(ws.Generation))
			Expect(applied.ObservedGeneration).To(BeNumerically(">", before.ObservedGeneration))
			Expect(applied.Status).To(Equal(metav1.ConditionTrue))
			Expect(applied.LastTransitionTime).To(Equal(before.LastTransitionTime))

			By("Leaving status.namespace and status.ready as the other client wrote them")
			Expect(ws.Status.Namespace).To(Equal(clv1alpha2.NameCreated{Name: "workspace-ws-ready-update", Created: true}))
			Expect(ws.Status.Ready).To(BeTrue())
		})

		It("Should keep it, and the fields of another client, when that client writes status.ready between the read and the patch", func() {
			create(workspace("ws-ready-race", cpuLimits("2")))
			raced := 0
			// race writes the rest of the status as another client, on a fresh read, right before the write of the controller.
			race := func(c client.Client, obj client.Object) {
				defer GinkgoRecover()
				var other clv1alpha1.Workspace
				Expect(c.Get(ctx, client.ObjectKeyFromObject(obj), &other)).To(Succeed())
				other.Status.Namespace = clv1alpha2.NameCreated{Name: "workspace-ws-ready-race", Created: true}
				other.Status.Ready = true
				Expect(c.Status().Update(ctx, &other, client.FieldOwner("workspace-controller-test"))).To(Succeed())
				raced++
			}
			racing := interceptor.NewClient(fakeWatchClient{k8sClient}, interceptor.Funcs{
				SubResourcePatch: func(ctx context.Context, c client.Client, sub string, obj client.Object, patch client.Patch, opts ...client.SubResourcePatchOption) error {
					race(c, obj)
					return c.SubResource(sub).Patch(ctx, obj, patch, opts...)
				},
				SubResourceUpdate: func(ctx context.Context, c client.Client, sub string, obj client.Object, opts ...client.SubResourceUpdateOption) error {
					race(c, obj)
					return c.SubResource(sub).Update(ctx, obj, opts...)
				},
			})
			reconciler := queueReconciler
			reconciler.Client = racing
			_, err := reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: types.NamespacedName{Name: "ws-ready-race"}})
			Expect(err).ToNot(HaveOccurred())
			Expect(raced).To(Equal(1), "the other client wrote the status between the read and the write of the controller")

			condition, ws := queueReady("ws-ready-race")
			Expect(condition).ToNot(BeNil())
			Expect(condition.Status).To(Equal(metav1.ConditionTrue))
			Expect(condition.Reason).To(Equal(crownjob.QueueReasonQueueCreated))
			Expect(ws.Status.Ready).To(BeTrue())
			Expect(ws.Status.Namespace).To(Equal(clv1alpha2.NameCreated{Name: "workspace-ws-ready-race", Created: true}))
		})

		It("Should write nothing when a reconcile has nothing to change: the ClusterQueue, the class and the status keep their resourceVersion", func() {
			create(workspace("ws-noop", cpuLimits("2")))
			reconcileWorkspace("ws-noop")
			queue, err := clusterQueue("crownlabs-ws-noop")
			Expect(err).ToNot(HaveOccurred())
			class, err := priorityClass("workspace-ws-noop")
			Expect(err).ToNot(HaveOccurred())
			_, ws := queueReady("ws-noop")

			By("Reconciling again, more than a second later, with nothing changed")
			time.Sleep(1100 * time.Millisecond)
			calls, err := reconcileRecording("ws-noop")
			Expect(err).ToNot(HaveOccurred())
			Expect(calls).To(Equal([]string{"apply WorkloadPriorityClass", "apply ClusterQueue"}), "no status write")
			queueAgain, err := clusterQueue("crownlabs-ws-noop")
			Expect(err).ToNot(HaveOccurred())
			Expect(queueAgain.ResourceVersion).To(Equal(queue.ResourceVersion))
			classAgain, err := priorityClass("workspace-ws-noop")
			Expect(err).ToNot(HaveOccurred())
			Expect(classAgain.ResourceVersion).To(Equal(class.ResourceVersion))
			_, wsAgain := queueReady("ws-noop")
			Expect(wsAgain.ResourceVersion).To(Equal(ws.ResourceVersion))

			By("The control: a change of the priority is written to the class, and the new generation to the condition")
			wsAgain.Spec.JobOptions.Priority = ptr.To[int32](700)
			Expect(k8sClient.Update(ctx, wsAgain)).To(Succeed())
			reconcileWorkspace("ws-noop")
			classChanged, err := priorityClass("workspace-ws-noop")
			Expect(err).ToNot(HaveOccurred())
			Expect(classChanged.ResourceVersion).ToNot(Equal(class.ResourceVersion))
			Expect(classChanged.Value).To(BeEquivalentTo(700))
			queueSame, err := clusterQueue("crownlabs-ws-noop")
			Expect(err).ToNot(HaveOccurred())
			Expect(queueSame.ResourceVersion).To(Equal(queue.ResourceVersion), "the queue did not change")
			condition, _ := queueReady("ws-noop")
			Expect(condition.ObservedGeneration).To(Equal(wsAgain.Generation), "the generation returned by the update")
			Expect(condition.ObservedGeneration).To(BeNumerically(">", ws.Generation))
		})

		It("Should set it to False (NameTooLong) for a name too long for the label values of the jobs, and apply the queue anyway", func() {
			name := strings.Repeat("q", 54)
			create(workspace(name, cpuLimits("1")))
			reconcileWorkspace(name)

			condition, ws := queueReady(name)
			Expect(condition).ToNot(BeNil())
			Expect(condition.Status).To(Equal(metav1.ConditionFalse))
			Expect(condition.Reason).To(Equal(crownjob.QueueReasonNameTooLong))
			Expect(condition.Message).To(Equal(fmt.Sprintf("The name of the workspace %s is too long for its job queue (crownlabs-%s) "+
				"and its job priority class (workspace-%s).", name, name, name)))
			Expect(condition.ObservedGeneration).To(Equal(ws.Generation))
			_, err := clusterQueue("crownlabs-" + name)
			Expect(err).ToNot(HaveOccurred())
			_, err = priorityClass("workspace-" + name)
			Expect(err).ToNot(HaveOccurred())
		})

		It("Should set it to False (ApplyFailed) when the ClusterQueue cannot be applied, return the error, and recover", func() {
			// Kueue covers at most 64 resources per resource group: cpu, memory and 63 more are too many.
			limits := map[string]resource.Quantity{"cpu": resource.MustParse("1")}
			for i := range 63 {
				limits[fmt.Sprintf("example.com/r%02d", i)] = resource.MustParse("1")
			}
			create(workspace("ws-applyfail", &clv1alpha1.QueueLimits{Limits: limits}))
			_, err := queueReconciler.Reconcile(ctx, ctrl.Request{NamespacedName: types.NamespacedName{Name: "ws-applyfail"}})
			Expect(err).To(HaveOccurred())

			condition, ws := queueReady("ws-applyfail")
			Expect(condition).ToNot(BeNil())
			Expect(condition.Status).To(Equal(metav1.ConditionFalse))
			Expect(condition.Reason).To(Equal(crownjob.QueueReasonApplyFailed))
			Expect(condition.Message).To(HavePrefix("The ClusterQueue crownlabs-ws-applyfail could not be applied: "))
			Expect(condition.Message).To(ContainSubstring("must have at most 64 items"))
			_, err = clusterQueue("crownlabs-ws-applyfail")
			Expect(kerrors.IsNotFound(err)).To(BeTrue())

			By("Once the limits can be applied, True with a new lastTransitionTime")
			time.Sleep(1100 * time.Millisecond)
			ws.Spec.JobOptions.QueueLimits.Limits = map[string]resource.Quantity{"cpu": resource.MustParse("1")}
			Expect(k8sClient.Update(ctx, ws)).To(Succeed())
			reconcileWorkspace("ws-applyfail")
			recovered, _ := queueReady("ws-applyfail")
			Expect(recovered.Status).To(Equal(metav1.ConditionTrue))
			Expect(recovered.Reason).To(Equal(crownjob.QueueReasonQueueCreated))
			Expect(recovered.LastTransitionTime.After(condition.LastTransitionTime.Time)).To(BeTrue())
		})

		It("Should remove it when jobOptions is removed, and write nothing afterwards", func() {
			create(workspace("ws-ready-removed", cpuLimits("1")))
			reconcileWorkspace("ws-ready-removed")
			condition, ws := queueReady("ws-ready-removed")
			Expect(condition).ToNot(BeNil())

			ws.Spec.JobOptions = nil
			Expect(k8sClient.Update(ctx, ws)).To(Succeed())
			reconcileWorkspace("ws-ready-removed")
			condition, ws = queueReady("ws-ready-removed")
			Expect(condition).To(BeNil())
			Expect(ws.Status.Conditions).To(BeEmpty())

			reconcileWorkspace("ws-ready-removed")
			_, again := queueReady("ws-ready-removed")
			Expect(again.ResourceVersion).To(Equal(ws.ResourceVersion))
		})

		It("Should remove it when jobOptions is removed, keeping the status that another client wrote", func() {
			create(workspace("ws-ready-removed-other", cpuLimits("1")))
			reconcileWorkspace("ws-ready-removed-other")
			_, ws := queueReady("ws-ready-removed-other")
			ws.Status.Namespace = clv1alpha2.NameCreated{Name: "workspace-ws-ready-removed-other", Created: true}
			ws.Status.Ready = true
			Expect(k8sClient.Status().Update(ctx, ws, client.FieldOwner("workspace-controller-test"))).To(Succeed())

			_, ws = queueReady("ws-ready-removed-other")
			ws.Spec.JobOptions = nil
			Expect(k8sClient.Update(ctx, ws)).To(Succeed())
			reconcileWorkspace("ws-ready-removed-other")
			condition, ws := queueReady("ws-ready-removed-other")
			Expect(condition).To(BeNil())
			Expect(ws.Status.Namespace).To(Equal(clv1alpha2.NameCreated{Name: "workspace-ws-ready-removed-other", Created: true}))
			Expect(ws.Status.Ready).To(BeTrue())
		})

		It("Should never set it on a Workspace without jobOptions", func() {
			create(workspace("ws-ready-none", nil))
			calls, err := reconcileRecording("ws-ready-none")
			Expect(err).ToNot(HaveOccurred())
			Expect(calls).To(BeEmpty())
			condition, ws := queueReady("ws-ready-none")
			Expect(condition).To(BeNil())
			Expect(ws.Status.Conditions).To(BeEmpty())
		})
	})
})
