# CrownLabs frontend

This file describes the logical flow, structure, and general coding guidelines of the CrownLabs frontend.

## Frontend Logic

The CrownLabs frontend is implemented as a **Single Page Application (SPA)** in charge of rendering the user interface, managing client-side state.
We present in the following its main operational workflows: (1) user authentication through **Keycloak**, (2) resource management via the **GraphQL** API layer, and (3) secure access to remote environments across the **Gateway API Data Plane**.

### Scenario 1: Login and Authentication

CrownLabs is a **SPA**, hence a webserver in CrownLabs will always return the initial assets to the client (HTML, CSS, JS, etc.), without requiring any authentication.
When loading the initial assets, the JavaScript code runs in the user's browser and detects whether the user is already authenticated or not; if it cannot found a valid session or an active token, it triggers the OIDC authentication procedure with **Keycloak**.

Main interacting elements:
* **Browser:** The user browser executes the SPA's JavaScript code, managing state, routing, and rendering.
* **Web Server:** Delivers the static frontend application files.
* **Keycloak:** Acts as the *Identity & Authorization Server*, handling login, SSO sessions, and JWT token issuance.

```mermaid
sequenceDiagram
    actor User
    participant Browser as Browser<br/>(SPA Client)
    participant Server as Web Server<br/>(Assets)
    participant Keycloak as Keycloak<br/>(OIDC Provider)

    User->>Browser: Navigate to crownlabs.polito.it/app
    Browser->>Server: Request web assets
    Server-->>Browser: Return HTML, CSS, and JS bundle
    Browser->>Browser: Execute JS bundle and initialize SPA
    Browser->>Browser: Check for active token / valid session

    opt User is not authenticated
        Browser->>Keycloak: Redirect to Keycloak
        Keycloak-->>Browser: Return login page
        Browser-->>User: Display login form
        User->>Browser: Enter credentials
        Browser->>Keycloak: Submit credentials
        Keycloak->>Keycloak: Verify credentials
        Keycloak-->>Browser: Redirect to Callback URL with Authorization Code
        Browser->>Keycloak: Exchange Authorization Code for tokens
        Keycloak-->>Browser: Return Access, Refresh, and ID Tokens
        Browser->>Browser: Store/manage tokens in session memory
        Note over User,Keycloak: Authentication successful
    end

    Browser->>Browser: Render SPA user interface (UI)
    Browser-->>User: Display CrownLabs main page
```

### Scenario 2: GraphQL Operations

This workflow describes how the User can read, modify, or subscribe to the state of Kubernetes resources via the GraphQL endpoint.
Each GraphQL request carries the `Bearer Token` to enable identity validation and permission checks across the chain. Therefore, the User must already be authenticated.

**Note**: The GraphQL playground is available at [https://crownlabs.polito.it/graph](https://crownlabs.polito.it/graph).

Main interacting elements:

* **QLKube**: GraphQL layer that translates frontend queries and mutations into Kubernetes API operations using the user's Bearer Token. For subscriptions, it validates user access and filters events from its Kubernetes watch stream, forwarding only resources the user is permitted to see.

* **Kubernetes API Server**: Core cluster component that validates tokens, exposes, streams events, and persists the state of Kubernetes resources.

* **Gateway API Plane**: Entry point for the traffic; handles routing (HTTP/WebSocket) and network policies.

```mermaid
sequenceDiagram
    actor User
    participant Browser as User Browser
    participant LB as Gateway API Plane
    participant GraphQL as QLKube
    participant APIServer as Kubernetes API Server

    Note over GraphQL,APIServer: QLKube Startup
    GraphQL->>APIServer: Watch Kubernetes resources (with QLKube ServiceAccount Token)
    APIServer->>APIServer: Validate QLKube token 
    APIServer-->>GraphQL: Open QLKube watch channel (stream cluster resource events)

    Note over User,LB: User must be authenticated with a valid Bearer Token (see Scenario 1)

    alt Query or Mutation 
        User->>Browser: Perform UI action (read or write)
        Browser->>LB: HTTP POST /graph (Query/Mutation + Authorization: Bearer <token>)
        LB->>GraphQL: Route /graph request
        Note over GraphQL,APIServer: QLKube may split a single user request into multiple Kubernetes API calls
        loop For each Kubernetes API call needed to fulfill the user request
            GraphQL->>APIServer: Query or update Kubernetes resources (forward User Bearer Token)
            APIServer->>APIServer: Validate User token
            APIServer-->>GraphQL: Return resource data or operation result
        end
        GraphQL->>GraphQL: Convert Kubernetes API response to GraphQL format
        GraphQL-->>LB: Return GraphQL payload
        LB-->>Browser: Forward GraphQL response
        Browser-->>User: Display updated state
    else Subscription (Real-time Updates)
        User->>Browser: Open view requiring live updates
        Browser->>LB: WebSocket /graph (Subscription + Authorization: Bearer <token>)
        LB->>GraphQL: Route /graph connection
        GraphQL->>APIServer: Validate User access (forward User Bearer Token)
        APIServer->>APIServer: Validate User token
        APIServer-->>GraphQL: Confirm User access
        GraphQL-->>LB: Open subscription channel
        LB-->>Browser: Establish WebSocket stream
        loop On Resource State Change
            APIServer-->>GraphQL: Push resource event via QLKube watch channel
            GraphQL->>GraphQL: Filter event according to User permissions
            GraphQL->>GraphQL: Convert Kubernetes API response to GraphQL format
            GraphQL-->>LB: Push filtered GraphQL subscription event
            LB-->>Browser: Forward event payload
            Browser-->>User: Update UI in real-time
        end
    end
```

### Scenario 3: Accessing a Remote Instance

CrownLabs frontend provides **two main ways** to access a remote instance (e.g., a VM):

- **Web GUI Mode:** *(see point 3A below)* the browser opens the instance-provided web interface, such as VS Code or the distro's GNOME remote desktop.
- **Web SSH:** *(see point 3B below)* the browser opens a WebSocket connection routed to the `/webssh` gateway endpoint; the Bastion service validates the session/token and establishes SSH access to the selected instance.

**Note**: CrownLabs provides also a [direct SSH connection](#environment-ip-resolution--ssh-access) bypassing the frontend. 

Main interacting elements:
- **Gateway API Data Plane:** Entry point for the traffic; enforces *Security Policies* (for Web GUI) and routes traffic.
- **Kubernetes API Server**: Core cluster component that validates tokens, exposes, streams events, and persists the state of Kubernetes resources.
- **Keycloak:** Acts as the *Identity & Authorization Server*, handling login, SSO sessions, and JWT token issuance.
- **Instance Environment:** The virtual environment that exposes the remote desktop/web frontend or SSH target.
- **Bastion WebSSH:** Intermediary service that enforces access policies and establishes the SSH session to the target instance.

**3A. Web GUI Mode Access (`/instance/<uuid>/<env>`)**

The following picture shows the traffic routing and integrated **OIDC Authentication Flow** managed by the **Gateway API Plane** and **Keycloak** when accessing the graphical web interface of an instance.

```mermaid
sequenceDiagram
    actor User
    participant Browser as User Browser
    participant LB as Gateway API Plane
    participant Keycloak as Keycloak<br/>(OIDC Provider)
    participant Instance as Instance Environment

    User->>Browser: Choose "Connect to the GUI"
    Browser->>LB: HTTP GET /instance/<uuid>/<env>
    LB->>LB: Enforce Security Policy (check session/token)

    alt User is not authenticated or token is invalid
        LB->>Keycloak: Redirect to Keycloak login page
        Keycloak-->>Browser: Return login page
        Browser-->>User: Display login form
        User->>Browser: Enter credentials
        Browser->>Keycloak: Submit credentials
        Keycloak->>Keycloak: Verify credentials
        Keycloak-->>LB: Redirect to Gateway callback route with Authorization Code
        LB->>Keycloak: Exchange Authorization Code for tokens
        Keycloak-->>LB: Return Access, Refresh, and ID Tokens
        LB-->>Browser: Set session cookie and redirect to original URL
        Browser->>LB: Retry HTTP GET /instance/<uuid>/<env> (authenticated)
        LB->>LB: Validate session/token
    end

    LB->>Instance: Route request to /instance/<uuid>/<env>
    Instance-->>LB: Return instance-provided frontend
    LB-->>Browser: Forward response
    Browser-->>User: Display instance-provided frontend (e.g., remote desktop)
```

**3B. Web SSH Access (`/app/instance/<uuid>/<env>/ssh`)**

The following picture shows the WebSocket connection flow through the **Gateway API Plane** to the **Bastion WebSSH** service. The terminal window and WebSocket connection open immediately; the Bastion forwards the user's token to the Kubernetes API Server for validation. If authentication fails, SSH session establishment fails and the terminal displays the connection error, without an interactive login redirect.

```mermaid
sequenceDiagram
    actor User
    participant Browser as User Browser
    participant LB as Gateway API Plane
    participant Bastion as Bastion WebSSH
    participant APIServer as Kubernetes API Server
    participant Instance as Instance Environment

    User->>Browser: Choose "Connect through SSH"
    Browser->>Browser: Resolve /app/instance/<uuid>/<env>/ssh & mount SSHTerminal
    Browser->>LB: Open WebSocket to /webssh (via SSHTerminal)
    LB->>Bastion: Route WebSocket connection to /webssh
    Bastion-->>LB: Open Websocket connection
    LB-->>Browser: Establish WebSocket connection
    Browser-->>User: Display SSH terminal window
    Browser-->>Bastion: Send User Bearer Token
    Bastion->>APIServer: Forward User Bearer Token for validation
    APIServer->>APIServer: Validate User token
    APIServer-->>Bastion: Return token validation result

    alt Token is valid and user is authorized
        Bastion->>Instance: Establish SSH session
        Instance-->>Bastion: Open terminal stream
        Bastion-->>Browser: Stream terminal session
        Browser-->>User: Display remote terminal
    else User is not authenticated
        Bastion-->>Browser: Send SSH connection failure and close Websocket
        Browser-->>User: Display "Failed to establish SSH connection. Connection closed." in terminal
    end
```

## Development

### Local setup

Before starting, set the necessary environment variables either using a `.env` file (preferred on windows) or by defining them on your local machine. To setup the repo, use the following commands.

```bash
# install necessary packages
npm install

# To run the app locally
npm start

# To build the app locally
npm build-app

```

After the setup is complete, if you start the app locally and see the apiserver url on the home page everything is working fine.

### Project structure

Our frontend is a [React](https://it.reactjs.org/) application. We use [antd](https://ant.design/) as the main component library and [Tailwind](https://tailwindcss.com/) utilities to handle specific css scenarios (padding and margin). We chose to use [Typescript](https://www.typescriptlang.org/) to have a bettere development experience.

The application is made to be deployed using docker and can be hosted on a custom subroute. The application takes some environment variables, each needs to have the `REACT_APP_CROWNLABS` prefix. In order to define environment variables at container run-time they need to be defined on the `window` object in the `public/config.js` file.


### Folder structure

```text
frontend/
├── .husky/                  # Git hooks
├── deploy/frontend-app/     # Helm chart and Kubernetes templates
├── public/                  # Static assets
└── src/                     # React application source
    ├── assets/              # Images and icons
    ├── components/          # UI grouped in accountPage/, activePage/, common/,
    │                        # debug/, misc/, shared/, tenants/, workspaces/
    ├── contexts/            # React contexts and providers
    ├── errorHandling/       # ErrorHandler/ and RenderErrorHandler/ components
    ├── graphql-components/  # Apollo setup, fragments/, mutation/, query/, subscription/
    ├── theming/             # Themes and global styles
    └── utils/               # Shared utility functions
```

The application entry point is `src/index.tsx`. `package.json` and `vite.config.ts` define the dependencies, scripts, and Vite configuration; `Dockerfile` builds the frontend image, and `nginx.conf.tmpl` configures the web server.

### CI checks

We use ESLint to enforce linting and code quality. We use Prettier to have a uniform code style. These checks are enforced by a GitHub Action run on PRs. Also locally a pre-commit hook written with [husky](https://typicode.github.io/husky/#/) uses [lint-staged](https://github.com/okonet/lint-staged) to format and check files in the staging area before each commit.

Be sure to add the following to `~/.config/husky/init.sh` if you're using `nvm` (which is strongly advised)

```sh
export NVM_DIR="$HOME/.nvm"
[ -s "$NVM_DIR/nvm.sh" ] && \. "$NVM_DIR/nvm.sh"
```

### Coding guidelines

We define some coding guidelines to ease the collaboration in our team and to ease the review process.

**Component directory organization**

Each UI component lives in its own folder under `src/components`, for example:

- `Example.tsx` - component definition
- `Exmaple.css` - css specific code for component
- `index.ts` - utility file to shorten component import statement in other files

**Component conventions**

Each component file needs to host a single component and needs to have the following structure:

- import declarations (when you can use non-default imports use them to reduce bundle size)
- general constant declarations for the components (if needed)
- component props interface with the name `${ComponentName}Props` (if needed)
- functional component declaration

Additionally:

- if a task (like manipulating dynamic elements, animations, resizing) can be **_easily_** implemented using tailwind/css follow that implementation instead of relying on React/TS
- have jsx only inside the return statement of the component

  - Invalid:

  ```ts
  const Example: FC<IExampleProps> = ({ ...props }) => {
    const { text, disabled, onClick, size, specialCSS } = props;
    // do not have jsx outside the return
    const content = <h5 className={specialCSS ? 'rainbow-text' : ''}>{text}</h5>

    return (
    <Button
        disabled={disabled}
        size={size}
        onClick={onClick}
        type="primary"
        className="p-10"
    >
        {content}
    </Button>
  );
  ```

  - Accepted:

  ```tsx
  const Example: FC<IExampleProps> = ({ ...props }) => {
    const { text, disabled, onClick, size, specialCSS } = props;

    return (
    <Button
        disabled={disabled}
        size={size}
        onClick={onClick}
        type="primary"
        className="p-10"
    >
        <h5 className={specialCSS ? 'rainbow-text' : ''}>{text}</h5>
    </Button>
  );
  ```

## Environment IP Resolution & SSH Access

Instance IP addresses and SSH access instructions are handled through a joint backend-frontend workflow:

### Backend IP Resolution
1. **IP Field Population**: The Instance Operator resolves the internal VMI or container Pod IP address (`GetEnvironmentResolvedIP`) and populates the `ip` field under `status.environments[]` in the `Instance` Custom Resource status.

### Frontend SSH Command Generation
1. **Direct SSH Connection**: In the SSH modal (`SSHModalContent`), the frontend reads `env.ip` and dynamically constructs the copyable SSH command:
   ```bash
   ssh -J bastion@${VITE_APP_CROWNLABS_BASTION_HOST} crownlabs@${env.ip}
   ```
2. **WebSSH Connection**: For in-browser SSH sessions, the frontend builds the URL `/instance/${namespace}/${name}/${envName}/ssh`, launching the WebSSH terminal component (`SSHTerminal`) which connects via WebSockets to the Bastion service exposed on `/webssh`.

## Kubernetes cluster templates

Deploy the cluster-aware CRDs and GraphQL schema before this frontend: the
shared template fragment requests `cluster.workersCount` for all environments.
The instance operator and ClusterFlavor catalog publisher come from the
cluster-in-cluster backend.

Template and instance resource summaries, including quota prechecks, count CPU
and RAM for all workers. These are worker-only estimates: the flavor's
control-plane and storage allocations are not exposed by the catalog, and
Kubernetes remains authoritative for resource quota enforcement.

Cluster GUI/SSH/kubeconfig access and stop/restart are not implemented by the
current backend. The editor hides unsupported environment controls (storing
disabled flags such as `guiEnabled: false`, `persistent: false`, and
`mountMyDriveVolume: false` on the environment); templates containing a cluster
disable inactivity cleanup, public port exposure, and node selection, while
preserving maximum-lifetime cleanup. Instance actions derive availability
directly from the template and environment flags (plus SSH support), so
supported VM connections and persistence controls remain available in mixed
instances. Cluster instances can still be monitored and deleted.

## Useful links

- [Useful answer for deploying react app on subroute](https://stackoverflow.com/questions/49429906/how-should-i-configure-create-react-app-to-serve-app-from-subdirectory/58508562#58508562)
