import {
  CrownJobStatusPhase,
  type CrownJobsQuery,
} from '../../../../generated-types';
import { timeoutMinutes } from '../../../../utils/timeouts';

/** A CrownJob as the crownJobs query returns it. */
export type CrownJob = NonNullable<
  NonNullable<CrownJobsQuery['crownJobList']>['crownJobs'][number]
>;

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
