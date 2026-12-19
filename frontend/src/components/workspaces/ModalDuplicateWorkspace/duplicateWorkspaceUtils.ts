import type { Rule } from 'antd/es/form';
import {
  AutoEnroll,
  type ItPolitoCrownlabsV1alpha2TemplateInput,
  type WorkspaceTemplatesForCopyQuery,
} from '../../../generated-types';
import type { WorkspaceEditData } from '../ModalCreateWorkspace';
import { getOriginalK8sKey } from '../../../utils';

/** A template of the source workspace, with all the fields required to copy it. */
export type SourceTemplate = NonNullable<
  NonNullable<
    WorkspaceTemplatesForCopyQuery['templateList']
  >['templates'][number]
>;

type SourceTemplateSpec = NonNullable<SourceTemplate['spec']>;

/** Label selecting the operator instance in charge of the workspace. */
const OPERATOR_SELECTOR_LABEL = 'crownlabs.polito.it/operator-selector';

/* Validation rules for the name of the new workspace. */
export const workspaceNameRules = (
  existingWorkspaceNames: string[],
): Rule[] => [
  { required: true, message: 'Please input workspace name!' },
  {
    pattern: /^[a-z0-9]([-a-z0-9]*[a-z0-9])?$/,
    message:
      'Name must be lowercase alphanumeric with hyphens (e.g., my-workspace)',
  },
  {
    validator: async (_, value) => {
      if (value && existingWorkspaceNames.includes(value)) {
        throw new Error(
          `Workspace "${value}" already exists. Please choose a different name.`,
        );
      }
    },
  },
];

/**
 * Settings copied unchanged from the source workspace: self-enrollment,
 * quotas (e.g. 8Gi stays 8Gi) and the operator selector label.
 */
export const copiedSettings = (
  source: WorkspaceEditData,
  sourceLabels: { [key: string]: string } | null | undefined,
) => ({
  // Kubernetes expects no value instead of the GraphQL EMPTY value
  autoEnroll:
    source.autoEnroll && source.autoEnroll !== AutoEnroll.Empty
      ? (source.autoEnroll as AutoEnroll)
      : null,
  cpu: Number(source.cpu),
  memory: source.memory,
  instances: source.instances,
  disk: source.disk ?? '0Gi',
  otherResources: source.otherResources ?? {},
  // Keep the new workspace handled by the same operator instance
  labels: {
    [OPERATOR_SELECTOR_LABEL]:
      sourceLabels?.[OPERATOR_SELECTOR_LABEL] ?? 'production',
  },
});

/** Whether any environment of the template mounts a shared volume. */
export const hasSharedVolumeMounts = (template: SourceTemplate): boolean =>
  !!template.spec?.environmentList.some(env => env?.sharedVolumeMounts?.length);

/**
 * The job section of a copied template, with its resources named as in
 * Kubernetes: qlkube returns the keys of a JSON map camelCased (e.g.
 * nvidia.com/gpu as nvidiaComGpu), and a copy would keep them so.
 */
const copiedJob = (job: SourceTemplateSpec['job']) =>
  job?.resources
    ? {
        job: {
          ...job,
          resources: Object.fromEntries(
            Object.entries(job.resources as Record<string, unknown>).map(
              ([name, value]) => [getOriginalK8sKey(name), value],
            ),
          ),
        },
      }
    : {};

/**
 * Builds a copy of a template in the given workspace, keeping its name.
 * The GraphQL __typename fields and the null values are removed, since they
 * are not valid mutation input. Shared volume mounts are dropped too, since
 * shared volumes belong to the source workspace.
 */
export const buildTemplateCopy = (
  template: SourceTemplate,
  workspaceName: string,
  workspaceNamespace: string,
): ItPolitoCrownlabsV1alpha2TemplateInput => ({
  apiVersion: 'crownlabs.polito.it/v1alpha2',
  kind: 'Template',
  metadata: { name: template.metadata?.name, namespace: workspaceNamespace },
  spec: {
    ...JSON.parse(
      JSON.stringify(
        { ...template.spec, ...copiedJob(template.spec?.job) },
        (key, value) =>
          key === '__typename' || key === 'sharedVolumeMounts' || value === null
            ? undefined
            : value,
      ),
    ),
    workspaceCrownlabsPolitoItWorkspaceRef: { name: workspaceName },
  },
});

/** Returns the message of an error of unknown type. */
export const errorMessage = (error: unknown): string =>
  error instanceof Error ? error.message : String(error);

/** Formats a counter followed by the (pluralized) noun. */
export const pluralize = (count: number, noun: string): string =>
  `${count} ${noun}${count === 1 ? '' : 's'}`;
