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
	"fmt"

	kamajicpv1alpha2 "github.com/clastix/cluster-api-control-plane-provider-kamaji/api/v1alpha2"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/json"
	"k8s.io/klog/v2"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/cluster-api/util/conditions"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/yaml"

	clv1alpha2 "github.com/netgroup-polito/CrownLabs/operators/api/v1alpha2"
	clctx "github.com/netgroup-polito/CrownLabs/operators/pkg/clcontext"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/forge"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/utils"
)

// EnforceClusterEnvironment implements the logic to create all the Cluster API (and related providers)
// resources required to provision a nested Kubernetes cluster environment, based on the ClusterFlavor
// referenced through the environment image ("namespace/name"), which must live in the configured central namespace.
func (r *InstanceReconciler) EnforceClusterEnvironment(ctx context.Context) error {
	log := ctrl.LoggerFrom(ctx)
	instance := clctx.InstanceFrom(ctx)
	environment := clctx.EnvironmentFrom(ctx)
	envIndex := clctx.EnvironmentIndexFrom(ctx)

	if environment.Cluster == nil {
		return fmt.Errorf("environment %q of type Cluster is missing the cluster specification", environment.Name)
	}
	if len(environment.Resources.OtherResources) > 0 {
		return fmt.Errorf("environment %q of type Cluster does not support extended resources: resources.otherResources must be empty", environment.Name)
	}

	flavorName, err := forge.ParseClusterFlavorImage(environment.Image)
	if err != nil {
		return err
	}
	var flavor clv1alpha2.ClusterFlavor
	if err := r.Get(ctx, flavorName, &flavor); err != nil {
		log.Error(err, "failed retrieving the cluster flavor", "clusterflavor", flavorName)
		r.EventsRecorder.Eventf(instance, nil, corev1.EventTypeWarning, EvClusterFlavorNotFound, "Reconcile", EvClusterFlavorNotFoundMsg, flavorName.Namespace, flavorName.Name)
		return err
	}

	names := forge.ClusterNamesFromInstance(instance, environment)
	selectorLabels := forge.ClusterSelectorLabels(instance, environment)
	labels := forge.EnvironmentObjectLabels(nil, instance, environment)

	cluster, err := r.enforceClusterAPIObject(ctx, forge.GVKCluster, names.Cluster, instance.Namespace, labels, forge.ClusterSpec(names), nil)
	if err != nil {
		return err
	}

	if _, err := r.enforceClusterAPIObject(ctx, forge.GVKKubevirtCluster, names.Infrastructure, instance.Namespace, labels, nil, forge.KubevirtClusterAnnotations()); err != nil {
		return err
	}

	machineTemplateSpec, err := forge.KubevirtMachineTemplateSpec(instance.Namespace, &flavor.Spec.Workers, environment)
	if err != nil {
		return err
	}
	if _, err := r.enforceClusterAPIObject(ctx, forge.GVKKubevirtMachineTemplate, names.MachineDeployment, instance.Namespace, labels, machineTemplateSpec, nil); err != nil {
		return err
	}

	if _, err := r.enforceClusterAPIObject(ctx, forge.GVKKubeadmConfigTemplate, names.MachineDeployment, instance.Namespace, labels, forge.KubeadmConfigTemplateSpec(), nil); err != nil {
		return err
	}

	for i := range flavor.Spec.AddonList {
		addon := flavor.Spec.AddonList[i]
		addonName := forge.HelmChartProxyName(names, &addon)
		if _, err := r.enforceClusterAPIObject(ctx, forge.GVKHelmChartProxy, addonName, instance.Namespace, labels, forge.HelmChartProxySpec(&addon, selectorLabels), nil); err != nil {
			return err
		}
	}

	phase, err := r.enforceClusterPower(ctx, cluster, &flavor, names, labels)
	if err != nil {
		return err
	}
	instance.Status.Environments[envIndex].Phase = phase
	return nil
}

func (r *InstanceReconciler) enforceClusterPower(
	ctx context.Context, cluster *unstructured.Unstructured, flavor *clv1alpha2.ClusterFlavor, names forge.ClusterResourceNames, labels map[string]string,
) (clv1alpha2.EnvironmentPhase, error) {
	instance := clctx.InstanceFrom(ctx)
	namespace := instance.Namespace
	workersCount := clctx.EnvironmentFrom(ctx).Cluster.WorkersCount
	controlPlaneSpec := forge.KamajiControlPlaneSpec(flavor)

	if instance.Spec.Running {
		controlPlane, err := r.enforceClusterAPIObject(ctx, forge.GVKKamajiControlPlane, names.ControlPlane, namespace, labels, controlPlaneSpec, nil)
		if err != nil {
			return clv1alpha2.EnvironmentPhaseStarting, err
		}
		phase := r.RetrievePhaseFromCluster(cluster, workersCount)
		if phase == clv1alpha2.EnvironmentPhaseFailed || phase == clv1alpha2.EnvironmentPhaseStopping {
			return phase, nil
		}
		ready, err := currentClusterCondition(controlPlane, string(kamajicpv1alpha2.AvailableConditionType))
		if err != nil || !ready {
			return clv1alpha2.EnvironmentPhaseStarting, err
		}
		available, _, err := unstructured.NestedInt64(controlPlane.Object, "status", "availableReplicas")
		if err != nil || available < int64(*controlPlaneSpec.Replicas) {
			return clv1alpha2.EnvironmentPhaseStarting, err
		}
		spec := forge.MachineDeploymentSpec(names.Cluster, names, flavor.Spec.Version, workersCount)
		if _, err := r.enforceClusterAPIObject(ctx, forge.GVKMachineDeployment, names.MachineDeployment, namespace, labels, spec, nil); err != nil {
			return clv1alpha2.EnvironmentPhaseStarting, err
		}
		return phase, nil
	}

	spec := forge.MachineDeploymentSpec(names.Cluster, names, flavor.Spec.Version, 0)
	workers, err := r.enforceClusterAPIObject(ctx, forge.GVKMachineDeployment, names.MachineDeployment, namespace, labels, spec, nil)
	if err != nil {
		return clv1alpha2.EnvironmentPhaseStopping, err
	}
	observed, found, err := unstructured.NestedInt64(workers.Object, "status", "observedGeneration")
	if err != nil || !found || observed != workers.GetGeneration() {
		return clv1alpha2.EnvironmentPhaseStopping, err
	}
	replicas, _, err := unstructured.NestedInt64(workers.Object, "status", "replicas")
	if err != nil || replicas != 0 {
		return clv1alpha2.EnvironmentPhaseStopping, err
	}

	controlPlane := forge.NewClusterAPIObject(forge.GVKKamajiControlPlane, names.ControlPlane, namespace)
	if err := r.Get(ctx, client.ObjectKeyFromObject(controlPlane), controlPlane); kerrors.IsNotFound(err) {
		return clv1alpha2.EnvironmentPhaseOff, nil
	} else if err != nil {
		return clv1alpha2.EnvironmentPhaseStopping, err
	}
	controlPlaneSpec.Replicas = ptr.To[int32](0)
	controlPlane, err = r.enforceClusterAPIObject(ctx, forge.GVKKamajiControlPlane, names.ControlPlane, namespace, labels, controlPlaneSpec, nil)
	if err != nil {
		return clv1alpha2.EnvironmentPhaseStopping, err
	}
	applied, err := currentClusterCondition(controlPlane, string(kamajicpv1alpha2.TenantControlPlaneCreatedConditionType))
	if err != nil || !applied {
		return clv1alpha2.EnvironmentPhaseStopping, err
	}
	stopped, err := r.clusterControlPlaneStopped(ctx, client.ObjectKeyFromObject(controlPlane))
	if err != nil || !stopped {
		return clv1alpha2.EnvironmentPhaseStopping, err
	}
	return clv1alpha2.EnvironmentPhaseOff, nil
}

func currentClusterCondition(obj *unstructured.Unstructured, conditionType string) (bool, error) {
	condition, err := conditions.UnstructuredGet(obj, conditionType)
	if err != nil {
		return false, fmt.Errorf("read %s condition of %s %s: %w", conditionType, obj.GetKind(), obj.GetName(), err)
	}
	return condition != nil && condition.Status == metav1.ConditionTrue && condition.ObservedGeneration == obj.GetGeneration(), nil
}

func (r *InstanceReconciler) clusterControlPlaneStopped(ctx context.Context, key client.ObjectKey) (bool, error) {
	// Kamaji's replica status can lag and doesn't account for pods still terminating.
	var deployment appsv1.Deployment
	if err := r.Get(ctx, key, &deployment); err == nil {
		if ptr.Deref(deployment.Spec.Replicas, 1) != 0 || deployment.Status.ObservedGeneration != deployment.Generation || deployment.Status.Replicas != 0 {
			return false, nil
		}
	} else if !kerrors.IsNotFound(err) {
		return false, err
	}
	var pods corev1.PodList
	if err := r.List(ctx, &pods, client.InNamespace(key.Namespace), client.MatchingLabels{"kamaji.clastix.io/name": key.Name}); err != nil {
		return false, err
	}
	return len(pods.Items) == 0, nil
}

// enforceClusterAPIObject creates or updates a single unstructured Cluster API (or related provider) resource,
// owned by the current instance, converting the provider's typed spec at the client boundary.
func (r *InstanceReconciler) enforceClusterAPIObject(
	ctx context.Context,
	gvk schema.GroupVersionKind,
	name, namespace string,
	labels map[string]string,
	spec interface{},
	annotations map[string]string,
) (*unstructured.Unstructured, error) {
	log := ctrl.LoggerFrom(ctx)
	instance := clctx.InstanceFrom(ctx)

	obj := forge.NewClusterAPIObject(gvk, name, namespace)
	var specMap map[string]interface{}
	if spec != nil {
		var err error
		specMap, err = clusterSpecToUnstructured(spec)
		if err != nil {
			return nil, fmt.Errorf("convert %s spec: %w", gvk.Kind, err)
		}
		if gvk == forge.GVKKamajiControlPlane {
			// The control plane endpoint is populated by the provider: the empty typed value must not override it.
			delete(specMap, "controlPlaneEndpoint")
		}
	}

	mutate := func() error {
		obj.SetGroupVersionKind(gvk)
		// Add our labels without dropping the ones set by the Cluster API controllers (e.g., cluster.x-k8s.io/cluster-name).
		merged := obj.GetLabels()
		if merged == nil {
			merged = make(map[string]string, len(labels))
		}
		for k, v := range labels {
			merged[k] = v
		}
		obj.SetLabels(merged)
		if specMap != nil {
			// Merge instead of replacing, to preserve the fields set by the Cluster API providers
			// (e.g., spec.controlPlaneEndpoint on the Cluster, patched by Kamaji): overwriting them would
			// trigger an endless update loop between the providers and this controller.
			existing, _, _ := unstructured.NestedMap(obj.Object, "spec")
			obj.Object["spec"] = mergeSpec(existing, specMap)
		}
		if annotations != nil {
			obj.SetAnnotations(annotations)
		}

		if gvk == forge.GVKCluster || gvk == forge.GVKHelmChartProxy {
			return ctrl.SetControllerReference(instance, obj, r.Scheme)
		}

		return nil
	}

	// Apply the mutation once upfront, so the desired manifest can be logged
	// before CreateOrUpdate possibly overwrites obj with the existing server state.
	if err := mutate(); err != nil {
		return nil, err
	}

	objYAML, err := yaml.Marshal(obj.Object)
	if err != nil {
		log.Error(err, "failed to serialize desired object", "kind", gvk.Kind, "object", klog.KRef(namespace, name))
		return nil, err
	}

	res, err := ctrl.CreateOrUpdate(ctx, r.Client, obj, mutate)
	if err != nil {
		log.Error(err, "failed to enforce object", "kind", gvk.Kind, "object", klog.KRef(namespace, name))
		return nil, err
	}
	log.V(utils.FromResult(res)).Info("object enforced", "kind", gvk.Kind, "object", klog.KRef(namespace, name), "result", objYAML)
	return obj, nil
}

func mergeSpec(existing, desired map[string]interface{}) map[string]interface{} {
	if existing == nil {
		existing = make(map[string]interface{}, len(desired))
	}
	for key, value := range desired {
		desiredMap, desiredIsMap := value.(map[string]interface{})
		existingMap, existingIsMap := existing[key].(map[string]interface{})
		if desiredIsMap && existingIsMap {
			existing[key] = mergeSpec(existingMap, desiredMap)
			continue
		}
		existing[key] = runtime.DeepCopyJSONValue(value)
	}
	return existing
}

func clusterSpecToUnstructured(spec interface{}) (map[string]interface{}, error) {
	// JSON normalizes unsigned KubeVirt fields to types supported by DeepCopyJSON.
	// The Kubernetes decoder preserves integers as int64 rather than float64.
	data, err := json.Marshal(spec)
	if err != nil {
		return nil, err
	}
	var specMap map[string]interface{}
	if err := json.Unmarshal(data, &specMap); err != nil {
		return nil, err
	}
	return specMap, nil
}

// RetrievePhaseFromCluster converts the status of a Cluster API Cluster resource to the corresponding
// EnvironmentPhase of the instance.
func (r *InstanceReconciler) RetrievePhaseFromCluster(cluster *unstructured.Unstructured, workersCount int32) clv1alpha2.EnvironmentPhase {
	if !cluster.GetDeletionTimestamp().IsZero() {
		return clv1alpha2.EnvironmentPhaseStopping
	}

	phase, _, _ := unstructured.NestedString(cluster.Object, "status", "phase")

	switch phase {
	case "Failed":
		return clv1alpha2.EnvironmentPhaseFailed
	case "Deleting":
		return clv1alpha2.EnvironmentPhaseStopping
	case "Provisioning", "Pending", "":
		return clv1alpha2.EnvironmentPhaseImporting
	case "Provisioned":
		// Cluster API v1beta2 replaced status.controlPlaneReady/infrastructureReady with status.initialization.
		controlPlaneInitialized, _, _ := unstructured.NestedBool(cluster.Object, "status", "initialization", "controlPlaneInitialized")
		infrastructureProvisioned, _, _ := unstructured.NestedBool(cluster.Object, "status", "initialization", "infrastructureProvisioned")
		desiredWorkers, desiredFound, _ := unstructured.NestedInt64(cluster.Object, "status", "workers", "desiredReplicas")
		availableWorkers, availableFound, _ := unstructured.NestedInt64(cluster.Object, "status", "workers", "availableReplicas")
		if controlPlaneInitialized && infrastructureProvisioned &&
			desiredFound && availableFound &&
			desiredWorkers >= int64(workersCount) && availableWorkers >= int64(workersCount) {
			return clv1alpha2.EnvironmentPhaseReady
		}
		return clv1alpha2.EnvironmentPhaseRunning
	default:
		return clv1alpha2.EnvironmentPhaseStarting
	}
}
