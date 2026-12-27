# CrownLabs Operators

This folder contains the different components that constitute the server-side of the CrownLabs business logic. Specifically, they are either Kubernetes operators or stand-alone components which interact with Kubernetes resources.

## How to deploy

To simplify the deployment and the configuration of the different components, CrownLabs leverages an [Helm](https://helm.sh/) chart.
More details about the chart and the entire deployment process are available in the [CrownLabs deployment README](../deploy/crownlabs/README.md).
The following instructions, instead focus on the deployment of a single operator, for development/testing purposes.

### Pre-requirements (instance-operator only)

The only external requirement of the instance-operator is KubeVirt, which is responsible for the management of virtual machines on top of a Kubernetes cluster.
Please, refer to the corresponding [README](../infrastructure/virtualization/README.md), for more information about the installation process.

### Install the CRDs

Before deploying the CrownLabs operators, it is necessary to install the different required CRDs. This can be done manually:

```bash
kubectl apply -f deploy/crds
```

or through the Makefile:

```bash
make install
```

### Deploy the CrownLabs operators

Thanks to the modularity of the Helm charts, it is possible to deploy each operator independently.
The following guide focuses on the instance-operator, but it can be trivially adapted to the other components.

First, it is necessary to configure the different parameters (e.g. number of replicas, URLs, credentials, ...), depending on the specific set-up.
In particular, this operation can be completed creating a copy of the [default configuration](deploy/instance-operator/values.yaml), and customizing it with the suitable values.
It is suggested not to edit the configuration in-place, to avoid checking it out inadvertently in the versioning system.

Then, it is possible to proceed with the deployment/upgrade of the instance-operator:

```bash
# Get the version to be deployed (e.g. the latest commit on master)
git fetch origin master
VERSION=$(git show-ref -s origin/master)

# Perform the instance-operator installation/upgrade
helm upgrade crownlabs-instance-operator deploy/instance-operator \
  --install --create-namespace \
  --namespace crownlabs-instance-operator \
  --values path/to/configuration.yaml \
  --set version=${VERSION}
```

## Instance Operator

Based on [Kubebuilder 2.3](https://github.com/kubernetes-sigs/kubebuilder.git), the operator implements the environment creation logic of CrownLabs.

The next picture shows the general architecture of the Instance Operator.
On the left you can see the controller (in blue) and the two CRDs used to describe the desired status (in green) and better detailed below.
On the right you can see the set of resources that are created for each environment.
It is divided into two parts, one representing the components that are created only in the persistent case (that will be analyzed in the _Persistent Feature_ section), while the other one is the set of resources created in both scenarios (i.e. the VirtualMachine Instance itself and the components useful to connect to it, e.g. secret, service, and HTTPRoute).

![Instance Operator Architecture](instance-operator.svg)

Upon the creation of an *Instance*, the operator triggers the creation of the following components:
* Kubevirt VirtualMachine Instance and the logic to access the noVNC instance inside the VM (i.e. Service and HTTPRoute)
* A [DataVolume](https://github.com/kubevirt/containerized-data-importer/blob/main/doc/datavolumes.md) (only in case of persistent VMs). It wraps a Persistent Volume Claim (PVC), and takes care of initializing it with the content of the selected VM image through an importer pod.

All those resources are bound to the Instance life-cycle via the [OwnerRef property](https://kubernetes.io/docs/concepts/workloads/controllers/garbage-collection/)

#### Gateway API & Exposition Flags

The Instance Operator exposes VM and container instances through Gateway API `HTTPRoute` resources:

##### Runtime Configuration Flags
The Instance Operator behavior is configured through the following runtime command-line flags:
* `--gateway-api-refs-values`: Specifies the target Gateway reference in `<gateway-namespace>/<gateway-name>` format (e.g., `crownlabs-production/crownlabs-main`). The operator parses this string to extract the target namespace and name to populate the `parentRef` field of the `HTTPRoute`. Note that this is a **strictly syntactic parser**: it only validates the format (the presence of the slash separator) but performs no semantic checks. It does not verify if the specified namespace or Gateway actually exist in the cluster. This avoids hardcoding internal names and guarantees maximum flexibility and decoupling from the Gateway's lifecycle.

##### Exposition Enablement Mechanics
To manage the exposure state of services dynamically without destroying or recreating the underlying workloads, CrownLabs uses toggle mechanisms:
* **For WebSSH Bastion**: Controlled via the Helm chart parameter `webssh.expositionEnabled` (which acts as the `exposition enable` flag). Enabling or disabling it toggles the generation of the `HTTPRoute` resource, allowing or blocking external SSH access while the Bastion daemon pods remain running.
* **For Instances (VMs/Containers)**: Controlled via the `running` field in the `InstanceSpec`. For non-persistent environments, when `running` is set to `false`, the operator tears down the exposition objects (`HTTPRoute` and `Service`) to make the instance unreachable, while preserving the environment specification so it can be re-exposed later without data loss.

##### Modular Refactoring: GUI Exposition Functions
To abstract the HTTP route management, all internal GUI exposure path helper functions use the `Exposition` naming:
* `ExpositionGUIPath`: returns the path of the route targeting the environment GUI vnc or Standalone.
* `ExpositionGUICleanPath`: returns the clean path without regex.
* `ExpositionGuiStatusURL`: composes the instance GUI status URL.
* `ExpositionGuiStatusInstanceURL`: composes the root instance URL.

##### Controller & Reconciler Logic
The support for Gateway API resources (such as `HTTPRoute`) was implemented by extending the pre-existing reconciliation builder (`ctrl.NewControllerManagedBy(mgr)` in `SetupWithManager`) rather than introducing a separate Gateway-API builder.
When `--gateway-api-mode` is enabled, Gateway API resources are conditionally registered to the controller builder (`bld.Owns(&gatewayv1.HTTPRoute{})`).
This establishes a controller reference, ensuring that any modifications to the exposed resources in the cluster automatically trigger a reconciliation loop in the operator to restore the correct deployment state.

##### Exposition Accepted Status (`expositionAccepted`)
The Instance Custom Resource Definition (CRD) includes the boolean status field `expositionAccepted` under each environment in `.status.environments[].expositionAccepted`.
* **Accepted**: For HTTPRoute, the operator dynamically reads the Gateway's parent binding status to check if it has been accepted by the Gateway controller (using the `RouteConditionAccepted` condition).
* **Troubleshooting**: A status of `false` does not necessarily mean a platform failure. For example, in environments connecting via WebSSH Bastion where a public URL is absent, `false` is acceptable. However, if a public URL is present and `expositionAccepted` remains `false`, it indicates a listener mismatch, missing labels, or configuration issue that requires troubleshooting.

##### Dynamic Environment IP Resolution
To maintain an accurate internal state, the Instance Operator dynamically resolves the actual IP address of the underlying Pod or Virtual Machine Instance (VMI).
This IP is stored in the `Instance` status (`status.environments[].ip`).
During reconciliation, the operator filters out Pods that are terminating (`DeletionTimestamp != nil`) or in a terminal phase (`Failed`/`Succeeded`).
This guarantees that the IP exposed in the status always points to the active workload, which is crucial for routing SSH connections through the Bastion and for reliable activity tracking via Prometheus.


### APIs/CRDs

The Instance Operator implements the backend logic necessary to spawn new environments starting from a predefined template. The operator relies on two Kubernetes Custom Resource Definitions (CRDs) which implement the basic APIs:

- **Template** defines the size of the execution environment (e.g.; Virtual Machine), its base image and a description. This object is created by managers and read by users, while creating new instances.
- **Instance** defines an instance of a certain template. The manipulation of those objects triggers the reconciliation logic in the operator, which creates/destroy associated resources (e.g.; Virtual Machines).

### Persistent Feature

The Instance Operator enables the creation of persistent Virtual Machines (VM), i.e., VMs that can be stopped and restarted, deleted and recreated while keeping all the modifications done on the VM image disk.
In order to use this feature, [the CDI operator](../infrastructure/virtualization/README.md) has to be installed.

Provided that the CDI Operator has been deployed, the Instance Operator spawns a persistent VM similarly to a normal (i.e. non-persistent) one. To this end, the selection about which kind of VM is wanted, i.e. persistent or not, is performed looking at the corresponding field in the `template` spec. In the same way you can choose the size of the persistent disk that the VM will have.

Focusing on the resources created by the controller, it is worth highlighting that in the persistent case the Instance Operator instantiates a KubeVirt VirtualMachine object instead of a simple VirtualMachineInstance one. Indeed, this design choice allows to delegate the start and stop process of a VM to KubeVirt itself. Hence, a persistent VM can be easily stopped and started again modifying the `running` field of the Instance resource (optionally through the graphical user interface).

It is important to notice that the Instance Operator has to watch not only Instance resources but also the DataVolumes associated to them. In other words when an Instance or a DataVolume is modified, the controller is triggered and it starts a reconcile process in order to achieve a consistent state in the cluster. Since only one specific change in the DataVolume is important (i.e., when the status Phase becomes Succeeded) and a lot of changes in the Instance do not need controller actions (e.g., those affecting the status) a [Predicate](https://sdk.operatorframework.io/docs/building-operators/golang/references/event-filtering/) has been used. That function acts before the reconcile, working as a filter and letting the reconcile function be called only in the cases explained before.

Focusing now on the operator workflow, once the Instance is deployed, the controller starts creating a DataVolume, which triggers the CDI controller that generates two resources: the PVC and the importer pod.
The PVC represents a request for a PersistentVolume (PV). In other words thanks to the PVC a persistent disk is created and reserved for the VM.

The aim of the importer pod is to extract an image (in this case from a docker registry where it is saved) and load it inside the PVC. This process, depending on the size of the image, can take some minutes. Once the import is completed, the Phase of the DataVolume becomes Succeeded and the Instance Operator wakes up so that all the other resources are created.

N.B. The process of creating a persistent VirtualMachine can take, as said, a bit more time with the respect to a normal one (5-10 mins). However when you restart the VM you will not have to wait such time.

### Attachable storage

The Instance Operator can mount two types of AttachableVolumes to the running instance, that are the user's personal storage (aka `MyDrive`) and `SharedVolume`s. 

The Instance Operator mounts or not the user's personal storage inside an Environment, based on the `MountMyDriveVolume` flag inside each Environment that can be found in an Instance Resource.

The Instance Operator, also, mounts all SharedVolumes mentioned inside an Environment, based on the `SharedVolumeMounts` array inside each Environment that can be found in an Instance Resource.

This operation is performed both for Containers and VirtualMachines. 
In both cases, for SharedVolumes, the Instance Operator creates a PVC (known as "mirror PVC") in the tenant's namespace, that will be used to refer to the original PVC without moving it from the workspace namespace (as `Pod`s cannot refer to PVC across namespaces).

But more specifically:
- for Containers, the mirror PVCs are directly mounted on the `Pod` as `VolumeMount`.
- for Virtual Machines, the mirror PVCs are attached to the `Pod`: then, to use them in the VM, cloud-init is used to add the mount point to the VM's `/etc/fstab` file and the machine tries to mount it using the virtio Filesystem.

### Instance Activity Tracking

To provide a consistent and up-to-date view of instance utilization, the Instance Operator performs a periodic, lightweight check on all running instances.
This feature queries Prometheus to retrieve the latest usage metrics (evaluating traffic from Nginx, WebSSH, and direct SSH connections) and updates the `crownlabs.polito.it/last-activity` annotation on the Instance resource accordingly. 

Key aspects of this feature include:
- **Universal tracking:** The activity of all instances is monitored, regardless of whether inactivity or cleanup policies are configured in their respective templates.
- **Randomized reconciliation (Jitter):** To prevent "thundering herd" effects on Prometheus when a large number of instances are running, the operator schedules the next activity check at a randomized interval defined by the `minLastActivityRequeueTime` and `maxLastActivityRequeueTime` Helm parameters.
- **Non-blocking behavior:** If Prometheus is unreachable or queries fail, the operator silently skips the activity update without disrupting the core reconciliation flow of the instance.

This mechanism acts as a reliable source of truth for the instance's last activity, which can then be safely consumed by the Instance Automation Operator (or other external tools) for lifecycle management.

### Build from source

The Instance Operator requires Golang 1.16 and `make`. To build the operator:

```bash
go build ./cmd/instance-operator/main.go
```

### Instance Automation Operator

The **Instance Automation Controller** (`instautoctrl` package) is responsible for all the automation tasks with regard to Instances, focusing on four main actions:

- instance inactivity
- instance expiration
- instance termination
- instance submission

The first two actions ensure that unused or expired resources are efficiently managed, improving resource utilization and reducing unnecessary costs, while still providing tenants with proper notifications as well as flexibility to the administrator through configuration options and annotations.

The last two actions are instead related to exam automation, allowing to automatically terminate Instances and submit exam files.

You can find the full documentation [here](/operators/pkg/instautoctrl/README.md).

#### Instance Inactive Termination controller

This controller periodically checks running Instances to determine if they are still in use or can be terminated because of inactivity.
Each **Template** resource associated with an Instance defines inactivity policy fields under the `cleanup` block; in particular `cleanup.stopAfterInactivity` represents the period of inactivity after which the Instance is considered unused.
If omitted, `cleanup.stopAfterInactivity` defaults to `never`, meaning that Instances created from that template will be ignored by this controller.

To evaluate whether an Instance is active, the controller relies on **Prometheus** metrics.
It verifies whether the tenant has accessed the Instance recently, either through the frontend (by analyzing HTTPRoute or Ingress traffic metrics) or via SSH (using a specific SSH bastion tracker metric).
If activity is detected, the controller postpones the check.
If no activity is recorded for a time longer than `cleanup.stopAfterInactivity`, the process of inactivity handling begins:
- **If email notifications are enabled** (`enableInactivityNotifications` is set to `true`), the controller sends warning email notifications to tenants, warning them that the Instance will be paused (if persistent) or deleted (if not persistent) if they do not access it. The number of notifications sent is defined by the `inactiveTerminationMaxNumberOfAlerts` parameter in the Helm chart. Once this limit is reached, the controller takes action: **persistent Instances are paused**, while **non-persistent Instances are deleted**, followed by a final notification email.
- **If email notifications are disabled** (`enableInactivityNotifications` is set to `false`), the controller immediately takes action (i.e., **pauses persistent Instances** or **deletes non-persistent Instances**) when the inactivity threshold is exceeded, without sending any warning or confirmation emails.

Additionally, for persistent Instances that are already paused/powered off, a destruction process is handled based on `cleanup.deleteAfterInactivity` (if it is set and different from `never`):
- **If email notifications are enabled**, warning notifications are sent to the tenant before the Instance is permanently **destroyed** (deleted) to free up resources.
- **If email notifications are disabled**, the Instance is immediately **destroyed** once the powered-off duration exceeds the `cleanup.deleteAfterInactivity` threshold, without sending warning emails.

Both the controller and the email notifications can be enabled or disabled through the Helm chart using the `enableInstanceInactiveTermination` and `enableInactivityNotifications` parameters.
In addition, the behavior can be customized using annotations. For example, the `crownlabs.polito.it/custom-number-alerts` annotation on a Template allows overriding the default number of notifications for a specific Instance type, while the `crownlabs.polito.it/instance-inactivity-ignore` annotation, set to `True` on a Namespace completely excludes its Instances from the inactivity termination logic.

#### Instance Expiration controller
While the Instance Inactive Termination Controller deletes Instances when these are not used for an extended period of time, this controller (_Instance Expiration Controller_) introduces an orthogonal feature, i.e., the capability to delete an Instance when its maximum lifespan has expired, no matter if the instance has been used or not.
Each Template defines `cleanup.deleteAfterCreation` which specifies how long an Instance can exist before it must be removed. When an Instance reaches this limit, the controller automatically deletes it.
Analogously to the Instance Inactive Termination Controller, omitting `cleanup.deleteAfterCreation` means it defaults to `never`, meaning that Instances created from that template will be ignored by this controller.
As with inactivity termination, this feature can be managed through Helm chart parameters: `enableInstanceExpiration` controls whether the controller is active, while `enableExpirationNotifications` enables or disables email alerts to inform tenants before deletion.
This feature can be used when we know already that an Instance will not be needed after a given period; a possible example is the instance used to carry out an exam, which can be safely deleted when the exam has finished.
The `crownlabs.polito.it/expiration-ignore` annotation, when set to `True`, allows to ignore all Instances in a Namespace, preventing them from being deleted due to expiration.

### Instance services public exposure
The "Instance services public exposure" feature allows services running inside an Instance (for example, a web server in a VM) to be reachable from outside the cluster. Public exposure is implemented by creating a Kubernetes Service of type LoadBalancer and mapping public ports on the LoadBalancer IP 1:1 to the target ports inside the VM. MetalLB (or another LoadBalancer controller) is responsible for advertising and assigning the LoadBalancer IP to the Service.

Below you will find a concise description of the reconcile flow, the assignment logic, the main implementation files for developers, and the Helm values that control behavior.

#### Reconcile flow
- A user updates the Instance CR (for example using `kubectl apply -f instance-spec.yaml`) or issues the request through the frontend UI.
- The Instance controller reconciles the Instance and invokes the public-exposure enforcement (see `pkg/instctrl/publicexposure.go`). When `spec.publicExposure` is present and valid, the controller creates or updates a `Service` of type `LoadBalancer` to expose the requested port mappings.
- The public IP and ports are allocated according to controller rules and constraints: the IP is picked from a configured pool (Helm), while target and external ports come from the `spec.publicExposure` request.
- Once the LoadBalancer Service is created/updated, the operator sets `status.publicExposure` on the Instance and creates or removes the corresponding `NetworkPolicy` to allow traffic to the instance (`pkg/instctrl/networkpolicy.go`).
- The controller watches the LoadBalancer Service, hence the external IP is reported in `status.publicExposure` as soon as the LoadBalancer controller assigns it.

#### Developer reference (implementation and useful links)
- `pkg/instctrl/publicexposure.go` — entrypoint for the feature. Contains `EnforcePublicExposure`, `enforcePublicExposurePresence` and `enforcePublicExposureAbsence`, which orchestrate Service creation/update/deletion and Instance status updates.
- `pkg/instctrl/ip_manager.go` — IP/port allocation logic. Key functions: `BuildPrioritizedIPPool`, `FindBestIPAndAssignPorts`, `UpdateUsedPortsByIP`, `tryAssignPorts`, `splitPorts`.
- `pkg/instctrl/networkpolicy.go` — creates/removes the `NetworkPolicy` associated to an active public exposure.
- `pkg/utils/ip.go` — helpers for parsing IP pools (CIDR, ranges, single IPs) via `ParseIPPool`. Utilities currently target IPv4.
- `pkg/forge/loadbalancers.go` — helpers that build metadata, names, labels and annotations for LoadBalancer Services; labels used to filter relevant Services are defined here and some values are configurable via Helm.

#### References
- CRD fields( [Instance](deploy/crds/crownlabs.polito.it_instances.yaml) and [Template](deploy/crds/crownlabs.polito.it_templates.yaml)): `Instance.spec.publicExposure` and `Instance.status.publicExposure`; `Template.spec.allowPublicExposure` enables the feature per-template.
- [Helm values](deploy/instance-operator/values.yaml) : see `configurations.publicExposure` below.
- [Deployment template](deploy/instance-operator/templates/deployment.yaml) : the flag `--public-exposure-loadbalancer-ips-key=...` passes the annotation key.

#### Assignment logic (high level)
1) IP pool
  The pool of available public IPs is configured via Helm and passed to the operator in `PublicExposureOpts.IPPool`. Pool entries may be CIDRs, ranges or single IPs; parsing is performed by `operators/pkg/utils/ip.go::ParseIPPool`.

2) Existing services and used ports
  Before allocating IPs/ports, the operator scans existing LoadBalancer Services (filtered using the labels from `forge.LoadBalancerServiceLabels()`) to build a `usedPortsByIP` map that records which ports are already occupied on each IP. This is implemented in `operators/pkg/instctrl/ip_manager.go::UpdateUsedPortsByIP`.

3) Prioritization and preferences
  `BuildPrioritizedIPPool` sorts IPs to favour reuse (reducing fragmentation). If the Instance already had a preferred IP (e.g. during updates), that IP is moved to the front by `reorderIPPoolWithPreferredIP`.

4) Port assignment
  `FindBestIPAndAssignPorts` iterates the prioritized IP list, trying to allocate the requested ports (explicit or automatic). `tryAssignPorts` checks availability and builds the list of assigned ports.

5) Service creation/configuration
  When a compatible IP/port set is found, the operator creates or updates the `LoadBalancer` Service via `controllerutil.CreateOrUpdate` (see `enforcePublicExposurePresence`). The chosen IP is written using the configured annotation key (for example `metallb.universe.tf/loadBalancerIPs`) and `spec.ports` is set with the assigned mappings.

6) Status and network policy
  After the Service is ready, the operator updates `instance.Status.PublicExposure` with the `ExternalIP` and the assigned ports, and creates the needed `NetworkPolicy` to allow traffic to the Instance (`pkg/instctrl/networkpolicy.go`).

#### Helm
The public exposure configuration is in the instance-operator values chart under `configurations.publicExposure`. The defaults target Cilium LB-IPAM:
  ```yaml
  configurations:
    publicExposure:
      # IP pool used to assign public IPs to Services (single IPs, ranges or CIDRs)
      ipPool:
        - "130.192.77.93-130.192.77.95"
      # Common annotations applied to all LoadBalancers (format: key1=val1,key2=val2)
      commonAnnotations: "lbipam.cilium.io/sharing-key=crownlabs-pe,lbipam.cilium.io/sharing-cross-namespace=*"
      # Common labels applied to all LoadBalancers (format: key1=val1,key2=val2)
      commonLabels: "lb-ipam.cilium.io/pool=public"
      # Annotation key used to pre-assign IPs to LoadBalancers
      loadBalancerIPsKey: "lbipam.cilium.io/ips"
  ```

With Cilium LB-IPAM, a sharing key is scoped to a single namespace: Instances of different tenants requesting the same IP stay pending unless cross-namespace sharing is allowed on all the Services sharing it. Since the annotations are comma-separated, only the `*` value is supported. The pool must not include addresses of LoadBalancer Services that cannot be shared, such as the SSH bastion. The operator only considers the public exposure Services when looking for free IPs and ports, hence the bastion should be pinned to an address outside the pool (e.g., `lbipam.cilium.io/ips: "130.192.77.92"` in `bastion.serviceAnnotations`), otherwise Cilium may assign it one of the pool addresses.

With MetalLB (e.g., on a local kind cluster), the configuration becomes:
  ```yaml
  configurations:
    publicExposure:
      ipPool:
        - "172.18.0.240-172.18.0.249"
        - "172.18.0.250/30"
      commonAnnotations: "metallb.universe.tf/allow-shared-ip=pe"
      loadBalancerIPsKey: "metallb.universe.tf/loadBalancerIPs"
  ```

Common labels and annotations are enforced on every reconciliation, hence configuration changes are propagated also to the existing Services.

#### Validation and controls
- Requests are validated by `ValidatePublicExposureRequest` (checks for duplicates, ranges, protocols, etc.).
- If a request is invalid, `PublicExposure` status is set to `Error` and an explanatory message is recorded.

#### Notes and operational caveats
- Requirement: MetalLB (or another LoadBalancer controller that supports the used annotation mechanism) must be installed to make this feature work out-of-the-box.
- Port-request priority: the allocator prefers to satisfy explicitly requested ports before assigning automatic/random ports. In corner cases where a user requests a specific port on an Instance that previously had that port assigned automatically, the allocator may reassign the old automatic port to the new explicit request and select a different automatic port for the previous service.
- Enabling public exposure: the feature is available only for Instances that reference Templates with `spec.allowPublicExposure: true`.

#### Run-time configuration example
When a user configures a new public exposure for his VM/container, the controller automatically generates a set of YAML configurations in order to allow the system to work.
Below is a minimal example that follows the Instance CRD schema in `deploy/crds/crownlabs.polito.it_instances.yaml`.

##### Instance spec (CRD-compliant example)
```yaml
apiVersion: crownlabs.polito.it/v1alpha2
kind: Instance
metadata:
  name: example-instance
spec:
  ...
  publicExposure:
    ports:
      - name: web
        protocol: TCP
        targetPort: 80
        port: 0        # 0 => assign an external port automatically
      - name: ssh
        protocol: TCP
        targetPort: 22
        port: 2222     # explicit external port requested
```

##### Expected status after reconcile (CRD-compliant example)
```yaml
kind: Instance
metadata:
  name: example-instance
spec:
  ...
status:
  ...
  publicExposure:
    externalIP: 172.18.0.241
    phase: Ready
    message: "Public exposure assigned"
    ports:
      - name: web
        port: 41952
        protocol: TCP
        targetPort: 80
      - name: ssh
        port: 2222
        protocol: TCP
        targetPort: 22
```

The operator will also create or update the corresponding `Service` of type `LoadBalancer` (annotated with the selected IP) and a `NetworkPolicy` allowing traffic to the Instance. The operator always writes the `status.publicExposure.phase` and `status.publicExposure.message` to reflect the outcome of the request:

- On success or during normal processing the phase will be set to a provisioning/ready state (for example `Provisioning` while resources are being reconciled and `Ready` when fully available) and `message` will contain a short informative text.
- On failure (for example validation errors or IP/port allocation conflicts) the phase will be set to `Error` and `message` will contain a descriptive error explaining the reason and, when possible, hints to recover.


## SSH bastion

The SSH bastion is composed of two basic blocks:

1. `ssh-bastion`: a lightweight alpine-based container running `sshd`.
2. `ssh-controller`: an operator-like tool based on on [Kubebuilder 2.3](https://github.com/kubernetes-sigs/kubebuilder.git) to read and sync SSH keys which also tracks forwarded SSH connections, leveraging the netfilter/conntrack subsystem, and exposing them as metrics for Prometheus.

### Bastion SSH Tracker
The ssh tracker enables lightweight and non-intrusive monitoring of SSH activity from the bastion, complementing monitoring focused on GUI accesses coming from the ingress controller.
The idea is to track each time a new SSH session is established from a user to an instance (e.g., VM), in order to monitor whether the instance is currently being used by its owner, or it is a 'stale' instance which consumes resources for no reason.
This is done by tracking all the new TCP connections (through netfilter/conntrack) from the SSH bastion to any instance; when such a new connection is detected, the corresponding Prometheus metric is incremented.

An example of the metric exposed by the tracker is the following:
```
bastion_ssh_connections{container="bastion-operator", destination_ip="1.2.3.4", destination_port="22", endpoint="metrics", instance="10.244.1.195:8082", job="bastion-bastion-operator-metrics", namespace="default", pod="bastion-bastion-operator-67b688c479-dlx49", service="bastion-bastion-operator-metrics"}
```
with its corresponding counter value, which is incremented each time a new SSH connection is established to the instance with IP `1.2.3.4`.

The Bastion SSH Tracker captures raw Ethernet frames using Linux's `AF_PACKET` interface in `TPACKET_V3` mode, a memory-mapped ring buffer mechanism that allows efficient, low-overhead packet capture in user space without interfering with in-kernel networking.

The tracker:
* Attaches to a specific network interface (via `--ssh-tracker-interface`)
* Applies a BPF filter that matches outbound TCP SYN packets on a configurable destination port (via `--ssh-tracker-port`)
* Parses only IPv4 TCP packets with the SYN flag set to detect new SSH connections
* Exposes Prometheus metrics labeled by destination IP
* Leaves the original packets untouched, allowing them to pass through the kernel normally without drops or redirection

This tracker runs as a sidecar container within the `bastion` deployment, which is needed to share the same network namespace and see the SSH traffic directly.
The container requires more privileges to open raw sockets and apply BPF filters, but it avoids full privilege escalation. It needs in fact to run as root inside the container to access the `AF_PACKET` interface, but it drops all other capabilities apart from the required `NET_RAW` and `NET_ADMIN`.

#### SSH Key generation

In order to deploy the SSH bastion, it is necessary to generate in advance the keys that will be used by the ssh daemon.
These keys are automatically generated by an helm hook in case not already present.
Nonetheless, for reference purposes, the following is the manual procedure achieving the same goal:

1. Generate the host keys needed to run sshd using:

```bash
# Generate the keys in this folder (they will be ignored by git) or in a folder outside the project
ssh-keygen -f ssh_host_key_ecdsa -N "" -t ecdsa -C ""
ssh-keygen -f ssh_host_key_ed25519 -N "" -t ed25519 -C ""
ssh-keygen -f ssh_host_key_rsa -N "" -t rsa -C ""
```

2. Create the secret holding the keys:

```bash
kubectl create secret generic <secret-name> \
  --namespace: <namespace>
  --from-file=./ssh_host_key_ecdsa \
  --from-file=./ssh_host_key_ed25519 \
  --from-file=./ssh_host_key_rsa
```

## Operator

The tenant operator manages users inside the Crownlabs cluster, its workflow is based upon 2 CRDs:

- `Tenant`: represents a CrownLabs user (i.e. a student or a professor), describing the basic contact information and the Workspaces he is granted access to.
- `Workspace`: represents the collection of related `Templates` (e.g. those belonging to the same course)

### Main actions performed by the operator

The operator executes some actions to setup cluster and external resources to allow users to operate properly.

- To maintain consistency inside and outside the cluster, actions are executed
  - after every update on the `Tenant` or `Workspace` resource
  - after every update on the cluster resources managed by the operator itself.
  - periodically, (i.e. in a range between 1 and 2 hours since the last update)
- When performing the actions, the operator utilizes a `fail-fast:false` strategy. Hence, if an action fails (e.g. due to Keycloak being temporarily offline), the operator does not stop and tries to execute all the other independent actions.
- PVCs for the users personal storage are all created in the same namespace, specified by the `--mydrive-pvcs-namespace` parameter of the operator, and different from the namespace of the user.
This prevents the loss of the user data after the deletion of the user account, which removes also the namespace of the user itself and all the resources therein.
- The PVCs for the users personal storage have a size specified via the `--mydrive-pvcs-size` parameter, with default value `1Gi`.

The actions performed by the operator are the following:

- `Tenant` ([details](pkg/controller/tenant/))
  - update the tenant resource with labels for firstName and lastName
  - create or update some cluster resources:
    - namespace: to host all cluster resources related to the tenant. The Tenant Operator reconciles namespace labels combining two parts:
      - **Static Labels**: Common labels loaded once at operator startup.
      - **Dynamic Labels**: Labels evaluated dynamically during the reconciliation loop for each specific tenant resource.
    - resourceQuota; to limit resources used by the tenant
    - roleBindings: to allow user to manage own instances
    - clusterRole: to allow user to watch own resource
    - clusterRoleBinding: to bind the above cluster role
    - networkPolicies:
      - one to allow to send/receive traffic to own instances
      - one to deny send/receive traffic to instances of other users
    - persistentVolumeClaim: for the user's personal storage, the persistentVolume is dynamically provisioned by Rook-NFS
    - secret: to store the parameters to connect to the user's personal storage via NFS
      - serverName: the DNS name of the service for the NFS server
      - path: the pseudo-path to the user's folder
  - check if the tenant subscribed to non-existing workspaces, in case some are found add to the tenant status
  - append a label for each subscribed workspace that exists
  - create or update the corresponding user in keycloak and assign him/her a role for each subscribed workspace
  - send an email to the tenant when it is added to or removed from a workspace ([details](#workspace-notifications))
  - delete all managed resources upon tenant deletion
- `Workspace` ([details](pkg/controller/workspace/))
  - create or update some cluster resources
    - namespace: to host all other cluster resources related to the workspace
    - clusterRoleBinding: to allow managers of the workspace to interact with all instances inside the workspace
    - roleBindings
      - one to allow users inside the workspace to view the available templates
      - one to allow managers of the workspace to edit templates of the workspace
  - create the corresponding keycloak roles to allow tenant to consume them
  - delete all managed resources upon workspace deletion
  - upon deletion, unsubscribe all tenants which previously subscribed to the workspace
- `Instance` ([details](pkg/controller/instance/))
  - ensures that the tenant has enough resources for the instance in the workspace, using a webhook

### Keycloak integration
The operator integrates with Keycloak to manage the users and roles of the CrownLabs platform.
In order to connect to Keycloak, a dedicated Keycloak client is required, which can be created using the Keycloak admin console, and some authorization needs to be granted to the client.
More information are available in the [dedicated page](./Keycloak.md).

### Instance quota validation
The operator guarantees that a tenant does not use more resources than those made available by a workspace.

Since all instances created by a tenant are placed in the same namespace regardless of the (CrownLabs) workspace they belong to, the `ResourceQuota` parameter created by the tenant operator represents only a _last resort_ global security barrier.
The operator creates a validation webhook that is triggered when an instance is created or resumed (after been paused), hence updating the amount of used resources, and ensuring that those do not exceed the resource quota.

Each user can therefore leverage the resources granted by the workspace his pods belongs to.
In other words, a user can consume a quota Q1 for all the pods belonging to workspace W1, a quota Q2 for all the pods belonging to workspace W2, and more.
Furthermore, a further quota (e.g., QP) is specified for the pods belonging to his Personal Workspace.

To increase the resources available to a Tenant in their personal workspace, you must modify the `personalWorkspace` field in the Tenant CR.

### Workspace notifications
With `--enable-workspace-notifications`, the operator emails a tenant when it becomes a `user` or `manager` of a workspace, and when it is removed from it, using the `tenant_workspace_added_notification.yaml` and `tenant_workspace_removed_notification.yaml` [crownmail](pkg/utils/mail/README.md) templates.
Candidates are not notified until their request is approved (nor if it is rejected), and base workspaces (`--base-workspaces`) are never notified.
Tenants are notified only once they have verified their email address in Keycloak (whatever `--wait-user-verification`), and then about all their current workspaces. Keycloak does not tell the operator about the verification: it is noticed at the next reconcile of the tenant, usually triggered by its first login to the frontend (which sets `spec.lastLogin`), otherwise by the periodic requeue (`--reschedule-min`/`--reschedule-max`, 1 to 7 days by default). Without Keycloak, tenants are notified anyway.
Deleting a workspace removes all its tenants, so each of them receives a removal email.

Each workspace the tenant has been notified about has its own annotation on the Tenant, `notified-workspace.crownlabs.polito.it/<workspace>`, whose value is the time the addition was recorded (RFC 3339, e.g., `2026-11-18T10:30:00Z`):

- The annotation is created once the email about joining the workspace has been sent, and deleted once the email about leaving it has been sent, so being added again sends a new email (and records a new time).
- A failed email leaves the annotation of that workspace unchanged, so it is retried at the next reconcile, without affecting the tenant readiness.
- An annotation for a workspace the tenant is not part of is treated as a removal: it is deleted, and a removal email is sent. To mark a workspace as already notified (e.g., in a bulk import), set its annotation in the same request that adds the tenant to the workspace, or keep notification disabled for the first reconciliation run (in order to update annotations).
- The annotations are kept up to date in the same way even when notifications are disabled, so enabling them never sends emails for earlier changes.
  In that case, the value is prefixed by `dry-run:` (e.g., `dry-run:2026-11-18T10:30:00Z`), to tell that no email was sent, and the timestamp is when the operator detected the addition (shortly after the tenant was added, as the change triggers a reconcile).
- Any workspace without an annotation is notified, including those of the tenants created before this feature. To avoid emailing all of them, **deploy the first version with notifications disabled**, so that the operator records their current workspaces without sending any email, and enable notifications afterwards.

### Usage

```
go run cmd/operator/main.go\
      --target-label=crownlabs.polito.it/operator-selector=local\
      --keycloak-url=$(KEYCLOAK_URL)\
      --keycloak-realm=$(KEYCLOAK_REALM)\
      --keycloak-client-id=$(KEYCLOAK_CLIENT_ID)\
      --keycloak-client-secret=$(KEYCLOAK_CLIENT_SECRET)\
      --keycloak-roles-client-id=$(KEYCLOAK_TARGET_CLIENT)\
      --enable-webhooks=false
      --mydrive-pvcs-size=MYDRIVE_PVCS_SIZE\
      --mydrive-pvcs-storage-class-name=MYDRIVE_PVCS_STORAGE_CLASS\
      --mydrive-pvcs-namespace=MYDRIVE_PVCS_NAMESPACE


Arguments:
  --target-label
                The key=value pair label that needs to be in the resource to be reconciled. A single pair in the format key=value
  --tenant-namespace-common-labels
                Comma-separated key=value list defining common static labels to stamp on tenant namespaces
  --keycloak-url
                The URL of the keycloak server
  --keycloak-realm
                The realm where to login the keycloak acting account
  --keycloak-client-id
                The client ID for authentication with keycloak
  --keycloak-client-secret
                The client secret for authentication with keycloak
  --keycloak-roles-client-id
                The target client for keycloak users and roles
  --enable-tenant
                Enable the tenant controller
  --enable-workspace
                Enable the workspace controller
  --enable-instance
                Enable the instance controller
  --enable-webhooks
                Enable webhook endpoints in the operator
  --enable-workspace-notifications
                Send an email to tenants when they are added to or removed from a workspace
  --mail-config-dir
                The directory containing the SMTP configuration (smtp-config.yaml)
  --mail-template-dir
                The directory containing the email templates
  --mydrive-pvcs-size
                The dimension of the user's personal space
  --mydrive-pvcs-storage-class-name
                The name for the user's storage class
  --mydrive-pvcs-namespace
                The namespace where the PVCs are created
  --mydrive-pvcs-namespace
                The namespace where the PVCs are created
```

For local development (e.g. using [KinD](https://kind.sigs.k8s.io/)), the operator can be easily started using `make`, after having set the proper environment variables regarding the different configurations:

```make
make run-operator
```

### CRD definitions

For a deeper definition go to

- `Tenant` [GoLang code version](./api/v1alpha2/tenant_types.go)
- `Tenant` [YAML version](./deploy/crds/crownlabs.polito.it_tenants.yaml)
- `Workspace` [GoLang code version](./api/v1alpha1/workspace_types.go)
- `Workspace` [YAML version](./deploy/crds/crownlabs.polito.it_workspaces.yaml)
- `CrownJob` [GoLang code version](./api/v1alpha2/crownjob_types.go)
- `CrownJob` [YAML version](./deploy/crds/crownlabs.polito.it_crownjobs.yaml)

### Job API

The job API lets a user run a batch job from one of their Instances ("Run job"): the job copies the environment of the Instance, runs once, and ends. It consists of optional fields in Workspace and Template, and of the namespaced `CrownJob` resource (`crownlabs.polito.it/v1alpha2`), one object per run. The controllers that run the jobs are described in [CrownLabs CrownJob controllers](#crownlabs-crownjob-controllers).

A Workspace runs jobs only if it has `jobOptions`:
- `priority`, from 0 to 10000 (default 100), the priority of all the jobs of the Workspace: when jobs of several Workspaces wait for the same shared resources, the job with the higher value is admitted first. The operator creates one Kueue `WorkloadPriorityClass` per Workspace, named `workspace-<name of the Workspace>`, with this value: it orders the jobs in the queues of Kueue, and does not change the priority of their pods.
- `queueLimits`, required: the limits of the job queue, named like the requests and limits of a container:
  - `limits`, required, with at least one resource: the most that all the jobs of the Workspace may use at the same time;
  - `requests`: the resources reserved for the jobs of the Workspace; the operator checks that requests do not exceed limits, and that they list cpu and memory when the job queues share them (see [The shared job capacity](#the-shared-job-capacity));
  - `jobLimits`: the most that one job may run (`maxRunTime`) and ask for (`resources`);
  - `perUser`: the limits of each member.
- `overrideWindows`: each window changes some limits during given hours of given days. Every field set in `overrides` (`limits`, `requests`, `jobLimits`, `perUser`) replaces the default of `queueLimits` as a whole, without merging the content, and the omitted fields keep the default. `limits` is required only in `queueLimits`, not in `overrides`.

The days and times of a window are in UTC, so a window does not follow daylight saving time (e.g., 20:00 in Rome is 19:00 UTC in winter and 18:00 UTC in summer). A window covers `[start, end)` within one day: `start` is included, `end` is excluded, and `end` may be `"24:00"`. A window cannot cross midnight (UTC), so a night needs two windows (`"20:00"`-`"24:00"` and `"00:00"`-`"06:00"`); quote the times in YAML. Durations are a positive number of at most four digits followed by `m`, `h` or `d` (e.g., `30m`, `6h`, `2d`), the format read by `utils.ParseDurationWithDays` (shared with instance-automation); `never` is not allowed.

```yaml
apiVersion: crownlabs.polito.it/v1alpha1
kind: Workspace
metadata:
  name: ml
spec:
  prettyName: Machine Learning
  quota:
    cpu: 16
    memory: "32Gi"
    instances: 4
  jobOptions:
    priority: 100
    queueLimits:
      limits:
        cpu: "16"
        memory: "64Gi"
        nvidia.com/gpu: "2"
      jobLimits:
        maxRunTime: 6h
        resources:
          cpu: "8"
          memory: "32Gi"
          nvidia.com/gpu: "1"
      perUser:
        resources:
          nvidia.com/gpu: "1"
        maxActiveJobs: 2
    overrideWindows:
      - days: [Mon, Tue, Wed, Thu, Fri]
        start: "19:00"
        end: "24:00"
        overrides:
          limits:
            cpu: "32"
            memory: "128Gi"
            nvidia.com/gpu: "4"
```

The operator reports the state of the job queue of a Workspace in `status.conditions`, as the condition of type `QueueReady`, also shown in the `Queue Ready` column of `kubectl get workspaces`: `True` if the job queue exists and its requests fit in the job capacity; `False`, with a reason and a message, if it could not be created or grown (e.g., the requests of all the queues would exceed the job capacity). In that case the Workspace itself is still created. How the operator applies `queueLimits` and `overrideWindows` is described in [Queue policies](#queue-policies).

`maxRunTime` and `resources` have one type, `JobLimits`: the `jobLimits` of a `queueLimits` in a Workspace, and inline in the `job` section of a Template, with the same validation in both. A `maxRunTime` is counted from the start of the pod of the job, so its set-up (mounting the disk, downloading the image) is included. In a Template they are the time limit and the resources of its jobs: the operator applies the smaller of its `maxRunTime` and that of the Workspace; a resource listed in `resources` (e.g., `cpu`, `memory`, `nvidia.com/gpu`) replaces the value of the Instance for the job, with requests equal to limits, the resources not listed keep the values of the Instance, and a quantity of 0 of an extended resource (e.g., `nvidia.com/gpu: 0`) means that the job does not ask for it, even if the Instance does.

A Template enables "Run job" through a `job` section. The environment it names must be persistent and of type `Container` or `Standalone`. A job changes only the arguments of its container, never the entrypoint of the image: `args` and `editable` (default `false`) decide them.

| `editable` | the args used | absent | a list, even empty |
|---|---|---|---|
| `false` | the `args` of the Template only | the args of the container | copied as they are |
| `true` | the `args` of the CrownJob only | the args of the container | copied as they are |

- **The args of the container** are the `startupArgs` of the environment, or else the CMD of the image.
- **A list replaces them as it is.** An empty list sets no args, and Kubernetes then uses the CMD of the image.
- **With `editable: true`, the operator never reads the `args` of the Template.** They are only the default that the dashboard shows and lets the user restore.
- **A CrownJob may set `args`**, the empty list included, only if the `job` section of its Template is `editable`; the operator checks this.

The image must be prepared to run its args in a job, and it can detect a job through the environment variable `CROWNLABS_JOB=true`.

```yaml
apiVersion: crownlabs.polito.it/v1alpha2
kind: Template
metadata:
  name: pytorch-gpu
  namespace: workspace-ml
spec:
  prettyName: PyTorch (GPU)
  description: JupyterLab with PyTorch
  workspace.crownlabs.polito.it/WorkspaceRef:
    name: ml
  environmentList:
    - name: jupyter-env
      environmentType: Standalone
      image: harbor.crownlabs.polito.it/crownlabs-standalone/jupyterlab:1.0.0
      persistent: true
      resources:
        cpu: 4
        memory: 8G
        disk: 20G
        reservedCPUPercentage: 50
  job:
    environmentName: jupyter-env
    args: ["python", "train.py"]
    resources:
      nvidia.com/gpu: 1
    maxRunTime: 4h
```

A CrownJob is created in the namespace of its Instance, whose name is in `spec.instance`. `spec.prettyName` is an optional free text for the user. The dashboard names each CrownJob through `metadata.generateName: <name of the Instance>-`, so the API server appends a random suffix (e.g., `pytorch-gpu-x7k2p-4mz9q`); with kubectl, such an object needs `kubectl create`, since `kubectl apply` requires a name. `spec.args` are the args of the run:

| `spec.args` | the args of the container of the job |
|---|---|
| absent | unchanged: the `startupArgs` of the environment, or else the CMD of the image |
| `[]` | none, so Kubernetes uses the CMD of the image |
| a list | that list, as it is |

`spec.args` may be set, `[]` included, only if the `job` section of the Template is `editable`; the operator checks this. Like that of InstanceSnapshot, its `spec` is immutable: to change a run, delete it and create a new one. `spec.maxRunTime`, like the `maxRunTime` of a Template, is counted from the start of the pod of the job, so its set-up is included. The operator reports the progress of the run in `status` (`phase`, `reason`, `message`, `queuePosition`, `deadline` and `runFolder`); `deadline` is the start of the pod of the job plus its maximum run time. `runFolder` is set when the Job of the run exists, and written again by every reconcile that finds it: a job refused before its Job is created has none.

```yaml
apiVersion: crownlabs.polito.it/v1alpha2
kind: CrownJob
metadata:
  generateName: pytorch-gpu-x7k2p-
  namespace: tenant-mario
spec:
  instance: pytorch-gpu-x7k2p
  prettyName: Training, 3 epochs
  maxRunTime: 1h
```

## CrownLabs InstanceSnapshot Controller

The InstanceSnapshot controller creates a reusable copy of a VM disk through a CDI `DataVolume` clone. It runs in the main `operator` process and watches namespaced `InstanceSnapshot` resources (`crownlabs.polito.it/v1alpha2`) and their owned DataVolumes. The resulting DataVolume and PVC have the same name and namespace as the snapshot.

The implementation is in [instsnapctrl/controller.go](pkg/instsnapctrl/controller.go), with admission checks in the [snapshot webhook](pkg/controller/instancesnapshot/webhook/validator.go) and [instance webhook](pkg/controller/instance/webhook/validator.go).

### Snapshot API

Create the resource in the destination namespace, referencing the source Instance and its environment explicitly:

```yaml
apiVersion: crownlabs.polito.it/v1alpha2
kind: InstanceSnapshot
metadata:
  name: ubuntu-lab-snapshot
  namespace: crownlabs-public-snapshots
  labels:
    crownlabs.polito.it/tenant: mario
spec:
  instanceRef:
    name: ubuntu-lab
    namespace: tenant-mario
  environment: desktop
  imageName: ubuntu-lab
  description: Base disk for the laboratory
```

For ordinary users, `crownlabs.polito.it/tenant` must be present and equal the authenticated username. Ownership is recorded in this label, replacing the former `spec.tenantRef` field. The source namespace is required by the webhook and has no default. `imageName` and `description` are optional; they become annotations on the DataVolume and do not determine its name.

The entire `spec`, including the descriptive fields, is immutable after creation. The CRD enforces spec immutability, and the validating webhook also prevents changes to the tenant label. These update restrictions apply even to users in the bypass groups. See the [API types](api/v1alpha2/instancesnapshot_types.go) and [CRD schema](deploy/crds/crownlabs.polito.it_instancesnapshots.yaml).

### Reconciliation and artifacts

The source must have an existing disk PVC and a Template with exactly one environment. Use that environment's name in `spec.environment`. Stop the Instance and wait for its VirtualMachineInstance to disappear before taking the snapshot.

1. The controller adds `instancesnapshot.crownlabs.polito.it/finalizer` using a metadata patch, preserving the immutable spec, and initializes an empty phase to `Pending`.
2. It resolves the source Instance and Template, then checks `Instance.spec.running` and the presence of the source VirtualMachineInstance. A running Instance or a remaining VMI causes reconciliation to retry; these checks happen in the controller, not at snapshot admission.
3. It creates a DataVolume in the snapshot's namespace with `spec.source.pvc` pointing to the source disk. The clone copies the source PVC's storage request, storage class, access modes and volume mode. CDI performs the clone, including cross-namespace data movement when needed.
4. While the DataVolume is non-terminal, the snapshot becomes `Processing`. On CDI `Succeeded`, the controller labels the artifact PVC `crownlabs.polito.it/snapshot-artifact=true` and marks the snapshot `Completed`. On CDI `Failed`, it marks the snapshot `Failed`.

An existing DataVolume at the destination must already be controlled by this snapshot; otherwise the snapshot fails with `ArtifactNotOwned`. Completed and failed snapshots are terminal and are not retried automatically. A new attempt requires a new InstanceSnapshot resource.

Successful status includes the artifact reference and storage size:

```yaml
status:
  phase: Completed
  artifact:
    dataVolumeRef:
      name: ubuntu-lab-snapshot
      namespace: crownlabs-public-snapshots
    volumeSize: 20Gi
```

`volumeSize` is a Kubernetes quantity copied from the DataVolume PVC storage request. It describes the provisioned disk request, not a compressed image size. The DataVolume also carries the `crownlabs.polito.it/image-name`, `crownlabs.polito.it/snapshot-description` and `crownlabs.polito.it/snapshot-tenant` annotations when the corresponding values are available.

On deletion, the finalizer requests deletion of the referenced DataVolume only if it is controlled by that snapshot, then removes itself. An absent artifact is accepted; an unowned DataVolume is left untouched. CDI/Kubernetes handle the dependent PVC cleanup. A failed clone is retained until the snapshot is deleted so it can be inspected.

### Access control

Kubernetes RBAC controls creation in the destination namespace. The snapshot webhook additionally validates the tenant label, permission to publish into the public namespace, and permission to read the source namespace. Ordinary tenants can read sources in:

| Source namespace | Access |
| --- | --- |
| Their own tenant namespace | Allowed. |
| An enrolled workspace namespace | Allowed for users and managers; candidate or failing memberships are excluded. |
| The configured public snapshot namespace | Allowed. |
| Another tenant or an unrelated workspace | Denied. |

Workspace managers do not gain access to the private namespaces of their workspace's tenants. Namespace access is shared with LocalVM validation through `forge.TenantCanReadNamespace`.

Publishing to the public namespace also requires membership in `snapshotPublisherGroup`. The umbrella chart binds this group to `crownlabs-publish-instance-snapshots` through a namespaced RoleBinding; that role grants only `create`, not read, update or delete. The existing view and management roles provide their respective permissions through normal RBAC aggregation.

Membership in `snapshotWebhookBypassGroups` skips the snapshot webhook's creation checks for tenant ownership, source access and publisher membership. It does not grant Kubernetes RBAC permissions. An empty `snapshotPublisherGroup` prevents ordinary users from publishing publicly; bypass users still follow their RBAC permissions.

### Public snapshot namespace

The public snapshot catalog uses `crownlabs-public-snapshots` by default. The Go default is defined by `forge.DefaultPublicSnapshotNamespace` in [namespace.go](pkg/forge/namespace.go) and can be overridden with `--snapshot-public-namespace`.

For Helm deployments, set `configurations.snapshotPublicNamespace` in the operator chart, or `operator.configurations.snapshotPublicNamespace` in the umbrella chart. Both charts explicitly configure the same default in their values. This value is passed to the operator's snapshot and instance admission checks and determines the namespace of the public snapshot publisher RoleBinding.

Volumes in this namespace can be read by every tenant. Publishing remains controlled by `snapshotPublisherGroup` and `webhook.deployment.snapshotWebhookBypassGroups`; the namespace setting does not change those permissions.

### Configuration and deployment

The controller is enabled by `configurations.features.instanceSnapshot` in the operator chart, or `operator.configurations.features.instanceSnapshot` in the umbrella chart. Both charts and the binary default to enabling the controller. Admission checks require the webhook server and validating webhook configuration as well:

```yaml
# Umbrella chart values
operator:
  configurations:
    features:
      instanceSnapshot: true
      instance: true
      webhooks: true
    snapshotPublicNamespace: crownlabs-public-snapshots
    snapshotPublisherGroup: kubernetes:image-publisher
  webhook:
    enableValidating: true
    deployment:
      snapshotWebhookBypassGroups: system:masters,kubernetes:admin
```

The umbrella chart already enables these webhooks. The standalone operator chart defaults `features.webhooks` and `webhook.enableValidating` to `false`, so enable both when deploying it directly. The publisher RoleBinding and user-facing ClusterRoles are supplied by the umbrella chart.

| CLI flag | Binary default | Helm default |
| --- | --- | --- |
| `--enable-instancesnapshot` | `true` | `true` |
| `--snapshot-public-namespace` | `crownlabs-public-snapshots` | `crownlabs-public-snapshots` |
| `--snapshot-publisher-group` | Empty | `kubernetes:image-publisher` |
| `--snapshot-webhook-bypass-groups` | `system:masters` | `system:masters,kubernetes:admin` |

Install the updated InstanceSnapshot CRD before upgrading the operator, and ensure CDI and the storage backend support the required PVC cloning. Provision the destination namespace and label it to match `configurations.targetLabel`: the validating webhook configurations select namespaces using that label. The public namespace setting alone does not create or label the namespace. Clients using the former `spec.tenantRef` field must switch to the tenant label; restart qlkube after applying CRD changes if GraphQL clients consume the schema.

### Starting instances from a snapshot

Use a completed artifact as a Template environment with `environmentType: LocalVM` and `image: <artifact-namespace>/<artifact-name>`. For the example above, the image is `crownlabs-public-snapshots/ubuntu-lab-snapshot`. The instance controller creates a new DataVolume cloned from that PVC.

The instance webhook validates LocalVM sources on Instance creation and when changing a stopped Instance to running:

- The source reference must contain a namespace and PVC name, and the PVC must exist.
- The requesting tenant must be allowed to read the namespace. Outside the public catalog, the PVC must also carry `crownlabs.polito.it/snapshot-artifact=true`.
- The Template environment's `resources.disk` must be at least the larger of the source PVC's storage request and reported capacity. Missing or non-positive source sizes are rejected.

The bypass groups skip namespace and artifact-label authorization checks, but PVC existence and disk-size checks still apply, including for public images.

### Checking and troubleshooting snapshots

Inspect the snapshot, its events, and its DataVolume/PVC in the destination namespace:

```bash
kubectl get isnap -n crownlabs-public-snapshots
kubectl describe isnap ubuntu-lab-snapshot -n crownlabs-public-snapshots
kubectl get datavolume,pvc ubuntu-lab-snapshot -n crownlabs-public-snapshots
```

| Symptom or event | Meaning |
| --- | --- |
| `Pending` with running-Instance/VMI errors in operator logs | Stop the source VM and wait for its VMI to disappear. |
| `Processing` | Inspect the DataVolume's CDI status and events for clone progress or storage problems. |
| `SourceInstanceDeleted` / `TemplateNotFound` | The referenced Instance or its Template was not found; the snapshot is `Failed`. |
| `MultiEnvTemplateNotAllowed` | The Template has zero or multiple environments; the snapshot is `Failed`. |
| `ArtifactNotOwned` | The target or cleanup reference points to a DataVolume not owned by this snapshot. |
| `SnapshotFailed` / `SnapshotCompleted` | CDI reported failure, or the clone succeeded and the artifact PVC was labeled. |

`status.conditions` is part of the API but is not populated by the current controller; use `status.phase`, Kubernetes events and operator logs to diagnose progress.

## CrownLabs CrownJob controllers

The CrownJob controllers run each `CrownJob` (see the [Job API](#job-api)) as a batch Job queued by [Kueue](https://kueue.sigs.k8s.io/). They run in the main `operator` process, behind the flag `--enable-crownjob`. The Helm charts enable them where the cluster serves the Kueue API that they use (`features.crownJob: null`, the default), while the default of the flag itself is `false`:

- `crownjob` ([reconciler.go](pkg/controller/crownjob/reconciler.go)) checks a new CrownJob, creates its Job and keeps its `status` up to date;
- `crownjob-queue` ([queue.go](pkg/controller/crownjob/queue.go)) turns the `jobOptions` of each Workspace into the Kueue ClusterQueue `crownlabs-<workspace>` and the Kueue WorkloadPriorityClass `workspace-<workspace>` and, with a job capacity, keeps the root Kueue Cohort `crownlabs-jobs` that the ClusterQueues share (see [Queue policies](#queue-policies)); it reports them in the condition `QueueReady` of the Workspace;
- `crownjob-instance` ([instance.go](pkg/controller/crownjob/instance.go)) keeps an Instance while its jobs run.

The Job is forged in [crownjobs.go](pkg/forge/crownjobs.go), and the Kueue objects in [kueue.go](pkg/forge/kueue.go) with the Go types of Kueue (`sigs.k8s.io/kueue`, `apis/kueue/v1beta2`) and their apply configurations, so that a change of the Kueue API is checked by the compiler. The ClusterQueue, the root Cohort, the WorkloadPriorityClass, the LocalQueues and the ServiceAccount, Role and RoleBinding of the log helpers are written with server-side apply, with the field manager `crownlabs-crownjob`; the ResourceFlavor is created if missing.

### How a job runs

1. The controller checks the CrownJob: its Instance (named by `spec.instance` and read in the namespace of the CrownJob, not being deleted), the Template (with a `job` section), the Workspace (with `jobOptions`), the Tenant (a user or manager of the Workspace), the args, `maxRunTime` and the resources. A failed check is final: `Failed`/`CannotStart`.
2. It waits, without creating anything, while the Deployment or the disk of the instance does not exist yet (`InstanceNotReady`), or while the ClusterQueue of the Workspace, or the priority class of its jobs, does not exist (`QueueNotReady`). It also waits while the Job of a deleted CrownJob with the same name still exists (`NameInUse`), e.g. after a `kubectl delete` and a `kubectl apply` of the same file; any other Job with that name gives `CannotStart`. A change of the instance's Deployment wakes up its waiting jobs. Jobs run only on a ReadWriteMany disk: a disk without that access mode gives `CannotStart` ("Jobs need a disk that can be shared (ReadWriteMany), but the disk of the instance … is ReadWriteOnce.").
3. It adds the finalizer `crownlabs.polito.it/crownjobs` to the Instance, applies the LocalQueue `crownlabs-<workspace>` in the namespace and creates the Job, suspended. The Job copies the pod template of the Deployment of the instance: only the app container, with the chosen args (see below), after an init container that creates `runs/<name>` and the log helper, a native sidecar (see [Logs and retention](#logs-and-retention)). Each resource listed in the `job.resources` of the Template replaces the request and the limit of the instance, with the request equal to the limit; the resources not listed keep the values of the instance. Zero requests of extended resources (e.g., `nvidia.com/gpu: 0`, which the Template editor of the dashboard writes in an environment, or a Template lists in `job.resources` so that its jobs do not ask for it) are ignored: they are left out of the Job, and neither checked against the job queue nor mapped to a runtime class. Its pods carry an `activeDeadlineSeconds` equal to `maxRunTime` (the smaller of the values of the Template and of the Workspace, which the CrownJob can only lower), which the kubelet counts from the start of the pod: the time limit includes the job's set-up (mounting the disk, downloading the image). The Job names the LocalQueue and the WorkloadPriorityClass of its Workspace (see [Priority](#priority)).
4. Kueue admits the Job when the job queue of the Workspace has room, and the scheduler looks for a node for its pod. Kueue counts the jobs only: while the instances use what the job needs (e.g., the GPUs), the job waits for a free node (`WaitingForNode`) and keeps its quota. The Job has a deadline of its own, `maxRunTime` plus 10 minutes from its admission: a job that still has no node then ends `CannotStart` ("The job could not start: no node was free in time."). When the pod starts more than 5 minutes after the admission, the controller moves this deadline by as much, so that the job still has its whole `maxRunTime`.
5. The log helper, which starts before the app container, saves the log of the app container into `runs/<name>/log.txt`.
6. The job ends: it succeeds or fails, or it reaches its time limit. The pod ends once the log helper has saved the last lines.
7. The finished Job, with its pods, is deleted after `--crownjob-finished-job-ttl`. The CrownJob is kept, with its final status.

The args of a job are chosen as the `editable` table of the [Job API](#job-api) says; a CrownJob that sets `args` when its Template is not `editable` ends `CannotStart`: "The arguments of this job are fixed by its template: the job cannot set its own arguments.". The controller sets only `args`: the entrypoint and the working directory of the instance's container are kept. An image runs its args in a job only if its entrypoint does; it can detect a job through `CROWNLABS_JOB=true`.

The resources of a job are checked before its Job is created, and a failed check is final (`CannotStart`):

- In the `job.resources` of the Template, a negative quantity is refused, and so is 0 of a standard resource (a name without a `/`, e.g., `cpu`, `memory`). 0 of an extended resource means that the job does not ask for it.
- The `queueLimits.jobLimits.resources` of the Workspace are the most that one job may ask for. For each resource they list, neither the request of the pod of the job nor the limit of its container may exceed it, e.g. "The job asks for 16 of cpu, but one job of workspace ml may ask for at most 8.". A resource they do not list has the bound that `--crownjob-default-max-resources` gives it in every Workspace (e.g., `nvidia.com/gpu=1`, where a container cannot use more than one GPU), or none. A negative quantity there is refused too. This bound counts the student's containers only, without the log helper: a Template that asks for exactly the bound runs.
- Every resource the job requests must be covered by the job queue, within `limits`: otherwise the job could never start. This check counts the whole pod, the log helper included, as Kueue and the scheduler do: the requests of the sidecars are added to those of the app container.

These checks use the limits in force when the Job is created: the defaults of `queueLimits`, or those of the override window in force. A job that they do not allow, but the limits of a window do, waits for that window (`WaitingForWindow`); a job that no set of limits allows is `CannotStart`. Before the Job is created, the per-user limits are checked too (`UserLimitReached`). See [Queue policies](#queue-policies).

### Status

| `phase` | `reason` | meaning |
| --- | --- | --- |
| `Waiting` | `InQueue`, `QuotaReached` | In the queue; the queue uses all its resources. |
| `Waiting` | `GuaranteeInUse`, `CapacityReached`, `LargerThanFree` | With a job capacity: other Workspaces use the `requests` of this one (they borrowed them while it was idle; no job is stopped); nothing is free in the shared capacity; something is free, but less than the job needs (the message gives both). |
| `Waiting` | `InstanceNotReady`, `QueueNotReady`, `NameInUse` | The Job does not exist yet (step 2). |
| `Waiting` | `UserLimitReached` | The jobs of the member in the queue of the Workspace (waiting or running), plus this one, exceed the per-user limits in force (`perUser.resources`, `perUser.maxActiveJobs`), or an older job of the member is held: the job is held, without a Job, and joins the queue at the back when one of the member's jobs ends (the held jobs of a member go oldest first). A job above `perUser.resources` on its own is `CannotStart`. |
| `Waiting` | `WaitingForWindow` | The limits in force do not allow the job, but those of an override window do: the Job is created when the next such window starts (the message names it, in UTC), with the limits in force then. A job that no set of limits allows is `CannotStart`. |
| `Starting` | `Admitted` | Admitted, and the pod is not running yet; the message says when the image is being downloaded (a `Pulling` event of the kubelet with no later `Pulled`). |
| `Starting` | `WaitingForNode` | Admitted, but no node has room for its pod (step 4). What is missing is in the condition `PodScheduled` of the pod, written by the scheduler. |
| `Running` | `Running` | The pod runs; `deadline` is the start of its pod plus `maxRunTime` (the set-up is included). |
| `Succeeded` | `Completed` | The job succeeded. |
| `Failed` | `ExitCode`, `TimeLimit`, `CannotStart`, `Canceled`, `Error` | The job ended with a non-zero exit code; the time limit was reached; the job was refused, its pod was rejected or evicted, or no node was free for it in time; the Instance was deleted before the job started; any other failure. |

`message` is a sentence for the user, e.g. "Your job ended with exit code 3. The output is saved in runs/train-1/log.txt.". Each phase change is also an event of the CrownJob. A final status is written once, when the Job ends, and never changes: its message ends with a sentence about the log, read from the log helper of the pod that ran last: " The output is saved in runs/<name>/log.txt." if it ended with exit code 0, " The output is saved in runs/<name>/log.txt, but its last lines may be missing." if it was stopped before it ended, or else " The output could not be saved." (see [Logs and retention](#logs-and-retention)). `queuePosition` is the position of the Job in the ClusterQueue of its Workspace, from 1, while it waits in Kueue (see [Queue positions](#queue-positions)); `conditions` is not set yet.

The reason of a job waiting in Kueue is computed from the state of the job queues (see [Why a job waits](#why-a-job-waits)), not from the Kueue Workload of the job: Kueue gives one message for several causes, and no condition at all to identical waiting Workloads after the first, so identical waiting jobs read the same reason. A change of any job queue (its reservation included) updates the waiting jobs at once, and a waiting job is read again every 30 s. Events are recorded on phase changes only, so a change from `InQueue` to `QuotaReached` has no event.

### Priority

For each Workspace with `jobOptions`, `crownjob-queue` applies the Kueue WorkloadPriorityClass `workspace-<workspace>`, next to the ClusterQueue: its value is `jobOptions.priority` (100 if unset). The class is owned by the Workspace, and it is restored if it is changed or deleted by hand. It is deleted when `jobOptions` is removed, and by the garbage collector when the Workspace is deleted.

- Every Job names the class of its Workspace, so all the jobs of a Workspace have the same priority.
- A Job is never created before its class exists: meanwhile the CrownJob waits (`QueueNotReady`). Kueue would hold a Job that names a missing class without a Workload and without an event.
- Without a job capacity, each Workspace has its own ClusterQueue, with no cohort: the jobs of different Workspaces never wait for the same resources, so the priority has no effect. With a job capacity, the ClusterQueues share the pool of the root Cohort, and the priority orders the jobs of different Workspaces that wait for the same shared resources.
- There is no preemption: a running job is never stopped for a job with a higher priority.
- The class orders the jobs in the queues of Kueue only: the pods of the jobs keep their scheduling priority.

### The condition QueueReady

`crownjob-queue` reports the job queue of each Workspace with `jobOptions` in its `status.conditions`, as the condition `QueueReady`, also shown in the `Queue Ready` column of `kubectl get workspaces`:

| `status` | `reason` | when |
| --- | --- | --- |
| `True` | `QueueCreated` | The priority class and the ClusterQueue of the Workspace were applied. |
| `False` | `NameTooLong` | The name of the Workspace is too long for the label values of its Jobs, which name its job queue and its priority class: both are applied, but every CrownJob is refused (`CannotStart`). This reason takes precedence over `ApplyFailed`. |
| `False` | `ApplyFailed` | The priority class, the ClusterQueue or the root Cohort could not be applied: the message names the object and the error of the API server, and the Workspace is reconciled again. |
| `False` | `RequestsAboveLimits` | The `requests` of the job queue exceed its `limits` (a resource other than cpu and memory that `limits` does not list cannot be requested): the message names the resource and both values. The ClusterQueue keeps its quotas, or is not created. |
| `False` | `RequestsIncomplete` | With `cpu` or `memory` in the job capacity, the `requests` of the job queue reserve another resource of the capacity without them, and would give its jobs no precedence (see [The shared job capacity](#the-shared-job-capacity)): the message names what is reserved, what is missing and, if it is the one in force, the override window. The ClusterQueue keeps its quotas, or is not created. |
| `False` | `RequestsDoNotFit` | With a job capacity, the `requests` of the job queue grow beyond what the other job queues leave free (the nominal quotas of their ClusterQueues, as they are): the message names the resource, the amount asked, the amount free and the capacity. The ClusterQueue keeps its quotas, or is not created; the Workspace is reconciled again when another job queue changes. |
| `False` | `WindowDoesNotFit` | The override window in force grows the `requests` of the job queue beyond what the other job queues leave free: the message names the window and the resource. Windows are best effort: the ClusterQueue keeps its quotas until the window ends, and the defaults apply again then. |

- The condition is removed with `jobOptions`.
- `NameTooLong` takes precedence over `RequestsAboveLimits`, `RequestsIncomplete` and `RequestsDoNotFit`; `ApplyFailed` is reported as soon as an apply fails.
- When the job capacity is lowered below what the job queues already request, they keep their quotas (and `True`): only a new queue, or larger requests, are refused.
- It is written only when it changes: `lastTransitionTime` changes only with `status`, and `observedGeneration` is the generation of the Workspace.
- It is written through the status subresource with a merge patch from the Workspace as read, as the instance and shared volume controllers write their statuses: the patch holds only the conditions, so the fields written by another client meanwhile are kept. The workspace controller writes the rest of the status with an update.

### Queue policies

#### The shared job capacity

`--crownjob-capacity` (e.g., `nvidia.com/gpu=8`; Helm `operator.configurations.crownJob.capacity`) is the job capacity: the resources that the jobs of all the Workspaces share. Empty, the default, nothing is shared: each ClusterQueue has the `limits` of its Workspace as nominal quota, with no Cohort, and the `requests` are only checked against the `limits`. With a capacity, the job queues share one pool, the root Kueue Cohort `crownlabs-jobs`, and for each resource of the capacity:

- the nominal quota of the Cohort is the capacity minus the `requests` in force of all the job queues;
- the ClusterQueue of each Workspace is a member of the Cohort, with its `requests` in force as nominal quota (0 if absent) and `limits - requests` as borrowing limit (unset when `limits` does not list cpu or memory); its lending limit is unset, so an idle reservation is lent to the other Workspaces;
- a resource outside the capacity is not shared: its nominal quota is the `limits`, with a borrowing limit of 0.

The ClusterQueues admit in `BestEffortFIFO` order, with no preemption: a running job is never stopped, and a reservation that another Workspace borrowed comes back as its jobs end.

When something becomes free, Kueue takes the first job of each job queue, and admits first the jobs that borrow nothing, then those with the higher priority, then the oldest. A job borrows as soon as *one* of its resources is above what is left of the `requests` of its Workspace, so a reservation has to cover all that its jobs ask for among the shared resources:

- With `cpu` and `memory` in the capacity, a Workspace that reserves only its GPUs would gain nothing: each of its jobs would borrow its cpu and memory, and wait behind the older jobs of the other Workspaces. Such `requests` are refused (`RequestsIncomplete`). They should hold the cpu and memory of the reserved jobs, with those of the log helper (50m and 64Mi for each job).
- It is simpler to list in the capacity only what is scarce, usually the GPUs: then `requests: {nvidia.com/gpu: 2}` is enough, and cpu and memory are bounded by the `limits` of each Workspace.

The jobs of a Workspace start in the order of their creation (those of the same second in any order; a job that needs more than what is free can be passed by a smaller one). There is no such order between two Workspaces: each job queue has one turn at a time, so when two GPUs become free together, two Workspaces with waiting jobs get one each.

The quotas change in two phases, so that the pool never holds more than the capacity: first what goes down (the Cohort when the `requests` of a Workspace grow, its ClusterQueue when they shrink), then what goes up. The requests of the other queues are read from their ClusterQueues, as they are, under one lock, so that two Workspaces never take the same free part of the capacity; a change of any ClusterQueue, or of the Cohort, reconciles every job queue. Without a capacity, a Cohort `crownlabs-jobs` with the managed-by label of the job queues is deleted.

For example, with `cpu=8`, Workspace A with `requests: {cpu: 2}` and `limits: {cpu: 6}`, and Workspace B with `requests: {cpu: 3}` and `limits: {cpu: 4}`: the Cohort has `8 - 2 - 3 = 3`; A's ClusterQueue has a nominal quota of 2 and a borrowing limit of 4, B's 3 and 1. While B is idle, A can run 6 cpu of jobs (its 2, plus 4 borrowed from the pool and from B's idle reservation); a job of B then waits (`GuaranteeInUse`) until enough of A's jobs end. A third Workspace asking for `requests: {cpu: 4}` does not fit (`RequestsDoNotFit`: 3 are free); with `requests: {cpu: 3}` it fits, and the Cohort goes to 0.

The `requests` of a job queue are checked before its ClusterQueue is applied, on the values in force: above its `limits` (`RequestsAboveLimits`), or, with a capacity, without the shared cpu or memory (`RequestsIncomplete`), or growing beyond what the other queues leave free (`RequestsDoNotFit`, or `WindowDoesNotFit` during an override window). The ClusterQueue then keeps its quotas, or is not created, and the Workspace is still created (see [The condition QueueReady](#the-condition-queueready)).

#### Override windows

The limits in force at an instant (in UTC) are the defaults of `queueLimits`, with each field set in the `overrides` of the first window, in list order, that covers the instant replacing the default as a whole; windows are never merged with each other. `crownjob-queue` reconciles each Workspace again one second after the next start or end of one of its windows, and applies the limits in force through the checks of the `requests`. Windows are best effort: a window whose `requests` do not fit in the capacity leaves the job queue as it is, with `QueueReady=False` (`WindowDoesNotFit`), until it ends; there is no check of the calendar when a window is defined.

A job is checked against the limits in force when its Job is created (its time limit is set then). A job that they do not allow, but those of a window do, waits without a Job (`WaitingForWindow`, the message names the start of the next such window in UTC), and its Job is created when that window starts. A job created during a window that still waits in Kueue when the window ends waits for the next one (`WaitingForWindow`).

#### Per-user limits

The `perUser` limits in force are held by the operator, outside Kueue, for each member of a Workspace (the tenant of the namespace of the CrownJob): the Job is created only while the member's jobs in the queue of the Workspace, waiting in Kueue or running, plus this one, fit in `perUser.resources` and in `perUser.maxActiveJobs`. A job counts the requests of its containers, without the log helper, as for `jobLimits`. A job that does not fit is held, without a Job (`UserLimitReached`); when one of the member's Jobs ends or is deleted, the oldest held job of the member in that Workspace is released first, and its Job joins the queue at the back. A held job is also checked again every 30 s. A job that `perUser.resources` never allows on its own is `CannotStart`. The new jobs of one tenant are handled one at a time, whatever the number of workers: two of them never take the same free part of the limits, and those sent together join the queue in their order. The jobs of different tenants do not wait for each other.

#### Why a job waits

While its Job waits in Kueue, the reason of a job is computed from the state of the job queues: the quotas of its ClusterQueue (nominal `n`, borrowing limit `b`), what its admitted Workloads reserve (`u`, from the status of the ClusterQueue), and, in the root Cohort, what is free in the pool (the Cohort, plus the nominal quotas of its members, minus what they reserve). For the first resource of the job (`q`) that gives one:

1. `u + q > n + b`: `QuotaReached` ("Job enqueued, waiting for a free execution slot."), or `WaitingForWindow` if the job alone is above the limits in force and a window allows it;
2. free `< q` and `u + q <= n`: `GuaranteeInUse` ("Job enqueued, waiting for a job of another workspace to end.");
3. free `< q` and nothing free: `CapacityReached`;
4. free `< q`: `LargerThanFree` (the message gives what the job needs and what is free);
5. else `InQueue`: the job waits for its turn.

A ClusterQueue without a Cohort borrows nothing (`b = 0`). If the state of the queue cannot be read, the condition of the Kueue Workload is read instead.

#### Queue positions

`status.queuePosition` is the position of a waiting Job in the ClusterQueue of its Workspace, from 1: the summary of the waiting Workloads of the ClusterQueue, read from the visibility API of Kueue (`visibility.kueue.x-k8s.io/v1beta2`, with the typed clientset of Kueue) and mapped to the Job by the owner of each Workload. It is set only while the job waits in Kueue, read again when a job queue changes and every 30 s, and cleared otherwise. It is shown as it is, with no promise: a job that needs more than what is free can stay first while smaller jobs start before it. If the visibility API cannot be read (e.g., without its RBAC rule), the position stays empty and the operator logs the error of the API server once per ClusterQueue, until a read succeeds.

#### Known limits

- Kueue does not count the instances: an admitted job can still wait for a node (`WaitingForNode`). The capacity, or the `limits`, should be what the instances leave free.
- The `requests` are a reservation of quota in Kueue, not a promise to start at once: a reservation lent to other Workspaces comes back only as their jobs end.
- When the capacity is lowered below what the job queues already request, they keep their quotas; only new queues and larger `requests` are refused.
- When a capacity is first set, the existing ClusterQueues join the pool as their Workspaces are reconciled: the first ones take the free capacity first.
- A job queue is in the Cohort only through its own ClusterQueue: a ClusterQueue changed by hand is applied again with the operator's quotas.
- Kueue changes the priority of the waiting Workloads of a Workspace when its `priority` changes.

### Requirements and configuration

The controllers need Kueue serving `kueue.x-k8s.io/v1beta2` (the operator is built with the Go module `sigs.k8s.io/kueue` v0.16.9; tested on a cluster with Kueue v0.18.3) with the `batch/job` integration, and `manageJobsWithoutQueueName: false` (the default). With `--enable-crownjob`, the operator stops at startup if the cluster does not serve the ClusterQueue, LocalQueue, ResourceFlavor, WorkloadPriorityClass, Workload and Cohort kinds. The queue positions need the visibility API of Kueue (`visibility.kueue.x-k8s.io/v1beta2`): without it, the positions stay empty.

| CLI flag | Default | Helm value (umbrella chart) |
| --- | --- | --- |
| `--enable-crownjob` | `false` | `operator.configurations.features.crownJob` (`null` by default: detected) |
| `--crownjob-runtime-classes` | Empty | `operator.configurations.crownJob.runtimeClasses` (e.g. `nvidia.com/gpu=nvidia`) |
| `--crownjob-capacity` | Empty (nothing shared) | `operator.configurations.crownJob.capacity` (e.g. `nvidia.com/gpu=8`) |
| `--crownjob-default-max-run-time` | `2h` | `operator.configurations.crownJob.defaultMaxRunTime` |
| `--crownjob-default-max-resources` | Empty (no bound) | `operator.configurations.crownJob.defaultMaxResources` (e.g. `nvidia.com/gpu=1`) |
| `--crownjob-finished-job-ttl` | `10m` | `operator.configurations.crownJob.finishedJobTTL` |
| `--container-env-content-tools-img` | `crownlabs/content-tools` | `operator.configurations.containerEnvironmentOptions.contentToolsImg` |
| `--container-env-sidecars-tag` | `latest` | `operator.configurations.containerEnvironmentOptions.tag` (empty: the version of the operator) |
| `--max-concurrent-reconciles-crownjob` | `1` | `operator.configurations.crownJob.maxConcurrentReconciles` (`8`: the first jobs of a class that starts together do not wait for each other) |
| `--job-storage-class` (instance operator) | Empty | `instance-operator.configurations.jobStorageClass` |

`features.crownJob` decides whether the chart enables the controllers:

- `null` (the default): they are enabled if the cluster serves `kueue.x-k8s.io/v1beta2`, read from `.Capabilities.APIVersions` when the chart is rendered. `helm install`, `helm upgrade` and ArgoCD give Helm the APIs of the cluster; `helm template` alone does not, unless it is run with `--api-versions kueue.x-k8s.io/v1beta2/LocalQueue`. If Kueue is installed or removed later, the change takes effect at the next render.
- `true` or `false`: they are enabled or disabled, whatever the cluster serves. Any other value stops the rendering.

When they are disabled, the chart passes none of the operator flags above. The two durations are positive Go durations (e.g., `2h`, `90m`): the operator does not start with a value of 0 or less. The capacity and the default bounds of one job are read with the same parser as the runtime classes, then each quantity as a Kubernetes quantity: the operator does not start with a value it cannot read, or with a negative quantity.

### Changes in other components

- **Tenant quotas.** The tenant namespace has two ResourceQuotas: `crownlabs-resource-quota` (the number of instances and the storage) and `crownlabs-resource-quota-instances` (scope `NotTerminating`: CPU, memory and the extended resources). The pods of the instances have no `activeDeadlineSeconds` and are counted as before; the pods of the jobs have one, and are limited by the job queue instead.
- **Disks for jobs.** Jobs need a ReadWriteMany disk, so set `--job-storage-class`: the instance operator then creates the disk of the environment named by `job.environmentName` ReadWriteMany, with the storage class of the environment if set, or else the flag's, and a job can run on another node while the instance runs. Without the flag, this disk is the same as that of any other instance (ReadWriteOnce, with the storage class of the environment or the default one): the instance works, and its jobs end with `CannotStart`. The default class is not tried with ReadWriteMany, because many classes cannot serve it for a filesystem (e.g. Ceph RBD): the disk would stay pending, and the instance would not start. Existing disks keep their access mode: an instance created before (with a ReadWriteOnce disk) must be created again to run jobs, and its jobs end with `CannotStart`. The reason `DiskInUse` is no longer used.
- **Deleting an instance.** An Instance with jobs not yet final keeps the finalizer: its container is stopped (0 replicas) and its disk kept. Its jobs still waiting are canceled (`Canceled`): the Job of each is deleted first, and only as it was read, so that a job that Kueue admits meanwhile is not canceled. Those admitted run until they end, then the finalizer is removed and the Instance is deleted. Deleting its CrownJobs removes it at once. The expiration and inactivity controllers of instance-automation skip an Instance being deleted.

### Logs and retention

The log of each job pod is saved in its run folder by the log helper `save-log`, a native sidecar of the pod (an init container with `restartPolicy: Always`, after the one that creates the run folder), so that Kueue and the scheduler count it with the job, and it never waits for a node of its own:

- It runs the script `save-log` of the content-tools image ([provisioning/containers/utils/content-tools](../provisioning/containers/utils/content-tools/scripts/save-log), next to `download` and `upload`), set by `--container-env-content-tools-img` and `--container-env-sidecars-tag` as in the instance operator: its args are `save-log`, and its environment gives the pod (`POD_NAME` and `POD_NAMESPACE`, from the Downward API), the app container (`CONTAINER_NAME`) and the log file (`LOG_FILE`). It is a shell loop around `curl`, with a few lines of Perl. It follows the log of the app container from its start through the API server (`follow=true`) into `runs/<name>/log.txt`, so nothing is lost when the kubelet rotates the log files. Until the app container starts, the API server answers 400 and the loop retries every second; the kubelet starts the app container once the helper runs. A stream that ends before the app container does goes on from the last line saved: the kubelet closes each stream after 4 hours, and a restart of the kubelet or of the API server cuts it. The lines are read with their time (`timestamps=true`), which is not saved, and the next request asks for those after it (`sinceTime`). Lines are lost only if the kubelet rotates them away before they are read, during an interruption or because the app writes faster than the helper reads: a new request reads only the current log file (`containerLogMaxSize`, 10Mi by default). A `log.txt` left by an earlier pod (a replacement pod, or a restart of the helper) is kept as `log-1.txt`, `log-2.txt`, ...: `log.txt` is always the output of the newest pod.
- The stop signal of the kubelet, which reaches a sidecar only after the app container has ended, tells it that the log is complete: it ends with the first stream that it opens after the signal, within the `terminationGracePeriodSeconds` of the pod (copied from the instance).
- The pod runs with the ServiceAccount `crownjob-log-reader` of the namespace, which can only read pods and their logs, and `automountServiceAccountToken: false`: its token, the CA and the namespace are mounted only in the helper, at `/var/run/secrets/kubernetes.io/serviceaccount`. The app container gets no token. The controller applies the ServiceAccount, its Role and its RoleBinding before it creates the Job.
- It mounts the disk of the job at the path of the app container, and runs with the user and group of the pod.
- It requests 50m of CPU and 64Mi of memory, equal to its limits. They are added to the requests of the job in the job queue (Kueue) and in the check against `limits`, but not in the bound of one job (`jobLimits.resources`).

When the Job ends, the final message says " The output is saved in runs/<name>/log.txt." if the helper of the pod that ran last ended with exit code 0. If the helper was stopped before it ended (e.g., the job wrote tens of MB in its last seconds), it says " The output is saved in runs/<name>/log.txt, but its last lines may be missing.", and " The output could not be saved." in the other cases, both with a `LogsNotSaved` event; if that pod can no longer be read, it says neither. The helper never changes the phase.

Finished Jobs are deleted after `--crownjob-finished-job-ttl`, with their pods and Kueue Workloads: until then, their finished pods keep the disk of an instance in use (`pvc-protection`), and a deleted instance keeps counting against `requests.storage`. CrownJobs are not deleted automatically.

### Access control

- The operator ClusterRole has a CrownJob section, rendered only when the controllers are enabled: the Jobs (including `delete`), the pods (`list`; `get` and `pods/log` are needed to create the Role of the log helpers), the events, the Deployments (read, and watched: `list` and `watch`) and disks (read), the ServiceAccount, Role and RoleBinding of the log helpers, and the Kueue objects (the ClusterQueues, the WorkloadPriorityClasses and the root Cohort are created, patched, watched and deleted; the LocalQueues are created and patched; `get` on `clusterqueues/pendingworkloads` of `visibility.kueue.x-k8s.io` reads the queue positions). Without the `cohorts` rule the operator cannot start its watch, and exits. Its `crownjobs` rule is always rendered, since the operator binds `crownlabs-manage-instances`. The condition `QueueReady` is written through `workspaces/status` (`patch`), which the Workspace rule of the ClusterRole already grants.
- `crownlabs-manage-instances` lets tenants `get`, `list`, `watch`, `create`, `delete` and `deletecollection` CrownJobs; neither `update` nor `patch` (the `spec` is immutable), nor the `status`. Workspace managers get it in every namespace, as for instances. `crownlabs-view-instances` reads CrownJobs and their status.

### Operational notes

- Before disabling the controllers, delete the CrownJobs that are not final, or their Instances keep the finalizer, which no other component removes.
- A job and its instance can run at the same time on a ReadWriteMany disk: two nodes appending to the same file on NFS lost lines in our tests, so they should write different files.
- The log helper needs a content-tools image with the script `save-log`, added with the CrownJob controllers: the tag defaults to the version of the operator, as for the instance operator.
- If the operator is stopped for longer than the TTL across the end of a Job, the Job is gone when it restarts, and the CrownJob reads "The job was deleted before it ended.".

## CrownLabs Image List Updater

The CrownLabs Image List Updater synchronizes images from container registries and completed public snapshots into cluster-scoped `ImageList` custom resources (`crownlabs.polito.it/v1alpha1`). Each configured source writes its own catalog, identified by `imageListName`.

The updater runs inside the main operator, performs an initial update at startup, and then refreshes the catalogs periodically. Enable it through `configurations.features.imageList` in the operator chart, or `operator.configurations.features.imageList` in the umbrella chart. The umbrella chart enables the feature by default; the standalone operator chart disables it. Both configure a 600-second interval. The Harbor sources are present in both charts; the public snapshot source is added in the umbrella chart. See [Integration with the Operator](#integration-with-the-operator) for the configuration and CLI flags.

### Architecture

The Image List Updater is composed of:

1. **Update Method** (`(*BackgroundUpdater).Update(ctx)`) - Reloads the configuration file and processes each source in sequence. A failed source is logged without stopping the remaining sources; the cycle returns an error if any source fails. A mutex prevents overlapping update cycles.

2. **Periodic Scheduler** (`StartScheduler(ctx)`) - Manages automatic updates at a configurable interval:
   - Runs inside the operator when enabled
   - Prevents concurrent updates with mutex protection
   - Performs initial update on startup, then periodic updates

3. **Configuration System** - Reads source configurations from the `image-lists-sources` ConfigMap containing:
   - Registry URLs and authentication credentials
   - Source types and namespaces for snapshot catalogs
   - Target ImageList resource names

4. **Processing Pipeline**:
   - **Registry sources**: A `Requestor` retrieves image names and tags, and `ProcessImageList` converts them into `ImageListItem` entries. It removes `latest` tags and excludes images without another tag.
   - **Public snapshots**: `PublicSnapshotImageListSource` reads typed snapshot artifacts and produces `ImageListItem` entries directly, preserving local artifact names and volume metadata without registry tag processing.
   - **Saver**: Creates or replaces the catalog's spec, including `registryName`, `projectBaseName` and `images`. A successful empty result persists `images: []` to clear stale entries.

`ProcessSingleRegistryConfigWithItems` returns the processed items after saving them, without querying the source twice or reading the updated ImageList back from the Kubernetes client cache.

### Supported Sources

| Configuration `type` | Implementation | Source |
| --- | --- | --- |
| `docker` | `DockerImageListRequestor` | Docker Registry HTTP API V2. |
| `harbor` | `HarborImageListRequestor` | Harbor REST API v2; requires `project`. |
| `instancesnapshot` | `InstanceSnapshotImageListRequestor` | Legacy registry exports: reads completed snapshots and their export Jobs in `namespace`. Also accepts `instancesnapshots` and `instanceSnapshot`. |
| `public-snapshots` | `PublicSnapshotImageListSource` | Local CDI artifacts referenced by completed snapshots in `namespace`. |

Use `public-snapshots` for the CDI snapshot controller. The legacy `instancesnapshot` source expects export Jobs and cannot discover these local artifacts.

### Local snapshot catalogs

The `public-snapshots` source reads `InstanceSnapshot` resources (`crownlabs.polito.it/v1alpha2`) and publishes their `status.artifact.dataVolumeRef` references. The snapshot controller creates the CDI DataVolume/PVC artifacts; the updater only catalogs them and does not query export Jobs, registries, DataVolumes or PVCs.

#### Source configuration

Add a source to `configurations.imageList.registries` (under `operator` in the umbrella chart). In Helm values, omit `namespace` to inherit `configurations.snapshotPublicNamespace`:

```yaml
- name: snapshots-workspace
  type: public-snapshots
  imageListName: public-local-snapshots
```

This source is defined in the umbrella chart's [values.yaml](../deploy/crownlabs/values.yaml), alongside the Harbor sources. The operator subchart retains its Harbor defaults and provides the ConfigMap template. `name` identifies the source in logs; `imageListName` is the name of the generated Kubernetes resource and is independent of the artifact namespace. Configure the public namespace once through `operator.configurations.snapshotPublicNamespace` (or `configurations.snapshotPublicNamespace` in the operator chart); it defaults to `crownlabs-public-snapshots`. Helm fills in any missing or empty `namespace` on `public-snapshots` sources before writing the ConfigMap. An explicit source namespace is preserved and must be kept aligned with the public access configuration.

For `public-snapshots`, the configuration file consumed by the Go updater must contain `namespace`, which supplies the saved `spec.registryName`; raw configuration files must set it explicitly. The public namespace flag defaults to `forge.DefaultPublicSnapshotNamespace` when running the binary directly, but does not fill in source configuration files. `projectBaseName` is empty and omitted from the serialized spec. Registry fields (`url`, `registryName`, `project`, `username`, `password`) are not used. Assign a distinct `imageListName` to each source so that catalogs do not overwrite one another.

ImageLists are cluster-scoped and readable by every authenticated user. Only publish the public namespace through this source; private and workspace catalogs must be queried through namespaced InstanceSnapshots with the appropriate access checks. The source does not verify that its namespace matches `snapshotPublicNamespace`.

#### Image names and versions

The snapshot controller gives the DataVolume/PVC the same name as the InstanceSnapshot. For resources named `<image-name>-YYYYMMDD-HHmmss`, the catalog splits the final valid date/time suffix into a version and groups artifacts by the remaining prefix. Images are sorted alphabetically and versions by descending timestamp string. For example, snapshots `ubuntu-lab-20260924-103000` and `ubuntu-lab-20260925-090001` produce:

```yaml
apiVersion: crownlabs.polito.it/v1alpha1
kind: ImageList
metadata:
  name: public-local-snapshots
spec:
  registryName: crownlabs-public-snapshots
  images:
    - name: ubuntu-lab
      versions:
        - "20260925-090001"
        - "20260924-103000"
      versionDetails:
        - version: "20260925-090001"
          volumeSize: "20Gi"
        - version: "20260924-103000"
          volumeSize: "10Gi"
```

The suffix is copied from the resource name; it is not derived from `creationTimestamp` or converted to UTC. Sorting therefore follows the encoded timestamps, which may reflect the creator's local time. Only the final suffix is parsed, so image names may contain hyphens and dates. The prefix in the public namespace defines a catalog image even when snapshots come from different source instances; `spec.imageName` does not override artifact identity.

The updater only splits names when `status.artifact.dataVolumeRef.name` matches the snapshot name and the suffix is a real date/time. Older/custom names, invalid dates and different artifact names retain the full artifact name with `versions: []`. If an unversioned artifact coexists with dated versions of the same image, `versions` also contains `""` as the last choice. Duplicate choices are removed.

#### Volume capacity metadata

`versionDetails` is an optional list of metadata keyed by `version`. The public source copies positive `status.artifact.volumeSize` values into `volumeSize` as Kubernetes quantity strings, for example `"20Gi"`. This is the volume capacity, not the compressed size of a registry image.

- Match details by `version`, not by array index: missing, zero and negative sizes produce no metadata entry, while the image version remains available.
- Unversioned artifacts use `version: ""`, including when `versions` is empty.
- Duplicate references to the same artifact produce one entry with the largest reported positive capacity.
- Catalogs without `versionDetails` remain valid. Docker, Harbor and legacy snapshot sources continue to publish names and versions without this metadata.

The API definition and schema are in [imagelist_types.go](api/v1alpha1/imagelist_types.go) and the [ImageList CRD](deploy/crds/crownlabs.polito.it_imagelists.yaml).

#### Frontend and GraphQL consumers

For this catalog, build a `LocalVM` environment whose `image` points to the source PVC:

| Selected version | Environment `image` |
| --- | --- |
| Non-empty version | `registryName + "/" + name + "-" + selectedVersion` |
| Empty version, or `versions: []` | `registryName + "/" + name` |

For the example above, selecting `20260925-090001` yields `crownlabs-public-snapshots/ubuntu-lab-20260925-090001`. Keep this catalog separate from Docker/Harbor catalogs in the frontend because registry tags and local PVC versions use different image references.

After qlkube reloads the updated CRD schema, consumers can query the metadata alongside the existing fields:

```graphql
query publicSnapshotCatalog {
  itPolitoCrownlabsV1alpha1ImageList(name: "public-local-snapshots") {
    spec {
      registryName
      images {
        name
        versions
        versionDetails {
          version
          volumeSize
        }
      }
    }
  }
}
```

The frontend does not list all ImageLists: it fetches only the ones it uses, each one by name, with the [imageList query](../frontend/src/graphql-components/query/imageList.query.graphql), which also requests `versionDetails`. The name of the public catalog is read from `VITE_APP_CROWNLABS_IMAGELIST_PUBLIC_SNAPSHOTS`, set by the frontend Helm chart; see [Frontend image lists](../deploy/crownlabs/README.md#frontend-image-lists) for how the chart chooses it.

#### Refresh behavior and permissions

Only snapshots with `status.phase: Completed`, no deletion timestamp, a non-empty artifact name and an artifact namespace matching the configured namespace are included. An empty source clears stale entries; a failed snapshot list request leaves the existing catalog intact. Additions and deletions are reflected at the next successful refresh. The updater trusts snapshot status and does not check whether the referenced PVC still exists.

The public source needs read access to InstanceSnapshots and get/list/watch/create/update access to ImageLists. It does not need snapshot status writes, Job access or DataVolume permissions. The existing operator ClusterRole already grants the necessary access.

#### Upgrading and checking the catalog

Apply the updated ImageList CRD before upgrading the operator so Kubernetes accepts `versionDetails`:

```bash
# Run from the repository root.
kubectl apply -f operators/deploy/crds/crownlabs.polito.it_imagelists.yaml
```

Configure the public source and deploy the operator, then restart qlkube to reload the schema. After the startup refresh, inspect the catalog with:

```bash
kubectl get imagelist public-local-snapshots -o yaml
```

For an empty catalog, check the configured namespace and the snapshots' phase, deletion timestamp and artifact references. If metadata is missing, check `status.artifact.volumeSize` and confirm the updated CRD is installed. If updates fail, inspect the operator's `imagelist-updater` logs for the source name and target ImageList.

### Architecture and Extensibility

The Image List Updater uses a modular interface-based design that allows easy extension with new registry types:

#### Requestor Interface

Docker, Harbor and legacy registry exports use the `Requestor` interface below. The public snapshot source instead returns typed `[]clv1alpha1.ImageListItem` entries directly through the dedicated path in `public_snapshots.go`.

```go
type Requestor interface {
	// Initialize sets up the requestor with authentication credentials and registry URL
	Initialize(username, password, registryURL string) (bool, error)
	
	// GetImageList retrieves the list of images from the registry
	GetImageList(ctx context.Context) ([]map[string]interface{}, error)
}
```

**Key responsibilities:**
- `Initialize`: Validates credentials and prepares the requestor for API calls
- `GetImageList`: Fetches images from the registry and returns them in a normalized format

#### Saver Interface

The storage layer uses a `Saver` interface for creating/updating ImageList resources:

```go
type Saver interface {
  // CreateOrUpdateImageList creates or updates the Kubernetes ImageList resource with images from a registry
  CreateOrUpdateImageList(registryName, projectBaseName string, images []clv1alpha1.ImageListItem) error
}
```

#### Adding a New Registry Type

To add support for a new registry type:

1. **Create a new requestor struct** in `pkg/imagelist/requestors.go`:
   ```go
   type MyCustomRegistryRequestor struct {
       url         string
       username    string
       password    string
       client      *http.Client
       initialized bool
       log         logr.Logger
   }
   ```

2. **Implement the Requestor interface**:
   ```go
   func (r *MyCustomRegistryRequestor) Initialize(username, password, registryURL string) (bool, error) {
       // Validate credentials and setup
       return true, nil
   }
   
   func (r *MyCustomRegistryRequestor) GetImageList(ctx context.Context) ([]map[string]interface{}, error) {
       // Query registry API and return images
   }
   ```

3. **Create a constructor function**:
   ```go
   func NewMyCustomRegistryRequestor(log logr.Logger) *MyCustomRegistryRequestor {
       return &MyCustomRegistryRequestor{
           client:      &http.Client{},
           initialized: false,
           log:         log,
       }
   }
   ```

4. **Update both processing functions**, `ProcessSingleRegistryConfig` and `ProcessSingleRegistryConfigWithItems`, in `pkg/imagelist/agent.go` to instantiate your requestor when the registry type matches:
   ```go
   case "mycustom":
       requestor = NewMyCustomRegistryRequestor(log)
   ```

5. **Optional: Share configuration** using `RequestersSharedData` map for per-registry settings (e.g., project names):
   ```go
   RequestersSharedData["custom_project_name"] = regConfig.Project
   ```

### Integration with the Operator

The Image List Updater is integrated into the main operator controller and can be enabled via Helm values or command-line flags:

**Via Helm values** (operator chart; nest under `operator` in the umbrella chart):

```yaml
configurations:
  features:
    imageList: true
  snapshotPublicNamespace: crownlabs-public-snapshots
  imageList:
    configFile: /etc/config/registries.yaml
    updateInterval: 600  # seconds
    registries:
      - name: public-snapshots
        type: public-snapshots
        imageListName: public-local-snapshots
```

The example configures only the public catalog. Include the Docker/Harbor entries in `registries` as well to keep those sources enabled: a Helm list override replaces the default list.

**Via command-line flags:**

```bash
--enable-imagelist=true
--image-list-config-file=/etc/config/registries.yaml
--image-list-update-interval=600
```

The binary defaults to `--enable-imagelist=false` and a 300-second interval; a non-positive interval also falls back to 300 seconds. The umbrella chart enables the feature by default, while the standalone operator chart disables it; both configure a 600-second interval. Set the feature flag to `true` to enable updates; when using the operator chart directly, add a `public-snapshots` entry to `configurations.imageList.registries` to include the public catalog.

Use `configurations.features.imageList` to enable or disable updates (under `operator` in the umbrella chart). Omitting `configurations.imageList` from an override file retains the chart's default source list. The feature flag controls ConfigMap generation and the configuration/interval arguments; the optional ConfigMap volume mount is separately conditional on the presence of `configurations.imageList`.

### Registry Configuration (ConfigMap)

The chart renders `configurations.imageList.registries` as a YAML array in the `registries` key of the `image-lists-sources` ConfigMap, mounted at `/etc/config/registries.yaml`. When running the binary directly, provide the same array in the file passed through `--image-list-config-file`. The file must contain at least one source and is reloaded at each update cycle.

```yaml
- name: dockerhub
  type: docker
  url: https://registry.hub.docker.com
  registryName: docker.io
  imageListName: imagelist-docker
  username: ""
  password: ""

- name: harbor
  type: harbor
  url: https://harbor.example.com
  registryName: harbor.example.com
  imageListName: imagelist-harbor
  project: crownlabs-container-disks
  username: admin
  password: password

- name: snapshots-workspace
  type: public-snapshots
  namespace: crownlabs-public-snapshots
  imageListName: public-local-snapshots
```

### Usage

The operator initializes the updater through `imagelist.Initialize` and runs `imagelist.StartScheduler(ctx)` as a manager runnable. Other components can refresh an individual source with `ProcessSingleRegistryConfigWithItems`, passing an existing context, Kubernetes client and logger:

```go
import "github.com/netgroup-polito/CrownLabs/operators/pkg/imagelist"

config := imagelist.RegistryConfig{
    Name:          "public-snapshots",
    Type:          "public-snapshots",
    Namespace:     "crownlabs-public-snapshots",
    ImageListName: "public-local-snapshots",
}
items, err := imagelist.ProcessSingleRegistryConfigWithItems(ctx, &config, k8sClient, log)
```

`items` contains the processed catalog after a successful save. `ProcessSingleRegistryConfig` provides the same operation when only an error result is needed. Direct calls do not acquire the background updater's mutex; callers must coordinate concurrent writes to the same ImageList.
