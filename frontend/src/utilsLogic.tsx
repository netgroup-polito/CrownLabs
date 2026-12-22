import {
  CheckCircleOutlined,
  ExclamationCircleOutlined,
} from '@ant-design/icons';
import type { FetchResult, MutationFunctionOptions } from '@apollo/client';
import { Button } from 'antd';
import { type Dispatch, type SetStateAction } from 'react';
import type {
  ApplyInstanceMutation,
  Exact,
  ItPolitoCrownlabsV1alpha1Workspace,
  ItPolitoCrownlabsV1alpha2Instance,
  ItPolitoCrownlabsV1alpha2SharedVolume,
  ItPolitoCrownlabsV1alpha2Template,
  Maybe,
  OwnedInstancesQuery,
  TenantsQuery,
  UpdatedOwnedInstancesSubscriptionResult,
  WorkspacesListItem,
} from './generated-types';
import {
  AutoEnroll,
  EnvironmentType,
  GuiMode,
  type InstanceStatusPublicExposurePhase,
  InstanceStatusPhase,
  SharedVolumeStatusPhase,
  Role,
  UpdateType,
} from './generated-types';
import { BASE_URL } from './env';
import { getInstancePatchJson } from './graphql-components/utils';
import {
  convertToGiB,
  WorkspaceRole,
  WorkspacesAvailableAction,
  getOriginalK8sKey,
} from './utils';
import type {
  Instance,
  InstanceEnvironment,
  PortListItem,
  SharedVolume,
  Template,
  Workspace,
  WorkspacesAvailable,
  PublicExposure,
  Tenant,
} from './utils';
import type { DeepPartial } from '@apollo/client/utilities';
import type { JointContent } from 'antd/lib/message/interface';
import type { Notifier } from './contexts/TenantContext';

type Nullable<T> = T | null | undefined;

export enum SubObjType {
  Deletion,
  UpdatedInfo,
  PrettyName,
  Addition,
  Drop,
  PublicExposureChange,
}
interface ItPolitoCrownlabsV1alpha2TemplateAlias {
  original: Nullable<DeepPartial<ItPolitoCrownlabsV1alpha2Template>>;
  alias: {
    name: string;
    id: string;
  };
}

// Helper to extract and normalize otherResources as Objects
const parseOtherResources = (
  rawOther?: Record<string, number>,
): Record<string, number> => {
  if (!rawOther) return {};
  const parsed: Record<string, number> = {};

  Object.entries(rawOther).forEach(([k, v]) => {
    if (k && v != null) {
      const k8sKey = getOriginalK8sKey(k);
      parsed[k8sKey] = (parsed[k8sKey] || 0) + (Number(v) || 0);
    }
  });

  return parsed;
};

// Mirrors EffectiveGuiMode of the instance operator: guiMode when set, otherwise Web if the
// legacy guiEnabled flag is true (the templates created before guiMode existed).
const effectiveGuiMode = (
  env?: { guiMode?: GuiMode | null; guiEnabled?: boolean | null } | null,
): GuiMode | undefined =>
  env?.guiMode ?? (env?.guiEnabled ? GuiMode.Web : undefined);

export const makeGuiTemplate = (
  tq: ItPolitoCrownlabsV1alpha2TemplateAlias,
): Template => {
  if (!tq.original) {
    throw new Error(
      'makeGuiTemplate() error: a required parameter is undefined',
    );
  }

  const environmentList = tq.original.spec?.environmentList ?? [];
  const hasMultipleEnvironments = environmentList.length > 1;

  const hasGUI = environmentList.some(env => effectiveGuiMode(env));
  const hasPersistent = environmentList.some(env => env?.persistent);

  // Aggregate Resources from Environments of template
  const aggregatedResources = environmentList.reduce(
    (acc, env) => {
      if (env?.resources) {
        acc.cpu += env.resources.cpu ?? 0;
        acc.memorySum += env.resources.memory
          ? convertToGiB(env.resources.memory)
          : 0;
        acc.diskSum += env.resources.disk
          ? convertToGiB(env.resources.disk)
          : 0;

        const envOther = parseOtherResources(env.resources?.otherResources);
        Object.entries(envOther).forEach(([k, v]) => {
          acc.otherResources[k] = (acc.otherResources[k] || 0) + v;
        });
      }
      return acc;
    },
    {
      cpu: 0,
      memorySum: 0,
      diskSum: 0,
      otherResources: {} as Record<string, number>,
    },
  );

  return {
    id: tq.alias.id ?? '',
    name: tq.alias.name ?? '',
    gui: hasGUI,
    description: tq.original.spec?.description ?? '',
    cleanup: {
      deleteAfterCreation:
        tq.original.spec?.cleanup?.deleteAfterCreation ?? 'never',
      stopAfterInactivity:
        tq.original.spec?.cleanup?.stopAfterInactivity ?? 'never',
      deleteAfterInactivity:
        tq.original.spec?.cleanup?.deleteAfterInactivity ?? 'never',
    },
    persistent: hasPersistent,
    nodeSelector: tq.original.spec?.nodeSelector,
    resources: {
      cpu: aggregatedResources.cpu,
      memory:
        aggregatedResources.memorySum > 0
          ? `${aggregatedResources.memorySum}G`
          : '',
      disk:
        aggregatedResources.diskSum > 0
          ? `${aggregatedResources.diskSum}G`
          : '0G',
      otherResources: aggregatedResources.otherResources,
    },
    environmentList: environmentList.map(env => ({
      name: env?.name ?? '',
      guiMode: effectiveGuiMode(env),
      disableControls: env?.disableControls ?? undefined,
      containerStartupOptions: env?.containerStartupOptions ?? undefined,
      storageClassName: env?.storageClassName,
      rewriteUrl: !!env?.rewriteURL,
      persistent: !!env?.persistent,
      environmentType: env?.environmentType,
      mountMyDriveVolume: env?.mountMyDriveVolume ?? true,
      image: env?.image ?? '',
      sharedVolumeMounts:
        env?.sharedVolumeMounts
          ?.filter(svm => svm != null)
          .map(svm => ({
            name: svm?.sharedVolume?.name ?? '',
            namespace: svm?.sharedVolume?.namespace ?? '',
            mountPath: svm.mountPath ?? '',
            readOnly: svm.readOnly ?? false,
          })) ?? [],
      resources: {
        cpu: env?.resources?.cpu ?? 0,
        memory: env?.resources?.memory ?? '',
        disk: env?.resources?.disk ?? '0Gi',
        reservedCPUPercentage: env?.resources?.reservedCPUPercentage ?? 50,
        otherResources: parseOtherResources(env?.resources?.otherResources),
      },
    })),
    hasMultipleEnvironments,
    workspaceName:
      tq.original.spec?.workspaceCrownlabsPolitoItWorkspaceRef?.name ?? '',
    instances: [],
    workspaceNamespace:
      'workspace-' +
      (tq.original.spec?.workspaceCrownlabsPolitoItWorkspaceRef?.name ?? ''),
    allowPublicExposure: tq.original.spec?.allowPublicExposure ?? false,
  } as Template;
};

export type InstanceLabels = {
  crownlabsPolitoItManagedBy?: string;
  crownlabsPolitoItPersistent?: string;
  crownlabsPolitoItTemplate?: string;
  crownlabsPolitoItWorkspace?: string;
};

export const getInstanceLabels = (
  i: DeepPartial<ItPolitoCrownlabsV1alpha2Instance>,
): InstanceLabels | undefined => i.metadata?.labels as InstanceLabels;

/** Gets the workspace name of an instance from its labels.
 * If not available, derives it from the template's namespace
 */
export function getInstanceWorkspaceName(
  instance: DeepPartial<ItPolitoCrownlabsV1alpha2Instance>,
): string {
  return (
    getInstanceLabels(instance)?.crownlabsPolitoItWorkspace ||
    instance?.spec?.templateCrownlabsPolitoItTemplateRef?.namespace?.slice(
      'workspace-'.length,
    ) ||
    ''
  );
}

/** Gets the template name of an instance from its labels.
 * If not available, derives it from the instance's spec.
 */
export function getInstanceTemplateName(
  instance: DeepPartial<ItPolitoCrownlabsV1alpha2Instance>,
): string {
  return (
    getInstanceLabels(instance)?.crownlabsPolitoItTemplate ||
    instance?.spec?.templateCrownlabsPolitoItTemplateRef?.name ||
    ''
  );
}

// Helper functions for type conversions
const safeInstanceStatusPhaseConversion = (
  phase: unknown,
): InstanceStatusPhase => {
  return (phase as InstanceStatusPhase) || InstanceStatusPhase.Running;
};

const safeSharedVolumeStatusPhaseConversion = (
  phase: unknown,
): SharedVolumeStatusPhase => {
  return (phase as SharedVolumeStatusPhase) || SharedVolumeStatusPhase.Empty;
};

const safeWorkspaceRoleConversion = (role: unknown): WorkspaceRole => {
  return (role as WorkspaceRole) || WorkspaceRole.user;
};

// Helper functions for public exposure logic
interface PublicExposurePort {
  name?: string;
  port?: number;
  targetPort?: number;
  protocol?: 'TCP' | 'UDP' | 'SCTP';
}

interface PublicExposureSpec {
  ports?: PublicExposurePort[];
}

interface PublicExposureStatus {
  externalIP?: string;
  phase?: InstanceStatusPublicExposurePhase;
  ports?: PublicExposurePort[];
}

const hasActivePublicExposure = (
  publicExposure: unknown,
  publicExposureStatus: unknown,
): boolean => {
  const spec = publicExposure as PublicExposureSpec;
  const status = publicExposureStatus as PublicExposureStatus;

  return Boolean(
    (spec?.ports && spec.ports.length > 0) ||
      (status?.ports &&
        status.ports.length > 0 &&
        safeInstanceStatusPhaseConversion(status.phase) !==
          InstanceStatusPhase.Off),
  );
};

const mapPortToPortListItem = (
  p: unknown,
  specPort?: unknown,
): PortListItem => {
  const port = p as PublicExposurePort;
  const spec = specPort as PublicExposurePort;

  // Use spec port information to preserve original user request
  // If specPort is 0, it means "Auto" was requested, so we preserve that info
  const isAutoPort = spec?.port === 0;

  return {
    name: port.name || '',
    port: port.port && port.port > 0 ? String(port.port) : '',
    targetPort: port.targetPort || 0,
    protocol: port.protocol || 'TCP',
    // Add metadata to distinguish between auto and manually requested ports
    isAutoPort: isAutoPort,
    specPort: spec?.port || 0, // Original spec.port value
  };
};

const buildPublicExposureObject = (
  publicExposure: unknown,
  publicExposureStatus: unknown,
): PublicExposure | undefined => {
  if (!hasActivePublicExposure(publicExposure, publicExposureStatus)) {
    return undefined;
  }

  const spec = publicExposure as PublicExposureSpec;
  const status = publicExposureStatus as PublicExposureStatus;

  // Normalize ports to [] if null/undefined
  const statusPorts = Array.isArray(status?.ports) ? status.ports : [];
  const specPorts = Array.isArray(spec?.ports) ? spec.ports : [];

  // Create a map for matching status ports with spec ports by targetPort
  const specPortsByTarget = new Map<number, PublicExposurePort>();
  specPorts.forEach(sp => {
    if (sp?.targetPort) {
      specPortsByTarget.set(sp.targetPort, sp);
    }
  });

  const portsToUse = statusPorts.length > 0 ? statusPorts : specPorts;

  return {
    externalIP: status?.externalIP || '',
    phase: safeInstanceStatusPhaseConversion(status?.phase),
    ports: portsToUse
      .filter((p): p is PublicExposurePort => p != null)
      .map(p => {
        // Find matching spec port by targetPort to preserve original spec.port info
        const matchingSpecPort = p.targetPort
          ? specPortsByTarget.get(p.targetPort)
          : undefined;
        return mapPortToPortListItem(p, matchingSpecPort);
      }),
  };
};

// Key of the instance label recording the graphical interface mode of the given environment, as
// exposed by qlkube, which converts the label keys to camelCase: e.g.,
// crownlabs.polito.it/gui-mode-my-vm becomes crownlabsPolitoItGuiModeMyVm.
const guiModeLabelKey = (environmentName: string) =>
  'crownlabsPolitoItGuiMode' +
  environmentName
    .split('-')
    .map(part => part.charAt(0).toUpperCase() + part.slice(1))
    .join('');

// Returns the graphical interface mode the environment was created with, which the instance
// operator records on the instance: the existing VMs do not follow the template changes.
// Falls back to the template mode if the label has not been written yet.
const getEnvironmentGuiMode = (
  instanceLabels: Record<string, string>,
  environmentName: string,
  templateGuiMode?: GuiMode | null,
): GuiMode | undefined => {
  switch (instanceLabels[guiModeLabelKey(environmentName)]) {
    case GuiMode.Native:
      return GuiMode.Native;
    case GuiMode.Web:
      return GuiMode.Web;
    case 'None':
      return undefined;
    default:
      return templateGuiMode ?? undefined;
  }
};

export const makeGuiInstance = (
  instance?: Nullable<DeepPartial<ItPolitoCrownlabsV1alpha2Instance>>,
): Instance => {
  if (!instance) {
    throw new Error(
      'makeGuiInstance() error: a required parameter is undefined',
    );
  }

  const { metadata, spec, status } = instance;
  const instanceLabels = (metadata?.labels ?? {}) as Record<string, string>;
  const { name, namespace: tenantNamespace, uid } = metadata ?? {};
  const { running, prettyName, publicExposure } = spec ?? {};
  const { publicExposure: publicExposureStatus } = status ?? {};

  // Template Info
  const templateSpec =
    spec?.templateCrownlabsPolitoItTemplateRef?.templateWrapper
      ?.itPolitoCrownlabsV1alpha2Template?.spec;
  const templatePrettyName = templateSpec?.prettyName || '';

  const templateName = getInstanceTemplateName(instance);

  // Workspace Info
  const workspaceName = getInstanceWorkspaceName(instance);

  // Tenant Info
  const { name: tenantName, tenantV1alpha2Wrapper } =
    spec?.tenantCrownlabsPolitoItTenantRef ?? {};
  const { firstName, lastName } =
    tenantV1alpha2Wrapper?.itPolitoCrownlabsV1alpha2Tenant?.spec ?? {};

  // Environments
  const templateEnvironmentList = templateSpec?.environmentList || [];
  const instanceStatusEnvironmentList = status?.environments || [];

  const environments =
    templateEnvironmentList.map(templateEnv => {
      const envStatus = instanceStatusEnvironmentList.find(
        env => env?.name === templateEnv?.name,
      );

      const parsedOther = parseOtherResources(
        templateEnv?.resources?.otherResources,
      );

      return {
        name: envStatus?.name ?? templateEnv?.name ?? '',
        phase: envStatus?.phase,
        ip: envStatus?.ip,
        vncEndpoint: envStatus?.vncEndpoint ?? undefined,
        guiMode: getEnvironmentGuiMode(
          instanceLabels,
          templateEnv?.name ?? '',
          effectiveGuiMode(templateEnv),
        ),
        persistent: templateEnv?.persistent ?? false,
        environmentType: templateEnv?.environmentType,
        quota: {
          cpu: templateEnv?.resources?.cpu || 0,
          memory: templateEnv?.resources?.memory
            ? convertToGiB(templateEnv?.resources?.memory)
            : 0,
          disk: templateEnv?.resources?.disk
            ? convertToGiB(templateEnv?.resources?.disk)
            : 0,
          otherResources: parsedOther,
        },
      } as InstanceEnvironment;
    }) ?? [];

  const hasMultipleEnvironments = environments.length > 1;

  // For backwards compatibility, use the first environment for main properties
  const primaryEnvironment = (templateEnvironmentList ?? [])[0] ?? {};
  const primaryStatus = environments[0];

  const { persistent, environmentType } = primaryEnvironment;

  // determine if public exposure is allowed from template spec
  const allowPublicExposure =
    spec?.templateCrownlabsPolitoItTemplateRef?.templateWrapper
      ?.itPolitoCrownlabsV1alpha2Template?.spec?.allowPublicExposure ?? false;

  const instanceID = tenantNamespace + '/' + metadata?.name;

  const publicExposureObj = buildPublicExposureObject(
    publicExposure,
    publicExposureStatus,
  );
  // Normalize ports to [] if null/undefined
  if (publicExposureObj && !publicExposureObj.ports) {
    publicExposureObj.ports = [];
  }

  return {
    id: instanceID,
    uid: uid ?? '',
    name: name || '',
    prettyName: prettyName || '',
    gui: !!primaryStatus?.guiMode,
    persistent: persistent || false,
    templatePrettyName: templatePrettyName,
    templateName: templateName,
    templateId: makeTemplateKey(templateName, workspaceName),
    environmentType: environmentType || EnvironmentType.CloudVm,
    ip: primaryStatus?.ip ?? '',
    status: safeInstanceStatusPhaseConversion(
      primaryStatus?.phase ?? status?.phase,
    ),
    url: status?.url || '',
    timeStamp: metadata?.creationTimestamp || '',
    lastActivity:
      (metadata?.annotations as Record<string, string> | undefined)?.[
        'crownlabsPolitoItLastActivity'
      ] || '',
    tenantId: tenantName || '',
    tenantNamespace: tenantNamespace || '',
    workspaceName: workspaceName,
    running: running || false,
    nodeName: status?.nodeName || '',
    nodeSelector: status?.nodeSelector,
    allowPublicExposure,
    tenantDisplayName: `${firstName}\n${lastName}`,
    myDriveUrl: '',
    publicExposure: publicExposureObj,
    environments: environments,
    hasMultipleEnvironments,
    resources: {
      cpu: environments.reduce((acc, env) => acc + env.quota.cpu, 0),
      memory: environments.reduce((acc, env) => acc + env.quota.memory, 0),
      disk: environments.reduce((acc, env) => acc + env.quota.disk, 0),
      otherResources: environments.reduce(
        (acc, env) => {
          if (env.quota.otherResources) {
            Object.entries(env.quota.otherResources).forEach(([key, val]) => {
              const k8sKey = getOriginalK8sKey(key);
              acc[k8sKey] = (acc[k8sKey] || 0) + val;
            });
          }
          return acc;
        },
        {} as Record<string, number>,
      ),
    },
    lastPoweredOffTimestamp:
      (metadata?.annotations as Record<string, string> | undefined)?.[
        'crownlabsPolitoItLastPoweredOffTimestamp'
      ] || '',
    cleanup: {
      deleteAfterCreation:
        templateSpec?.cleanup?.deleteAfterCreation ?? 'never',
      stopAfterInactivity:
        templateSpec?.cleanup?.stopAfterInactivity ?? 'never',
      deleteAfterInactivity:
        templateSpec?.cleanup?.deleteAfterInactivity ?? 'never',
    },
  };
};

// Returns the host of the given VNC endpoint, or undefined if it is not a valid URL.
const endpointHost = (endpoint?: string): string | undefined => {
  if (!endpoint) return undefined;
  try {
    return new URL(endpoint).host;
  } catch {
    return undefined;
  }
};

// Returns the address opening the graphical desktop of the given environment of the instance,
// or undefined if the environment has none. Native desktops are shown by the console page of
// CrownLabs, while web ones are served under the instance URL.
export const environmentGuiUrl = (
  instance: Pick<Instance, 'uid' | 'url'>,
  environment: Pick<InstanceEnvironment, 'name' | 'guiMode' | 'vncEndpoint'>,
): string | undefined => {
  switch (environment.guiMode) {
    case GuiMode.Native: {
      const consoleUrl = `${BASE_URL}vnc/${instance.uid}/${environment.name}`;
      // The console connects to the host of the deployment whose operator runs the
      // instance: the link names it when it is not the one serving this page.
      const host = endpointHost(environment.vncEndpoint);
      return host && host !== window.location.host
        ? `${consoleUrl}?host=${encodeURIComponent(host)}`
        : consoleUrl;
    }
    case GuiMode.Web: {
      if (!instance.url) return undefined;
      const baseUrl = instance.url.endsWith('/')
        ? instance.url.slice(0, -1)
        : instance.url;
      return `${baseUrl}/${environment.name}/`;
    }
    default:
      return undefined;
  }
};

export const makeWorkspace = (
  workspace: Nullable<DeepPartial<WorkspacesListItem>>,
) => {
  if (!workspace) {
    throw new Error('getInstances() error: a required parameter is undefined');
  }

  const { name, role, workspaceWrapperTenantV1alpha2 } = workspace;
  const { spec, status } =
    workspaceWrapperTenantV1alpha2?.itPolitoCrownlabsV1alpha1Workspace ?? {};

  return {
    name: name,
    namespace: status?.namespace?.name,
    prettyName: spec?.prettyName,
    role: safeWorkspaceRoleConversion(role),
    templates: [],
  } as Workspace;
};
interface InstancesSubscriptionData {
  subscriptionData: { data: OwnedInstancesQuery };
}
export const updateQueryOwnedInstancesQuery = (
  setDataInstances: Dispatch<SetStateAction<Instance[]>>,
  _notifier: Notifier,
) => {
  return (
    prev: OwnedInstancesQuery,
    subscriptionDataObject: InstancesSubscriptionData,
  ) => {
    const { data } =
      subscriptionDataObject.subscriptionData as UpdatedOwnedInstancesSubscriptionResult;

    if (!data?.updateInstance?.instance) return prev;

    const { instance: instanceK8s, updateType } = data.updateInstance;
    let shouldNotify = false;

    setDataInstances(old => {
      const instanceGui = makeGuiInstance(instanceK8s);
      const objType = getSubObjTypeCustom(
        old.find(i => i.id === instanceGui.id),
        instanceGui,
        updateType,
      );

      switch (objType) {
        case SubObjType.Addition:
          shouldNotify = true;
          return [...old, instanceGui];
        case SubObjType.Deletion:
          shouldNotify = true;
          return old.filter(i => i.id !== instanceGui.id);
        case SubObjType.UpdatedInfo:
          // Don't notify for publicExposure-only changes
          if (
            JSON.stringify(
              old.find(i => i.id === instanceGui.id)?.publicExposure,
            ) !== JSON.stringify(instanceGui.publicExposure)
          ) {
            // This is a publicExposure change, update silently
            return old.map(i => (i.id === instanceGui.id ? instanceGui : i));
          } else {
            shouldNotify = true;
            return old.map(i => (i.id === instanceGui.id ? instanceGui : i));
          }
        case SubObjType.PrettyName:
          return old.map(i => (i.id === instanceGui.id ? instanceGui : i));
        case SubObjType.Drop:
        default:
          // Always apply updates to ensure real-time sync
          return old.map(i => (i.id === instanceGui.id ? instanceGui : i));
      }
    });

    // Send notification if needed
    if (shouldNotify) {
      notifyStatus(
        instanceK8s.status?.phase,
        instanceK8s,
        updateType,
        _notifier,
      );
    }

    return prev;
  };
};

export const getSubObjTypeCustom = (
  oldObj: Nullable<Instance>,
  newObj: Instance,
  uType: Nullable<UpdateType>,
) => {
  if (uType === UpdateType.Deleted) return SubObjType.Deletion;
  const {
    running: oldRunning,
    status: oldStatus,
    publicExposure: oldPublicExposure,
    environments: oldEnvironments,
  } = oldObj ?? {};
  const {
    running: newRunning,
    status: newStatus,
    publicExposure: newPublicExposure,
    environments: newEnvironments,
  } = newObj;
  if (oldObj) {
    if (oldObj.prettyName !== newObj.prettyName) return SubObjType.PrettyName;

    if (oldStatus !== newStatus || oldRunning !== newRunning) {
      return SubObjType.UpdatedInfo;
    }

    // Check for publicExposure changes
    const oldPEString = JSON.stringify(oldPublicExposure);
    const newPEString = JSON.stringify(newPublicExposure);
    if (oldPEString !== newPEString) {
      // PublicExposure changed - force UI update without notification
      return SubObjType.UpdatedInfo;
    }

    if (oldEnvironments && newEnvironments) {
      const environmentPhaseChanged = oldEnvironments.some((oldEnv, index) => {
        const newEnv = newEnvironments[index];
        return newEnv && oldEnv?.phase !== newEnv?.phase;
      });

      if (environmentPhaseChanged) {
        return SubObjType.UpdatedInfo;
      }
    }
    return SubObjType.Drop;
  }
  return SubObjType.Addition;
};

// Enhanced version of getSubObjTypeK8s to detect publicExposure changes
const getSubObjTypeK8sEnhanced = (
  oldObj: Nullable<DeepPartial<ItPolitoCrownlabsV1alpha2Instance>>,
  newObj: DeepPartial<ItPolitoCrownlabsV1alpha2Instance>,
  uType: Nullable<UpdateType>,
) => {
  if (uType === UpdateType.Deleted) return SubObjType.Deletion;
  const { spec: oldSpec, status: oldStatus } = oldObj ?? {};
  const { spec: newSpec, status: newStatus } = newObj;

  if (oldObj) {
    if (oldSpec?.prettyName !== newSpec?.prettyName)
      return SubObjType.PrettyName;

    if (
      oldStatus?.phase !== newStatus?.phase ||
      oldSpec?.running !== newSpec?.running
    ) {
      return SubObjType.UpdatedInfo;
    }

    // Check for publicExposure changes in both spec and status
    const oldSpecPE = JSON.stringify(oldSpec?.publicExposure);
    const newSpecPE = JSON.stringify(newSpec?.publicExposure);
    const oldStatusPE = JSON.stringify(oldStatus?.publicExposure);
    const newStatusPE = JSON.stringify(newStatus?.publicExposure);

    if (oldSpecPE !== newSpecPE || oldStatusPE !== newStatusPE) {
      // PublicExposure changed - treat as PublicExposureChange without notification
      return SubObjType.PublicExposureChange;
    }

    // Check if any environment phase changed
    const oldEnvironments = oldStatus?.environments || [];
    const newEnvironments = newStatus?.environments || [];

    const environmentPhaseChanged = oldEnvironments.some((oldEnv, index) => {
      const newEnv = newEnvironments[index];
      return newEnv && oldEnv?.phase !== newEnv?.phase;
    });

    if (environmentPhaseChanged) {
      return SubObjType.UpdatedInfo;
    }
    return SubObjType.Drop;
  }
  return SubObjType.Addition;
};

// Override the original function
export { getSubObjTypeK8sEnhanced as getSubObjTypeK8s };

export const joinInstancesAndTemplates = (
  templates: Template[],
  instances: Instance[],
) =>
  templates.map(t => ({
    ...t,
    instances: instances.filter(
      i => i.templateId === makeTemplateKey(t.id, t.workspaceName),
    ),
  }));

export const availableWorkspaces = (
  workspaces: Maybe<DeepPartial<ItPolitoCrownlabsV1alpha1Workspace>>[],
  userWorkspaces: Workspace[],
) =>
  workspaces
    .map(w => {
      const wa: WorkspacesAvailable = {
        name: w?.metadata?.name ?? '',
        prettyName: w?.spec?.prettyName ?? '',
        role:
          userWorkspaces.find(uw => uw.name === w?.metadata?.name)?.role ??
          null,
      };
      if (wa.role === null) {
        // user is not enrolled and has not candidate status
        if (w?.spec?.autoEnroll === AutoEnroll.Immediate) {
          wa.action = WorkspacesAvailableAction.Join;
        } else if (w?.spec?.autoEnroll === AutoEnroll.WithApproval) {
          wa.action = WorkspacesAvailableAction.AskToJoin;
        }
      } else if (wa.role === WorkspaceRole.candidate) {
        // user has candidate status
        wa.action = WorkspacesAvailableAction.Waiting;
      } else {
        // user is enrolled
        wa.action = WorkspacesAvailableAction.None;
      }
      return wa;
    })
    .filter(w => w.action !== WorkspacesAvailableAction.None)
    .sort((a, b) =>
      a.prettyName?.toLowerCase() < b.prettyName?.toLowerCase() ? -1 : 1,
    );

//Utilities for active page only
export const getTemplatesMapped = (
  instances: Instance[],
  sortingData: Array<{
    sortingType: string;
    sorting: number;
    sortingTemplate: string;
  }>,
) => {
  return Array.from(new Set(instances?.map(i => i.templateId))).map(t => {
    // Find all instances with KEY[Template ID + Workspace ID] === t
    const instancesFiltered = instances?.filter(
      ({ templateId: tid }) => tid === t,
    );

    // Find sorting data for instances with KEY[Template ID + Workspace ID] === t
    const sortDataTmp = sortingData.find(s => s.sortingTemplate === t);

    // If sorting data exist for instances with KEY[Template ID + Workspace ID] === t => sort instances
    let instancesSorted;
    if (sortDataTmp) {
      const { sorting, sortingType } = sortDataTmp;
      instancesSorted = instancesFiltered.sort((a, b) =>
        sorter(a, b, sortingType as keyof Instance, sorting),
      );
    }

    const [
      {
        templateId,
        gui,
        persistent,
        workspaceName,
        templatePrettyName,
        allowPublicExposure,
        environments,
        hasMultipleEnvironments,
      },
    ] = instancesFiltered;

    const environmentList =
      environments?.map(env => ({
        name: env.name,
        guiMode: env.guiMode,
        persistent: env.persistent || false,
        environmentType: env.environmentType,
        resources: {
          cpu: env.quota?.cpu || 0,
          disk: env.quota?.disk ? `${env.quota.disk}Gi` : '',
          memory: env.quota?.memory ? `${env.quota.memory}Gi` : '',
          otherResources: env.quota?.otherResources || {},
        },
        image: '',
        mountMyDriveVolume: false,
        sharedVolumeMounts: [],
        rewriteUrl: false,
      })) || [];

    const aggregatedOther: Record<string, number> = {};
    environments?.forEach(env => {
      if (env.quota?.otherResources) {
        Object.entries(env.quota.otherResources).forEach(([k, v]) => {
          const k8sKey = getOriginalK8sKey(k);
          aggregatedOther[k8sKey] = (aggregatedOther[k8sKey] || 0) + v;
        });
      }
    });

    return {
      id: templateId,
      name: templatePrettyName,
      gui,
      persistent,
      resources: {
        cpu: environments?.reduce((acc, e) => acc + e.quota.cpu, 0) || 0,
        memory: `${environments?.reduce((acc, e) => acc + e.quota.memory, 0) || 0}Gi`,
        disk: `${environments?.reduce((acc, e) => acc + e.quota.disk, 0) || 0}Gi`,
        otherResources: aggregatedOther,
      },
      instances: instancesSorted || instancesFiltered,
      workspaceName,
      workspaceNamespace: 'workspace-' + workspaceName,
      allowPublicExposure,
      environmentList: environmentList,
      hasMultipleEnvironments: hasMultipleEnvironments ?? false,
      cleanup: {
        deleteAfterCreation: '',
        stopAfterInactivity: '',
        deleteAfterInactivity: '',
      },
    };
  });
};

export const getWorkspacesMapped = (
  templates: Template[],
  workspaces: Workspace[],
) => {
  return workspaces
    .map(ws => ({
      ...ws,
      templates: templates.filter(t => t.workspaceName === ws.name),
    }))
    .filter(ws => ws.templates.length);
};

export const makeTemplateKey = (tid: Nullable<string>, wid: string) =>
  `${tid}-${wid}`;

const makeNotificationContent = (
  templateName: Nullable<string>,
  instanceName: Nullable<string>,
  status: Nullable<string>,
  instanceUrl?: Nullable<string>,
) => {
  const font20px = { fontSize: '20px' };
  return {
    content: (
      <div className="flex justify-between items-start gap-1 p-1 w-72">
        <div className="flex flex-none items-start ">
          {status === InstanceStatusPhase.Ready ? (
            <CheckCircleOutlined
              className="success-color-fg mr-3"
              style={font20px}
            />
          ) : (
            <ExclamationCircleOutlined
              className="warning-color-fg mr-3"
              style={font20px}
            />
          )}
        </div>
        <div className="flex flex-grow flex-col items-start gap-1">
          <div className="pr-1 flex justify-start">
            <b> {templateName}</b>
          </div>
          <div className="pr-1 flex justify-start">
            Instance Name:
            <i> {instanceName}</i>
          </div>
          <div className="pr-1 flex justify-between w-full">
            <div>
              Status:
              <i>
                {status === InstanceStatusPhase.Ready
                  ? ' running'
                  : status === InstanceStatusPhase.Off
                    ? ' stopped'
                    : status === UpdateType.Deleted
                      ? ' deleted'
                      : ''}
              </i>
            </div>
            {instanceUrl && (
              <Button
                color="green"
                variant="solid"
                size="small"
                href={instanceUrl}
                target="_blank"
              >
                Connect
              </Button>
            )}
          </div>
        </div>
      </div>
    ),
    icon: <></>,
    className: 'mr-6 flex justify-end',
    duration: 5,
  } as JointContent;
};

export const makeImageNotificationContent = (
  imageName: string,
  notification: string,
) => {
  const font20px = { fontSize: '20px' };

  return {
    content: (
      <div className="flex justify-between items-start gap-1 p-1 w-72">
        <div className="flex flex-none items-start">
          <CheckCircleOutlined
            className="success-color-fg mr-3"
            style={font20px}
          />
        </div>
        <div className="flex flex-grow flex-col items-start gap-1">
          <div className="pr-1 flex justify-start">
            <b>Image creation requested</b>
          </div>
          <div className="pr-1 flex justify-start">
            Image Name: <i>&nbsp;{imageName}</i>
          </div>
          <div className="pr-1 text-left">{notification}</div>
        </div>
      </div>
    ),
    icon: <></>,
    className: 'mr-6 flex justify-end',
    duration: 5,
  } as JointContent;
};

export const notifyStatus = (
  status: Nullable<string>,
  instance: Nullable<DeepPartial<ItPolitoCrownlabsV1alpha2Instance>>,
  updateType: Nullable<UpdateType>,
  notify: Notifier,
) => {
  if (!instance) {
    throw new Error('notifyStatus error: instance parameter is undefined');
  }
  const { name, namespace } = instance.metadata ?? {};
  const { prettyName } = instance.spec ?? {};
  const { prettyName: templateName } =
    instance.spec?.templateCrownlabsPolitoItTemplateRef?.templateWrapper
      ?.itPolitoCrownlabsV1alpha2Template?.spec ?? {};

  if (updateType === UpdateType.Deleted) {
    notify(
      'warning',
      `${namespace}/${name}/deleted`,
      makeNotificationContent(
        templateName,
        prettyName || name,
        UpdateType.Deleted,
      ),
    );
    return;
  }

  // Only set the link for single-environment instances
  const guiInstance = makeGuiInstance(instance);
  const iUrl =
    guiInstance.environments?.length === 1
      ? environmentGuiUrl(guiInstance, guiInstance.environments[0])
      : undefined;

  switch (status) {
    case InstanceStatusPhase.Off:
      if (!instance.spec?.running) {
        notify(
          'warning',
          `${namespace}/${name}/stopped`,
          makeNotificationContent(templateName, prettyName || name, status),
        );
      }
      break;
    case InstanceStatusPhase.Ready:
      if (instance.spec?.running) {
        notify(
          'success',
          `${namespace}/${name}/ready`,
          makeNotificationContent(
            templateName,
            prettyName || name,
            status,
            iUrl,
          ),
        );
      }
      break;
  }
};

export const filterUser = (instance: Instance, search: string) => {
  if (!search) {
    return true;
  }
  const composedString = `${
    instance.tenantId
  }${instance.tenantDisplayName?.replace(/\s+/g, '')}`.toLowerCase();
  return composedString.includes(search);
};

export function sorter<T>(a: T, b: T, key: keyof T, value: number): number {
  const valA = a[key];
  const valB = b[key];
  let result = 1;
  if (typeof valA === 'string' && typeof valB === 'string') {
    result = valA?.toLowerCase() < valB?.toLowerCase() ? 1 : -1;
  }
  return value === 1 ? result : result * -1;
}

export const setInstanceRunning = async (
  running: boolean,
  instance: Nullable<Instance>,
  instanceMutation: (
    options?: MutationFunctionOptions<
      ApplyInstanceMutation,
      Exact<{
        instanceId: string;
        tenantNamespace: string;
        patchJson: string;
        manager: string;
      }>
    >,
  ) => Promise<
    FetchResult<
      ApplyInstanceMutation,
      Record<string, unknown>,
      Record<string, unknown>
    >
  >,
) => {
  if (!instance) {
    throw new Error(
      'setInstanceRunning error: instance parameter is undefined',
    );
  }
  try {
    return await instanceMutation({
      variables: {
        instanceId: instance.name,
        tenantNamespace: instance.tenantNamespace,
        patchJson: getInstancePatchJson({ running }),
        manager: 'frontend-instance-running',
      },
    });
  } catch {
    return false;
  }
};

export const setInstancePrettyname = async (
  prettyName: string,
  instance: Nullable<Instance>,
  instanceMutation: (
    options?: MutationFunctionOptions<
      ApplyInstanceMutation,
      Exact<{
        instanceId: string;
        tenantNamespace: string;
        patchJson: string;
        manager: string;
      }>
    >,
  ) => Promise<
    FetchResult<
      ApplyInstanceMutation,
      Record<string, unknown>,
      Record<string, unknown>
    >
  >,
) => {
  if (!instance) {
    throw new Error(
      'setInstancePrettyname error: instance parameter is undefined',
    );
  }
  try {
    return await instanceMutation({
      variables: {
        instanceId: instance.name,
        tenantNamespace: instance.tenantNamespace,
        patchJson: getInstancePatchJson({ prettyName }),
        manager: 'frontend-instance-pretty-name',
      },
    });
  } catch {
    return false;
  }
};

export const workspaceGetName = (
  ws: Nullable<DeepPartial<WorkspacesListItem>>,
): string =>
  ws?.workspaceWrapperTenantV1alpha2?.itPolitoCrownlabsV1alpha1Workspace?.spec
    ?.prettyName ?? '';

// The shared volume selected in the template form is identified by
// `namespace/name`, the same value as `SharedVolume.id`.
export const makeSharedVolumeId = (namespace: string, name: string) =>
  `${namespace}/${name}`;

export const parseSharedVolumeId = (id: string) => {
  const separator = id.indexOf('/');
  return separator < 0
    ? { namespace: '', name: id }
    : { namespace: id.slice(0, separator), name: id.slice(separator + 1) };
};

export const makeGuiSharedVolume = (
  shVol?: Nullable<ItPolitoCrownlabsV1alpha2SharedVolume>,
) => {
  if (!shVol) {
    throw new Error(
      'getSharedVolumes() error: a required parameter is undefined',
    );
  }

  const { metadata, spec, status } = shVol;

  return {
    id: makeSharedVolumeId(metadata?.namespace ?? '', metadata?.name ?? ''),
    name: metadata?.name,
    prettyName: spec?.prettyName,
    size: spec?.size,
    phase: safeSharedVolumeStatusPhaseConversion(status?.phase),
    timeStamp: metadata?.creationTimestamp,
    namespace: metadata?.namespace,
  } as SharedVolume;
};

export const makeTenantsList = (rawTenantsQuery?: TenantsQuery): Tenant[] => {
  return (
    rawTenantsQuery?.tenants?.items?.map(user => ({
      key: user?.metadata?.name || '',
      userid: user?.metadata?.name || '',
      name: user?.spec?.firstName || '',
      surname: user?.spec?.lastName || '',
      email: user?.spec?.email || '',
      creationDate: user?.metadata?.creationTimestamp || undefined,
      lastLogin: user?.spec?.lastLogin || undefined,
      labels: (user?.metadata?.labels as Record<string, string>) || undefined,
      personalWorkspace: user?.spec?.personalWorkspace != null,
      workspaces:
        user?.spec?.workspaces?.map(workspace => ({
          role: workspace?.role || Role.User,
          name: workspace?.name || '',
        })) || [],
    })) || []
  );
};
