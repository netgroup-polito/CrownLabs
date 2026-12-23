import {
  CrownJobStatusPhase,
  EnvironmentType,
  type CrownJobsQuery,
} from '../../../../generated-types';
import { WorkspaceRole, type Instance } from '../../../../utils';
import { timeoutMinutes } from '../../../../utils/timeouts';

/** A CrownJob as the crownJobs query returns it. */
export type CrownJob = NonNullable<
  NonNullable<CrownJobsQuery['crownJobList']>['crownJobs'][number]
>;

/**
 * Whether the row of an instance offers jobs: only in the user's own view
 * (the manager view shows the instances of other users), and only if the
 * Template has a job section naming a persistent Container or Standalone
 * environment, as the Template's CRD requires.
 */
export const canRunJobs = (
  instance: Pick<Instance, 'job' | 'environments'>,
  viewMode: WorkspaceRole,
): boolean => {
  const { job, environments } = instance;
  if (viewMode !== WorkspaceRole.user || !job) return false;
  const environment = environments?.find(
    env => env.name === job.environmentName,
  );
  return (
    Boolean(environment?.persistent) &&
    (environment?.environmentType === EnvironmentType.Container ||
      environment?.environmentType === EnvironmentType.Standalone)
  );
};

/** A job has ended when it Succeeded or Failed; it is active before. */
export const isJobFinished = (job: CrownJob): boolean =>
  job.status?.phase === CrownJobStatusPhase.Succeeded ||
  job.status?.phase === CrownJobStatusPhase.Failed;

const createdAt = (job: CrownJob): number =>
  new Date(job.metadata?.creationTimestamp ?? 0).getTime();

/** The jobs of an instance (spec.instance), the newest first. */
export const instanceJobs = (
  jobs: readonly (CrownJob | null)[],
  instanceName: string,
): CrownJob[] =>
  jobs
    .filter((job): job is CrownJob => job?.spec?.instance === instanceName)
    .sort(
      (a, b) =>
        createdAt(b) - createdAt(a) ||
        (a.metadata?.name ?? '').localeCompare(b.metadata?.name ?? ''),
    );

const queueRank = (job: CrownJob): number =>
  job.status?.queuePosition ??
  ((job.status?.phase ?? CrownJobStatusPhase.Waiting) ===
  CrownJobStatusPhase.Waiting
    ? Number.MAX_SAFE_INTEGER
    : 0);

/**
 * The active jobs in the order of the queue: first those that have left it,
 * then the waiting ones by position, last those whose position is not known.
 */
export const inQueueOrder = (jobs: readonly CrownJob[]): CrownJob[] =>
  [...jobs].sort((a, b) => queueRank(a) - queueRank(b));

/**
 * The time limit of the jobs of a Template, as the operator applies it: the
 * smaller of the Template's maxRunTime and the Workspace's jobLimits, or the
 * one that is set. Undefined if neither is: the operator's default applies.
 */
export const jobTimeLimit = (
  templateMaxRunTime?: string | null,
  workspaceMaxRunTime?: string | null,
): string | undefined => {
  const limits = [templateMaxRunTime, workspaceMaxRunTime]
    .map(limit => ({ limit, minutes: timeoutMinutes(limit ?? undefined) }))
    .filter(
      (entry): entry is { limit: string; minutes: number } =>
        entry.minutes !== undefined,
    );
  return limits.sort((a, b) => a.minutes - b.minutes)[0]?.limit;
};
