# CrownLabs Releases

The CrownLabs deployment is managed through the parent Helm chart in this directory, while ArgoCD creates a release for each target environment. The `operator-selector` label selects the release value and determines which CrownLabs components are installed in the **CrownLabs Release Namespace**.

The following diagram gives the architectural context for the
deployment steps described below, using the `production` release selected by
the `operator-selector` label as an example.

```mermaid
flowchart TB

ArgoHelm["Helm / ArgoCD"]
ProdDeploy["`_crownlabs-production_
    Production`"]
PreProdDeploy["`_crownlabs-pre-production_
    Pre-production`"]
StagingDeploy["`_crownlabs-staging-123_
    Staging (PR-associated)`"]

subgraph Controllers["CL Release Namespace"]
    direction TB

    subgraph Operator["`CL Operator
    (_operator-selector = prod_)`"]
        TenantController["Tenant Controller"]
        WorkspaceController["Workspace Controller"]
        ShVolController["Shared Volume Controller"]
        PMPController["PMP Controller"]
    end

    subgraph InstOp["`Instance Operator
    (_operator-selector = prod_)`"]
        InstanceController["Instance Controller"]
        InstanceSnapshotController["Instance Snapshot Controller"]
    end

    subgraph InstAutOp["`Instance Automation Controller
    (_operator-selector = prod_)`"]
        ExpirationController["Expiration Controller"]
        InactivityController["Inactivity Controller"]
        SubmissionController["Submission Controller"]
        TerminationController["Termination Controller"]
    end

    subgraph BastionOp["Bastion Operator"]
        SSHController["SSH Bastion"]
        BastionController["Bastion Controller"]
    end

    subgraph Others[" "]
        FrontendController["CrownLabs Frontend"]
        WebSSHController["WebSSH"]
        QLKubeController["QLKube"]
    end

    subgraph Others2[" "]
        RBAC@{shape: docs, label: "RBAC
        _when enabled_
        Shared Cluster Roles"}
        Gateway@{shape: docs, label: "Gateway/Exposition Related Resources¹"}
    end
end

ArgoHelm --> ProdDeploy
ArgoHelm --> PreProdDeploy
ArgoHelm --> StagingDeploy
ProdDeploy -- becomes --> Controllers

classDef ReleasesNSStyle stroke:#FF8000,rx:12,ry:12,fill:none,stroke-dasharray:8
classDef OperatorStyle stroke:#38677B,fill:none
classDef InvisibleStyle stroke:none,fill:none

class Controllers ReleasesNSStyle
class Others,Others2 InvisibleStyle
class Operator,InstOp,InstAutOp,BastionOp,FrontendController,WebSSHController,QLKubeController OperatorStyle
```

¹More about the Gateway API architecture [here](gateway.md).

# How to deploy CrownLabs

The CrownLabs business logic is composed of multiple containerized components, which are necessary to implement the desired services.
Specifically, it encompasses multiple Kubernetes operators, implementing the server-side logic, as well as a web-based dashboard, which exposes the different functionalities to the end users.

To simplify the deployment and the configuration of the different components, CrownLabs leverages an [Helm](https://helm.sh/) chart.
This folder contains the parent Helm chart which depends upon the different sub-charts responsible for the installation of the single components (e.g. the dashboard and each operator), available in the respective folders.
In the following, it is presented a brief description of the different steps required to deploy CrownLabs on your own cluster.

> [!NOTE]  
> CrownLabs can be installed on any Kubernetes cluster, although with a non-negligible degree of adaptation.
> This would require a non-trivial knowledge of how Kubernetes (and the wonderful world of microservices) works.
> No magic install procedure is unfortunately available (yet).
>
> Do not expect to complete this task in a few hours; likely, you may need several days, or even more.
> Help is available on our Slack channels.
> For more information, visit the CrownLabs website: [https://crownlabs.polito.it](https://crownlabs.polito.it).

## Pre-requirements

Crownlabs has been specifically designed for bare-metal clusters and this assumption will be adopted across the documentation. To deploy CrownLabs, we have to rely on a full-fledged Kubernetes cluster where at least a subset of nodes supports Hardware Virtualization. 

We strongly suggest to set up on your cluster the same components that we used, in order to avoid feature mismatch. In particular, **KubeVirt** is required to spawn virtual machines on top of the Kubernetes cluster.

## Deploying the Custom Resource Definitions (CRDs)

Before deploying the different CrownLabs components, and in particular the operators, it is necessary to install the CRDs they depend on.

At the moment, this operation is not automated by the Helm chart, and can be performed with the following command (from the CrownLabs root directory):

```bash
kubectl apply -f operators/deploy/crds
```

## Deploying CrownLabs

Once the CRDs have been correctly installed, it is possible to deploy CrownLabs.

First, it is necessary to configure the different parameters (e.g. number of replicas, URLs, credentials, ...), depending on the specific set-up. In particular, this operation can be completed creating a copy of the [default configuration](values.yaml), and customizing it with the suitable values.

### Required namespaces for MyDrive, ClusterFlavors and instance snapshots

Before deploying CrownLabs, manually create the shared namespaces used by MyDrive, ClusterFlavors and the public instance snapshot catalog. Neither the Helm charts nor the operators create these namespaces. The `--create-namespace` Helm option in the installation command below only creates the release namespace (`crownlabs-production`).

| Purpose | Default namespace | Chart value |
| --- | --- | --- |
| MyDrive: stores tenants' personal-drive PVCs | `mydrive-pvcs` | `operator.configurations.mydrivePVCsNamespace` |
| ClusterFlavors: source namespace for `local-clusterflavors` in the standard configuration | `crownlabs-clusterflavors` | `namespace` on the `clusterflavors` entry in `operator.configurations.imageList.registries` |
| Instance snapshots: stores public snapshot resources and their DataVolumes/PVCs | `crownlabs-public-snapshots` | `operator.configurations.snapshotPublicNamespace` |

Create the namespaces if they do not already exist, and label the public snapshot namespace so it is covered by the validating webhooks:

```bash
kubectl create namespace mydrive-pvcs
kubectl create namespace crownlabs-clusterflavors
kubectl create namespace crownlabs-public-snapshots
kubectl label namespace crownlabs-public-snapshots \
  crownlabs.polito.it/operator-selector=production --overwrite
```

The commands above use the default names and `operator.configurations.targetLabel`. If you customize them, use the same names and label in the commands and in your deployment configuration:

```yaml
operator:
  configurations:
    mydrivePVCsNamespace: mydrive-pvcs
    snapshotPublicNamespace: crownlabs-public-snapshots
    targetLabel: crownlabs.polito.it/operator-selector=production
```

The MyDrive and public snapshot namespaces have defaults in the [operator chart](../../operators/deploy/operator/values.yaml); override them in your deployment values when using different namespaces. No source-code changes are required. For the standalone operator chart, omit the `operator` prefix; when running the binary directly, use `--mydrive-pvcs-namespace` and `--snapshot-public-namespace`. Configuring a name does not create the corresponding namespace.

For `Cluster` environments, set the Template's `image` to `<namespace>/<clusterflavor-name>`. The instance operator looks up the `ClusterFlavor` in the named namespace without a fallback. Every `clusterflavors` ImageList source must also declare its `namespace` explicitly. The standard configuration sets `namespace: crownlabs-clusterflavors` on the `local-clusterflavors` source. To publish catalogs from multiple namespaces, configure each source with its own `namespace` and a distinct `imageListName`.

When upgrading an instance operator launched outside Helm, remove the obsolete `--cluster-flavor-namespace` argument.

### Instance snapshots

The main operator runs the snapshot controller when `operator.configurations.features.instanceSnapshot: true`. Snapshot and LocalVM admission checks also require `operator.configurations.features.webhooks: true` and `operator.webhook.enableValidating: true`; all three are enabled in the umbrella chart. Install the updated [InstanceSnapshot CRD](../../operators/deploy/crds/crownlabs.polito.it_instancesnapshots.yaml) before upgrading, and ensure CDI and the storage backend can clone the source PVCs.

The public snapshot namespace defaults to `crownlabs-public-snapshots`, explicitly configured in the umbrella chart's values. Override `operator.configurations.snapshotPublicNamespace` in your deployment values to change it. The operator's admission checks and the public snapshot publisher RoleBinding use this same value.

Provision the public catalog as described in [Required namespaces for MyDrive, ClusterFlavors and instance snapshots](#required-namespaces-for-mydrive-clusterflavors-and-instance-snapshots). Any other snapshot destination namespace must also exist and carry the label configured by `operator.configurations.targetLabel` so the validating webhooks cover it.

Publishing is controlled by `operator.configurations.snapshotPublisherGroup` (default `kubernetes:image-publisher`) and `operator.webhook.deployment.snapshotWebhookBypassGroups` (default `system:masters,kubernetes:admin`). The publisher group's RoleBinding grants snapshot creation only in the public namespace. Bypass groups skip creation authorization checks but still need Kubernetes RBAC permissions.

Clients must identify the creator through the immutable `crownlabs.polito.it/tenant` label instead of the former `spec.tenantRef` field. See the [InstanceSnapshot controller documentation](../../operators/README.md#crownlabs-instancesnapshot-controller) for resource examples, lifecycle, LocalVM disk-size checks and troubleshooting.

### Frontend image lists

The frontend shows the images of three ImageLists, and fetches each one by name. The frontend Helm chart sets these names in the frontend configuration, according to `frontend-app.configuration.imagelist.enabled`:

| Image source | Frontend variable | `enabled: true` | `enabled: false` (pre-production) |
| --- | --- | --- | --- |
| VM images | `VITE_APP_CROWNLABS_IMAGELIST_CONTAINERDISKS` | `imagelist.containerdisks` | `harbor-containerdisks-pre-production` |
| Container images | `VITE_APP_CROWNLABS_IMAGELIST_STANDALONE` | `imagelist.standalone` | `harbor-standalone-pre-production` |
| Public snapshots | `VITE_APP_CROWNLABS_IMAGELIST_PUBLIC_SNAPSHOTS` | `imagelist.publicSnapshots` | `crownlabs-public-local-snapshots-pre-production` |

- `enabled: true`: the frontend uses the names set in `imagelist.standalone`, `imagelist.containerdisks` and `imagelist.publicSnapshots`. Use it when the operator of this deployment generates its own ImageLists (`operator.configurations.features.imageList: true`): the names must match the `imageListName` of the sources in `operator.configurations.imageList.registries`.
- `enabled: false`: the chart ignores those three values and uses the pre-production ImageLists, which are always available in the cluster.

The umbrella chart sets `enabled: false`, while the standalone frontend chart defaults to `enabled: true`. The two flags are independent: the frontend sub-chart cannot read the operator values, so set `frontend-app.configuration.imagelist.enabled` explicitly when enabling or disabling the operator ImageList feature. For example, to use the ImageLists generated by the operator with the default sources:

```yaml
frontend-app:
  configuration:
    imagelist:
      enabled: true
      standalone: harbor-standalone
      containerdisks: harbor-containerdisks
      publicSnapshots: public-local-snapshots
```

The pre-production names are defined only in the [frontend chart configmap](../../frontend/deploy/frontend-app/templates/configmap.yaml): the frontend code has no hardcoded fallback. If a name is empty, or the ImageList does not exist, the frontend logs a warning in the browser console and shows an empty list for that source.

### Gateway API & Routing Configuration

CrownLabs uses **Envoy Gateway** implementing the Kubernetes Gateway API (`gateway.networking.k8s.io/v1`) for L7 traffic routing and authentication.

For detailed information about the Gateway architecture, routing, and authentication, see the [Gateway guide](gateway.md).

#### Instance activity tracking via Envoy ALS

When running with Gateway API, the unified operator (`operator.configurations.features.activityTracking: true`, debounce configured via `operator.configurations.activityTracking.debounceInterval`, default `15m`) exposes an Envoy gRPC Access Log Service (ALS) endpoint on port `9000` (`als-grpc`) through the operator's webhooks Service (`operator.rbacResourcesName`, default `crownlabs-operator`).

To feed instance HTTP activity to the operator, configure an `ALS` sink on your `EnvoyProxy` resource (e.g., `public` in `envoy-gateway-system`) targeting that Service:

```yaml
spec:
  telemetry:
    accessLog:
      settings:
        - matches:
            - >-
              xds.route_name.startsWith('httproute/tenant-') ||
              xds.cluster_name.startsWith('httproute/tenant-')
          sinks:
            - type: ALS
              als:
                type: HTTP
                backendRefs:
                  - group: ''
                    kind: Service
                    name: <operator-rbacResourcesName> # e.g. crownlabs-operator
                    namespace: <crownlabs-namespace>
                    port: 9000
                    weight: 1
```

If `EnvoyProxy` lives in a different namespace than the CrownLabs release (such as `envoy-gateway-system`), ensure cross-namespace `backendRefs` are permitted (e.g., via a `ReferenceGrant` in `<crownlabs-namespace>` if required by your Envoy Gateway version).

> [!NOTE]
> **Long-lived WebSockets / tunnels (e.g. noVNC, WebSSH):** By default, Envoy's `HttpConnectionManager` flushes HTTP access logs only when a stream completes. As a result, HTTP page/API/asset requests are logged immediately, whereas an established long-lived WebSocket tunnel is not logged periodically while it stays open (only at stream close, similarly to legacy NGINX request counters). Periodic intermediate flushing would require an xDS `EnvoyPatchPolicy` (`access_log_options.access_log_flush_interval`) plus timestamp handling updates in the ALS server, and would also cause idle browser tabs left open to continuously refresh activity; it is therefore intentionally omitted.

---


Then, it is possible to proceed with the deployment/upgrade of CrownLabs (all commands are relative to the CrownLabs root directory):

```bash
# Get the version to be deployed (e.g. the latest commit on master)
git fetch origin master
VERSION=$(git show-ref -s origin/master)

# Update the sub-chart dependencies
helm dependency update deploy/crownlabs

# Package the Helm chart with the desired version
helm package deploy/crownlabs --app-version=${VERSION}

# Perform the CrownLabs installation/upgrade
helm upgrade crownlabs crownlabs-*.tgz \
  --install --create-namespace \
  --namespace crownlabs-production \
  --values path/to/configuration.yaml \
  --set global.version=${VERSION}
```
