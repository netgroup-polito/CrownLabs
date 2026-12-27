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

package instautoctrl_test

import (
	"context"
	"fmt"
	"time"

	"github.com/golang/mock/gomock"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	apicommon "github.com/netgroup-polito/CrownLabs/operators/api/common"
	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	clctx "github.com/netgroup-polito/CrownLabs/operators/pkg/clcontext"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/instautoctrl"
)

var _ = Describe("Instautoctrl inactivity unit test", func() {
	// Define utility constants for object names and testing timeouts/durations and intervals.
	const (
		PersistentInstanceName                 = "test-instance-persistent"
		PersistentInstanceName2                = "test-instance-persistent2"
		NonPersistentInstanceName              = "test-instance-non-persistent"
		WorkingNamespace                       = "working-namespace"
		persistentTemplateName                 = "test-template-persistent"
		persistentTemplateName2                = "test-template-persistent-2"
		nonPersistentTemplateName              = "test-template-non-persistent"
		TenantName                             = "test-tenant"
		CustomDeleteAfter                      = instautoctrl.NeverTimeoutValue
		CustomStopAfterInactivity              = instautoctrl.NeverTimeoutValue
		CustomDeleteAfterNonPersistent         = "1m"
		CustomStopAfterInactivityNonPersistent = "1m"
		CustomDeleteAfterPersistent2           = "0m"
		CustomStopAfterInactivityPersistent2   = "0m"

		timeout  = time.Second * 150
		interval = time.Millisecond * 500
	)
	whiteListMap := map[string]string{
		"crownlabs.polito.it/operator-selector": "test-suite",
	}

	var (
		workingNs = corev1.Namespace{
			TypeMeta: metav1.TypeMeta{},
			ObjectMeta: metav1.ObjectMeta{
				Name: WorkingNamespace,
				Labels: map[string]string{
					"crownlabs.polito.it/operator-selector": "test-suite",
				},
			},
			Spec:   corev1.NamespaceSpec{},
			Status: corev1.NamespaceStatus{},
		}
		tenantNs = corev1.Namespace{
			TypeMeta: metav1.TypeMeta{},
			ObjectMeta: metav1.ObjectMeta{
				Name: TenantName,
				Labels: map[string]string{
					"crownlabs.polito.it/operator-selector": "test-suite",
					"crownlabs.polito.it/tenant":            TenantName,
				},
			},
			Spec:   corev1.NamespaceSpec{},
			Status: corev1.NamespaceStatus{},
		}
		templatePersistentEnvironment = clv1alpha2.TemplateSpec{
			WorkspaceRef: clv1alpha2.GenericRef{},
			PrettyName:   "My Template",
			Description:  "Description of my template",
			EnvironmentList: []clv1alpha2.Environment{
				{
					Name:    "env-1",
					GuiMode: clv1alpha2.GuiModeWeb,
					Resources: clv1alpha2.EnvironmentResources{
						ResourceSpec: apicommon.ResourceSpec{
							CPU:    1,
							Memory: resource.MustParse("1Gi"),
						},
						ReservedCPUPercentage: 1,
					},
					EnvironmentType: clv1alpha2.ClassVM,
					Persistent:      true,
					Image:           "crownlabs/vm",
				},
			},
			Cleanup: clv1alpha2.CleanupOptions{
				DeleteAfterCreation:   "never",
				StopAfterInactivity:   "never",
				DeleteAfterInactivity: "never",
			},
		}
		templateNonPersistentEnvironment = clv1alpha2.TemplateSpec{
			WorkspaceRef: clv1alpha2.GenericRef{},
			PrettyName:   "My Template",
			Description:  "Description of my template",
			EnvironmentList: []clv1alpha2.Environment{
				{
					Name:    "env-1",
					GuiMode: clv1alpha2.GuiModeWeb,
					Resources: clv1alpha2.EnvironmentResources{
						ResourceSpec: apicommon.ResourceSpec{
							CPU:    1,
							Memory: resource.MustParse("1Gi"),
						},
						ReservedCPUPercentage: 1,
					},
					EnvironmentType: clv1alpha2.ClassVM,
					Persistent:      false,
					Image:           "crownlabs/vm",
				},
			},
			Cleanup: clv1alpha2.CleanupOptions{
				DeleteAfterCreation:   CustomDeleteAfterNonPersistent,
				StopAfterInactivity:   CustomStopAfterInactivityNonPersistent,
				DeleteAfterInactivity: "never",
			},
		}
		templatePersistentEnvironmentWithCustomStopAfterInactivity = clv1alpha2.TemplateSpec{
			WorkspaceRef: clv1alpha2.GenericRef{},
			PrettyName:   "My Template",
			Description:  "Description of my template",
			EnvironmentList: []clv1alpha2.Environment{
				{
					Name:    "env-1",
					GuiMode: clv1alpha2.GuiModeWeb,
					Resources: clv1alpha2.EnvironmentResources{
						ResourceSpec: apicommon.ResourceSpec{
							CPU:    1,
							Memory: resource.MustParse("1Gi"),
						},
						ReservedCPUPercentage: 1,
					},
					EnvironmentType: clv1alpha2.ClassVM,
					Persistent:      false,
					Image:           "crownlabs/vm",
				},
			},
			Cleanup: clv1alpha2.CleanupOptions{
				DeleteAfterCreation:   CustomDeleteAfterPersistent2,
				StopAfterInactivity:   CustomStopAfterInactivityPersistent2,
				DeleteAfterInactivity: "never",
			},
		}
		persistentTemplate2 = clv1alpha2.Template{
			TypeMeta: metav1.TypeMeta{},
			ObjectMeta: metav1.ObjectMeta{
				Name:      persistentTemplateName2,
				Namespace: WorkingNamespace,
			},
			Spec:   templatePersistentEnvironmentWithCustomStopAfterInactivity,
			Status: clv1alpha2.TemplateStatus{},
		}
		persistentTemplate = clv1alpha2.Template{
			TypeMeta: metav1.TypeMeta{},
			ObjectMeta: metav1.ObjectMeta{
				Name:      persistentTemplateName,
				Namespace: WorkingNamespace,
			},
			Spec:   templatePersistentEnvironment,
			Status: clv1alpha2.TemplateStatus{},
		}
		nonPersistentTemplate = clv1alpha2.Template{
			TypeMeta: metav1.TypeMeta{},
			ObjectMeta: metav1.ObjectMeta{
				Name:      nonPersistentTemplateName,
				Namespace: WorkingNamespace,
			},
			Spec:   templateNonPersistentEnvironment,
			Status: clv1alpha2.TemplateStatus{},
		}
		persistentInstance2 = clv1alpha2.Instance{
			TypeMeta: metav1.TypeMeta{},
			ObjectMeta: metav1.ObjectMeta{
				Name:      PersistentInstanceName2,
				Namespace: tenantNs.Name,
				Labels: map[string]string{
					"crownlabs.polito.it/operator-selector": "test-suite",
					"crownlabs.polito.it/tenant":            TenantName,
					"crownlabs.polito.it/workspace":         WorkingNamespace,
					"crownlabs.polito.it/template":          persistentTemplateName2,
					"crownlabs.polito.it/instance-type":     "persistent",
				},
			},
			Spec: clv1alpha2.InstanceSpec{
				Running: true,
				Template: clv1alpha2.GenericRef{
					Name:      persistentTemplateName2,
					Namespace: WorkingNamespace,
				},
				Tenant: clv1alpha2.GenericRef{
					Name:      TenantName,
					Namespace: tenantNs.Name,
				},
			},
			Status: clv1alpha2.InstanceStatus{},
		}

		persistentInstance = clv1alpha2.Instance{
			TypeMeta: metav1.TypeMeta{},
			ObjectMeta: metav1.ObjectMeta{
				Name:      PersistentInstanceName,
				Namespace: tenantNs.Name,
				Labels: map[string]string{
					"crownlabs.polito.it/operator-selector": "test-suite",
					"crownlabs.polito.it/tenant":            TenantName,
					"crownlabs.polito.it/workspace":         WorkingNamespace,
					"crownlabs.polito.it/template":          nonPersistentTemplateName,
					"crownlabs.polito.it/instance-type":     "persistent",
				},
			},
			Spec: clv1alpha2.InstanceSpec{
				Running: true,
				Template: clv1alpha2.GenericRef{
					Name:      persistentTemplateName,
					Namespace: WorkingNamespace,
				},
				Tenant: clv1alpha2.GenericRef{
					Name:      TenantName,
					Namespace: tenantNs.Name,
				},
			},
			Status: clv1alpha2.InstanceStatus{},
		}
		nonPersistentInstance = clv1alpha2.Instance{
			TypeMeta: metav1.TypeMeta{},
			ObjectMeta: metav1.ObjectMeta{
				Name:      NonPersistentInstanceName,
				Namespace: tenantNs.Name,
				Labels: map[string]string{
					"crownlabs.polito.it/operator-selector": "test-suite",
					"crownlabs.polito.it/tenant":            TenantName,
					"crownlabs.polito.it/workspace":         WorkingNamespace,
					"crownlabs.polito.it/template":          nonPersistentTemplateName,
					"crownlabs.polito.it/instance-type":     "non-persistent",
				},
			},
			Spec: clv1alpha2.InstanceSpec{
				Running: true,
				Template: clv1alpha2.GenericRef{
					Name:      nonPersistentTemplateName,
					Namespace: WorkingNamespace,
				},
				Tenant: clv1alpha2.GenericRef{
					Name:      TenantName,
					Namespace: tenantNs.Name,
				},
			},
			Status: clv1alpha2.InstanceStatus{},
		}

		tenant = clv1alpha2.Tenant{
			TypeMeta: metav1.TypeMeta{},
			ObjectMeta: metav1.ObjectMeta{
				Name:      TenantName,
				Namespace: TenantName,
				Labels: map[string]string{
					"crownlabs.polito.it/operator-selector": "test-suite",
				},
			},
			Spec: clv1alpha2.TenantSpec{
				FirstName: "John",
				LastName:  "Doe",
				Email:     "john@gmail.com",
				Workspaces: []clv1alpha2.TenantWorkspaceEntry{
					{Name: workingNs.Name,
						Role: "user"},
				},
			}}
	)

	var cleanupEnvironment = func() {
		By("Cleaning up the environment")
		By("Deleting templates")
		Expect(k8sClient.Delete(ctx, &persistentTemplate)).Should(Succeed())
		Expect(k8sClient.Delete(ctx, &nonPersistentTemplate)).Should(Succeed())
		Expect(k8sClient.Delete(ctx, &persistentTemplate2)).Should(Succeed())

		By("Deleting instances")
		Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, &persistentInstance))).To(Succeed())
		Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, &nonPersistentInstance))).To(Succeed())
		Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, &persistentInstance2))).To(Succeed())

		By("Deleting tenant")
		Expect(k8sClient.Delete(ctx, &tenant)).Should(Succeed())
	}

	BeforeEach(func() {
		mockProm.EXPECT().
			IsPrometheusHealthy(gomock.Any(), gomock.Any()).
			Return(true, nil).
			AnyTimes()

		mockProm.EXPECT().
			GetLastActivityTime(gomock.Any(), gomock.Any()).
			Return(time.Now(), nil).
			AnyTimes()

		mockProm.EXPECT().
			GetQueryNginxData().
			Return("").
			AnyTimes()

		mockProm.EXPECT().
			GetQuerySSHData().
			Return("").
			AnyTimes()

		mockProm.EXPECT().
			GetQueryWebSSHData().
			Return("").
			AnyTimes()

		newNs := workingNs.DeepCopy()
		tenNs := tenantNs.DeepCopy()
		newPersistentTemplate := persistentTemplate.DeepCopy()
		newNonPersistentTemplate := nonPersistentTemplate.DeepCopy()
		newPersistentTemplate2 := persistentTemplate2.DeepCopy()
		newPersistentInstance := persistentInstance.DeepCopy()
		newNonPersistentInstance := nonPersistentInstance.DeepCopy()
		newPersistentInstance2 := persistentInstance2.DeepCopy()
		newTenant := tenant.DeepCopy()

		By("Creating the namespace where to create instance and template")
		err1 := k8sClient.Create(ctx, tenNs)
		err2 := k8sClient.Create(ctx, newNs)
		if (err1 != nil || err2 != nil) && (kerrors.IsAlreadyExists(err1) || kerrors.IsAlreadyExists(err2)) {
			cleanupEnvironment()
		} else if err1 != nil || err2 != nil {
			Fail(fmt.Sprintf("Unable to create namespace -> %s %s", err1, err2))
		}

		By("By checking that the namespace has been created")
		workNs := &corev1.Namespace{}
		tenantNs := &corev1.Namespace{}

		nsLookupKey := types.NamespacedName{Name: WorkingNamespace}
		doesEventuallyExists(ctx, nsLookupKey, workNs, BeTrue(), timeout, interval, k8sClient)
		tenantNsLookupKey := types.NamespacedName{Name: TenantName}
		doesEventuallyExists(ctx, tenantNsLookupKey, tenantNs, BeTrue(), timeout, interval, k8sClient)

		By("Creating the templates")

		Expect(k8sClient.Create(ctx, newPersistentTemplate)).Should(Succeed())
		Expect(k8sClient.Create(ctx, newNonPersistentTemplate)).Should(Succeed())
		Expect(k8sClient.Create(ctx, newPersistentTemplate2)).Should(Succeed())

		By("By checking that the template has been created")
		persistentTemplateLookupKey := types.NamespacedName{Name: persistentTemplateName, Namespace: WorkingNamespace}
		nonPersistentTemplateLookupKey := types.NamespacedName{Name: nonPersistentTemplateName, Namespace: WorkingNamespace}
		persistentTemplate2LookupKey := types.NamespacedName{Name: persistentTemplateName2, Namespace: WorkingNamespace}
		createdPersitentTemplate := &clv1alpha2.Template{}
		createdNonPersitentTemplate := &clv1alpha2.Template{}
		createdPersistentTemplate2 := &clv1alpha2.Template{}

		doesEventuallyExists(ctx, persistentTemplateLookupKey, createdPersitentTemplate, BeTrue(), timeout, interval, k8sClient)
		doesEventuallyExists(ctx, nonPersistentTemplateLookupKey, createdNonPersitentTemplate, BeTrue(), timeout, interval, k8sClient)
		doesEventuallyExists(ctx, persistentTemplate2LookupKey, createdPersistentTemplate2, BeTrue(), timeout, interval, k8sClient)

		By("Creating the tenant")
		Expect(k8sClient.Create(ctx, newTenant)).Should(Succeed())

		By("Checking that the tenant has been created")
		tenantLookupKey := types.NamespacedName{Name: TenantName, Namespace: WorkingNamespace}
		createdTenant := &clv1alpha2.Tenant{}
		doesEventuallyExists(ctx, tenantLookupKey, createdTenant, BeTrue(), timeout, interval, k8sClient)

		By("Creating the instances")
		Expect(k8sClient.Create(ctx, newPersistentInstance)).Should(Succeed())
		Expect(k8sClient.Create(ctx, newNonPersistentInstance)).Should(Succeed())
		Expect(k8sClient.Create(ctx, newPersistentInstance2)).Should(Succeed())

		By("Checking that the instances has been created")
		persistanteInstanceLookupKey := types.NamespacedName{Name: PersistentInstanceName, Namespace: tenantNs.Name}
		nonPersistentInstanceLookupKey := types.NamespacedName{Name: NonPersistentInstanceName, Namespace: tenNs.Name}
		persistentInstance2LookupKey := types.NamespacedName{Name: PersistentInstanceName, Namespace: tenantNs.Name}
		createdPersistentInstance := &clv1alpha2.Instance{}
		createdNonPersistentInstance := &clv1alpha2.Instance{}
		createdPersistentInstance2 := &clv1alpha2.Instance{}

		doesEventuallyExists(ctx, persistanteInstanceLookupKey, createdPersistentInstance, BeTrue(), timeout, interval, k8sClient)
		doesEventuallyExists(ctx, nonPersistentInstanceLookupKey, createdNonPersistentInstance, BeTrue(), timeout, interval, k8sClient)
		doesEventuallyExists(ctx, persistentInstance2LookupKey, createdPersistentInstance2, BeTrue(), timeout, interval, k8sClient)

	})

	Describe("testing TerminateInstance function", func() {
		It("should delete the instance successfully when terminated", func() {
			r := &instautoctrl.InstanceInactiveTerminationReconciler{
				Client:             k8sClient,
				NamespaceWhitelist: metav1.LabelSelector{MatchLabels: whiteListMap, MatchExpressions: []metav1.LabelSelectorRequirement{}},
				Prometheus:         mockProm,
			}

			By("Checking that the instance is running")
			InstanceLookupKey := types.NamespacedName{Name: NonPersistentInstanceName, Namespace: tenantNs.Name}
			currentInstance := &clv1alpha2.Instance{}
			doesEventuallyExists(ctx, InstanceLookupKey, currentInstance, BeTrue(), timeout, interval, k8sClient)
			TemplateLookupKey := types.NamespacedName{Name: nonPersistentTemplateName, Namespace: WorkingNamespace}
			currentTemplate := &clv1alpha2.Template{}
			doesEventuallyExists(ctx, TemplateLookupKey, currentTemplate, BeTrue(), timeout, interval, k8sClient)
			tenantLookupKey := types.NamespacedName{Name: TenantName, Namespace: tenantNs.Name}
			currentTenant := &clv1alpha2.Tenant{}
			doesEventuallyExists(ctx, tenantLookupKey, currentTenant, BeTrue(), timeout, interval, k8sClient)
			ctx := context.Background()
			ctx, _ = clctx.InstanceInto(ctx, currentInstance)
			ctx, _ = clctx.TemplateInto(ctx, currentTemplate)
			ctx, _ = clctx.TenantInto(ctx, currentTenant)
			By("Calling TerminateInstance function")
			var deleteInstance bool
			err := r.TerminateInstance(ctx, &deleteInstance)
			Expect(err).ToNot(HaveOccurred())

			By("Checking that the delete flag has been set for non-persistent instance")
			Expect(deleteInstance).To(BeTrue(), "deleteInstance flag should be set to true for non-persistent instances")
		})
	})

	Describe("Testing UpdateLastActivity function", func() {
		It("should update the last login time of the instance", func() {

			r := &instautoctrl.InstanceInactiveTerminationReconciler{
				Client:             k8sClient,
				NamespaceWhitelist: metav1.LabelSelector{MatchLabels: whiteListMap, MatchExpressions: []metav1.LabelSelectorRequirement{}},
				Prometheus:         mockProm,
			}

			By("Checking that the instance is running")
			InstanceLookupKey := types.NamespacedName{Name: NonPersistentInstanceName, Namespace: tenantNs.Name}
			currentInstance := &clv1alpha2.Instance{}
			doesEventuallyExists(ctx, InstanceLookupKey, currentInstance, BeTrue(), timeout, interval, k8sClient)
			TemplateLookupKey := types.NamespacedName{Name: nonPersistentTemplateName, Namespace: WorkingNamespace}
			currentTemplate := &clv1alpha2.Template{}
			doesEventuallyExists(ctx, TemplateLookupKey, currentTemplate, BeTrue(), timeout, interval, k8sClient)
			tenantLookupKey := types.NamespacedName{Name: TenantName, Namespace: tenantNs.Name}
			currentTenant := &clv1alpha2.Tenant{}
			doesEventuallyExists(ctx, tenantLookupKey, currentTenant, BeTrue(), timeout, interval, k8sClient)
			ctx := context.Background()
			ctx, _ = clctx.InstanceInto(ctx, currentInstance)
			ctx, _ = clctx.TemplateInto(ctx, currentTemplate)
			ctx, _ = clctx.TenantInto(ctx, currentTenant)

			oldLastLogin := currentInstance.GetAnnotations()[forge.LastActivityAnnotation]
			r.EnsureAnnotations(ctx)
			err := r.UpdateLastActivity(ctx)
			Expect(err).ToNot(HaveOccurred(), "UpdateLastActivity should not return an error")

			By("Checking that the instance has been updated in memory")
			annotations := currentInstance.GetAnnotations()
			newLoginTime, ok := annotations[forge.LastActivityAnnotation]
			Expect(ok).To(BeTrue(), "LastActivityAnnotation should exist")
			Expect(newLoginTime).ToNot(Equal(oldLastLogin), "Instance should be updated with a new last login time")
		})
	})

	Describe("Testing GetRemainingInactivityTime function", func() {
		var (
			r                           *instautoctrl.InstanceInactiveTerminationReconciler
			ctx                         context.Context
			currentInstance             *clv1alpha2.Instance
			currentTemplate             *clv1alpha2.Template
			currentTenant               *clv1alpha2.Tenant
			stopAfterInactivityDuration time.Duration
		)

		JustBeforeEach(func() {
			ctx = context.Background()

			r = &instautoctrl.InstanceInactiveTerminationReconciler{
				Client:             k8sClient,
				NamespaceWhitelist: metav1.LabelSelector{MatchLabels: whiteListMap},
				Prometheus:         mockProm,
			}

			By("Checking that the instance is running")
			InstanceLookupKey := types.NamespacedName{Name: NonPersistentInstanceName, Namespace: tenantNs.Name}
			currentInstance = &clv1alpha2.Instance{}
			doesEventuallyExists(ctx, InstanceLookupKey, currentInstance, BeTrue(), timeout, interval, k8sClient)

			TemplateLookupKey := types.NamespacedName{Name: nonPersistentTemplateName, Namespace: WorkingNamespace}
			currentTemplate = &clv1alpha2.Template{}
			doesEventuallyExists(ctx, TemplateLookupKey, currentTemplate, BeTrue(), timeout, interval, k8sClient)

			tenantLookupKey := types.NamespacedName{Name: TenantName, Namespace: tenantNs.Name}
			currentTenant = &clv1alpha2.Tenant{}
			doesEventuallyExists(ctx, tenantLookupKey, currentTenant, BeTrue(), timeout, interval, k8sClient)

			ctx, _ = clctx.InstanceInto(ctx, currentInstance)
			ctx, _ = clctx.TemplateInto(ctx, currentTemplate)
			ctx, _ = clctx.TenantInto(ctx, currentTenant)

			stopAfterInactivityDuration = time.Hour * 24 * 14
			r.EnsureAnnotations(ctx)
		})

		It("should return remaining time if instance is still active", func() {
			lastLogin := time.Now().Add(-10 * time.Minute).Format(time.RFC3339)
			currentInstance.Annotations[forge.LastActivityAnnotation] = lastLogin

			remaining, err := r.GetRemainingInactivityTime(ctx, stopAfterInactivityDuration)
			Expect(err).ToNot(HaveOccurred())
			Expect(remaining.Seconds()).To(BeNumerically(">", 0))
		})

		It("should return <=0 if inactivity timeout has been exceeded", func() {
			lastLogin := time.Now().Add(-1000 * time.Hour).Format(time.RFC3339)
			currentInstance.Annotations[forge.LastActivityAnnotation] = lastLogin

			remaining, err := r.GetRemainingInactivityTime(ctx, stopAfterInactivityDuration)
			Expect(err).ToNot(HaveOccurred())
			Expect(remaining).To(BeNumerically("<=", 0))
		})

		It("should return error if annotation is missing", func() {
			delete(currentInstance.Annotations, forge.LastActivityAnnotation)

			_, err := r.GetRemainingInactivityTime(ctx, stopAfterInactivityDuration)
			Expect(err).To(HaveOccurred())
		})

		It("should return error if annotation is not parseable", func() {
			currentInstance.Annotations[forge.LastActivityAnnotation] = "not-a-valid-time"

			_, err := r.GetRemainingInactivityTime(ctx, stopAfterInactivityDuration)
			Expect(err).To(HaveOccurred())
		})
	})

	Describe("Testing GetRemainingInactivityDestructionTime function", func() {
		var (
			r               *instautoctrl.InstanceInactiveTerminationReconciler
			ctx             context.Context
			currentInstance *clv1alpha2.Instance
			currentTemplate *clv1alpha2.Template
			currentTenant   *clv1alpha2.Tenant
		)

		JustBeforeEach(func() {
			ctx = context.Background()

			r = &instautoctrl.InstanceInactiveTerminationReconciler{
				Client:             k8sClient,
				NamespaceWhitelist: metav1.LabelSelector{MatchLabels: whiteListMap},
				Prometheus:         mockProm,
			}

			By("Checking that the instance is running")
			InstanceLookupKey := types.NamespacedName{Name: NonPersistentInstanceName, Namespace: tenantNs.Name}
			currentInstance = &clv1alpha2.Instance{}
			doesEventuallyExists(ctx, InstanceLookupKey, currentInstance, BeTrue(), timeout, interval, k8sClient)

			TemplateLookupKey := types.NamespacedName{Name: nonPersistentTemplateName, Namespace: WorkingNamespace}
			currentTemplate = &clv1alpha2.Template{}
			doesEventuallyExists(ctx, TemplateLookupKey, currentTemplate, BeTrue(), timeout, interval, k8sClient)

			tenantLookupKey := types.NamespacedName{Name: TenantName, Namespace: tenantNs.Name}
			currentTenant = &clv1alpha2.Tenant{}
			doesEventuallyExists(ctx, tenantLookupKey, currentTenant, BeTrue(), timeout, interval, k8sClient)

			ctx, _ = clctx.InstanceInto(ctx, currentInstance)
			ctx, _ = clctx.TemplateInto(ctx, currentTemplate)
			ctx, _ = clctx.TenantInto(ctx, currentTenant)

			r.EnsureAnnotations(ctx)
		})

		It("should return false if deleteAfterInactivity is NeverTimeoutValue", func() {
			currentTemplate.Spec.Cleanup.DeleteAfterInactivity = instautoctrl.NeverTimeoutValue

			remaining, isActive, err := r.GetRemainingInactivityDestructionTime(ctx, currentInstance)
			Expect(err).ToNot(HaveOccurred())
			Expect(isActive).To(BeFalse())
			Expect(remaining.Seconds()).To(BeNumerically("==", 0))
		})

		It("should return remaining time if destroy timer is set but not exceeded", func() {
			currentTemplate.Spec.Cleanup.DeleteAfterInactivity = "10d"
			poweredOffTime := time.Now().Add(-5 * 24 * time.Hour).Format(time.RFC3339)
			currentInstance.Annotations[forge.LastPoweredOffTimestampAnnotation] = poweredOffTime

			remaining, isActive, err := r.GetRemainingInactivityDestructionTime(ctx, currentInstance)
			Expect(err).ToNot(HaveOccurred())
			Expect(isActive).To(BeTrue())
			Expect(remaining.Seconds()).To(BeNumerically(">", 0))
		})

		It("should return <= 0 if destroy timer has been exceeded", func() {
			currentTemplate.Spec.Cleanup.DeleteAfterInactivity = "10d"
			poweredOffTime := time.Now().Add(-15 * 24 * time.Hour).Format(time.RFC3339)
			currentInstance.Annotations[forge.LastPoweredOffTimestampAnnotation] = poweredOffTime

			remaining, isActive, err := r.GetRemainingInactivityDestructionTime(ctx, currentInstance)
			Expect(err).ToNot(HaveOccurred())
			Expect(isActive).To(BeTrue())
			Expect(remaining.Seconds()).To(BeNumerically("<=", 0))
		})

		It("should return false if LastPoweredOffTimestampAnnotation is empty", func() {
			currentTemplate.Spec.Cleanup.DeleteAfterInactivity = "10d"
			currentInstance.Annotations[forge.LastPoweredOffTimestampAnnotation] = ""

			remaining, isActive, err := r.GetRemainingInactivityDestructionTime(ctx, currentInstance)
			Expect(err).ToNot(HaveOccurred())
			Expect(isActive).To(BeFalse())
			Expect(remaining.Seconds()).To(BeNumerically("==", 0))
		})
	})

	Describe("Testing IncrementAnnotation function", func() {
		var (
			reconciler *instautoctrl.InstanceInactiveTerminationReconciler
			ctx        context.Context
		)

		JustBeforeEach(func() {
			reconciler = &instautoctrl.InstanceInactiveTerminationReconciler{}
			ctx = context.Background()
		})

		It("should increment a valid numeric annotation string", func() {
			input := "3"
			output, err := reconciler.IncrementAnnotation(ctx, input)

			Expect(err).ToNot(HaveOccurred())
			Expect(output).To(Equal("4"))
		})

		It("should return error for invalid numeric input", func() {
			input := "abc"
			output, err := reconciler.IncrementAnnotation(ctx, input)

			Expect(err).To(HaveOccurred())
			Expect(output).To(Equal("0"))
		})
	})

	Describe("Reconciling an instance that is being deleted", func() {
		It("should skip it, while it initializes the annotations of an instance that is not (control)", func() {
			r := &instautoctrl.InstanceInactiveTerminationReconciler{
				Client:             k8sClient,
				NamespaceWhitelist: metav1.LabelSelector{MatchLabels: whiteListMap},
			}
			controlKey := types.NamespacedName{Name: NonPersistentInstanceName, Namespace: tenantNs.Name}
			deletedKey := types.NamespacedName{Name: PersistentInstanceName, Namespace: tenantNs.Name}

			By("Reconciling the instance that is not being deleted (control)")
			_, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: controlKey})
			Expect(err).ToNot(HaveOccurred())
			controlInstance := &clv1alpha2.Instance{}
			Expect(k8sClient.Get(ctx, controlKey, controlInstance)).To(Succeed())
			Expect(controlInstance.Annotations).To(HaveKey(forge.AlertAnnotationNum))

			By("Deleting the other instance, kept by a finalizer")
			deletedInstance := &clv1alpha2.Instance{}
			Expect(k8sClient.Get(ctx, deletedKey, deletedInstance)).To(Succeed())
			deletedInstance.Finalizers = append(deletedInstance.Finalizers, "crownlabs.polito.it/crownjobs")
			Expect(k8sClient.Update(ctx, deletedInstance)).To(Succeed())
			DeferCleanup(func() {
				Expect(k8sClient.Get(ctx, deletedKey, deletedInstance)).To(Succeed())
				deletedInstance.Finalizers = nil
				Expect(k8sClient.Update(ctx, deletedInstance)).To(Succeed())
			})
			Expect(k8sClient.Delete(ctx, deletedInstance)).To(Succeed())
			Expect(k8sClient.Get(ctx, deletedKey, deletedInstance)).To(Succeed())
			resourceVersion := deletedInstance.ResourceVersion

			By("Reconciling the instance being deleted: it is neither requeued nor changed")
			result, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: deletedKey})
			Expect(err).ToNot(HaveOccurred())
			Expect(result).To(Equal(ctrl.Result{}))
			Expect(k8sClient.Get(ctx, deletedKey, deletedInstance)).To(Succeed())
			Expect(deletedInstance.ResourceVersion).To(Equal(resourceVersion))
			Expect(deletedInstance.Annotations).ToNot(HaveKey(forge.AlertAnnotationNum))
		})
	})

	Describe("Testing EnsureAnnotations function", func() {
		var (
			r               *instautoctrl.InstanceInactiveTerminationReconciler
			ctx             context.Context
			currentInstance *clv1alpha2.Instance
			currentTemplate *clv1alpha2.Template
			currentTenant   *clv1alpha2.Tenant
		)

		JustBeforeEach(func() {

			ctx = context.Background()

			r = &instautoctrl.InstanceInactiveTerminationReconciler{
				Client:             k8sClient,
				NamespaceWhitelist: metav1.LabelSelector{MatchLabels: whiteListMap},
				Prometheus:         mockProm,
			}

			By("Checking that the instance is running")
			InstanceLookupKey := types.NamespacedName{Name: NonPersistentInstanceName, Namespace: tenantNs.Name}
			currentInstance = &clv1alpha2.Instance{}
			doesEventuallyExists(ctx, InstanceLookupKey, currentInstance, BeTrue(), timeout, interval, k8sClient)

			TemplateLookupKey := types.NamespacedName{Name: nonPersistentTemplateName, Namespace: WorkingNamespace}
			currentTemplate = &clv1alpha2.Template{}
			doesEventuallyExists(ctx, TemplateLookupKey, currentTemplate, BeTrue(), timeout, interval, k8sClient)

			tenantLookupKey := types.NamespacedName{Name: TenantName, Namespace: tenantNs.Name}
			currentTenant = &clv1alpha2.Tenant{}
			doesEventuallyExists(ctx, tenantLookupKey, currentTenant, BeTrue(), timeout, interval, k8sClient)

			ctx, _ = clctx.InstanceInto(ctx, currentInstance)
			ctx, _ = clctx.TemplateInto(ctx, currentTemplate)
			ctx, _ = clctx.TenantInto(ctx, currentTenant)
		})

		It("should add all missing annotations in-memory", func() {
			r.EnsureAnnotations(ctx)

			Expect(currentInstance.Annotations).To(HaveKeyWithValue(forge.AlertAnnotationNum, "0"))
			Expect(currentInstance.Annotations).To(HaveKey(forge.LastActivityAnnotation))
			Expect(currentInstance.Annotations).To(HaveKey(forge.LastNotificationTimestampAnnotation))
		})
	})

	Describe("Testing shouldSendWarningNotification function", func() {
		var (
			reconciler *instautoctrl.InstanceInactiveTerminationReconciler
			instance   *clv1alpha2.Instance
			ctx        context.Context
			template   *clv1alpha2.Template
		)

		BeforeEach(func() {
			reconciler = &instautoctrl.InstanceInactiveTerminationReconciler{
				EnableInactivityNotifications: true,
				NotificationInterval:          time.Hour,
				InstanceMaxNumberOfAlerts:     3,
			}
			instance = &clv1alpha2.Instance{
				ObjectMeta: metav1.ObjectMeta{
					Name:        "test-instance",
					Annotations: map[string]string{},
				},
				Spec: clv1alpha2.InstanceSpec{
					Running: true,
				},
			}
			template = &clv1alpha2.Template{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						forge.CustomNumberOfAlertsAnnotation: "4",
					},
				},
			}
			ctx = context.Background()
			ctx, _ = clctx.TemplateInto(ctx, template)
		})

		It("returns false if inactivity notifications are disabled", func() {
			reconciler.EnableInactivityNotifications = false
			send, err := reconciler.ShouldSendWarningNotification(ctx, instance)
			Expect(send).To(BeFalse())
			Expect(err).To(BeNil())
		})

		It("returns error if AlertAnnotationNum is invalid", func() {
			instance.Annotations[forge.AlertAnnotationNum] = "invalid"
			send, err := reconciler.ShouldSendWarningNotification(ctx, instance)
			Expect(send).To(BeFalse())
			Expect(err).To(HaveOccurred())
		})

		It("returns true if last notification timestamp is missing", func() {
			instance.Annotations[forge.AlertAnnotationNum] = "0"
			send, err := reconciler.ShouldSendWarningNotification(ctx, instance)
			Expect(send).To(BeTrue())
			Expect(err).To(BeNil())
		})

		It("returns false if last notification is within interval", func() {
			instance.Annotations[forge.AlertAnnotationNum] = "1"
			instance.Annotations[forge.LastNotificationTimestampAnnotation] = time.Now().Add(-30 * time.Minute).Format(time.RFC3339)

			send, err := reconciler.ShouldSendWarningNotification(ctx, instance)
			Expect(send).To(BeFalse())
			Expect(err).To(BeNil())
		})

		It("returns false if instance is not running", func() {
			instance.Spec.Running = false
			instance.Annotations[forge.AlertAnnotationNum] = "0"
			send, err := reconciler.ShouldSendWarningNotification(ctx, instance)
			Expect(send).To(BeFalse())
			Expect(err).To(BeNil())
		})

		It("respects custom max alerts annotation", func() {
			instance.Annotations[forge.AlertAnnotationNum] = "2"
			send, err := reconciler.ShouldSendWarningNotification(ctx, instance)
			Expect(send).To(BeTrue())
			Expect(err).To(BeNil())
		})

		It("returns false if numAlerts exceeds default max", func() {
			instance.Annotations[forge.AlertAnnotationNum] = "5"
			instance.Annotations[forge.LastNotificationTimestampAnnotation] = time.Now().Add(-2 * time.Hour).Format(time.RFC3339)
			send, err := reconciler.ShouldSendWarningNotification(ctx, instance)
			Expect(send).To(BeFalse())
			Expect(err).To(BeNil())
		})
	})

	Describe("Testing ResetAlertAnnotation function", func() {
		var (
			r               *instautoctrl.InstanceInactiveTerminationReconciler
			ctx             context.Context
			currentInstance *clv1alpha2.Instance
			currentTemplate *clv1alpha2.Template
			currentTenant   *clv1alpha2.Tenant
		)
		JustBeforeEach(func() {
			ctx = context.Background()

			r = &instautoctrl.InstanceInactiveTerminationReconciler{
				Client:             k8sClient,
				NamespaceWhitelist: metav1.LabelSelector{MatchLabels: whiteListMap},
				Prometheus:         mockProm,
			}

			By("Checking that the instance is running")
			InstanceLookupKey := types.NamespacedName{Name: NonPersistentInstanceName, Namespace: tenantNs.Name}
			currentInstance = &clv1alpha2.Instance{}
			doesEventuallyExists(ctx, InstanceLookupKey, currentInstance, BeTrue(), timeout, interval, k8sClient)

			TemplateLookupKey := types.NamespacedName{Name: nonPersistentTemplateName, Namespace: WorkingNamespace}
			currentTemplate = &clv1alpha2.Template{}
			doesEventuallyExists(ctx, TemplateLookupKey, currentTemplate, BeTrue(), timeout, interval, k8sClient)

			tenantLookupKey := types.NamespacedName{Name: TenantName, Namespace: tenantNs.Name}
			currentTenant = &clv1alpha2.Tenant{}
			doesEventuallyExists(ctx, tenantLookupKey, currentTenant, BeTrue(), timeout, interval, k8sClient)

			ctx, _ = clctx.InstanceInto(ctx, currentInstance)
			ctx, _ = clctx.TemplateInto(ctx, currentTemplate)
			ctx, _ = clctx.TenantInto(ctx, currentTenant)
			r.EnsureAnnotations(ctx)
		})

		It("should reset the AlertAnnotationNum to 0", func() {
			r.EnsureAnnotations(ctx)
			Expect(currentInstance.Annotations[forge.AlertAnnotationNum]).To(Equal("0"))
		})

	})

})
