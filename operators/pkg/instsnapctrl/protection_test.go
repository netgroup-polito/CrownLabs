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

package instsnapctrl_test

import (
	"context"
	"testing"
	"time"

	. "github.com/onsi/gomega"
	admissionv1 "k8s.io/api/admission/v1"
	authenticationv1 "k8s.io/api/authentication/v1"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/record"
	virtv1 "kubevirt.io/api/core/v1"
	cdiv1beta1 "kubevirt.io/containerized-data-importer-api/pkg/apis/core/v1beta1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	ctrlutil "sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/metrics/server"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	apicommon "github.com/netgroup-polito/CrownLabs/operators/api/common"
	clv1alpha1 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha1"
	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	ctrlcommon "github.com/netgroup-polito/CrownLabs/operators/pkg/controller/common"
	instancewebhook "github.com/netgroup-polito/CrownLabs/operators/pkg/controller/instance/webhook"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/controller/template"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/instsnapctrl"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/utils/tests"
)

// TestDeletionProtection exercises watch-driven cleanup against the Kubernetes API.
func TestDeletionProtection(t *testing.T) {
	g := NewWithT(t)
	testEnv := tests.ForgeEnvtestEnv(true)
	cfg, err := testEnv.Start()
	g.Expect(err).NotTo(HaveOccurred())
	t.Cleanup(func() { g.Expect(testEnv.Stop()).To(Succeed()) })

	scheme := runtime.NewScheme()
	g.Expect(corev1.AddToScheme(scheme)).To(Succeed())
	g.Expect(clv1alpha1.AddToScheme(scheme)).To(Succeed())
	g.Expect(clv1alpha2.AddToScheme(scheme)).To(Succeed())
	g.Expect(virtv1.AddToScheme(scheme)).To(Succeed())
	g.Expect(cdiv1beta1.AddToScheme(scheme)).To(Succeed())
	mgr, err := ctrl.NewManager(cfg, ctrl.Options{Scheme: scheme, Metrics: server.Options{BindAddress: "0"}})
	g.Expect(err).NotTo(HaveOccurred())
	cl, err := client.New(cfg, client.Options{Scheme: scheme})
	g.Expect(err).NotTo(HaveOccurred())
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)

	for _, ns := range []string{"workspace-catalog", "workspace-lab", "tenant-alice"} {
		g.Expect(cl.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: ns}})).To(Succeed())
	}
	workspaceSpec := clv1alpha1.WorkspaceSpec{Quota: apicommon.WorkspaceResourceQuota{Instances: 1,
		ResourceSpec: apicommon.ResourceSpec{CPU: 1, Memory: resource.MustParse("1Gi")}}}
	g.Expect(cl.Create(ctx, &clv1alpha1.Workspace{ObjectMeta: metav1.ObjectMeta{Name: "lab"}, Spec: workspaceSpec})).To(Succeed())
	g.Expect(cl.Create(ctx, &clv1alpha2.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "alice",
		Labels: map[string]string{forge.GetWorkspaceTargetLabel("catalog"): "user"}},
		Spec: clv1alpha2.TenantSpec{Email: "alice@example.org", FirstName: "Alice", LastName: "Test",
			Workspaces: []clv1alpha2.TenantWorkspaceEntry{{Name: "catalog", Role: clv1alpha2.User}}},
	})).To(Succeed())
	meta := metav1.ObjectMeta{Name: "golden", Namespace: "workspace-catalog"}
	snap := &clv1alpha2.InstanceSnapshot{ObjectMeta: meta, Spec: clv1alpha2.InstanceSnapshotSpec{
		Environment: "desktop", Instance: clv1alpha2.GenericRef{Name: "source", Namespace: "tenant-alice"},
	}}
	g.Expect(cl.Create(ctx, snap)).To(Succeed())
	snap.Status.Phase = clv1alpha2.SnapshotPhaseCompleted
	snap.Status.Artifact.DataVolumeRef = clv1alpha2.GenericRef{Name: meta.Name, Namespace: meta.Namespace}
	g.Expect(cl.Status().Update(ctx, snap)).To(Succeed())
	dv := &cdiv1beta1.DataVolume{ObjectMeta: meta}
	g.Expect(ctrlutil.SetControllerReference(snap, dv, scheme)).To(Succeed())
	g.Expect(cl.Create(ctx, dv)).To(Succeed())
	pvc := &corev1.PersistentVolumeClaim{ObjectMeta: meta, Spec: corev1.PersistentVolumeClaimSpec{
		AccessModes: []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce},
		Resources:   corev1.VolumeResourceRequirements{Requests: corev1.ResourceList{corev1.ResourceStorage: resource.MustParse("1Gi")}},
	}}
	pvc.Labels = map[string]string{forge.LabelSnapshotArtifactKey: forge.LabelSnapshotArtifactValue}
	// Published PVCs may refer to the DataVolume without setting the controller flag.
	g.Expect(ctrlutil.SetOwnerReference(dv, pvc, scheme)).To(Succeed())
	pvc.OwnerReferences[0].APIVersion = "cdi.kubevirt.io/v1alpha1"
	g.Expect(cl.Create(ctx, pvc)).To(Succeed())

	tmpl := &clv1alpha2.Template{ObjectMeta: metav1.ObjectMeta{Name: "desktop", Namespace: "workspace-lab"}, Spec: clv1alpha2.TemplateSpec{
		WorkspaceRef: clv1alpha2.GenericRef{Name: "lab"},
		Cleanup:      clv1alpha2.CleanupOptions{DeleteAfterCreation: "never", StopAfterInactivity: "never", DeleteAfterInactivity: "never"},
		EnvironmentList: []clv1alpha2.Environment{{Name: "desktop", Image: "workspace-catalog/golden", EnvironmentType: clv1alpha2.ClassLocalVM,
			Resources: clv1alpha2.EnvironmentResources{ReservedCPUPercentage: 50, ResourceSpec: apicommon.ResourceSpec{CPU: 1, Memory: resource.MustParse("1Gi"), Disk: resource.MustParse("1Gi")}}}},
	}}
	other := tmpl.DeepCopy()
	other.Name = "second-template"
	instance := &clv1alpha2.Instance{ObjectMeta: metav1.ObjectMeta{Name: "existing", Namespace: "tenant-alice"}, Spec: clv1alpha2.InstanceSpec{
		Template: clv1alpha2.GenericRef{Name: tmpl.Name, Namespace: tmpl.Namespace}, Tenant: clv1alpha2.GenericRef{Name: "alice"},
	}}
	tmplEvents, snapEvents := record.NewFakeRecorder(100), record.NewFakeRecorder(100)
	templateController := template.Reconciler{Client: mgr.GetClient(), EventsRecorder: tmplEvents, TargetLabel: ctrlcommon.NewLabel("managed", "yes")}
	snapshotController := instsnapctrl.InstanceSnapshotReconciler{Client: mgr.GetClient(), Scheme: scheme, EventsRecorder: snapEvents}
	g.Expect(templateController.SetupWithManager(mgr)).To(Succeed())
	g.Expect(snapshotController.SetupWithManager(mgr, 1)).To(Succeed())
	stopped := make(chan error, 1)
	go func() { stopped <- mgr.Start(ctx) }()
	t.Cleanup(func() {
		cancel()
		g.Eventually(stopped, 10*time.Second).Should(Receive(BeNil()))
	})

	hasFinalizer := func(obj client.Object, finalizer string) bool {
		current := obj.DeepCopyObject().(client.Object)
		return cl.Get(ctx, client.ObjectKeyFromObject(obj), current) == nil && ctrlutil.ContainsFinalizer(current, finalizer)
	}
	g.Eventually(func() bool { return hasFinalizer(pvc, clv1alpha2.SnapshotPVCProtectionFinalizer) }, 10*time.Second).Should(BeTrue())
	expectUsage := func(t *testing.T, status metav1.ConditionStatus) {
		t.Helper()
		NewWithT(t).Eventually(func() bool {
			return cl.Get(ctx, client.ObjectKeyFromObject(snap), snap) == nil &&
				apimeta.IsStatusConditionPresentAndEqual(snap.Status.Conditions, "InUse", status)
		}, 10*time.Second).Should(BeTrue())
	}

	t.Run("a change of image invalidates an old delete confirmation", func(t *testing.T) {
		g := NewWithT(t)
		expectUsage(t, metav1.ConditionFalse)
		unusedVersion := snap.ResourceVersion
		probe := tmpl.DeepCopy()
		probe.Name = "probe"
		g.Expect(cl.Create(ctx, probe)).To(Succeed())
		expectUsage(t, metav1.ConditionTrue)
		// A confirmation from Images based on the old InUse=False must not queue a deletion.
		g.Expect(kerrors.IsConflict(cl.Delete(ctx, snap, client.Preconditions{UID: &snap.UID, ResourceVersion: &unusedVersion}))).To(BeTrue())
		g.Expect(cl.Get(ctx, client.ObjectKeyFromObject(snap), snap)).To(Succeed())
		g.Expect(snap.DeletionTimestamp.IsZero()).To(BeTrue())
		probe.Spec.EnvironmentList[0].Image = "workspace-catalog/another"
		g.Expect(cl.Update(ctx, probe)).To(Succeed())
		expectUsage(t, metav1.ConditionFalse)
		g.Expect(cl.Delete(ctx, probe)).To(Succeed())
	})

	t.Run("a stopped Instance protects its Template and the shared image until the last reference disappears", func(t *testing.T) {
		g := NewWithT(t)
		g.Expect(cl.Create(ctx, tmpl)).To(Succeed())
		g.Expect(cl.Create(ctx, other)).To(Succeed())
		g.Expect(cl.Create(ctx, instance)).To(Succeed())
		expectUsage(t, metav1.ConditionTrue)
		var workspace corev1.Namespace
		g.Expect(cl.Get(ctx, client.ObjectKey{Name: tmpl.Namespace}, &workspace)).To(Succeed())
		g.Expect(hasFinalizer(tmpl, clv1alpha2.TemplateProtectionFinalizer)).To(BeFalse())
		workspace.Labels["managed"] = "yes"
		g.Expect(cl.Update(ctx, &workspace)).To(Succeed())
		g.Eventually(func() bool { return hasFinalizer(tmpl, clv1alpha2.TemplateProtectionFinalizer) }, 10*time.Second).Should(BeTrue())

		g.Expect(cl.Delete(ctx, snap)).To(Succeed())
		g.Eventually(snapEvents.Events, 10*time.Second).Should(Receive(ContainSubstring("DeletionBlocked")))

		restarted := instance.DeepCopy()
		restarted.Spec.Running = true
		req := admission.Request{AdmissionRequest: admissionv1.AdmissionRequest{UserInfo: authenticationv1.UserInfo{Username: "alice"}}}
		validator := instancewebhook.InstanceValidator{Client: mgr.GetClient()}
		_, err := validator.ValidateUpdate(admission.NewContextWithRequest(ctx, req), instance, restarted)
		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(cl.Update(ctx, restarted)).To(Succeed())
		clone, err := forge.DataVolumeSpec(&tmpl.Spec.EnvironmentList[0])
		g.Expect(err).NotTo(HaveOccurred())
		source := &corev1.PersistentVolumeClaim{}
		g.Expect(cl.Get(ctx, client.ObjectKey{Namespace: clone.Source.PVC.Namespace, Name: clone.Source.PVC.Name}, source)).To(Succeed())
		g.Expect(source.UID).To(Equal(pvc.UID))
		g.Expect(source.DeletionTimestamp.IsZero()).To(BeTrue())
		g.Expect(cl.Delete(ctx, tmpl)).To(Succeed())
		g.Eventually(tmplEvents.Events, 10*time.Second).Should(Receive(ContainSubstring(template.ConditionDeletionBlocked)))
		g.Eventually(func() bool {
			return cl.Get(ctx, client.ObjectKeyFromObject(tmpl), tmpl) == nil &&
				apimeta.IsStatusConditionTrue(tmpl.Status.Conditions, template.ConditionDeletionBlocked)
		}, 10*time.Second).Should(BeTrue())
		_, err = validator.ValidateCreate(admission.NewContextWithRequest(ctx, req), instance)
		g.Expect(err).To(MatchError(ContainSubstring("being deleted")))
		_, err = validator.ValidateUpdate(admission.NewContextWithRequest(ctx, req), instance, restarted)
		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(cl.Get(ctx, client.ObjectKeyFromObject(dv), dv)).To(Succeed())
		g.Expect(dv.DeletionTimestamp.IsZero()).To(BeTrue())
		g.Expect(hasFinalizer(pvc, clv1alpha2.SnapshotPVCProtectionFinalizer)).To(BeTrue())

		g.Expect(cl.Delete(ctx, instance)).To(Succeed())
		g.Eventually(func() bool {
			return kerrors.IsNotFound(cl.Get(ctx, client.ObjectKeyFromObject(tmpl), tmpl))
		}, 10*time.Second).Should(BeTrue())
		g.Expect(cl.Get(ctx, client.ObjectKeyFromObject(snap), snap)).To(Succeed())
		g.Expect(cl.Get(ctx, client.ObjectKeyFromObject(dv), dv)).To(Succeed())

		g.Expect(cl.Get(ctx, client.ObjectKeyFromObject(pvc), pvc)).To(Succeed())
		g.Expect(pvc.DeletionTimestamp.IsZero()).To(BeTrue())
		g.Expect(cl.Delete(ctx, pvc)).To(Succeed())
		g.Expect(hasFinalizer(pvc, clv1alpha2.SnapshotPVCProtectionFinalizer)).To(BeTrue())

		// Losing the last reference on UPDATE must wake the old snapshot, too.
		g.Expect(cl.Get(ctx, client.ObjectKeyFromObject(other), other)).To(Succeed())
		other.Spec.EnvironmentList[0].EnvironmentType = clv1alpha2.ClassVM
		g.Expect(cl.Update(ctx, other)).To(Succeed())
		g.Eventually(func() bool {
			return kerrors.IsNotFound(cl.Get(ctx, client.ObjectKeyFromObject(snap), snap))
		}, 10*time.Second).Should(BeTrue())
		g.Expect(kerrors.IsNotFound(cl.Get(ctx, client.ObjectKeyFromObject(dv), dv))).To(BeTrue())
		if err := cl.Get(ctx, client.ObjectKeyFromObject(pvc), pvc); !kerrors.IsNotFound(err) {
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(pvc.Finalizers).NotTo(ContainElement(clv1alpha2.SnapshotPVCProtectionFinalizer))
		}
	})
}
