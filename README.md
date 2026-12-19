<!-- markdown-link-check-disable -->

[![Coverage Status](https://coveralls.io/repos/github/netgroup-polito/CrownLabs/badge.svg)](https://coveralls.io/github/netgroup-polito/CrownLabs)

<!-- markdown-link-check-enable -->

# CrownLabs

CrownLabs is a set of services designed to deliver **remote computing labs** through **per-user environments**, based either on virtual machines or lightweight containers.

Instructors can provision a set of environments (e.g., VMs), properly installed with the software required for a given lab (e.g., compilers, simulation software, etc).

Each student can connect to its own set of (remote) private environments without requiring any additional software, just a simple Web browser. No space problems on the student hard disk, no troubles in setting up the environment required to support multiple subjects on the same machine, and more.

In addition, each student can share his remote desktop with his groupmates, enabling multiple students to complete their labs in a team.

Finally, CrownLabs supports also instructors, who can connect to the remote desktop of the student and play directly with his environment, e.g., in case some help is required.

For more information, visit the CrownLabs website ([https://crownlabs.polito.it](https://crownlabs.polito.it)) and download our [scientific paper](https://ieeexplore.ieee.org/document/9136697) published in IEEE Access.

## General information

This section provides some general information about the CrownLabs project:

* [Contributing guidelines](CONTRIBUTING.md): how to contribute to the CrownLabs project.
* [Community](COMMUNITY.md): how the CrownLabs community is structured, and how to join it.
* [License](LICENSE): legal terms for the CrownLabs software.
* [Code of conduct](CODE_OF_CONDUCT.md): behavior standards for contributors and how to report and handle abuse or conflicts.
* [Authors](AUTHORS): list of people who contributed to the project.

## Architecture

CrownLabs architecture is heavily based on Kubernetes namespaces, hence resources are created and managed mainly according to namespace concepts and permissions.
In its essence, the CrownLabs architecture is based on three main classes of namespaces:

* the **CrownLabs Release** namespace, which contains the controllers and platform services, including the frontend, GraphQL relay, and SSH bastion;
* **Workspace** namespaces, which contain the templates used to define computing environments;
* **Tenant** namespaces, which contain resources (e.g., instances and environments) available to each tenant.

Cluster-wide `Workspace` and `Tenant` resources connect these scopes.
Controllers reconcile them into their corresponding namespaces, while _instances_ reference _workspace_ templates and create the environments used by students and instructors.
_QLKube_ acts as the GraphQL relay allowing the dashboard to get access to the Kubernetes API Server.
The API Gateway and the SSH Bastion provide access to the resulting environments.

The namespace-oriented model focuses on the main components required to provide remote computing instances.
It omits low-level components and services associated with cluster operation, such as monitoring.

```mermaid
flowchart LR

User@{shape: trap-b, label: "User Browser⁵"}

subgraph Cluster["Kubernetes Cluster"]
    %% Cells
    Argo["Argo/Helm¹"]
    Release["CL Argo Application¹"]

    %% subgraphs
    subgraph ReleaseNS["CL Release Namespace¹"]
        Controllers@{shape: docs, label: "Controller Set¹"}
        Frontend["Frontend-app⁵"]:::FrontendStyle
        GraphQL["GraphQL Relay⁶"]
        Bastion["SSH Bastion"]
    end
    WorkspaceCR["`Workspace CR
        [cluster-wide]
        _workspace: abc_`"]:::CustomResourceStyle
    Controllers -- manages --> WorkspaceCR
    subgraph WorkspaceNS["`Workspace Namespace:
    _workspace-abc_ ⁴`"]
        direction LR
        TemplateCR["`Template CR
            template: _foo_`"]:::CustomResourceStyle
    end
    TenantCR["`Tenant CR
        [cluster-wide]
        _tenant: xyz-efg_`"]:::CustomResourceStyle
    subgraph TenantNS["`Tenant Namespace: _tenant-xyz-efg_ ³`"]
        InstanceCR["`Instance CR
            _instance: bar_`"]:::CustomResourceStyle
        InstanceEnv@{shape: docs, label: "bar Environments"}

    end
    subgraph K8S["K8s Provided Infrastructure"]
        APIServer["API Server"]
        GWAPI["Envoy Gateway Data Plane²"]
    end
end

Controllers -- manages --> TenantCR
Argo .-> Release
Release -. becomes .-> ReleaseNS
Frontend -. exposed through .-> GWAPI
Frontend -. delivered to .-> User
GraphQL .-> APIServer
GWAPI ---> InstanceEnv
WorkspaceCR -- reconciles to --> WorkspaceNS
TenantCR -- reconciles to --> TenantNS
User --> GWAPI
User -. interacts with .-> GraphQL
User -. interacts with .-> InstanceEnv
InstanceCR -. references to ..-> TemplateCR
InstanceCR --> InstanceEnv
GraphQL -. exposed through .-> GWAPI
User --> Bastion
Bastion  --> InstanceEnv

classDef ControllerStyle stroke:#FF8000,rx:12,ry:12,fill:none
classDef WorkspaceStyle stroke:#0A6522,rx:12,ry:12,fill:none
classDef CustomResourceStyle stroke:#FF0000,rx:12,ry:12,fill:none
classDef TenantStyle stroke:#2222FF,rx:12,ry:12,fill:none
classDef EnvironmentStyle stroke:#A865B5,rx:12,ry:12,fill:none
classDef FrontendStyle stroke:#FDDCD7,rx:12,ry:12,fill:none
classDef ClusterStyle stroke:#80FF00,rx:12,ry:12,fill:none

classDef GenericDomainStyle fill:none,rx:12,ry:12,stroke-dasharray:8
classDef WorkspaceNSStyle stroke:#0A6522,rx:12,ry:12,fill:none,stroke-dasharray:8
classDef TenantNSStyle stroke:#2222FF,rx:12,ry:12,fill:none,stroke-dasharray:8
classDef ReleaseNSStyle stroke:#FF8000,rx:12,ry:12,fill:none,stroke-dasharray:8

class K8S GenericDomainStyle
class ReleaseNS ReleaseNSStyle
class Controllers ControllerStyle
class WorkspaceNS WorkspaceNSStyle
class InstanceEnv EnvironmentStyle
class TenantNS TenantNSStyle
class Cluster ClusterStyle
```

¹More about how to deploy CrownLabs [here](deploy/crownlabs/README.md).  
²The Envoy Gateway Data Plane comprises the external LoadBalancer and Envoy Proxy, which process and forward incoming traffic. See the [Gateway API architecture documentation](deploy/crownlabs/docs/gateway-architecture-and-routing.md) for details.  
³More about Tenant soon.  
⁴More about Workspace soon.  
⁵More about Frontend [here](frontend/README.md).  
⁶More about QLKube [here](qlkube/README.md).

### Graph Legend:

Dashed borders represent logical domains such as namespaces or infrastructure groups; solid borders represent individual entities.  
Solid arrows show physical or operational links, while dashed arrows show logical relationships.

```mermaid
%% ==== OVERVIEW GRAPH ====
flowchart LR


Domain["Logical Domain"]:::DomainStyle
Entity["Single Entity"]:::EntityStyle

Domain -- physical link --> Entity
Domain -. logical link .-> Entity

classDef DomainStyle rx:12,ry:12,fill:none,stroke-dasharray:8
classDef EntityStyle rx:12,ry:12,fill:none
```

### Controllers and Resource Management

CrownLabs business logic is implemented by custom Kubernetes operators, while the data model is defined with Kubernetes Custom Resource Definitions (CRDs).
These operators reconcile cluster-wide and namespace-scoped resources across the namespace-oriented architecture.
Main controllers are:

* the **Instance Operator**, which implements the logic to spawn new environments starting from predefined templates;
* the **Crownlabs Operator**, which automates the management of CrownLabs users (i.e. tenants) and groups (i.e. workspaces);
* the **Bastion Operator**, which configures an SSH bastion to provide command-line access to the environments instead of the web-based GUI.

Furthermore, additional components simplify and automate companion tasks, such as listing the available images and deleting stale environments.

For more information about the operators, as well as deployment and configuration instructions, please refer to the corresponding [README](./operators/README.md).

### User Access

The frontend dashboard, exposed through the release namespace, provides access to CrownLabs resources through an easy-to-use graphical interface.
It allows users to explore the workspaces they are enrolled in, spawn new environments in tenant namespaces, and connect to their instances.
Privileged users can also create, update, and delete templates and tenant resources, managing the environments and permissions available across the workspace and tenant namespaces.
Authentication is managed through an external OIDC identity provider integrated with Kubernetes, while the authorizations to access specific resources are granted leveraging the Kubernetes RBAC approach.

## Installation

### Preliminary Note

CrownLabs can be installed on any Kubernetes cluster, although with a non-negligible degree of adaptation.
This would require a non-trivial knowledge of how Kubernetes (and the wonderful world of microservices) works.
No magic install procedure is unfortunately available (yet).

In a nutshell, you have to install all the components with your own custom configuration files, which may largely depend upon your physical install.
A huge degree of customization is possible in this respect: pure data-link vs. BGP-based load balancing, the number (and capabilities) of your servers, the desired degree of high availability, integration with external authentication servers, creation of admin/user credentials, your own secrets to protect the internal communication among the components.

Do not expect to complete this task in a few hours; likely, you may need several days, or even more.
Help is available on our Slack channels.
For more information, visit the CrownLabs website: [https://crownlabs.polito.it](https://crownlabs.polito.it).

### Pre-Requirements

Crownlabs has been specifically designed for bare-metal clusters and this assumption will be adopted across the documentation. To deploy CrownLabs, we have to rely on a full-fledged Kubernetes cluster where at least a subset of nodes supports Hardware Virtualization.
In [infrastructure](infrastructure/), we present all the services which should be installed on the cluster, with an example of configuration. We strongly suggest to set up on your cluster the same components that we used, in order to avoid feature mismatch.

### Deploying the CrownLabs components

The deployment and configuration of the different CrownLabs components can be performed leveraging the provided Helm Chart.
Please, refer to the corresponding [README](./deploy/crownlabs/README.md) file for more information about the installation procedure.

Before installation, manually create the shared namespaces for MyDrive and the public instance snapshot catalog, and ensure their names match the deployment configuration. See [Required namespaces for MyDrive and instance snapshots](./deploy/crownlabs/README.md#required-namespaces-for-mydrive-and-instance-snapshots) for commands and configuration values.

## CrownLabs run-time configuration

Crownlabs has several components, mostly operators, which may need to be configured with appropriate labels and/or other information in order to achieve the intended behaviour.

The [Operators/docs](operators/docs/) section of the documentation presents the possible configuration options for the most important components.

## Repo Structure

The repository is organized by the main areas of the CrownLabs platform.
The following directories provide the primary implementation and deployment entry points. Follow each link for setup instructions and additional details.

- [`deploy/`](deploy/crownlabs/README.md) — Contains the main CrownLabs umbrella Helm chart, which assembles the charts for the Roles, Gateway, and Envoy' Security Policies. It also documents the most important variables that need to be configured to run CrownLabs.

- [`dev-local/`](dev-local/README.md) — Provides manifests and guides for creating a local Kubernetes environment and running CrownLabs components for development and debugging. The directory covers prerequisites such as k3s, Envoy Gateway, Keycloak, and the configuration of CrownLabs operators running on your local machine.

- `documentation/` [DEPRECATED] — Collects the architecture diagrams and visual resources that describe how the CrownLabs components interact.

- [`frontend/`](frontend/README.md) — Contains the source code of the React and TypeScript web dashboard used by students and instructors. It contains also the Helm chart for the frontend deploy and Kubernetes resources, UI components and pages.

- [`infrastructure/`](infrastructure/README.md) [DEPRECATED] — Groups the infrastructure services required to operate CrownLabs on Kubernetes, such as networking, load balancing, DNS, storage, monitoring, certificate management, identity, and virtualization. The content of this folder is deprecated after the new deployment of CrownLabs@POLITO carried out in September 2026, in which all this configuration has been moved in an external repository, managed through ArgoCD. 

- [`operators/`](operators/README.md) — Implements the server-side business logic as Kubernetes operators and related components. This includes reconciliation of tenant, workspace, instance, bastion, and auxiliary resources, together with CRDs, deployment charts, and tests.

- [`policies/`](policies/README.md) — Contains the Helm chart for Kyverno policies applied to sandbox namespaces. These policies enforce pod security settings, prevent the use of undesired Service types, and validate resource-specific requirements.

- [`provisioning/`](provisioning/README.md) — Provides resources for building and packaging user environments based on virtual machines, containers, or standalone applications. It includes automation for VM images and tools for creating browser-accessible desktop applications such as VS Code and JupyterLab.

- [`qlkube/`](qlkube/README.md) — Implements a GraphQL gateway over the Kubernetes API. It enables clients to query Kubernetes resources and use GraphQL subscriptions in a way tailored to CrownLabs.
