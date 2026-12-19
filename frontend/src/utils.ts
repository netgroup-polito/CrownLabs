import type { Dispatch, ReactNode, SetStateAction } from 'react';
import type {
  EnvironmentType,
  InstanceStatusPhase,
  SharedVolumeStatusPhase,
} from './generated-types';
import { Role } from './generated-types';
import type { ContainerStartupOptionsForm } from './components/workspaces/ModalCreateTemplate/types';
import { VITE_APP_CUSTOM_RESOURCES } from './env';
export type someKeysOf<T> = { [key in keyof T]?: T[key] };
export enum WorkspaceRole {
  user = Role.User,
  manager = Role.Manager,
  candidate = Role.Candidate,
}
export type BadgeSize = 'small' | 'middle' | 'large';
export type User = { tenantId: string; tenantNamespace: string };
export type BoxHeaderSize = 'small' | 'middle' | 'large';
export type Workspace = {
  name: string;
  namespace: string;
  prettyName: string;
  role: WorkspaceRole;
  templates?: Array<Template>;
  waitingTenants?: number;
  /** the QueueReady condition, set by the operator only if the workspace has a job queue */
  jobQueue?: { ready: boolean; message: string };
};
export type Resources = {
  cpu: number;
  disk: string;
  memory: string;
  reservedCPUPercentage?: number;
  otherResources?: Record<string, number> | null;
};
export type TemplateEnvironment = {
  name: string;
  guiEnabled: boolean;
  persistent: boolean;
  environmentType?: EnvironmentType;
  resources: Resources;
  image: string;
  mountMyDriveVolume?: boolean;
  sharedVolumeMounts: Array<{
    name: string;
    namespace: string;
    mountPath: string;
    readOnly: boolean;
  }>;
  rewriteUrl?: boolean;
  containerStartupOptions?: ContainerStartupOptionsForm;
  storageClassName?: string;
  disableControls?: boolean;
};

export type InstanceResources = {
  cpu: number;
  memory: number;
  disk: number;
  otherResources?: Record<string, number>;
};

export type InstanceEnvironment = {
  name: string;
  phase?: InstanceStatusPhase;
  ip?: string;
  guiEnabled?: boolean;
  persistent?: boolean;
  environmentType?: EnvironmentType;
  quota: InstanceResources;
};

export type Template = {
  id: string;
  name: string;
  description?: string;
  gui: boolean;
  persistent: boolean;
  nodeSelector?: Record<string, string>;
  resources: Resources;
  instances: Array<Instance>;
  workspaceName: string;
  workspaceNamespace: string;
  /** whether public exposure is allowed by the template */
  allowPublicExposure: boolean;
  environmentList: Array<TemplateEnvironment>;
  hasMultipleEnvironments: boolean;
  cleanup?: {
    deleteAfterCreation?: string;
    stopAfterInactivity?: string;
    deleteAfterInactivity?: string;
  };
  otherResources?: Record<string, number> | null;
};

/** The job section of a Template: jobs can be started only if it is set. */
export type TemplateJob = {
  /** the persistent Container or Standalone environment a job copies */
  environmentName: string;
  /** whether a job may set its own arguments */
  editable: boolean;
  /** absent (undefined) and empty are different: absent keeps the arguments of the environment */
  args?: string[];
  maxRunTime?: string;
  resources?: Record<string, string>;
};

export type Instance = {
  id: string;
  gui: boolean;
  templateId: string;
  templateName: string;
  templatePrettyName: string;
  persistent: boolean;
  tenantId: string;
  tenantDisplayName: string;
  tenantNamespace: string;
  environmentType: EnvironmentType;
  name: string;
  prettyName: string;
  ip: string;
  status: InstanceStatusPhase;
  url: string | null;
  timeStamp: string;
  lastActivity: string;
  workspaceName: string;
  workspacePrettyName?: string;
  running: boolean;
  nodeSelector?: Record<string, string>;
  nodeName?: string;
  myDriveUrl: string;
  publicExposure?: PublicExposure;
  /** whether public exposure is allowed by the template */
  allowPublicExposure: boolean;
  environments?: Array<InstanceEnvironment>;
  hasMultipleEnvironments?: boolean;
  resources: InstanceResources;
  lastPoweredOffTimestamp: string;
  cleanup?: {
    deleteAfterCreation?: string;
    stopAfterInactivity?: string;
    deleteAfterInactivity?: string;
  };
  /** the job section of the Template of the instance */
  job?: TemplateJob;
};

export type SharedVolume = {
  id: string;
  name: string;
  prettyName: string;
  size: string;
  phase: SharedVolumeStatusPhase;
  timeStamp: string;
  namespace: string;
};

export type PublicExposure = {
  externalIP: string;
  phase: InstanceStatusPhase;
  ports: Array<PortListItem>;
};

export type PortListItem = {
  name?: string;
  port: string;
  targetPort: number;
  protocol?: 'TCP' | 'UDP' | 'SCTP';
  // Additional fields to track desired vs actual ports
  _actualPort?: string;
  _desiredPort?: string;
  // New fields to preserve spec vs status information
  isAutoPort?: boolean;
  specPort?: number;
};

export enum LinkPosition {
  MenuButton,
  NavbarButton,
  Hidden,
  WebSSH,
}

export enum WorkspacesAvailableAction {
  None,
  Join,
  AskToJoin,
  Waiting,
}

export type WorkspacesAvailable = {
  name: string;
  prettyName: string;
  role: WorkspaceRole | null;
  action?: WorkspacesAvailableAction;
};

export const generateAvatarUrl = (style: string, seed: string) => {
  return `https://api.dicebear.com/8.x/${style}/svg?seed=${stringHash(seed)}`;
};

export const stringHash = (s: string) => {
  return s.split('').reduce((a, b) => {
    a = (a << 5) - a + b.charCodeAt(0);
    return a & a;
  }, 0);
};

export type RouteData = {
  name: string;
  path: string;
  navbarMenuIcon?: ReactNode;
  onClick?: () => void;
  loading?: boolean;
};

export type RouteDescriptor = {
  route: RouteData;
  content?: ReactNode;
  linkPosition: LinkPosition;
  requiredGroups?: string[];
};

export function multiStringIncludes(needle: string, ...haystack: string[]) {
  needle = needle.toLowerCase().replace(/\s/g, '');
  const concatenatedString = haystack.join('').toLowerCase().replace(/\s/g, '');

  return concatenatedString.includes(needle);
}

/**
 * Create a callback that can be used to set a list state, by toggling the presence of the list of a given value.
 * @param setList the setter for the list
 * @param create specify if the returned function is used to create a new instance or not
 * @returns a callback which accepts a value and toggles the presence of that value in the list
 */
export function makeListToggler<T>(
  setList: Dispatch<SetStateAction<Array<T>>>,
): (value: T, create: boolean) => void {
  return (value: T, create: boolean) => {
    setList(list =>
      list.includes(value)
        ? create
          ? list
          : list.filter(v => v !== value)
        : [...list, value],
    );
  };
}

export const JSONDeepCopy = <T>(obj: T) =>
  obj && (JSON.parse(JSON.stringify(obj)) as T);

export function formatRelativeDate(value?: string, now = new Date()): string {
  if (!value) return '-';

  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return '-';

  const today = new Date(now.getFullYear(), now.getMonth(), now.getDate());
  const targetDay = new Date(
    date.getFullYear(),
    date.getMonth(),
    date.getDate(),
  );
  const diffDays = Math.floor(
    (today.getTime() - targetDay.getTime()) / 86400000,
  );

  if (diffDays <= 0) return 'Today';
  if (diffDays === 1) return 'Yesterday';
  if (diffDays < 30) return `${diffDays} days ago`;

  const years =
    today.getFullYear() -
    targetDay.getFullYear() -
    (today.getMonth() < targetDay.getMonth() ||
    (today.getMonth() === targetDay.getMonth() &&
      today.getDate() < targetDay.getDate())
      ? 1
      : 0);

  if (years > 0) return `${years} ${years === 1 ? 'year' : 'years'} ago`;

  const months =
    today.getFullYear() * 12 +
    today.getMonth() -
    (targetDay.getFullYear() * 12 + targetDay.getMonth()) -
    (today.getDate() < targetDay.getDate() ? 1 : 0);

  const normalizedMonths = Math.max(1, months);
  return `${normalizedMonths} ${
    normalizedMonths === 1 ? 'month' : 'months'
  } ago`;
}

export type WorkspaceEntry = { role: Role; name: string };

export type UserAccountPage = {
  key: string;
  userid: string;
  name: string;
  surname: string;
  email: string;
  currentRole?: string;
  workspaces?: WorkspaceEntry[];
};

export type Tenant = {
  key: string;
  userid: string;
  name: string;
  surname: string;
  email: string;
  workspaces: WorkspaceEntry[];
  creationDate?: string;
  lastLogin?: string;
  labels?: Record<string, string>;
  personalWorkspace?: boolean;
};

export function makeRandomDigits(value: number) {
  return Math.random().toFixed(value).replace('0.', '');
}

export function filterUser(user: UserAccountPage, value: string) {
  return multiStringIncludes(
    value,
    user.name,
    user.surname,
    user.userid,
    user.userid,
  );
}

/**
 * Find the key for a given value of an Enum.
 * @param obj the enumeration
 * @param value the value of the enumeration
 * @returns the (first) key corresponding to the passed value or undefined
 */
export const findKeyByValue = <T, K extends keyof unknown>(
  obj: Record<K, T>,
  value: T,
): K | undefined => (Object.keys(obj) as K[]).find(key => obj[key] === value);

/**
 * Converts a string in k8s Resource.Quantity format to a number in GiB.
 * @param sizeStr the string to convert (e.g. '2048Mi')
 * @returns the number that represents the passed quantity in GiB (e.g. 2)
 */
export const convertToGiB = (sizeStr: string): number => {
  const match = sizeStr
    .trim()
    .match(/^(\d+(?:\.\d+)?)(?:(Ki|Mi|Gi|Ti|K|M|G|T)B?)?$/i);
  if (!match) {
    throw new Error('Invalid size string');
  }

  const [, valueStr, unitRaw] = match;
  const value = Number.parseFloat(valueStr);
  const round2 = (n: number) => Math.round(n * 100) / 100;
  // A quantity without a unit is expressed in bytes (e.g. an unset field is serialized as '0')
  if (!unitRaw) {
    return round2(value / (1024 * 1024 * 1024));
  }
  // Strip trailing 'i' and uppercase to normalise both X and Xi to the same prefix
  const unit = unitRaw.replace(/i$/i, '').toUpperCase();

  switch (unit) {
    case 'G':
      return round2(value);
    case 'M':
      return round2(value / 1024);
    case 'K':
      return round2(value / (1024 * 1024));
    case 'T':
      return round2(value * 1024);
    default:
      throw new Error('Unsupported size unit');
  }
};

/**
 * Converts a string in k8s Resource.Quantity format to a number in GB.
 * @param sizeStr the string to convert (e.g. '2000M')
 * @returns the number that represents the passed quantity in GB (e.g. 2)
 */
export const convertToGB = (sizeStr: string): number => {
  return convertToGiB(sizeStr) * 1.073741824;
};

/**
 * Approximates a number to the n-th decimal place.
 * @param value the number to approximate
 * @param n the number of decimal places to keep
 * @returns the approximated number
 */
export const approximate = (value: number, n: number): number => {
  const factor = Math.pow(10, n);
  return Math.round(value * factor) / factor;
};

export const camelize = (str: string) =>
  str
    .replace(/(?:^\w|[A-Z]|\b\w|\s+)/g, (match, index) =>
      +match === 0
        ? ''
        : index === 0
          ? match.toLowerCase()
          : match.toUpperCase(),
    )
    .replace(/-/g, '');

export const cleanupLabels = (s?: string) =>
  camelize(
    s?.replace('crownlabs.polito.it/', '').replace('crownlabsPolitoIt', '') ||
      '',
  );

export function enumKeyFromVal<T extends Record<string, string | number>>(
  enumObj: T,
  value: string | number,
): keyof T | undefined {
  return (Object.keys(enumObj) as (keyof T)[]).find(
    key => enumObj[key] === value,
  );
}

/**
 * Build YAML patch string for updating publicExposure ports on an Instance.
 * @param portsNormalized entries with name, targetPort, port, and protocol
 * @returns YAML patch string
 */
export function buildPublicExposurePatch(
  portsNormalized: Array<{
    name: string;
    targetPort: number;
    port: number;
    protocol: string;
  }>,
): string {
  // Handle empty ports array case - this will disable public exposure completely
  if (portsNormalized.length === 0) {
    return `apiVersion: crownlabs.polito.it/v1alpha2
kind: Instance
spec:
  publicExposure:
    ports: []`;
  }

  // Ensure all required fields are present according to CRD and sanitize names
  const portsFormatted = portsNormalized.map(p => ({
    // Sanitize name: replace spaces with hyphens and remove special characters
    name: p.name
      .trim()
      .replace(/\s+/g, '-') // Replace one or more spaces with single hyphen
      .replace(/[^a-zA-Z0-9-]/g, '') // Remove any non-alphanumeric characters except hyphens
      .toLowerCase(), // Convert to lowercase for consistency
    targetPort: p.targetPort,
    port: p.port,
    protocol: p.protocol.toUpperCase(), // Ensure uppercase protocol
  }));

  // Build YAML string with correct indentation (names are now sanitized, no quotes needed)
  const yamlPorts = portsFormatted
    .map(p => {
      return `    - name: ${p.name}
      targetPort: ${p.targetPort}
      port: ${p.port}
      protocol: ${p.protocol}`;
    })
    .join('\n');

  const finalPatch = `apiVersion: crownlabs.polito.it/v1alpha2
kind: Instance
spec:
  publicExposure:
    ports:
${yamlPorts}`;

  return finalPatch;
}

/**
 * Parses the custom resources JSON configuration from the environment (Vite or Helm ConfigMap).
 */
const getCustomResourcesConfig = (): Record<string, string> => {
  if (!VITE_APP_CUSTOM_RESOURCES) {
    return {};
  }
  try {
    return JSON.parse(VITE_APP_CUSTOM_RESOURCES);
  } catch (error) {
    console.error(
      'Error parsing VITE_APP_CUSTOM_RESOURCES configuration:',
      error,
    );
    return {};
  }
};

/**
 * Converts a camelCase or partial key (e.g., nvidiaComGpu) back to
 * its original Kubernetes standard key format (e.g., nvidia.com/gpu).
 */
export const getOriginalK8sKey = (key: string): string => {
  const customResources = getCustomResourcesConfig();

  for (const originalK8sKey of Object.keys(customResources)) {
    // Dynamically convert Kubernetes key format (e.g., nvidia.com/gpu) to qlkube camelCase (e.g., nvidiaComGpu)
    const computedCamelCase = originalK8sKey.replace(
      /([./])([a-z])/g,
      (_, __, letter) => letter.toUpperCase(),
    );

    if (key === originalK8sKey || key === computedCamelCase) {
      return originalK8sKey;
    }
  }
  return key;
};

/**
 * Converts a standard Kubernetes key format (e.g., nvidia.com/gpu)
 * to its qlkube camelCase counterpart (e.g., nvidiaComGpu).
 */
export const getCamelCaseKey = (key: string): string => {
  const customResources = getCustomResourcesConfig();

  for (const originalK8sKey of Object.keys(customResources)) {
    if (key === originalK8sKey) {
      return originalK8sKey.replace(/([./])([a-z])/g, (_, __, letter) =>
        letter.toUpperCase(),
      );
    }
  }
  // Fallback: apply the regex transformation directly if the key is not in config
  return key.replace(/([./])([a-z])/g, (_, __, letter) => letter.toUpperCase());
};

/**
 * Safely maps any resource key format (K8s or camelCase) to its
 * configured human-readable label (e.g., "NVIDIA GPU"). Fallback to uppercase key.
 */
export const formatExtendedResourceLabel = (key: string): string => {
  const customResources = getCustomResourcesConfig();

  // Clean input key from any non-alphanumeric characters and lowercase it (e.g. "nvidiaComGpu" -> "nvidiacomgpu")
  const cleanKey = key.replace(/[^a-zA-Z0-9]/g, '').toLowerCase();

  for (const [k8sKey, label] of Object.entries(customResources)) {
    // Clean the K8s key in the same way (e.g. "nvidia.com/gpu" -> "nvidiacomgpu")
    const cleanK8s = k8sKey.replace(/[^a-zA-Z0-9]/g, '').toLowerCase();

    if (cleanK8s === cleanKey || k8sKey.toLowerCase() === key.toLowerCase()) {
      return label;
    }
  }

  // Fallback behavior: if the key is not in the map, return it in uppercase
  return key.toUpperCase();
};
