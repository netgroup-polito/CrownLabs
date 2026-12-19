# QLKube

QLKube is the component that abstracts the Kubernetes database into a GraphQL API.
For more details, please refer to the relative videos in the [CrownLabs DevPills playlist](https://youtube.com/playlist?list=PLTAfidx4guQLpkWOY0XEYGkjyPtYE2CJy&si=junZ9TENy-s0GXI6).

When working on a local cluster, we also need to host a local QLKube instance: setting it up and getting it to talk to the K3s API server is the goal of this guide.

## 0. Prerequisites

### 0.1. Exposing the QLKube instance

When deploying Keycloak and Mailpit, we were deploying a stable piece of software.
The most convenient way to do so was via the Envoy gateway, that offered a stable hostname.

QLKube is instead something on which we may work on, needing frequent updates.
For this reason, it is instead hosted directly on the host machine, using a development server.
It is the same approach used for the operator, and the frontend React app.

## 1. Installing the QLKube instance

QLKube itself is simply a Javascript source file.
In order to run it, we just need to install the dependencies:

```bash
# from the root directory of the repo
cd qlkube
npm install
```

## 2. Connecting QLKube to the cluster

Once you run a QLKube query/mutation, QLKube needs to access the cluster API to answer/act correctly.
The connection between those two components can be done in one of the two ways, explained in the following.

### 2.1. Kubectl proxy

This is the easiest way: just open a proxy between your local device (where QLKube is) and the K3s cluster:

```bash
kubectl proxy --port=8001
```

At this point, the QLKube server can be easily started with the command:

```bash
npm run dev
```

This simple solution authenticates to the API server via the `kubectl proxy` command.
This means that any bearer token the user may send is ignored: everything is executed using the kubeconfig that was active when running the command &ndash; likely, the cluster-admin.

If you do not care about RBAC, this very simple solution fits you.

### 2.2. Direct connection to the API server

When using this approach, QLKube is talking directly to the K3s API server, without using kubectl as an intermediary.
This enables you to check what happens with the real RBAC.
It is however a bit more lengthy to setup.

The following steps will guide you into what is required to have a working system, while also trying to provide hints of the rationale.
For a better explanation of each step, please refer to the [`02.keycloak/apiserver-oidc-integration.md`](02.keycloak/apiserver-oidc-integration.md) guide.

First of all, you need a small `ServiceAccount`, to enable the local discovery:

```bash
kubectl create serviceaccount qlkube-local -n default
kubectl create clusterrolebinding qlkube-local-discovery --clusterrole=system:discovery --serviceaccount=default:qlkube-local
```

Then, you need to create a token for it:

```bash
export LOCAL_K8S_BOOTSTRAP_TOKEN=$(kubectl create token qlkube-local -n default --duration=87600h)
```

Finally, you can run QLKube with the `dev-local-cluster` command:

```bash
npm run dev-local-cluster
```

This other script takes care of setting the right environment variables, including the token generated earlier.

## 3. Using QLKube

By default, QLKube exposes the playground and endpoint at `http://localhost:8085/graph`.
This is fully configurable using the `BASE_URL` environment variable.

You can check that if it is up and running using the following command:

```bash
curl -s -o /dev/null -w "%{http_code}\n" http://localhost:8085/graph/schema
# Expected: 200.
```

If you use the Apollo dashboard, don't forget to set the Authorization token as explained in the [QLKube/Apollo video](https://youtu.be/eNfcxsH0Qrc?si=Ce3gTvmI085q1kL-).

## 4. Local configuration files

In the production environment, Helm takes care of generating the various configuration files.
In the development environment, this is instead done manually via the files `qlkube/src/wrappers.js` and `qlkube/src/subscriptions.js`.

Changes in the software may cause these files to not be up to date anymore.
A symptom of this may be indicated by errors such as `Cannot query field "workspaceWrapperTenantV1alpha2"`, or `Cannot query field "itPolitoCrownlabsV1alpha2TenantUpdate" on type "Subscription"`.

In such cases, check the `*Wrapper*` fields referenced in [`frontend/src/graphql-components/**`](/frontend/src/graphql-components/).
For each of those, make sure that every referenced type has a matching entry in [`wrappers.js`](/qlkube/src/wrappers.js), and every resource needed as a subscription is listed in [`subscriptions.js`](/qlkube/src/subscriptions.js).
