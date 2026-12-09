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
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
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

	apicommon "github.com/netgroup-polito/CrownLabs/operators/api/common"
	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	ctrlcommon "github.com/netgroup-polito/CrownLabs/operators/pkg/controller/common"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/controller/template"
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
	g.Expect(clv1alpha2.AddToScheme(scheme)).To(Succeed())
	g.Expect(virtv1.AddToScheme(scheme)).To(Succeed())
	g.Expect(cdiv1beta1.AddToScheme(scheme)).To(Succeed())
	mgr, err := ctrl.NewManager(cfg, ctrl.Options{Scheme: scheme, Metrics: server.Options{BindAddress: "0"}})
	g.Expect(err).NotTo(HaveOccurred())
	cl, err := client.New(cfg, client.Options{Scheme: scheme})
	g.Expect(err).NotTo(HaveOccurred())
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)

	for _, ns := range []string{"catalog", "workspace", "tenant"} {
		g.Expect(cl.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: ns}})).To(Succeed())
	}
	meta := metav1.ObjectMeta{Name: "golden", Namespace: "catalog"}
	snap := &clv1alpha2.InstanceSnapshot{ObjectMeta: meta, Spec: clv1alpha2.InstanceSnapshotSpec{
		Environment: "desktop", Instance: clv1alpha2.GenericRef{Name: "source", Namespace: "tenant"},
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
	g.Expect(ctrlutil.SetControllerReference(dv, pvc, scheme)).To(Succeed())
	g.Expect(cl.Create(ctx, pvc)).To(Succeed())

	tmpl := &clv1alpha2.Template{ObjectMeta: metav1.ObjectMeta{Name: "desktop", Namespace: "workspace"}, Spec: clv1alpha2.TemplateSpec{
		WorkspaceRef: clv1alpha2.GenericRef{Name: "workspace"},
		Cleanup:      clv1alpha2.CleanupOptions{DeleteAfterCreation: "never", StopAfterInactivity: "never", DeleteAfterInactivity: "never"},
		EnvironmentList: []clv1alpha2.Environment{{Name: "desktop", Image: "catalog/golden", EnvironmentType: clv1alpha2.ClassLocalVM,
			Resources: clv1alpha2.EnvironmentResources{ReservedCPUPercentage: 50, ResourceSpec: apicommon.ResourceSpec{CPU: 1, Memory: resource.MustParse("1Gi")}}}},
	}}
	other := tmpl.DeepCopy()
	other.Name = "second-template"
	g.Expect(cl.Create(ctx, tmpl)).To(Succeed())
	g.Expect(cl.Create(ctx, other)).To(Succeed())
	instance := &clv1alpha2.Instance{ObjectMeta: metav1.ObjectMeta{Name: "existing", Namespace: "tenant"}, Spec: clv1alpha2.InstanceSpec{
		Template: clv1alpha2.GenericRef{Name: tmpl.Name, Namespace: tmpl.Namespace}, Tenant: clv1alpha2.GenericRef{Name: "tenant"},
	}}
	g.Expect(cl.Create(ctx, instance)).To(Succeed())
	tmplEvents, snapEvents := record.NewFakeRecorder(100), record.NewFakeRecorder(100)
	templateController := template.Reconciler{Client: mgr.GetClient(), APIReader: cl, EventsRecorder: tmplEvents, TargetLabel: ctrlcommon.NewLabel("managed", "yes")}
	snapshotController := instsnapctrl.InstanceSnapshotReconciler{Client: mgr.GetClient(), APIReader: cl, Scheme: scheme, EventsRecorder: snapEvents}
	g.Expect(templateController.SetupWithManager(mgr)).To(Succeed())
	g.Expect(snapshotController.SetupWithManager(mgr, 1)).To(Succeed())
	stopped := make(chan error, 1)
	go func() { stopped <- mgr.Start(ctx) }()
	t.Cleanup(func() { cancel(); g.Eventually(stopped, 10*time.Second).Should(Receive(BeNil())) })

	hasFinalizer := func(obj client.Object, finalizer string) bool {
		current := obj.DeepCopyObject().(client.Object)
		return cl.Get(ctx, client.ObjectKeyFromObject(obj), current) == nil && ctrlutil.ContainsFinalizer(current, finalizer)
	}
	g.Eventually(func() bool { return hasFinalizer(pvc, clv1alpha2.SnapshotPVCProtectionFinalizer) }, 10*time.Second).Should(BeTrue())
	var workspace corev1.Namespace
	g.Expect(cl.Get(ctx, client.ObjectKey{Name: "workspace"}, &workspace)).To(Succeed())
	g.Expect(hasFinalizer(tmpl, clv1alpha2.TemplateProtectionFinalizer)).To(BeFalse())
	workspace.Labels["managed"] = "yes"
	g.Expect(cl.Update(ctx, &workspace)).To(Succeed())
	g.Eventually(func() bool { return hasFinalizer(tmpl, clv1alpha2.TemplateProtectionFinalizer) }, 10*time.Second).Should(BeTrue())

	g.Expect(cl.Delete(ctx, snap)).To(Succeed())
	g.Eventually(snapEvents.Events, 10*time.Second).Should(Receive(ContainSubstring("DeletionBlocked")))
	g.Expect(cl.Delete(ctx, tmpl)).To(Succeed())
	g.Eventually(tmplEvents.Events, 10*time.Second).Should(Receive(ContainSubstring("DeletionBlocked")))
	g.Expect(cl.Get(ctx, client.ObjectKeyFromObject(dv), dv)).To(Succeed())
	g.Expect(dv.DeletionTimestamp.IsZero()).To(BeTrue())
	g.Expect(hasFinalizer(pvc, clv1alpha2.SnapshotPVCProtectionFinalizer)).To(BeTrue())

	g.Expect(cl.Delete(ctx, instance)).To(Succeed())
	g.Eventually(func() bool { return kerrors.IsNotFound(cl.Get(ctx, client.ObjectKeyFromObject(tmpl), tmpl)) }, 10*time.Second).Should(BeTrue())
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
	g.Eventually(func() bool { return kerrors.IsNotFound(cl.Get(ctx, client.ObjectKeyFromObject(snap), snap)) }, 10*time.Second).Should(BeTrue())
	g.Expect(kerrors.IsNotFound(cl.Get(ctx, client.ObjectKeyFromObject(dv), dv))).To(BeTrue())
	if err := cl.Get(ctx, client.ObjectKeyFromObject(pvc), pvc); !kerrors.IsNotFound(err) {
		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(pvc.Finalizers).NotTo(ContainElement(clv1alpha2.SnapshotPVCProtectionFinalizer))
	}
}
