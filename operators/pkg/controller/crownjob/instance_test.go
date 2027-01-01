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
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/controller/crownjob"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
)

var _ = Describe("The instance controller of the CrownJobs (crownjob-instance)", func() {
	sh := []string{"sh", "-c", "sleep 60"}
	finalizer := forge.CrownJobInstanceFinalizer
	const (
		timeout  = 10 * time.Second
		interval = 100 * time.Millisecond
	)

	BeforeEach(func() { drainEvents() })

	// reconcileInstance reconciles the Instance until the given condition holds: the reconciler reads through a cache.
	reconcileInstanceUntil := func(name string, condition func() bool) {
		EventuallyWithOffset(1, func() bool {
			_, err := instanceReconciler.Reconcile(ctx, ctrl.Request{NamespacedName: types.NamespacedName{Namespace: tenantNamespace, Name: name}})
			Expect(err).ToNot(HaveOccurred())
			return condition()
		}, timeout, interval).Should(BeTrue())
	}

	hasFinalizer := func(name string) func() bool {
		return func() bool {
			inst, err := getInstance(name)
			return err == nil && len(inst.Finalizers) > 0 && inst.Finalizers[0] == finalizer
		}
	}

	// completeJob simulates the Job controller ending the Job successfully, and lets the CrownJob reconciler see it.
	completeJob := func(cj *clv1alpha2.CrownJob) {
		job, err := getJob(cj.Name)
		ExpectWithOffset(1, err).ToNot(HaveOccurred())
		updateJobStatus(job, func(status *batchv1.JobStatus) {
			status.StartTime = ptr.To(metav1.Now())
			status.CompletionTime = ptr.To(metav1.Now())
			status.Succeeded = 1
			status.Conditions = []batchv1.JobCondition{
				jobCondition(batchv1.JobSuccessCriteriaMet, "CompletionsReached", "Reached expected number of succeeded pods"),
				jobCondition(batchv1.JobComplete, "CompletionsReached", "Reached expected number of succeeded pods"),
			}
		})
		reconcileCrownJob(cj)
		ExpectWithOffset(1, crownJobStatus(cj).Phase).To(Equal(clv1alpha2.CrownJobPhaseSucceeded))
	}

	It("Should keep the finalizer while a job is not terminal, and remove it once every job is", func() {
		createInstance(tenantNamespace, "inst-keep", "tpl", tenantName, true)
		cj1, _ := startJob("inst-keep", sh)
		cj2 := newCrownJob("inst-keep", sh, "")
		reconcileCrownJob(cj2)
		Expect(hasFinalizer("inst-keep")()).To(BeTrue())

		By("Reconciling the instance while both jobs run: the finalizer stays")
		reconcileInstanceUntil("inst-keep", func() bool { return true })
		Consistently(hasFinalizer("inst-keep"), time.Second, interval).Should(BeTrue())

		By("Ending one job: the finalizer stays")
		completeJob(cj1)
		for range 5 {
			_, err := instanceReconciler.Reconcile(ctx, ctrl.Request{NamespacedName: types.NamespacedName{Namespace: tenantNamespace, Name: "inst-keep"}})
			Expect(err).ToNot(HaveOccurred())
			time.Sleep(interval)
		}
		Expect(hasFinalizer("inst-keep")()).To(BeTrue())

		By("Ending the other: the finalizer is removed, and the instance stays (it is not being deleted)")
		completeJob(cj2)
		reconcileInstanceUntil("inst-keep", func() bool { return !hasFinalizer("inst-keep")() })
		_, err := getInstance("inst-keep")
		Expect(err).ToNot(HaveOccurred())
	})

	It("Should cancel the jobs not admitted yet of an instance being deleted, and let the admitted ones run until they end", func() {
		createInstance(tenantNamespace, "inst-del", "tpl", tenantName, true)
		admitted, _ := startJob("inst-del", sh)
		reconcileCrownJob(admitted)
		Expect(crownJobStatus(admitted).Phase).To(Equal(clv1alpha2.CrownJobPhaseStarting))
		queued := newCrownJob("inst-del", sh, "")
		reconcileCrownJob(queued)
		Expect(crownJobStatus(queued).Reason).To(Equal(crownjob.ReasonInQueue))
		// A job just admitted by Kueue, whose CrownJob still reads Waiting: it is not canceled.
		justAdmitted := newCrownJob("inst-del", sh, "")
		reconcileCrownJob(justAdmitted)
		job, err := getJob(justAdmitted.Name)
		Expect(err).ToNot(HaveOccurred())
		admit(job)
		Expect(crownJobStatus(justAdmitted).Phase).To(Equal(clv1alpha2.CrownJobPhaseWaiting))
		// A job waiting before its Job exists (e.g., for the Deployment of the instance).
		noJob := newCrownJob("inst-del", sh, "")
		var current clv1alpha2.CrownJob
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(noJob), &current)).To(Succeed())
		current.Status = clv1alpha2.CrownJobStatus{Phase: clv1alpha2.CrownJobPhaseWaiting, Reason: crownjob.ReasonInstanceNotReady, Message: "waiting"}
		Expect(k8sClient.Status().Update(ctx, &current)).To(Succeed())
		// A job its reconciler has not seen yet: left to it.
		unseen := newCrownJob("inst-del", sh, "")
		Expect(hasFinalizer("inst-del")()).To(BeTrue())

		By("Deleting the instance: it is kept by the finalizer")
		drainEvents()
		inst, err := getInstance("inst-del")
		Expect(err).ToNot(HaveOccurred())
		Expect(k8sClient.Delete(ctx, inst)).To(Succeed())
		inst, err = getInstance("inst-del")
		Expect(err).ToNot(HaveOccurred())
		Expect(inst.DeletionTimestamp).ToNot(BeNil())

		reconcileInstanceUntil("inst-del", func() bool {
			return crownJobStatus(queued).Phase == clv1alpha2.CrownJobPhaseFailed && crownJobStatus(noJob).Phase == clv1alpha2.CrownJobPhaseFailed
		})
		message := "The instance inst-del was deleted before your job started."
		expectPhase(queued, clv1alpha2.CrownJobPhaseFailed, crownjob.ReasonCanceled, message)
		expectPhase(noJob, clv1alpha2.CrownJobPhaseFailed, crownjob.ReasonCanceled, message)
		_, err = getJob(queued.Name)
		Expect(kerrors.IsNotFound(err)).To(BeTrue(), "the Job of the canceled job is deleted")
		Expect(drainEvents()).To(ConsistOf("Warning Canceled "+message, "Warning Canceled "+message))

		Expect(crownJobStatus(admitted).Phase).To(Equal(clv1alpha2.CrownJobPhaseStarting))
		Expect(crownJobStatus(justAdmitted).Phase).To(Equal(clv1alpha2.CrownJobPhaseWaiting))
		_, err = getJob(justAdmitted.Name)
		Expect(err).ToNot(HaveOccurred())
		Expect(crownJobStatus(unseen).Phase).To(BeEmpty())
		Expect(hasFinalizer("inst-del")()).To(BeTrue())

		By("The job its reconciler had not seen is refused by it")
		reconcileCrownJob(unseen)
		expectPhase(unseen, clv1alpha2.CrownJobPhaseFailed, crownjob.ReasonCannotStart, "The instance inst-del is being deleted.")
		reconcileCrownJob(justAdmitted)
		Expect(crownJobStatus(justAdmitted).Phase).To(Equal(clv1alpha2.CrownJobPhaseStarting))

		By("Ending the admitted jobs: the finalizer is removed, and the instance is gone")
		completeJob(admitted)
		for range 5 {
			_, err := instanceReconciler.Reconcile(ctx, ctrl.Request{NamespacedName: types.NamespacedName{Namespace: tenantNamespace, Name: "inst-del"}})
			Expect(err).ToNot(HaveOccurred())
			time.Sleep(interval)
		}
		Expect(hasFinalizer("inst-del")()).To(BeTrue(), "one job is still running")
		completeJob(justAdmitted)
		reconcileInstanceUntil("inst-del", func() bool {
			_, err := getInstance("inst-del")
			return kerrors.IsNotFound(err)
		})
	})

	Describe("Canceling a job while another controller acts on it", func() {
		// racingInstanceReconciler returns an instance reconciler that calls the given functions right before and right
		// after it deletes a Job. It lists the CrownJobs from the cache, through their field index, as in the operator.
		racingInstanceReconciler := func(before, after func(job *batchv1.Job)) *crownjob.InstanceReconciler {
			withWatch, err := client.NewWithWatch(testEnv.Config, client.Options{Scheme: k8sClient.Scheme()})
			ExpectWithOffset(1, err).ToNot(HaveOccurred())
			reconciler := instanceReconciler
			reconciler.Client = interceptor.NewClient(withWatch, interceptor.Funcs{
				List: func(ctx context.Context, _ client.WithWatch, list client.ObjectList, opts ...client.ListOption) error {
					return instanceReconciler.List(ctx, list, opts...)
				},
				Delete: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.DeleteOption) error {
					job, ok := obj.(*batchv1.Job)
					Expect(ok).To(BeTrue())
					before(job.DeepCopy())
					if err := c.Delete(ctx, obj, opts...); err != nil {
						return err
					}
					after(job.DeepCopy())
					return nil
				},
			})
			return &reconciler
		}
		nothing := func(*batchv1.Job) {}

		// queuedJob returns a CrownJob in the queue of an instance that is being deleted, once the cache has seen it.
		queuedJob := func(name string) (*clv1alpha2.CrownJob, ctrl.Request) {
			createInstance(tenantNamespace, name, "tpl", tenantName, true)
			cj := newCrownJob(name, sh, "")
			reconcileCrownJob(cj)
			ExpectWithOffset(1, crownJobStatus(cj).Reason).To(Equal(crownjob.ReasonInQueue))
			inst, err := getInstance(name)
			ExpectWithOffset(1, err).ToNot(HaveOccurred())
			ExpectWithOffset(1, k8sClient.Delete(ctx, inst)).To(Succeed())
			EventuallyWithOffset(1, func() clv1alpha2.CrownJobPhase {
				var cached clv1alpha2.CrownJob
				_ = instanceReconciler.Get(ctx, client.ObjectKeyFromObject(cj), &cached)
				return cached.Status.Phase
			}, timeout, interval).Should(Equal(clv1alpha2.CrownJobPhaseWaiting))
			drainEvents()
			return cj, ctrl.Request{NamespacedName: types.NamespacedName{Namespace: tenantNamespace, Name: name}}
		}

		It("Should not cancel a job that Kueue admits right before its Job is deleted", func() {
			cj, req := queuedJob("inst-race-admit")
			admitted := 0
			reconciler := racingInstanceReconciler(func(job *batchv1.Job) { admit(job); admitted++ }, nothing)
			Expect(reconciler.Reconcile(ctx, req)).To(Equal(ctrl.Result{RequeueAfter: time.Second}))
			Expect(admitted).To(Equal(1), "the race happened")

			job, err := getJob(cj.Name)
			Expect(err).ToNot(HaveOccurred())
			Expect(job.DeletionTimestamp).To(BeNil())
			Expect(job.Spec.Suspend).To(HaveValue(BeFalse()))
			expectPhase(cj, clv1alpha2.CrownJobPhaseWaiting, crownjob.ReasonInQueue, "Your job is waiting in the queue of workspace ws.")
			Expect(drainEvents()).To(BeEmpty())

			By("The next reconcile leaves the job, and the CrownJob controller reports it as Starting")
			Expect(reconciler.Reconcile(ctx, req)).To(Equal(ctrl.Result{}))
			Expect(admitted).To(Equal(1), "no other deletion")
			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseStarting, crownjob.ReasonAdmitted, "Your job is starting.")
			Expect(hasFinalizer("inst-race-admit")()).To(BeTrue())
		})

		It("Should read as Canceled, once, when the CrownJob controller sees the deletion of the Job first", func() {
			cj, req := queuedJob("inst-race-seen")
			message := "The instance inst-race-seen was deleted before your job started."
			seen := 0
			reconciler := racingInstanceReconciler(nothing, func(*batchv1.Job) {
				reconcileCrownJob(cj)
				expectPhase(cj, clv1alpha2.CrownJobPhaseFailed, crownjob.ReasonCanceled, message)
				seen++
			})
			Expect(reconciler.Reconcile(ctx, req)).To(Equal(ctrl.Result{RequeueAfter: time.Second}))
			Expect(seen).To(Equal(1), "the race happened")
			reconcileInstanceUntil("inst-race-seen", func() bool {
				_, err := getInstance("inst-race-seen")
				return kerrors.IsNotFound(err)
			})
			expectPhase(cj, clv1alpha2.CrownJobPhaseFailed, crownjob.ReasonCanceled, message)
			Expect(drainEvents()).To(ConsistOf("Warning Canceled " + message))
		})

		DescribeTable("Should read as Error when its Job is deleted by hand",
			func(name string, prepare func(cj *clv1alpha2.CrownJob), phase clv1alpha2.CrownJobPhase, deleteInstance bool) {
				createInstance(tenantNamespace, name, "tpl", tenantName, true)
				cj := newCrownJob(name, sh, "")
				reconcileCrownJob(cj)
				prepare(cj)
				Expect(crownJobStatus(cj).Phase).To(Equal(phase))
				if deleteInstance {
					inst, err := getInstance(name)
					Expect(err).ToNot(HaveOccurred())
					Expect(k8sClient.Delete(ctx, inst)).To(Succeed())
				}
				job, err := getJob(cj.Name)
				Expect(err).ToNot(HaveOccurred())
				Expect(k8sClient.Delete(ctx, job, client.PropagationPolicy(metav1.DeletePropagationBackground))).To(Succeed())
				reconcileCrownJob(cj)
				expectPhase(cj, clv1alpha2.CrownJobPhaseFailed, crownjob.ReasonError, "The job was deleted before it ended.")
			},
			Entry("while it waits, and its instance is not being deleted", "inst-hand-waiting",
				func(*clv1alpha2.CrownJob) {}, clv1alpha2.CrownJobPhaseWaiting, false),
			Entry("while it starts, and its instance is being deleted", "inst-hand-starting", func(cj *clv1alpha2.CrownJob) {
				job, err := getJob(cj.Name)
				Expect(err).ToNot(HaveOccurred())
				admit(job)
				reconcileCrownJob(cj)
			}, clv1alpha2.CrownJobPhaseStarting, true),
			Entry("while it runs, and its instance is being deleted", "inst-hand-running", func(cj *clv1alpha2.CrownJob) {
				job, err := getJob(cj.Name)
				Expect(err).ToNot(HaveOccurred())
				admit(job)
				updateJobStatus(job, func(status *batchv1.JobStatus) {
					status.StartTime, status.Active, status.Ready = ptr.To(metav1.Now()), 1, ptr.To[int32](1)
				})
				reconcileCrownJob(cj)
			}, clv1alpha2.CrownJobPhaseRunning, true),
		)

		It("Should read as Canceled when its instance no longer exists", func() {
			cj, _ := queuedJob("inst-race-gone")
			inst, err := getInstance("inst-race-gone")
			Expect(err).ToNot(HaveOccurred())
			inst.Finalizers = nil
			Expect(k8sClient.Update(ctx, inst)).To(Succeed())
			job, err := getJob(cj.Name)
			Expect(err).ToNot(HaveOccurred())
			Expect(k8sClient.Delete(ctx, job, client.PropagationPolicy(metav1.DeletePropagationBackground))).To(Succeed())
			reconcileCrownJob(cj)
			expectPhase(cj, clv1alpha2.CrownJobPhaseFailed, crownjob.ReasonCanceled, "The instance inst-race-gone was deleted before your job started.")
		})
	})

	It("Should cancel a job that waits for the Job of a deleted CrownJob with the same name, and leave that Job alone", func() {
		createInstance(tenantNamespace, "inst-name", "tpl", tenantName, true)
		// The Instance is kept by an admitted job.
		_, _ = startJob("inst-name", sh)
		leftover := &batchv1.Job{
			ObjectMeta: metav1.ObjectMeta{Name: "cj-name-in-use", Namespace: tenantNamespace, OwnerReferences: []metav1.OwnerReference{{
				APIVersion: clv1alpha2.GroupVersion.String(), Kind: "CrownJob", Name: "cj-name-in-use", UID: "earlier", Controller: ptr.To(true)}}},
			Spec: batchv1.JobSpec{Suspend: ptr.To(true), Template: corev1.PodTemplateSpec{Spec: corev1.PodSpec{
				RestartPolicy: corev1.RestartPolicyNever, Containers: []corev1.Container{{Name: "c", Image: "busybox"}}}}},
		}
		create(leftover)
		cj := &clv1alpha2.CrownJob{ObjectMeta: metav1.ObjectMeta{Name: leftover.Name, Namespace: tenantNamespace},
			Spec: clv1alpha2.CrownJobSpec{Instance: "inst-name", Args: sh}}
		create(cj)
		reconcileCrownJob(cj)
		Expect(crownJobStatus(cj).Reason).To(Equal(crownjob.ReasonNameInUse))

		inst, err := getInstance("inst-name")
		Expect(err).ToNot(HaveOccurred())
		Expect(k8sClient.Delete(ctx, inst)).To(Succeed())
		reconcileInstanceUntil("inst-name", func() bool { return crownJobStatus(cj).Phase == clv1alpha2.CrownJobPhaseFailed })
		expectPhase(cj, clv1alpha2.CrownJobPhaseFailed, crownjob.ReasonCanceled, "The instance inst-name was deleted before your job started.")
		reconcileCrownJob(cj)
		job, err := getJob(leftover.Name)
		Expect(err).ToNot(HaveOccurred())
		Expect(job.UID).To(Equal(leftover.UID))
		Expect(job.DeletionTimestamp).To(BeNil())
	})

	It("Should remove the finalizer when the running jobs are deleted (the force path)", func() {
		createInstance(tenantNamespace, "inst-force", "tpl", tenantName, true)
		cj, _ := startJob("inst-force", sh)
		reconcileCrownJob(cj)
		inst, err := getInstance("inst-force")
		Expect(err).ToNot(HaveOccurred())
		Expect(k8sClient.Delete(ctx, inst)).To(Succeed())
		reconcileInstanceUntil("inst-force", func() bool { return true })
		Consistently(hasFinalizer("inst-force"), time.Second, interval).Should(BeTrue())

		Expect(k8sClient.Delete(ctx, cj)).To(Succeed())
		reconcileInstanceUntil("inst-force", func() bool {
			_, err := getInstance("inst-force")
			return kerrors.IsNotFound(err)
		})
	})

	It("Should remove a finalizer left on an instance without jobs, and leave untargeted namespaces alone", func() {
		createInstance(tenantNamespace, "inst-leftover", "tpl", tenantName, true)
		inst, err := getInstance("inst-leftover")
		Expect(err).ToNot(HaveOccurred())
		inst.Finalizers = []string{finalizer}
		Expect(k8sClient.Update(ctx, inst)).To(Succeed())
		reconcileInstanceUntil("inst-leftover", func() bool { return !hasFinalizer("inst-leftover")() })

		var untargeted clv1alpha2.Instance
		key := types.NamespacedName{Namespace: untargetedNamespace, Name: "inst"}
		Expect(k8sClient.Get(ctx, key, &untargeted)).To(Succeed())
		untargeted.Finalizers = []string{finalizer}
		Expect(k8sClient.Update(ctx, &untargeted)).To(Succeed())
		Eventually(func() error {
			_, err := instanceReconciler.Reconcile(ctx, ctrl.Request{NamespacedName: key})
			return err
		}, timeout, interval).Should(Succeed())
		Consistently(func() []string {
			_, _ = instanceReconciler.Reconcile(ctx, ctrl.Request{NamespacedName: key})
			Expect(k8sClient.Get(ctx, key, &untargeted)).To(Succeed())
			return untargeted.Finalizers
		}, time.Second, interval).Should(ConsistOf(finalizer))
		untargeted.Finalizers = nil
		Expect(k8sClient.Update(ctx, &untargeted)).To(Succeed())
	})

	It("Should map a CrownJob to its instance, in the namespace of the CrownJob", func() {
		cj := &clv1alpha2.CrownJob{
			ObjectMeta: metav1.ObjectMeta{Name: "cj", Namespace: tenantNamespace},
			Spec:       clv1alpha2.CrownJobSpec{Instance: "inst-x"},
		}
		Expect(crownjob.CrownJobToInstance(ctx, cj)).To(Equal([]reconcile.Request{
			{NamespacedName: types.NamespacedName{Namespace: tenantNamespace, Name: "inst-x"}},
		}))
		Expect(crownjob.CrownJobToInstance(ctx, &clv1alpha2.CrownJob{})).To(BeEmpty())
	})
})
