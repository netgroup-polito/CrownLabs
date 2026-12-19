import { EnvironmentType, type JobLimits } from '../../../generated-types';
import {
  convertToGiB,
  getCamelCaseKey,
  getOriginalK8sKey,
  type TemplateJob,
} from '../../../utils';
import type { TemplateFormEnv, TemplateFormJob } from './types';

// The resources of a job that the section edits: CPU, memory and the GPUs of
// the environment's widget (the same keys, sent as Kubernetes names).
export const JOB_GPU_KEYS = ['nvidiaComGpu', 'amdComGpu'] as const;

type JobResourcesForm = NonNullable<TemplateFormJob['resources']>;

const parseCpu = (value: string): number | undefined => {
  const match = /^(\d+(?:\.\d+)?)(m)?$/.exec(value.trim());
  if (!match) return undefined;
  return match[2] ? Number(match[1]) / 1000 : Number(match[1]);
};

const parseGiB = (value: string): number | undefined => {
  try {
    return convertToGiB(value);
  } catch {
    return undefined;
  }
};

/** A quantity of the jobLimits of a Workspace as a number of the widget. */
export const jobLimitOf = (
  limits: JobLimits | null | undefined,
  key: keyof JobResourcesForm,
): number | undefined => {
  const raw = Object.entries(
    (limits?.resources ?? {}) as Record<string, unknown>,
  ).find(([name]) => getCamelCaseKey(getOriginalK8sKey(name)) === key)?.[1];
  if (raw === undefined || raw === null) return undefined;
  const value = String(raw);
  if (key === 'cpu') return parseCpu(value);
  if (key === 'memory') return parseGiB(value);
  return /^\d+$/.test(value) ? Number(value) : undefined;
};

/**
 * The resources of a saved job section split in those the widget shows and
 * those it does not, which are kept as they are.
 */
export const splitJobResources = (
  resources: Record<string, string> = {},
): { widget: JobResourcesForm; kept: Record<string, string> } => {
  const widget: JobResourcesForm = {};
  const kept: Record<string, string> = {};
  for (const [name, value] of Object.entries(resources)) {
    // Only the forms the widget writes back unchanged (2, 4Gi, 1): another
    // form (500m, 512Mi) is kept, so that an untouched section stays the same.
    const key = getCamelCaseKey(name);
    const parsed =
      (key === 'cpu' && /^\d+(\.\d+)?$/.test(value)) ||
      (key === 'memory' && /^\d+(\.\d+)?Gi$/.test(value)) ||
      ((JOB_GPU_KEYS as readonly string[]).includes(key) && /^\d+$/.test(value))
        ? Number.parseFloat(value)
        : undefined;
    if (parsed === undefined) kept[name] = value;
    else widget[key as keyof JobResourcesForm] = parsed;
  }
  return { widget, kept };
};

const NO_RESOURCES = {
  cpu: null,
  memory: null,
  nvidiaComGpu: null,
  amdComGpu: null,
};

/**
 * The section as the form edits it, from the saved job section (if any).
 * Every field is set, so that the values of a Template edited before do not
 * stay in the form (setFieldsValue merges nested objects).
 */
export const templateFormJob = (
  saved?: TemplateJob | null,
): TemplateFormJob => ({
  enabled: Boolean(saved),
  environmentName: saved?.environmentName,
  editable: saved?.editable ?? false,
  override: saved?.args !== undefined,
  args: saved?.args ?? [],
  maxRunTime: saved?.maxRunTime,
  resources: { ...NO_RESOURCES, ...splitJobResources(saved?.resources).widget },
});

/**
 * spec.job from the form: undefined leaves it as it is (the section is not
 * shown), null removes it. The resources the widget leaves empty keep the
 * values of the instance; a 0 of a GPU is sent (the job asks for none).
 */
export const templateJobFromForm = (
  job: TemplateFormJob | undefined,
  saved?: TemplateJob | null,
): TemplateJob | null | undefined => {
  if (!job) return undefined;
  if (!job.enabled) return null;
  const resources: Record<string, string> = {
    ...splitJobResources(saved?.resources).kept,
  };
  const { cpu, memory } = job.resources ?? {};
  if (cpu != null) resources.cpu = String(cpu);
  if (memory != null) resources.memory = `${memory}Gi`;
  for (const key of JOB_GPU_KEYS) {
    const value = job.resources?.[key];
    if (value != null) resources[getOriginalK8sKey(key)] = String(value);
  }
  return {
    environmentName: job.environmentName ?? '',
    editable: job.editable ?? false,
    ...(job.override && { args: [...(job.args ?? [])] }),
    ...(job.maxRunTime && { maxRunTime: job.maxRunTime }),
    ...(Object.keys(resources).length > 0 && { resources }),
  };
};

export type JsonPatchOperation =
  | { op: 'add' | 'replace'; path: string; value: unknown }
  | { op: 'remove'; path: string };

const canonical = (value: unknown): string =>
  JSON.stringify(value, (_, v) =>
    v && typeof v === 'object' && !Array.isArray(v)
      ? Object.fromEntries(
          Object.entries(v).sort(([a], [b]) => a.localeCompare(b)),
        )
      : v,
  );

/**
 * The JSON patch of spec.job: add when jobs are turned on, replace when they
 * change, remove when they are turned off, nothing otherwise.
 */
export const templateJobPatch = (
  saved: TemplateJob | null | undefined,
  next: TemplateJob | null | undefined,
): JsonPatchOperation[] => {
  if (next === undefined) return [];
  if (next === null) return saved ? [{ op: 'remove', path: '/spec/job' }] : [];
  if (!saved) return [{ op: 'add', path: '/spec/job', value: next }];
  if (canonical(saved) === canonical(next)) return [];
  return [{ op: 'replace', path: '/spec/job', value: next }];
};

const NOT_A_CONTAINER: Partial<Record<EnvironmentType, string>> = {
  [EnvironmentType.VirtualMachine]: 'a virtual machine',
  [EnvironmentType.CloudVm]: 'a cloud VM',
  [EnvironmentType.LocalVm]: 'a local VM',
};

/** Why an environment cannot run jobs (the Template's CEL rule), or null. */
export const jobEnvironmentProblem = (
  env: Pick<TemplateFormEnv, 'persistent' | 'environmentType'>,
): string | null => {
  const problems: string[] = [];
  if (
    env.environmentType !== EnvironmentType.Container &&
    env.environmentType !== EnvironmentType.Standalone
  ) {
    problems.push(NOT_A_CONTAINER[env.environmentType] ?? 'not a container');
  }
  if (!env.persistent) problems.push('not persistent');
  return problems.length > 0 ? problems.join(' and ') : null;
};
