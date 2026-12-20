# Gateway Architecture, Routing, and Authentication

CrownLabs uses [*Envoy Gateway*](https://gateway.envoyproxy.io/) implementing the Kubernetes Gateway API (`gateway.networking.k8s.io/v1`) to manage L7 traffic routing, domain unification, and access security policies for all cluster services and user environments.

## Contents

- [Architecture](#architecture)
  - [Gateway Choice Rationale](#gateway-choice-rationale)
  - [Architecture Overview](#architecture-overview)
- [Configuration and Security](#configuration-and-security)
  - [Deployment & Configuration Model](#deployment--configuration-model)
  - [Route Selection and Security](#route-selection-and-security-allowedroutes--matchlabels)
  - [Control Flags](#control-flags)
  - [Centralized Authentication](#centralized-authentication-securitypolicy--oidc)
- [Routing](#routing)
  - [Domain Unification and Path Routing](#domain-unification-and-path-routing)
  - [Route Logic Optimization](#route-logic-optimization)
  - [Legacy Ingress Annotations to Gateway API Mapping](#legacy-ingress-annotations-to-gateway-api-mapping)

## Architecture

### Gateway Choice Rationale

CrownLabs originally relied on a legacy NGINX Ingress Controller setup using custom annotations for L7 ingress routing.

During the transition to the Kubernetes Gateway API, an implementation based on **Cilium** was evaluated following an initial Proof of Concept (PoC) in summer 2026.
While Cilium offers efficient eBPF-based kernel networking, testing revealed critical L7 policy limitations:
* **Lack of `SecurityPolicy` Resource Support**: When native Kubernetes `SecurityPolicy` custom resources were applied, Cilium did not support or recognize them at all, forcing access control rules to rely on fragmented annotation-based workarounds.
* **Focused Ingress vs CNI Scope**: Cilium's Gateway API controller is tightly coupled with its CNI networking engine rather than acting as a dedicated, pure application-level proxy controller.

To achieve a clean, maintainable, and standards-compliant architecture, CrownLabs selected the **Envoy Gateway**, which provides the following key advantages:
* **Native `SecurityPolicy` Support**: Full native recognition and processing of `SecurityPolicy` custom resources, enabling a clean two-level security policy model (Global Gateway policy + per-route overrides).
* **CNCF Reference Standard**: As the official CNCF reference controller for the Kubernetes Gateway API project, it adheres strictly to upstream standards without vendor lock-in or proprietary CRD extensions.
* **High Performance & Low Latency**: Powered directly by Envoy Proxy (the industry-standard C++ data plane), providing high request throughput, low latency, and efficient memory usage.
* **Decoupled Control & Data Plane**: Clear architectural separation between the Gateway Controller (control plane) and the Envoy Proxy fleet (data plane), enabling independent horizontal scaling.
* **Native Policy Extensibility & Authentication**: First-class support for authentication policies (OIDC), TLS termination, and advanced L7 traffic management (URL rewriting, path prefix matching, timeouts) without custom annotation friction or service mesh operational overhead.

### Architecture Overview

The gateway architecture separates the control plane from the data plane:
* **Gateway Controller**: Reconciles `Gateway`, `HTTPRoute`, and `SecurityPolicy` resources, programming the underlying proxy configuration.
* **Envoy Proxy**: Data plane proxies dispatching incoming HTTPS traffic to target services.

The following diagrams describe the same Gateway architecture from two complementary
perspectives. The **data plane flow** shows how requests travel through the deployed
data-plane components: users and the frontend reach the Envoy load balancer, which
forwards traffic through the Envoy proxy to the target service. The **control plane and
routing flow** shows how the Kubernetes Gateway API resources work together: the Gateway
routes requests to the appropriate HTTPRoutes, applies the configured Security Policies,
and is continuously reconciled by the Envoy Gateway Controller, which watches these
resources and updates the proxy configuration.

Solid arrows represent data-plane request or forwarding paths, while dashed arrows
represent control-plane and routing relationships.

#### Data Plane Flow

```mermaid
flowchart LR

User@{shape: trap-b, label: "User Browser"}

subgraph ReleaseNS["CL Release Namespace"]
    FrontendApp["Frontend-app"]:::FrontendStyle
end
subgraph EnvoyNS["`envoy-gateway-system Namespace`"]
    LoadBalancer["LoadBalancer"]
    EnvoyGatewayController["Envoy Gateway Controller"]
    Proxy["Proxy"]
end
subgraph TenantNS["`Tenant Namespace:
    _tenant-xyz_`"]
    TargetService["Target Service"]
end

User --> LoadBalancer
LoadBalancer --> Proxy
Proxy --> TargetService
Proxy --> FrontendApp
FrontendApp --> TargetService

EnvoyGatewayController -. creates/updates .-> Proxy

classDef ReleaseNSStyle stroke:#FF8000,rx:12,ry:12,fill:none,stroke-dasharray:8
classDef EnvoyNSStyle stroke:#38677B,rx:12,ry:12,fill:none,stroke-dasharray:8
classDef TenantNSStyle stroke:#2222FF,rx:12,ry:12,fill:none,stroke-dasharray:8
classDef TenantStyle stroke:#2222FF,rx:12,ry:12,fill:none
classDef FrontendStyle stroke:#FDDCD7,rx:12,ry:12,fill:none

class ReleaseNS ReleaseNSStyle
class EnvoyNS EnvoyNSStyle
class TenantNS TenantNSStyle
class TargetService TenantStyle
```

#### Control Plane and Routing Flow

```mermaid
flowchart LR

User@{shape: trap-b, label: "User Browser"}

subgraph ReleaseNS["CL Release Namespace"]
    Gateway["`Gateway
        (Envoy Gateway API)`"]
    FrontendApp["Frontend-app"]:::FrontendStyle

    subgraph SecPols["Security Policies"]
        SecPolG["Security Policy"]
        SecPolDummy["Dummy Security Policy"]
    end

    subgraph Routes["HTTPRoutes"]
        CallbackRoute["`callback HTTPRoute
            _/app/instauth/callback_`"]
        subgraph PublicRoutes["Public Routes"]
            FrontendRoute["`Frontend-app HTTPRoute
                _/_`"]
            WebSSHRoute["`WebSSH HTTPRoute
                _/webssh_`"]
            QLKubeRoute["`QLKube HTTPRoute
                _/graph_`"]
        end
    end
end
subgraph EnvoyNS["`envoy-gateway-system Namespace`"]
    EnvoyGatewayController["Envoy Gateway Controller"]
end
subgraph TenantNS["`Tenant Namespace: _tenant-xyz_`"]
    OtherRoute["`another HTTPRoute
        _/instance/{uuid}/{env-name}_`"]
    TargetService["Target Service"]
end

User .-> FrontendApp
User .-> Gateway
FrontendApp .-> Gateway
Gateway -- is referenced by --> Routes
Gateway -- is referenced by --> OtherRoute
Gateway -. authenticated through .-> SecPols
SecPolG .-> CallbackRoute
SecPolG .-> OtherRoute
SecPolDummy .-> PublicRoutes

EnvoyGatewayController -. watches .-> Gateway
EnvoyGatewayController -. watches .-> Routes
EnvoyGatewayController -. watches .-> SecPols
EnvoyGatewayController -. watches .-> OtherRoute
OtherRoute -.-> TargetService

classDef ReleaseNSStyle stroke:#FF8000,rx:12,ry:12,fill:none,stroke-dasharray:8
classDef EnvoyNSStyle stroke:#38677B,rx:12,ry:12,fill:none,stroke-dasharray:8
classDef TenantNSStyle stroke:#2222FF,rx:12,ry:12,fill:none,stroke-dasharray:8
classDef GenericDomainStyle fill:none,rx:12,ry:12,stroke-dasharray:8
classDef TenantStyle stroke:#2222FF,rx:12,ry:12,fill:none
classDef FrontendStyle stroke:#FDDCD7,rx:12,ry:12,fill:none

class ReleaseNS ReleaseNSStyle
class EnvoyNS EnvoyNSStyle
class TenantNS TenantNSStyle
class Routes,PublicRoutes,SecPols GenericDomainStyle
class OtherRoute,TargetService TenantStyle
```

#### Single Global Gateway Model

CrownLabs adopts a **single global Gateway architecture** (`Crownlabs main`, class `envoy-public`) as the sole public entrypoint for the entire platform. The rationale behind this design includes:
* **Centralized Ingress Management**: Concentrates L7 traffic routing, domain unification, TLS certificate management, and global security policies under a single unified entrypoint.
* **Safe Multi-Tenancy via Route Selectors**: Rather than deploying separate gateway instances for different workspaces or tenants, a single shared Gateway safely serves all static core services and dynamic per-user instances by restricting route attachment using namespace label selectors.

## Configuration and Security

### Deployment & Configuration Model

Core Gateway API resources are declared in the main CrownLabs Helm chart (`deploy/crownlabs/`).

To ensure architectural consistency, non-changing properties are hardcoded within the resource template (`deploy/crownlabs/templates/gateway-api.yaml`), while deployment-specific properties are configured via `deploy/crownlabs/values.yaml`.

The Gateway is configured with these hardcoded properties:

* `apiVersion`: `gateway.networking.k8s.io/v1`
* `kind`: `Gateway`
* `protocol`: `HTTPS`
* `port`: `443`
* `tls.mode`: `Terminate`

The following properties are configurable via `values.yaml`:

* Gateway name (`name: crownlabs-main`)
* Gateway class (`class: envoy-public`)
* Listener name (`listenerName: https`)
* Hostname (`hostname`)
* TLS certificate reference (`tls.certificateRefName`)
* Route selector (`allowedRoutes` / `allowedRoutesSimple`)

### Route Selection and Security (`allowedRoutes` & `matchLabels`)

In a multi-tenant Kubernetes environment, allowing any namespace to freely attach `HTTPRoute` resources to a shared public Gateway presents a significant security risk. Without restriction, unauthorized users could create arbitrary routes to expose unmonitored external services (e.g., private servers or unauthorized web applications) through CrownLabs' primary domain and public TLS endpoint.

To prevent unauthorized attachment, the Gateway enforces a strict namespace route selector using `allowedRoutes.namespaces.from: Selector` configured with a `matchLabels` condition (e.g., `crownlabs.polito.it/gw-access: crownlabs-main-production`).

1. **Gateway Filtering**: The Gateway listener evaluates incoming `HTTPRoute` binding requests and accepts only routes whose parent namespace contains the matching key-value label pair.
2. **Dynamic Tenant Namespaces**: When tenant namespaces are provisioned by the Tenant Operator, the operator reconciles a unified common label map (including `crownlabs.polito.it/gw-access`). The Instance Operator then reconciles dynamic per-instance `HTTPRoute` resources inside these labeled namespaces, enabling them to bind successfully to the Gateway.
3. **Static Routes via Helm Sub-charts**: Core infrastructure services are declared as Helm sub-charts. During `helm install`, Helm automatically assigns all sub-chart resources to the primary release namespace (e.g., `crownlabs-production`). Because the release namespace is configured with the matching `gw-access` label, static `HTTPRoute` resources automatically bind to the Gateway.

### Control Flags

* `configurations.generic.gatewayApiRefsValues` (`--gateway-api-refs-values`): Configures the target Gateway reference formatted as `<namespace>/<name>` (e.g., `crownlabs-production/crownlabs-main`), enabling the Instance Operator to forge valid `parentRef` targets for `HTTPRoute` resources.
* `global.gateway.securityPolicy.enabled`: Helm deployment flag (enabled by default) that controls whether Envoy Gateway SecurityPolicy OIDC authentication resources and callback routes are rendered.

### Centralized Authentication (SecurityPolicy & OIDC)

With the transition to Envoy Gateway, CrownLabs leverages a **centralized authentication architecture** powered natively by the Gateway API `SecurityPolicy` CRD. This removes authentication logic from the individual Go operators. The Envoy Gateway natively implements the OpenID Connect (OIDC) protocol to interface directly with Keycloak (the OIDC provider).

*(Note: An early experiment to manage SecurityPolicies directly inside the Instance controller to enforce per-instance auth rules was developed in the [`monument/mrMela/secpol-in-instctrl`](https://github.com/netgroup-polito/CrownLabs/tree/monument/mrMela/secpol-in-instctrl) branch, but the architecture eventually shifted to the centralized global model described here).*

When a user attempts to access a protected dynamic route (e.g., a virtual machine's GUI), the Envoy Gateway intercepts the unauthenticated traffic and automatically redirects the user to Keycloak for login. Once authenticated, the gateway handles the token exchange and issues a session cookie natively.

#### Static vs Dynamic Routes (The `public` label)

Authentication policies are applied globally at the Gateway level, but individual routes can override or bypass them using labels:
* **Dynamic Routes**: By default, standard routes exposing protected resources or user environments do not possess any special labels. They inherit the global `SecurityPolicy`, meaning Envoy will intercept unauthenticated traffic and redirect users to Keycloak.
* **Static / Public Routes**: Core infrastructure routes (like the frontend dashboard or WebSSH) that do not require gateway-level authentication are labeled with `crownlabs.polito.it/public-route: "true"`. A dedicated, empty `SecurityPolicy` uses a `targetSelector` with this `matchLabels` condition to explicitly override the global policy, thereby disabling OIDC enforcement for these specific routes and allowing the applications to handle authentication internally.

#### The Callback URL (`instout/callback`)

During the OIDC flow, Keycloak redirects the user back to the Gateway to exchange the authorization code for a session token.
Initially, the callback URL (`instout/callback`) fell under the frontend's static route prefix. Because the frontend route bypassed authentication, Envoy ignored the callback request, failed to exchange the token, and failed to write the session cookie (resulting in a blank screen).
To resolve this, a dedicated, explicit `HTTPRoute` for `instout/callback` was created **without** the `public` label. This ensures the callback route is intercepted by the global authentication policy, allowing Envoy to successfully finalize the OIDC handshake and authenticate the user.

## Routing

### Domain Unification and Path Routing

CrownLabs consolidates all core web services under a single primary domain (e.g., `crownlabs.polito.it`) using path-prefix matching on `HTTPRoute` resources:

| Service | Sub-chart | Path Prefix | Description |
| :--- | :--- | :--- | :--- |
| **Frontend** | `frontend-app` | `/` | CrownLabs Dashboard UI |
| **QLKube** | `qlkube` | `/graph` | GraphQL API |
| **Web SSH** | `bastion` | `/webssh` | Command-line Web SSH interface |

Per-user VM and container instances generated by the Instance Operator receive dynamic `HTTPRoute` resources appended under unique instance path prefixes.

### Route Logic Optimization

#### Timeouts
Two separate timeout values are configured to prevent resource hangings:
* **Static Routes (e.g. WebSSH, QLKube, Frontend)**: Both `request` (maximum time for the gateway to process the request) and `backend request` (time the gateway waits for the backend service to respond) timeouts are set to **600 seconds** via Helm values.
* **Dynamic Routes (e.g. Interactive Virtual Machine Sessions)**: For dynamic routes (like the ones for interactive virtual machine sessions), the timeout is set to **3600 seconds** (1 hour).

#### URL Rewriting vs. Redirect
When cleaning up request paths before forwarding them to user backends, CrownLabs implements **Prefix URL Rewriting** instead of a Redirect logic. This relies on a strict routing schema (e.g., `https://<domain>/app/instance/<tenant-name>/<instance-name>/<environment-name>/`).
* **Mechanism**: The Gateway API `URLRewrite` filter intercepts traffic matching the instance-specific path prefix (which acts as the fundamental routing contract). It strips this entire prefix and replaces it with an empty string (`""`), passing only the trailing path (e.g. `/ssh`) to the backend service. Any divergence from this schema will result in an HTTP 404 error because the route won't match.
* **Rationale**: Using Rewrite instead of Redirects is faster and executes entirely in the Envoy data plane, saving client round-trips. It also abstracts away the complex path structures from the underlying user environments, which can simply serve their content from the root `/` path.
* **Path Management**: Under the legacy Ingress architecture, path stripping was managed via regex matching and the `rewrite-target` annotation. The Gateway API replaces this fragile parsing with a clean, native prefix replacement filter defined directly in the `HTTPRoute`.

#### Legacy Annotations Obsolescence
Under Gateway API mode, `HTTPRoute` resources **do not inherit or use any legacy NGINX Ingress annotations**. The previous annotation-based configurations have been entirely replaced by native mechanisms:
* **Timeouts (WebSSH/Instances)**: Migrated to the native `timeouts` block inside the `HTTPRoute` specification.
* **TLS & Cert-Manager (Frontend)**: The `cert-manager.io/cluster-issuer` annotation is no longer needed on individual routes. TLS termination and certificate management are now handled centrally on the global `Gateway` resource.
* **Buffer Sizes**: Obsolete. Envoy natively accommodates much larger headers (e.g., up to 60K for request headers) without requiring manual tuning of memory chunks, thus removing the need for `proxy-buffer-size` annotations.
* **Custom HTTP Errors**: Obsolete. Envoy manages error flows directly. While NGINX required the `custom-http-errors` annotation (e.g. for error 418), under Gateway API this custom logic is no longer implemented at the route level. (If needed in the future, it can be handled via `EnvoyPatchPolicy`).

#### WebSockets Support
In Gateway API v1.3, WebSocket integration is greatly simplified. Instead of using custom proxy annotations to upgrade connections, administrators define `App Protocol` as `"kubernetes.io/ws"` directly on the Service port definition. The Envoy proxy automatically detects this protocol and upgrades connections natively.

#### Buffer Size & Large Headers
The legacy NGINX Ingress constraint of a 4K/8K buffer size is obsolete under Envoy. NGINX traditionally uses fixed-size memory chunks to parse response headers, requiring administrators to manually tune annotations like `proxy-buffer-size` to prevent 502 Bad Gateway errors when dealing with large headers.
Envoy natively accommodates much larger headers (by default up to 60K) without requiring manual tuning of memory chunks, thus making legacy buffer tuning annotations entirely unnecessary.

---

### Legacy Ingress Annotations to Gateway API Mapping

The following table summarizes how legacy NGINX Ingress annotations are mapped to native Gateway API specs or Envoy mechanisms within CrownLabs:

| Legacy Ingress Annotation | Gateway API / Envoy Native Equivalent | Description |
| :--- | :--- | :--- |
| `nginx.ingress.kubernetes.io/proxy-read-timeout` / `proxy-send-timeout` | `HTTPRoute.spec.rules[].timeouts.backendRequest` | Configured to 600s for static routes (3600s for VM sessions) |
| `nginx.ingress.kubernetes.io/proxy-connect-timeout` | `HTTPRoute.spec.rules[].timeouts.request` | Configured to 600s for static routes (3600s for VM sessions) |
| `nginx.ingress.kubernetes.io/rewrite-target` | `HTTPRoute.spec.rules[].filters` (Type: `URLRewrite`) | Replaces matched prefix path with `""` |
| `nginx.ingress.kubernetes.io/websocket-services` | Service Port `appProtocol: kubernetes.io/ws` | Gateway API 1.3 native WebSocket upgrade |
| `nginx.ingress.kubernetes.io/proxy-buffer-size` | Native Envoy Stream Handling | Obsolete. Envoy natively supports headers/streams up to 60K |
| `nginx.ingress.kubernetes.io/custom-http-errors` | Native Envoy Error Flows | Obsolete. Envoy manages errors directly; custom logic can be patched via Envoy Patch Policy if needed in the future |
