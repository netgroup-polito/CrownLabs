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

package instctrl

import (
	"context"
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/json"
	"k8s.io/client-go/tools/events"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	apicommon "github.com/netgroup-polito/CrownLabs/operators/api/common"
	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	clctx "github.com/netgroup-polito/CrownLabs/operators/pkg/clcontext"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
)

func TestClusterFlavorNamespaceResolution(t *testing.T) {
	for _, tt := range []struct {
		name           string
		image          string
		want           string
		missing        bool
		invalid        string
		otherResources map[string]resource.Quantity
	}{
		{name: "default catalog", image: "crownlabs-clusterflavors/basic", want: "crownlabs-clusterflavors"},
		{name: "another catalog", image: "shared-blueprints/basic", want: "shared-blueprints"},
		{name: "workspace catalog", image: "workspace/basic", want: "workspace"},
		{name: "no workspace fallback", image: "missing-catalog/basic", want: "missing-catalog", missing: true},
		{name: "bare name rejected", image: "basic", invalid: "expected namespace/clusterflavor-name"},
		{
			name: "GPU rejected", image: "crownlabs-clusterflavors/basic",
			otherResources: map[string]resource.Quantity{"nvidia.com/gpu": resource.MustParse("1")},
			invalid:        `environment "cluster" of type Cluster does not support extended resources`,
		},
		{
			name: "custom resource rejected", image: "crownlabs-clusterflavors/basic",
			otherResources: map[string]resource.Quantity{"example.com/device": resource.MustParse("2")},
			invalid:        `environment "cluster" of type Cluster does not support extended resources`,
		},
		{
			name: "zero-valued resource rejected", image: "crownlabs-clusterflavors/basic",
			otherResources: map[string]resource.Quantity{"nvidia.com/gpu": resource.MustParse("0")},
			invalid:        `environment "cluster" of type Cluster does not support extended resources`,
		},
		{
			name: "empty extended resources allowed", image: "crownlabs-clusterflavors/basic", want: "crownlabs-clusterflavors",
			otherResources: map[string]resource.Quantity{},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			scheme := runtime.NewScheme()
			if err := clv1alpha2.AddToScheme(scheme); err != nil {
				t.Fatal(err)
			}
			var objects []client.Object
			for _, namespace := range []string{"crownlabs-clusterflavors", "shared-blueprints", "workspace"} {
				objects = append(objects, &clv1alpha2.ClusterFlavor{
					ObjectMeta: metav1.ObjectMeta{Name: "basic", Namespace: namespace},
				})
			}
			stop := errors.New("stop before provisioning cluster resources")
			var lookups []client.ObjectKey
			c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(objects...).
				WithInterceptorFuncs(interceptor.Funcs{
					Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
						if _, ok := obj.(*clv1alpha2.ClusterFlavor); ok {
							lookups = append(lookups, key)
							return c.Get(ctx, key, obj, opts...)
						}
						return stop
					},
				}).Build()
			instance := &clv1alpha2.Instance{ObjectMeta: metav1.ObjectMeta{Name: "instance", Namespace: "tenant"}}
			template := &clv1alpha2.Template{ObjectMeta: metav1.ObjectMeta{Name: "template", Namespace: "workspace"}}
			env := &clv1alpha2.Environment{
				Name: "cluster", Image: tt.image, Cluster: &clv1alpha2.ClusterSpec{},
				Resources: clv1alpha2.EnvironmentResources{
					ResourceSpec: apicommon.ResourceSpec{OtherResources: tt.otherResources},
				},
			}
			ctx, _ := clctx.InstanceInto(context.Background(), instance)
			ctx, _ = clctx.TemplateInto(ctx, template)
			ctx, _ = clctx.EnvironmentInto(ctx, env)
			ctx = clctx.EnvironmentIndexInto(ctx, 0)
			recorder := events.NewFakeRecorder(1)
			r := &InstanceReconciler{
				Client: c, Scheme: scheme, EventsRecorder: recorder,
			}
			err := r.EnforceClusterEnvironment(ctx)
			if tt.invalid != "" {
				if err == nil || !strings.Contains(err.Error(), tt.invalid) {
					t.Fatalf("expected error containing %q, got %v", tt.invalid, err)
				}
				if len(lookups) != 0 {
					t.Fatalf("expected no flavor lookup for an invalid environment, got %v", lookups)
				}
				return
			}
			if tt.missing {
				if !kerrors.IsNotFound(err) {
					t.Fatalf("expected missing flavor, got %v", err)
				}
				select {
				case event := <-recorder.Events:
					if !strings.Contains(event, tt.want+"/basic") {
						t.Fatalf("event does not identify the requested flavor: %s", event)
					}
				default:
					t.Fatal("expected a missing flavor event")
				}
			} else if !errors.Is(err, stop) {
				t.Fatalf("expected flavor lookup to succeed before provisioning, got %v", err)
			}
			want := []client.ObjectKey{{Namespace: tt.want, Name: "basic"}}
			if !reflect.DeepEqual(lookups, want) {
				t.Fatalf("flavor lookups: got %v, want %v", lookups, want)
			}
		})
	}
}

func TestClusterPowerLifecycle(t *testing.T) {
	scheme := runtime.NewScheme()
	for _, add := range []func(*runtime.Scheme) error{clv1alpha2.AddToScheme, appsv1.AddToScheme, corev1.AddToScheme} {
		if err := add(scheme); err != nil {
			t.Fatal(err)
		}
	}
	flavor := &clv1alpha2.ClusterFlavor{
		ObjectMeta: metav1.ObjectMeta{Name: "basic", Namespace: "catalog"},
		Spec: clv1alpha2.ClusterFlavorSpec{
			Version:      "v1.30.1",
			ControlPlane: clv1alpha2.ControlPlaneSpec{Replicas: 2},
			Workers:      clv1alpha2.WorkerSpec{WorkerImage: "worker:v1"},
		},
	}
	instance := &clv1alpha2.Instance{
		ObjectMeta: metav1.ObjectMeta{Name: "instance", Namespace: "tenant", UID: "instance-uid"},
		Status:     clv1alpha2.InstanceStatus{Environments: []clv1alpha2.InstanceStatusEnv{{Name: "cluster"}}},
	}
	environment := &clv1alpha2.Environment{
		Name: "cluster", Image: "catalog/basic",
		Cluster: &clv1alpha2.ClusterSpec{WorkersCount: 3},
		Resources: clv1alpha2.EnvironmentResources{
			ResourceSpec:          apicommon.ResourceSpec{CPU: 2, Memory: resource.MustParse("2Gi")},
			ReservedCPUPercentage: 50,
		},
	}
	c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(flavor).Build()
	r := &InstanceReconciler{Client: c, Scheme: scheme}
	ctx, _ := clctx.InstanceInto(context.Background(), instance)
	ctx, _ = clctx.EnvironmentInto(ctx, environment)
	ctx = clctx.EnvironmentIndexInto(ctx, 0)
	names := forge.ClusterNamesFromInstance(instance, environment)
	workers := forge.NewClusterAPIObject(forge.GVKMachineDeployment, names.MachineDeployment, instance.Namespace)
	controlPlane := forge.NewClusterAPIObject(forge.GVKKamajiControlPlane, names.ControlPlane, instance.Namespace)

	expectReplicas := func(obj *unstructured.Unstructured, want int64) {
		t.Helper()
		key := client.ObjectKeyFromObject(obj)
		got := obj.DeepCopy()
		if err := c.Get(ctx, key, got); err != nil {
			t.Fatal(err)
		}
		replicas, found, err := unstructured.NestedInt64(got.Object, "spec", "replicas")
		if err != nil || !found || replicas != want {
			t.Fatalf("%s %s: replicas = %d (found=%t, err=%v), want %d", obj.GetKind(), key, replicas, found, err, want)
		}
	}
	reconcile := func(wantPhase clv1alpha2.EnvironmentPhase, wantWorkers, wantControlPlane int64) {
		t.Helper()
		if err := r.EnforceClusterEnvironment(ctx); err != nil {
			t.Fatal(err)
		}
		if got := instance.Status.Environments[0].Phase; got != wantPhase {
			t.Fatalf("phase: got %q, want %q", got, wantPhase)
		}
		expectReplicas(workers, wantWorkers)
		if wantControlPlane >= 0 {
			expectReplicas(controlPlane, wantControlPlane)
		} else if err := c.Get(ctx, client.ObjectKeyFromObject(controlPlane), controlPlane.DeepCopy()); !kerrors.IsNotFound(err) {
			t.Fatalf("expected no control plane, got err=%v", err)
		}
	}
	setStatus := func(obj *unstructured.Unstructured, generation int64, status map[string]interface{}) {
		t.Helper()
		obj = obj.DeepCopy()
		if err := c.Get(ctx, client.ObjectKeyFromObject(obj), obj); err != nil {
			t.Fatal(err)
		}
		obj.SetGeneration(generation)
		obj.Object["status"] = status
		if err := c.Update(ctx, obj); err != nil {
			t.Fatal(err)
		}
	}
	condition := func(kind string, generation int64) []interface{} {
		return []interface{}{map[string]interface{}{
			"type": kind, "status": "True", "observedGeneration": generation,
		}}
	}

	reconcile(clv1alpha2.EnvironmentPhaseStopping, 0, -1)
	setStatus(workers, 1, map[string]interface{}{"observedGeneration": int64(1), "replicas": int64(0)})
	reconcile(clv1alpha2.EnvironmentPhaseOff, 0, -1)

	instance.Spec.Running = true
	reconcile(clv1alpha2.EnvironmentPhaseStarting, 0, 2)
	setStatus(controlPlane, 2, map[string]interface{}{"conditions": condition("Available", 1), "availableReplicas": int64(2)})
	reconcile(clv1alpha2.EnvironmentPhaseStarting, 0, 2)
	setStatus(controlPlane, 2, map[string]interface{}{"conditions": condition("Available", 2), "availableReplicas": int64(2)})
	reconcile(clv1alpha2.EnvironmentPhaseImporting, 3, 2)

	instance.Spec.Running = false
	setStatus(workers, 3, map[string]interface{}{"observedGeneration": int64(2), "replicas": int64(0)})
	reconcile(clv1alpha2.EnvironmentPhaseStopping, 0, 2)
	setStatus(workers, 3, map[string]interface{}{"observedGeneration": int64(3), "replicas": int64(1)})
	reconcile(clv1alpha2.EnvironmentPhaseStopping, 0, 2)
	setStatus(workers, 3, map[string]interface{}{"observedGeneration": int64(3), "replicas": int64(0)})
	reconcile(clv1alpha2.EnvironmentPhaseStopping, 0, 0)

	deployment := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: names.ControlPlane, Namespace: instance.Namespace, Generation: 1},
		Spec:       appsv1.DeploymentSpec{Replicas: ptr.To[int32](1)},
	}
	pod := &corev1.Pod{ObjectMeta: metav1.ObjectMeta{
		Name: "api-server", Namespace: instance.Namespace, Labels: map[string]string{"kamaji.clastix.io/name": names.ControlPlane},
	}}
	for _, obj := range []client.Object{deployment, pod} {
		if err := c.Create(ctx, obj); err != nil {
			t.Fatal(err)
		}
	}
	setStatus(controlPlane, 3, map[string]interface{}{"conditions": condition("TenantControlPlaneCreated", 3)})
	reconcile(clv1alpha2.EnvironmentPhaseStopping, 0, 0)
	deployment.Spec.Replicas = ptr.To[int32](0)
	if err := c.Update(ctx, deployment); err != nil {
		t.Fatal(err)
	}
	deployment.Status.ObservedGeneration = deployment.Generation
	if err := c.Status().Update(ctx, deployment); err != nil {
		t.Fatal(err)
	}
	reconcile(clv1alpha2.EnvironmentPhaseStopping, 0, 0)
	if err := c.Delete(ctx, pod); err != nil {
		t.Fatal(err)
	}
	reconcile(clv1alpha2.EnvironmentPhaseOff, 0, 0)

	instance.Spec.Running = true
	reconcile(clv1alpha2.EnvironmentPhaseStarting, 0, 2)
	setStatus(controlPlane, 4, map[string]interface{}{"conditions": condition("Available", 4), "availableReplicas": int64(1)})
	reconcile(clv1alpha2.EnvironmentPhaseStarting, 0, 2)
	setStatus(controlPlane, 4, map[string]interface{}{"conditions": condition("Available", 4), "availableReplicas": int64(2)})
	reconcile(clv1alpha2.EnvironmentPhaseImporting, 3, 2)
}

func TestClusterSpecToUnstructured(t *testing.T) {
	names := forge.ClusterResourceNames{
		Cluster: "cluster", ControlPlane: "control-plane",
		Infrastructure: "infrastructure", MachineDeployment: "workers",
	}
	environment := &clv1alpha2.Environment{
		Resources: clv1alpha2.EnvironmentResources{
			ResourceSpec:          apicommon.ResourceSpec{CPU: 2, Memory: resource.MustParse("2Gi")},
			ReservedCPUPercentage: 50,
		},
	}
	workerVM, err := forge.KubevirtMachineTemplateSpec("tenant", &clv1alpha2.WorkerSpec{
		WorkerImage: "worker:v1",
	}, environment)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		spec interface{}
	}{
		{"cluster", forge.ClusterSpec(names)},
		{"control plane", forge.KamajiControlPlaneSpec(&clv1alpha2.ClusterFlavor{})},
		{"workers", forge.MachineDeploymentSpec(names.Cluster, names, "v1.35.0", 2)},
		{"worker VM", workerVM},
		{"bootstrap", forge.KubeadmConfigTemplateSpec()},
		{"addon", forge.HelmChartProxySpec(&clv1alpha2.AddonSpec{Name: "cni"}, map[string]string{"cluster": "cluster"})},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := clusterSpecToUnstructured(tt.spec)
			if err != nil {
				t.Fatal(err)
			}
			copied := runtime.DeepCopyJSON(got)
			data, err := json.Marshal(tt.spec)
			if err != nil {
				t.Fatal(err)
			}
			var want map[string]interface{}
			if err := json.Unmarshal(data, &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(copied, want) {
				t.Fatalf("converted spec differs from its JSON representation:\ngot: %#v\nwant: %#v", copied, want)
			}
			if tt.name == "worker VM" {
				cores, found, err := unstructured.NestedInt64(got,
					"template", "spec", "virtualMachineTemplate", "spec", "template", "spec", "domain", "cpu", "cores")
				if err != nil || !found || cores != 2 {
					t.Fatalf("expected CPU cores as int64(2), got %d (found=%t, err=%v)", cores, found, err)
				}
			}
		})
	}
}

func TestClusterSpecToUnstructuredIntegers(t *testing.T) {
	spec := &struct {
		Unsigned uint64 `json:"unsigned"`
		Signed   int64  `json:"signed"`
	}{Unsigned: math.MaxInt64, Signed: math.MaxInt64}
	got, err := clusterSpecToUnstructured(spec)
	if err != nil {
		t.Fatal(err)
	}
	runtime.DeepCopyJSON(got)
	for _, field := range []string{"unsigned", "signed"} {
		value, found, err := unstructured.NestedInt64(got, field)
		if err != nil || !found || value != math.MaxInt64 {
			t.Fatalf("%s: integer precision lost: %d (found=%t, err=%v)", field, value, found, err)
		}
	}
}

func TestClusterSpecToUnstructuredErrors(t *testing.T) {
	for _, spec := range []interface{}{
		&struct{ Unsupported chan int }{},
		&struct{ Invalid float64 }{Invalid: math.NaN()},
		[]string{"not", "an", "object"},
	} {
		if _, err := clusterSpecToUnstructured(spec); err == nil {
			t.Fatalf("expected conversion error for %#v", spec)
		}
	}
}

func TestRetrievePhaseFromCluster(t *testing.T) {
	cluster := func(status map[string]interface{}) *unstructured.Unstructured {
		return &unstructured.Unstructured{Object: map[string]interface{}{"status": status}}
	}
	tests := []struct {
		name   string
		status map[string]interface{}
		want   clv1alpha2.EnvironmentPhase
	}{
		{"no status", map[string]interface{}{}, clv1alpha2.EnvironmentPhaseImporting},
		{"provisioning", map[string]interface{}{"phase": "Provisioning"}, clv1alpha2.EnvironmentPhaseImporting},
		{"failed", map[string]interface{}{"phase": "Failed"}, clv1alpha2.EnvironmentPhaseFailed},
		{"provisioned, not initialized", map[string]interface{}{"phase": "Provisioned"}, clv1alpha2.EnvironmentPhaseRunning},
		{"provisioned, only control plane", map[string]interface{}{
			"phase":          "Provisioned",
			"initialization": map[string]interface{}{"controlPlaneInitialized": true},
		}, clv1alpha2.EnvironmentPhaseRunning},
		{"workers not available", map[string]interface{}{
			"phase": "Provisioned",
			"initialization": map[string]interface{}{
				"controlPlaneInitialized": true, "infrastructureProvisioned": true,
			},
			"workers": map[string]interface{}{"desiredReplicas": int64(1), "availableReplicas": int64(0)},
		}, clv1alpha2.EnvironmentPhaseRunning},
		{"workers status missing", map[string]interface{}{
			"phase": "Provisioned",
			"initialization": map[string]interface{}{
				"controlPlaneInitialized": true, "infrastructureProvisioned": true,
			},
		}, clv1alpha2.EnvironmentPhaseRunning},
		{"desired replicas missing", map[string]interface{}{
			"phase": "Provisioned",
			"initialization": map[string]interface{}{
				"controlPlaneInitialized": true, "infrastructureProvisioned": true,
			},
			"workers": map[string]interface{}{"availableReplicas": int64(1)},
		}, clv1alpha2.EnvironmentPhaseRunning},
		{"available replicas missing", map[string]interface{}{
			"phase": "Provisioned",
			"initialization": map[string]interface{}{
				"controlPlaneInitialized": true, "infrastructureProvisioned": true,
			},
			"workers": map[string]interface{}{"desiredReplicas": int64(1)},
		}, clv1alpha2.EnvironmentPhaseRunning},
		{"stale desired replicas", map[string]interface{}{
			"phase": "Provisioned",
			"initialization": map[string]interface{}{
				"controlPlaneInitialized": true, "infrastructureProvisioned": true,
			},
			"workers": map[string]interface{}{"desiredReplicas": int64(0), "availableReplicas": int64(1)},
		}, clv1alpha2.EnvironmentPhaseRunning},
		{"provisioned and initialized", map[string]interface{}{
			"phase": "Provisioned",
			"initialization": map[string]interface{}{
				"controlPlaneInitialized": true, "infrastructureProvisioned": true,
			},
			"workers": map[string]interface{}{"desiredReplicas": int64(1), "availableReplicas": int64(1)},
		}, clv1alpha2.EnvironmentPhaseReady},
	}
	r := &InstanceReconciler{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := r.RetrievePhaseFromCluster(cluster(tt.status), 1); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
	t.Run("available workers below configured count", func(t *testing.T) {
		status := map[string]interface{}{
			"phase": "Provisioned",
			"initialization": map[string]interface{}{
				"controlPlaneInitialized": true, "infrastructureProvisioned": true,
			},
			"workers": map[string]interface{}{"desiredReplicas": int64(2), "availableReplicas": int64(1)},
		}
		if got := r.RetrievePhaseFromCluster(cluster(status), 2); got != clv1alpha2.EnvironmentPhaseRunning {
			t.Fatalf("got %q, want Running", got)
		}
	})
}

func TestMergeSpecPreservesProviderFields(t *testing.T) {
	existing := map[string]interface{}{
		"controlPlaneEndpoint": map[string]interface{}{"host": "10.0.0.1", "port": int64(6443)},
		"clusterNetwork":       map[string]interface{}{"pods": map[string]interface{}{"cidrBlocks": []interface{}{"old"}}},
	}
	desired := map[string]interface{}{
		"clusterNetwork":  map[string]interface{}{"pods": map[string]interface{}{"cidrBlocks": []interface{}{"new"}}},
		"controlPlaneRef": map[string]interface{}{"name": "cp"},
	}
	want := map[string]interface{}{
		"controlPlaneEndpoint": map[string]interface{}{"host": "10.0.0.1", "port": int64(6443)},
		"clusterNetwork":       map[string]interface{}{"pods": map[string]interface{}{"cidrBlocks": []interface{}{"new"}}},
		"controlPlaneRef":      map[string]interface{}{"name": "cp"},
	}
	if got := mergeSpec(existing, desired); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
	if got := mergeSpec(nil, desired); !reflect.DeepEqual(got, desired) {
		t.Fatalf("nil existing: got %#v, want %#v", got, desired)
	}
}
