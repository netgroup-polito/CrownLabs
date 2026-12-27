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

// Package crownjob_test implements the crownjob controllers tests.
package crownjob_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/record"
	"k8s.io/klog/v2/textlogger"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"
	kueuev1beta2 "sigs.k8s.io/kueue/apis/kueue/v1beta2"

	apicommon "github.com/netgroup-polito/CrownLabs/operators/api/common"
	clv1alpha1 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha1"
	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	ctrlcommon "github.com/netgroup-polito/CrownLabs/operators/pkg/controller/common"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/controller/crownjob"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/utils/tests"
)

// These tests use Ginkgo (BDD-style Go testing framework). Refer to
// http://onsi.github.io/ginkgo/ to learn more about Ginkgo.

const (
	tenantNamespace     = "tenant-student"
	otherNamespace      = "tenant-other"
	untargetedNamespace = "tenant-untargeted"
	workspaceNamespace  = "workspace-ws"
	workspaceName       = "ws"
	noQueueWorkspace    = "ws-noqueue"
	prioWorkspace       = "ws-prio"
	perJobWorkspace     = "ws-perjob"
	negativeWorkspace   = "ws-negative"
	tenantName          = "student"
	envName             = "work"
	image               = "harbor.example.com/standalone:v1"
	gpu                 = "nvidia.com/gpu"
	fpga                = "example.com/fpga"
	contentToolsImg     = "crownlabs/content-tools"
	sidecarsTag         = "v0.1.2"
	finishedJobTTL      = 10 * time.Minute
)

var (
	ctx                context.Context
	k8sClient          client.Client
	recorder           *record.FakeRecorder
	crownJobReconciler crownjob.Reconciler
	queueReconciler    crownjob.QueueReconciler
	instanceReconciler crownjob.InstanceReconciler
	testEnv            *envtest.Environment
	stopManager        context.CancelFunc

	targetLabel = ctrlcommon.NewLabel("crownlabs.polito.it/operator-selector", "test")

	// longWorkspace is one character too long: crownlabs-<name> and workspace-<name> would have 64 characters.
	longWorkspace = strings.Repeat("w", 54)
)

func TestCrownJob(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "CrownJob Controller Suite")
}

var _ = BeforeSuite(func() {
	tests.LogsToGinkgoWriter()

	// The Kueue CRDs are in a subdirectory, which neither the other suites nor "kubectl apply -f tests/crds" read.
	testEnv = tests.ForgeEnvtestEnv(true)
	testEnv.CRDDirectoryPaths = append(testEnv.CRDDirectoryPaths, filepath.Join("..", "..", "..", "tests", "crds", "kueue"))
	// Deployment.status.terminatingReplicas is an alpha field in Kubernetes 1.34: without the gate, the API server drops it.
	testEnv.ControlPlane.GetAPIServer().Configure().Append("feature-gates", "DeploymentReplicaSetTerminatingReplicas=true")

	cfg, err := testEnv.Start()
	Expect(err).ToNot(HaveOccurred())
	Expect(cfg).ToNot(BeNil())

	Expect(clv1alpha2.AddToScheme(scheme.Scheme)).NotTo(HaveOccurred())
	Expect(clv1alpha1.AddToScheme(scheme.Scheme)).NotTo(HaveOccurred())
	Expect(kueuev1beta2.AddToScheme(scheme.Scheme)).NotTo(HaveOccurred())

	ctrl.SetLogger(textlogger.NewLogger(textlogger.NewConfig()))
	ctx = ctrl.LoggerInto(context.Background(), ctrl.Log)

	k8sClient, err = client.New(cfg, client.Options{Scheme: scheme.Scheme})
	Expect(err).ToNot(HaveOccurred())
	Expect(k8sClient).NotTo(BeNil())

	recorder = record.NewFakeRecorder(1024)
	crownJobReconciler = crownjob.Reconciler{
		Client:             k8sClient,
		APIReader:          k8sClient,
		TargetLabel:        targetLabel,
		EventsRecorder:     recorder,
		RuntimeClasses:     map[string]string{gpu: "nvidia", fpga: "fpga"},
		DefaultMaxRunTime:  2 * time.Hour,
		ContainerEnvOpts:   forge.ContainerEnvOpts{ImagesTag: sidecarsTag, ContentToolsImg: contentToolsImg},
		FinishedJobTTL:     finishedJobTTL,
		ReconcileDeferHook: GinkgoRecover,
	}
	queueReconciler = crownjob.QueueReconciler{
		Client:             k8sClient,
		APIReader:          k8sClient,
		TargetLabel:        targetLabel,
		ReconcileDeferHook: GinkgoRecover,
	}

	// The instance reconciler lists the CrownJobs through a field index, which only a cache serves: a manager is
	// started for its cache only (no controller is registered), and Reconcile is called by the tests.
	mgr, err := ctrl.NewManager(cfg, ctrl.Options{Scheme: scheme.Scheme, Metrics: metricsserver.Options{BindAddress: "0"}})
	Expect(err).ToNot(HaveOccurred())
	Expect(crownjob.IndexCrownJobsByInstance(ctx, mgr.GetFieldIndexer())).To(Succeed())
	var managerCtx context.Context
	managerCtx, stopManager = context.WithCancel(ctx)
	go func() {
		defer GinkgoRecover()
		Expect(mgr.Start(managerCtx)).To(Succeed())
	}()
	Expect(mgr.GetCache().WaitForCacheSync(ctx)).To(BeTrue())
	instanceReconciler = crownjob.InstanceReconciler{
		Client:             mgr.GetClient(),
		APIReader:          k8sClient,
		TargetLabel:        targetLabel,
		EventsRecorder:     recorder,
		ReconcileDeferHook: GinkgoRecover,
	}

	createFixtures()
})

var _ = AfterSuite(func() {
	stopManager()
	Expect(testEnv.Stop()).To(Succeed())
})

// createFixtures creates the objects shared by all the tests: namespaces, workspaces, templates, tenants, instances
// and their deployments.
func createFixtures() {
	targeted := map[string]string{targetLabel.GetKey(): targetLabel.GetValue(), forge.LabelTypeKey: "tenant"}
	create(&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: tenantNamespace, Labels: targeted}})
	create(&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: otherNamespace, Labels: targeted}})
	create(&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: untargetedNamespace, Labels: map[string]string{forge.LabelTypeKey: "tenant"}}})
	create(&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: workspaceNamespace}})

	create(workspace(workspaceName, &clv1alpha1.QueueLimits{
		Limits: map[string]resource.Quantity{
			"cpu": resource.MustParse("4"), "memory": resource.MustParse("8Gi"),
			gpu: resource.MustParse("1"), fpga: resource.MustParse("1"),
		},
		JobLimits: &apicommon.JobLimits{MaxRunTime: "6h"},
	}))
	create(workspace(noQueueWorkspace, nil))
	// limits is required in jobOptions, with at least one resource.
	prio := workspace(prioWorkspace, &clv1alpha1.QueueLimits{Limits: map[string]resource.Quantity{"cpu": resource.MustParse("4")}})
	prio.Spec.JobOptions.Priority = ptr.To[int32](500)
	create(prio)
	// One job of this workspace may ask for at most 2 cpu and 3Gi of memory; all its jobs together, for 4 cpu.
	create(workspace(perJobWorkspace, &clv1alpha1.QueueLimits{
		Limits:    map[string]resource.Quantity{"cpu": resource.MustParse("4")},
		JobLimits: &apicommon.JobLimits{Resources: map[string]resource.Quantity{"cpu": resource.MustParse("2"), "memory": resource.MustParse("3Gi")}},
	}))
	// A negative bound, which the API accepts.
	create(workspace(negativeWorkspace, &clv1alpha1.QueueLimits{
		Limits:    map[string]resource.Quantity{"cpu": resource.MustParse("4")},
		JobLimits: &apicommon.JobLimits{Resources: map[string]resource.Quantity{"cpu": resource.MustParse("-1")}},
	}))
	// The ClusterQueue and the WorkloadPriorityClass of each workspace, as the queue controller creates them.
	for _, name := range []string{workspaceName, prioWorkspace, perJobWorkspace, negativeWorkspace} {
		_, err := queueReconciler.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKey{Name: name}})
		Expect(err).ToNot(HaveOccurred())
	}

	create(tenant(tenantName, clv1alpha2.TenantWorkspaceEntry{Name: workspaceName, Role: clv1alpha2.User},
		clv1alpha2.TenantWorkspaceEntry{Name: noQueueWorkspace, Role: clv1alpha2.Manager},
		clv1alpha2.TenantWorkspaceEntry{Name: prioWorkspace, Role: clv1alpha2.User},
		clv1alpha2.TenantWorkspaceEntry{Name: perJobWorkspace, Role: clv1alpha2.User},
		clv1alpha2.TenantWorkspaceEntry{Name: negativeWorkspace, Role: clv1alpha2.User}))
	create(tenant("candidate", clv1alpha2.TenantWorkspaceEntry{Name: workspaceName, Role: clv1alpha2.Candidate}))

	editable := &clv1alpha2.TemplateJob{EnvironmentName: envName, Editable: true, JobLimits: apicommon.JobLimits{MaxRunTime: "1h"}}
	createTemplate("tpl", workspaceName, editable, 1, 50)
	createTemplate("tpl-nojob", workspaceName, nil, 1, 50)
	// Not editable: the args of the template, none ([]), or absent (the container then keeps its args).
	createTemplate("tpl-fixed", workspaceName, &clv1alpha2.TemplateJob{EnvironmentName: envName, Args: []string{"./run.sh"}}, 1, 50)
	createTemplate("tpl-fixed-empty", workspaceName, &clv1alpha2.TemplateJob{EnvironmentName: envName, Args: []string{}}, 1, 50)
	createTemplate("tpl-image", workspaceName, &clv1alpha2.TemplateJob{EnvironmentName: envName}, 1, 50)
	// Editable, with default args, which the operator never reads.
	createTemplate("tpl-default", workspaceName, &clv1alpha2.TemplateJob{EnvironmentName: envName, Editable: true, Args: []string{"./default.sh"}}, 1, 50)
	createTemplate("tpl-gpu", workspaceName, &clv1alpha2.TemplateJob{EnvironmentName: envName, Editable: true,
		JobLimits: apicommon.JobLimits{Resources: map[string]resource.Quantity{gpu: resource.MustParse("1")}}}, 1, 50)
	createTemplate("tpl-amd", workspaceName, &clv1alpha2.TemplateJob{EnvironmentName: envName, Editable: true,
		JobLimits: apicommon.JobLimits{Resources: map[string]resource.Quantity{"amd.com/gpu": resource.MustParse("1")}}}, 1, 50)
	createTemplate("tpl-conflict", workspaceName, &clv1alpha2.TemplateJob{EnvironmentName: envName, Editable: true,
		JobLimits: apicommon.JobLimits{Resources: map[string]resource.Quantity{gpu: resource.MustParse("1"), fpga: resource.MustParse("1")}}}, 1, 50)
	// The resources of the job replace those of the instance (cpu 500m requested, 1 as limit, and 1Gi of memory).
	createTemplate("tpl-resources", workspaceName, &clv1alpha2.TemplateJob{EnvironmentName: envName, Editable: true,
		JobLimits: apicommon.JobLimits{Resources: map[string]resource.Quantity{"cpu": resource.MustParse("2"), "memory": resource.MustParse("3Gi")}}}, 1, 50)
	createTemplate("tpl-bigcpu", workspaceName, editable, 8, 100)
	createTemplate("tpl-prio", prioWorkspace, editable, 1, 50)
	// Quantities that the API accepts and no job can have.
	createTemplate("tpl-negative", workspaceName, &clv1alpha2.TemplateJob{EnvironmentName: envName, Editable: true,
		JobLimits: apicommon.JobLimits{Resources: map[string]resource.Quantity{gpu: resource.MustParse("-1")}}}, 1, 50)
	createTemplate("tpl-zerocpu", workspaceName, &clv1alpha2.TemplateJob{EnvironmentName: envName, Editable: true,
		JobLimits: apicommon.JobLimits{Resources: map[string]resource.Quantity{"cpu": resource.MustParse("0")}}}, 1, 50)
	// Against the per-job bounds of their workspace (2 cpu, 3Gi): exactly at them, above with the request, and above with
	// the limit only (the instance requests 2 of its 4 cpu).
	createTemplate("tpl-perjob-at", perJobWorkspace, &clv1alpha2.TemplateJob{EnvironmentName: envName, Editable: true,
		JobLimits: apicommon.JobLimits{Resources: map[string]resource.Quantity{"cpu": resource.MustParse("2"), "memory": resource.MustParse("3Gi")}}}, 1, 50)
	createTemplate("tpl-perjob-over", perJobWorkspace, &clv1alpha2.TemplateJob{EnvironmentName: envName, Editable: true,
		JobLimits: apicommon.JobLimits{Resources: map[string]resource.Quantity{"cpu": resource.MustParse("3")}}}, 1, 50)
	createTemplate("tpl-perjob-limit", perJobWorkspace, editable, 4, 50)
	createTemplate("tpl-negbound", negativeWorkspace, editable, 1, 50)
	// An environment with zero GPUs, as the Template editor of the dashboard writes it.
	zeroGPUs := jobEnvironment(1, 50)
	zeroGPUs.Resources.OtherResources = map[string]resource.Quantity{"amd.com/gpu": resource.MustParse("0"), gpu: resource.MustParse("0")}
	createTemplateWithEnvironment("tpl-zerogpu", workspaceName, editable, &zeroGPUs)
	createTemplate("tpl-noqueue", noQueueWorkspace, editable, 1, 50)
	createTemplate("tpl-nows", "", editable, 1, 50)
	createTemplate("tpl-ghostws", "ghost", editable, 1, 50)
	createTemplate("tpl-longws", longWorkspace, editable, 1, 50)

	for name, tmpl := range map[string]string{
		"inst": "tpl", "inst-nojob": "tpl-nojob", "inst-fixed": "tpl-fixed", "inst-image": "tpl-image", "inst-default": "tpl-default",
		"inst-gpu": "tpl-gpu", "inst-amd": "tpl-amd", "inst-conflict": "tpl-conflict", "inst-resources": "tpl-resources",
		"inst-bigcpu": "tpl-bigcpu", "inst-prio": "tpl-prio", "inst-fixed-empty": "tpl-fixed-empty",
		"inst-zerogpu": "tpl-zerogpu",
		"inst-noqueue": "tpl-noqueue", "inst-nows": "tpl-nows", "inst-ghostws": "tpl-ghostws", "inst-ghosttpl": "ghost",
		"inst-longws": "tpl-longws", "inst-negative": "tpl-negative", "inst-zerocpu": "tpl-zerocpu",
		"inst-perjob-at": "tpl-perjob-at", "inst-perjob-over": "tpl-perjob-over", "inst-perjob-limit": "tpl-perjob-limit",
		"inst-negbound": "tpl-negbound",
	} {
		createInstance(tenantNamespace, name, tmpl, tenantName, true)
	}
	createInstance(tenantNamespace, "inst-candidate", "tpl", "candidate", true)
	createInstance(tenantNamespace, "inst-ghosttenant", "tpl", "ghost", true)
	createInstance(otherNamespace, "inst", "tpl", tenantName, true)
	// An instance that exists only in another namespace: a CrownJob names its instance, in its own namespace.
	createInstance(otherNamespace, "inst-elsewhere", "tpl", tenantName, true)
	createInstance(untargetedNamespace, "inst", "tpl", tenantName, true)
}

func create(obj client.Object) {
	ExpectWithOffset(1, k8sClient.Create(ctx, obj)).To(Succeed())
}

// workspace forges a Workspace whose jobOptions hold the given queue limits, or without jobOptions if they are nil.
func workspace(name string, limits *clv1alpha1.QueueLimits) *clv1alpha1.Workspace {
	var jobOptions *clv1alpha1.JobOptions
	if limits != nil {
		jobOptions = &clv1alpha1.JobOptions{QueueLimits: *limits}
	}
	return &clv1alpha1.Workspace{
		ObjectMeta: metav1.ObjectMeta{Name: name, Labels: map[string]string{targetLabel.GetKey(): targetLabel.GetValue()}},
		Spec: clv1alpha1.WorkspaceSpec{
			PrettyName: name,
			Quota: apicommon.WorkspaceResourceQuota{
				ResourceSpec: apicommon.ResourceSpec{CPU: 10, Memory: resource.MustParse("10Gi")},
				Instances:    5,
			},
			JobOptions: jobOptions,
		},
	}
}

func tenant(name string, entries ...clv1alpha2.TenantWorkspaceEntry) *clv1alpha2.Tenant {
	return &clv1alpha2.Tenant{
		ObjectMeta: metav1.ObjectMeta{Name: name, Labels: map[string]string{targetLabel.GetKey(): targetLabel.GetValue()}},
		Spec: clv1alpha2.TenantSpec{
			FirstName: "Test", LastName: "Tenant", Email: name + "@example.com",
			Workspaces: entries,
		},
	}
}

func jobEnvironment(cpu int64, reservedCPUPercentage uint32) clv1alpha2.Environment {
	return clv1alpha2.Environment{
		Name:            envName,
		Image:           image,
		EnvironmentType: clv1alpha2.ClassStandalone,
		Persistent:      true,
		Resources: clv1alpha2.EnvironmentResources{
			ResourceSpec:          apicommon.ResourceSpec{CPU: cpu, Memory: resource.MustParse("1Gi"), Disk: resource.MustParse("1Gi")},
			ReservedCPUPercentage: reservedCPUPercentage,
		},
		// The args of the container of the instance, which a job keeps when its args are absent.
		ContainerStartupOptions: &clv1alpha2.ContainerStartupOpts{StartupArgs: []string{"--from-the-image"}},
	}
}

func createTemplate(name, ws string, job *clv1alpha2.TemplateJob, cpu int64, reservedCPUPercentage uint32) {
	environment := jobEnvironment(cpu, reservedCPUPercentage)
	createTemplateWithEnvironment(name, ws, job, &environment)
}

func createTemplateWithEnvironment(name, ws string, job *clv1alpha2.TemplateJob, environment *clv1alpha2.Environment) {
	create(&clv1alpha2.Template{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: workspaceNamespace},
		Spec: clv1alpha2.TemplateSpec{
			PrettyName:      name,
			Description:     name,
			WorkspaceRef:    clv1alpha2.GenericRef{Name: ws},
			EnvironmentList: []clv1alpha2.Environment{*environment},
			Cleanup:         clv1alpha2.CleanupOptions{DeleteAfterCreation: "never", StopAfterInactivity: "never", DeleteAfterInactivity: "never"},
			Job:             job,
		},
	})
}

func instance(namespace, name, tmpl, tenantRef string) *clv1alpha2.Instance {
	return &clv1alpha2.Instance{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace},
		Spec: clv1alpha2.InstanceSpec{
			Template: clv1alpha2.GenericRef{Name: tmpl, Namespace: workspaceNamespace},
			Tenant:   clv1alpha2.GenericRef{Name: tenantRef},
			Running:  true,
		},
	}
}

// createInstance creates an Instance and, if requested, its Deployment and its ReadWriteMany disk, forged as the
// instance controller does.
func createInstance(namespace, name, tmpl, tenantRef string, withDeployment bool) {
	inst := instance(namespace, name, tmpl, tenantRef)
	create(inst)
	if withDeployment {
		createDeployment(inst, tmpl)
		createDisk(inst, corev1.ReadWriteMany)
	}
}

// createDisk creates the PVC of the job environment of the given Instance, with the given access mode.
func createDisk(inst *clv1alpha2.Instance, accessMode corev1.PersistentVolumeAccessMode) {
	environment := jobEnvironment(1, 50)
	pvc := corev1.PersistentVolumeClaim{
		ObjectMeta: forge.ObjectMetaWithSuffix(inst, envName),
		Spec:       forge.PVCSpec(accessMode, nil, &environment.Resources.Disk),
	}
	ExpectWithOffset(2, k8sClient.Create(ctx, &pvc)).To(Succeed())
}

func createDeployment(inst *clv1alpha2.Instance, tmpl string) {
	template := clv1alpha2.Template{ObjectMeta: metav1.ObjectMeta{Name: tmpl, Namespace: workspaceNamespace},
		Spec: clv1alpha2.TemplateSpec{EnvironmentList: []clv1alpha2.Environment{jobEnvironment(1, 50)}}}
	if err := k8sClient.Get(ctx, client.ObjectKeyFromObject(&template), &template); err != nil {
		ExpectWithOffset(2, kerrors.IsNotFound(err)).To(BeTrue())
	}
	environment := template.Spec.EnvironmentList[0]
	objectMeta := forge.ObjectMetaWithSuffix(inst, environment.Name)
	objectMeta.Labels = forge.EnvironmentObjectLabels(nil, inst, &environment)
	deployment := appsv1.Deployment{
		ObjectMeta: objectMeta,
		Spec: forge.DeploymentSpec(inst, &template, &environment, nil,
			&forge.ContainerEnvOpts{ImagesTag: "v1", ContentToolsImg: "tools"}),
	}
	ExpectWithOffset(2, k8sClient.Create(ctx, &deployment)).To(Succeed())
}

// stopInstanceContainer simulates stopping the instance: the Deployment scaled to 0, and its pod gone.
func stopInstanceContainer(inst *clv1alpha2.Instance) {
	var deployment appsv1.Deployment
	key := forge.NamespacedNameWithSuffix(inst, envName)
	ExpectWithOffset(1, k8sClient.Get(ctx, key, &deployment)).To(Succeed())
	deployment.Spec.Replicas = ptr.To[int32](0)
	ExpectWithOffset(1, k8sClient.Update(ctx, &deployment)).To(Succeed())
	deployment.Status.Replicas = 0
	ExpectWithOffset(1, k8sClient.Status().Update(ctx, &deployment)).To(Succeed())
}

// getInstance returns the current Instance with the given name, in the tenant namespace.
func getInstance(name string) (*clv1alpha2.Instance, error) {
	var inst clv1alpha2.Instance
	err := k8sClient.Get(ctx, client.ObjectKey{Namespace: tenantNamespace, Name: name}, &inst)
	return &inst, err
}
