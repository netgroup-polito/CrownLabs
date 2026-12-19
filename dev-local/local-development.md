# Local development with Keycloak

This guide explains how to bring up the whole CrownLabs stack locally (Keycloak, qlkube, frontend, operators), on top of an already-existing k3s cluster.
Follow the steps in order: each component depends on the previous one.

## Prerequisites

- The base k3s cluster, Envoy Gateway, Keycloak, and the CrownLabs operator, already set up. See [`base-k3s/README.md`](base-k3s/README.md), [`envoy/README.md`](envoy/README.md), [`keycloak/README.md`](keycloak/README.md), and [`operators/README.md`](operators/README.md), in that order.
- Node.js (the version pinned in `frontend/.nvmrc` and `qlkube/.nvmrc`).

The CrownLabs frontend dashboard itself is **not** exposed through Envoy Gateway.
It only ever runs as a local `npm start` dev server, on `localhost:3000`, the same as qlkube.
The Gateway is for services that need a stable, browser-reachable hostname, without a dev server in front of them (Keycloak now, [Mailpit](mailpit/README.md) later).

## 1. Base k3s cluster, Envoy Gateway, Keycloak, and the operator

These are covered on their own, in order:

1. [`base-k3s/README.md`](base-k3s/README.md): install k3s, and get `kubectl` access.
2. [`envoy/README.md`](envoy/README.md): set up the single Envoy Gateway every locally-exposed service (Keycloak, for now) is reachable through, at `https://<service>.crownlabs.local`.
3. [`keycloak/README.md`](keycloak/README.md): set up Keycloak (realm, clients, scopes, base users). If you also want the Kubernetes API server to enforce real per-user RBAC, instead of everything running as cluster-admin under `kubectl proxy`, this also covers the OIDC integration with k3s.
4. [`operators/README.md`](operators/README.md): set up base RBAC, and run the CrownLabs main operator.

Follow those first. Come back here once the main operator is up and reconciling.

## 2. qlkube

qlkube can talk to the cluster in two ways:

- **`kubectl proxy`** (`IN_CLUSTER=false USE_K_PROXY=true`, plain `npm run dev`): the simplest option. `kubectl proxy` always authenticates with its own kubeconfig credentials, and ignores whatever bearer token the client sends, so every request runs as cluster-admin, no matter who is logged into the frontend. This is fine for quick UI iteration, when you do not care about RBAC.
- **Direct API server connection** (`IN_CLUSTER=false` without `USE_K_PROXY`, `npm run dev-local-cluster`): this bypasses `kubectl proxy`, and talks straight to the real API server, forwarding the caller's token as-is, so the API server's own OIDC authenticator enforces per-user RBAC. This requires the k3s OIDC integration from [`keycloak/apiserver-oidc-integration.md`](keycloak/apiserver-oidc-integration.md) to be set up first, plus a bootstrap token for the one-off startup schema discovery call (see the same document, step 4).

Independently of the connection mode, `USE_FULL_CLUSTER=true` exposes the full set of subscriptions and wrappers (tenants, workspaces, shared volumes, ...) instead of the minimal one available to a normal user.
`npm run dev-local-cluster` sets it already; with `kubectl proxy` use `USE_FULL_CLUSTER=true npm run dev`.
The full set is also what the frontend's `npm run generate` expects.

Either way, qlkube itself is unaffected by the move to Envoy Gateway.
It keeps running locally, and keeps talking to the API server's own port (`localhost:6443`) or through `kubectl proxy`. Neither of these goes through the Gateway.

Option A — `kubectl proxy`:

```bash
kubectl proxy --port=8001
```

```bash
cd qlkube
npm install
IN_CLUSTER=false CROWNLABS_QLKUBE_PORT=8085 npm run dev
```

Option B — direct API server connection:

```bash
# See apiserver-oidc-integration.md step 5 for the qlkube-local ServiceAccount setup.
export LOCAL_K8S_BOOTSTRAP_TOKEN=$(kubectl create token qlkube-local -n default --duration=87600h)
cd qlkube
npm install
CROWNLABS_QLKUBE_PORT=8085 npm run dev-local-cluster
```

Either way, the GraphQL playground and endpoint are at `http://localhost:8085/graph`, not at the root. You can configure the path with `BASE_URL`.

Verify:

```bash
curl -s -o /dev/null -w "%{http_code}\n" http://localhost:8085/graph/schema
# Expected: 200.
```

### Connection modes (`IN_CLUSTER` and `USE_K_PROXY`)

Two environment variables decide how qlkube reaches the Kubernetes API server.
`IN_CLUSTER` is `true` unless it is set to exactly `false`.
`USE_K_PROXY` is `false` unless it is set to exactly `true`.

| `IN_CLUSTER` | `USE_K_PROXY` | API server URL | Credential used at startup (OpenAPI discovery) | Typical use |
|---|---|---|---|---|
| `true` (default) | `false` (default) | `https://kubernetes.default.svc` | The pod's ServiceAccount token | Production: qlkube deployed by the Helm chart |
| `true` (default) | `true` | `https://kubernetes.default.svc` | The pod's ServiceAccount token | Same as the row above: `USE_K_PROXY` is ignored inside the cluster |
| `false` | `true` | `http://localhost:8001` | None: `kubectl proxy` uses its own kubeconfig | Option A, `npm run dev`: quick UI iteration, every request runs with the kubeconfig's permissions |
| `false` | `false` (default) | `LOCAL_K8S_API_URL`, or `https://localhost:6443` | `LOCAL_K8S_BOOTSTRAP_TOKEN` | Option B, `npm run dev-local-cluster`: per-user RBAC enforced by the real API server |

The npm scripts already set the right values: `npm run dev` sets `IN_CLUSTER=false USE_K_PROXY=true`, and `npm run dev-local-cluster` sets `IN_CLUSTER=false` and leaves `USE_K_PROXY` unset.
If you start qlkube outside the cluster without the npm scripts (for example with `node src/index.js`), remember that leaving `USE_K_PROXY` unset selects the direct API server connection, not `kubectl proxy`.

`USE_FULL_CLUSTER` is independent of all four modes: it only selects which subscriptions and wrappers are exposed, not how qlkube connects.

### qlkube's configuration file

qlkube's whole configuration lives in `qlkube/src/config.js`: the exposed API groups, the node label regexes, the subscriptions, the wrappers, and the ambiguous type names to rename (`ambiguousTypes`).
The same file is used both locally and in production.
The Helm chart can replace it entirely, through the `qlkube.configuration` value (the full content of a `config.js` file), but leaves it untouched by default.

Subscriptions and wrappers come in two sets, selected by `USE_FULL_CLUSTER`:

- the minimal set (`subscriptionsRemote`, `wrappersRemote`), used by default: instances, instance snapshots, templates and CrownJobs, which a normal user (e.g. a student) watches in their own namespaces;
- the full set (`subscriptionsFull`, `wrappersFull`), used with `USE_FULL_CLUSTER=true`: it adds tenants, workspaces, shared volumes, and image lists.

If you get GraphQL errors like `Cannot query field "workspaceWrapperTenantV1alpha2"`, or `Cannot query field "itPolitoCrownlabsV1alpha2TenantUpdate" on type "Subscription"`, during local development, qlkube is most likely running with the minimal set: restart it with `USE_FULL_CLUSTER=true`.
If the error persists, check the `*Wrapper*` fields referenced in `frontend/src/graphql-components/**`, and make sure every referenced type (for example, `TenantCrownlabsPolitoItTenantRef`, `WorkspacesListItem`) has a matching entry in `wrappersFull`, and every resource needed as a subscription (for example, `tenants`) is listed in `subscriptionsFull`.

## 3. Frontend

```bash
cd frontend
cp .env.example .env
```

Edit `frontend/.env` (this file is never committed, since it is in `.gitignore`) with the local endpoints:

```bash
VITE_APP_CROWNLABS_OIDC_AUTHORITY=https://keycloak.crownlabs.local/realms/crownlabs
VITE_APP_CROWNLABS_OIDC_CLIENT_ID=k8s
VITE_APP_CROWNLABS_GRAPHQL_URL=http://localhost:8085/graph
```

On WSL2, use `https://keycloak.crownlabs.local:8443/realms/crownlabs` for `VITE_APP_CROWNLABS_OIDC_AUTHORITY` instead: this is the Gateway bridge port from [`envoy/README.md`](envoy/README.md) step 5.
This must exactly match the URL the browser actually uses to reach Keycloak. See step 5 in [`keycloak/apiserver-oidc-integration.md`](keycloak/apiserver-oidc-integration.md).

The other variables (`VITE_APP_MYDRIVE_*`, `VITE_APP_CROWNLABS_IMAGELIST_*`, and so on) can stay as they are in `.env.example`.
The `VITE_APP_CROWNLABS_IMAGELIST_*` variables in `.env.example` point to the pre-production ImageLists, the same names the Helm chart uses when `imagelist.enabled` is `false` (see [Frontend image lists](../deploy/crownlabs/README.md#frontend-image-lists)).

```bash
npm install
npm start
```

The frontend runs at `http://localhost:3000`.

> **Do not edit `frontend/.env.example`** with local values. It is the shared template committed to the repository, used in production and by other developers. Keep local customizations in `.env` only.

### If you change the GraphQL schema (`qlkube/src/config.js`, or frontend queries)

Regenerate the TypeScript types from qlkube's live schema.
qlkube must be running with `USE_FULL_CLUSTER=true`, otherwise the queries using tenants, workspaces, or shared volumes fail validation:

```bash
cd frontend
GRAPHQL_URL=http://localhost:8085/graph npm run generate
```

## 4. instance-operator

The CrownLabs **main** operator (which manages `Tenant`, `Workspace`, and Keycloak roles) is already up at this point: it is a prerequisite, covered in [`operators/README.md`](operators/README.md) (section 1 above).
The separate **instance-operator** manages `Instance` resources (deployment, VM, PVC, exposure). Starting it is a `local-development.md`-only step:

```bash
cd operators
export KUBECONFIG=~/.kube/config
make run-instance-local
```

This target also applies the CRDs and the samples (`operators/samples/`) before it starts the operator.

## 5. If the machine is low on RAM

`keycloak.yaml` already ships with a single replica by default, since high availability is not needed for solo local development.
If you scaled it up to test Keycloak's HA/Infinispan clustering, and now want to scale back down to free up RAM, use the command below.
A local cluster with Keycloak HA, Postgres, and several test instances can easily saturate a k3s single node's memory (for example, around 8 GiB under WSL2):

```bash
kubectl scale statefulset keycloak --replicas=1
```

When you scale a StatefulSet down, the pod with the lowest index (`keycloak-0`) is always the last one to go.
This means `https://keycloak.crownlabs.local` keeps working unchanged before, during, and after the scale-down, since it routes through the Gateway to the `keycloak` Service, and is not tied to any specific pod.

## 6. Login

Open `http://localhost:3000`, and log in with the test user's credentials.
See [`keycloak/README.md`](keycloak/README.md) for the default `john.doe` / `johndoe123`.

## Port summary

| Service | Local port | Command |
|---|---|---|
| Envoy Gateway (everything behind `*.crownlabs.local`, including Keycloak) | 80/443 (`:8443` on WSL2, bridged) | Already exposed (`ServiceLB`, see [`envoy/README.md`](envoy/README.md)). On WSL2: `kubectl port-forward -n envoy-gateway-system svc/<gateway-service> 8443:443` |
| kubectl proxy (API server, option A) | 8001 | `kubectl proxy --port=8001` |
| qlkube (GraphQL) | 8085, path `/graph` | `CROWNLABS_QLKUBE_PORT=8085 npm run dev` (or `dev-local-cluster`) |
| Frontend | 3000 | `npm start` |
| instance-operator | 8080/8081 (default) | `make run-instance-local` |
| main operator | 18080/18081/18082 | `make run-operator-local` |

## Troubleshooting

| Symptom | Likely cause | Fix |
|---|---|---|
| `invalid_scope: Invalid scopes: openid profile email api` at login | The `api` client scope is missing from the realm | This should already be present if you installed from `keycloak/manifests/`. Otherwise, create it (Admin Console → Client Scopes), and add it as a default scope on the `k8s` client |
| `Cannot query field "workspaceWrapperTenantV1alpha2"` / `"tenantV1alpha2Wrapper"` | qlkube is running without `USE_FULL_CLUSTER=true`, or a wrapper is missing in `wrappersFull` in `qlkube/src/config.js` | See section 2, "qlkube's configuration file" |
| `Cannot query field "itPolitoCrownlabsV1alpha2TenantUpdate" on type "Subscription"` | qlkube is running without `USE_FULL_CLUSTER=true`, or the `tenants` resource is missing in `subscriptionsFull` in `qlkube/src/config.js` | See section 2, "qlkube's configuration file" |
| Login works, but the dashboard is empty, and the tenant is always "not ready" | The Keycloak user is not verified (`emailVerified: false`), or the main operator is not running | Verify the user in Keycloak, and run the main operator (`operators/README.md`) |
| `bind: address already in use` restarting a port-forward or operator | A previous process (often the compiled Go binary, not the wrapper script) is still alive | Run `ss -tlnp \| grep <port>` to find the real PID, then `kill -9 <pid>` |
| Refresh token rejected (`400` on `/protocol/openid-connect/token`, Keycloak log says `"Token is not active"`) | With more than 1 Keycloak replica, the Service can route a request to a different pod than the one that issued the token (the Infinispan session cache is not perfectly synced) | Scale down to 1 replica (section 5, and the default) |
| `PersistentVolumeClaim ... spec.resources[storage]: Invalid value: "0"` | A template has `persistent: true`, but no `disk` value set | Set a `disk` value in the template |
| `Service "..." is invalid: spec.ports: Required value` | A `Container`/`Standalone` environment has no `guiMode` (a bug, fixed in `operators/pkg/forge/services.go`) | Confirm the fix is present in the branch you are using |
| Browser: `ERR_CONNECTION_REFUSED` on `https://keycloak.crownlabs.local/...` (WSL2 only) | The Gateway's `LoadBalancer` Service has no real listening socket. WSL2's `localhostForwarding` only relays real sockets. We tested this on both `networkingMode` settings (`NAT` and `mirrored`): switching to `mirrored` does **not** fix it | Run `kubectl port-forward -n envoy-gateway-system svc/<gateway-service> 8443:443` (a port different from 80/443 themselves: reusing them gets hijacked by kube-proxy's own `iptables` rules, and times out). See `envoy/README.md` step 5 |
