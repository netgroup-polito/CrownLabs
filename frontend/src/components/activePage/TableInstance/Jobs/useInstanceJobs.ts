import { useContext, useMemo } from 'react';
import { ErrorContext } from '../../../../errorHandling/ErrorContext';
import { useCrownJobsQuery } from '../../../../generated-types';
import type { Instance } from '../../../../utils';
import { instanceJobs, isJobFinished, type CrownJob } from './jobsUtils';

const POLL_OPEN_MS = 2000;
// For the number of active jobs on the button, while the popup is closed.
const POLL_CLOSED_MS = 30000;

const NO_JOBS: (CrownJob | null)[] = [];

/** The jobs of an instance, kept up to date while the row is shown. */
export const useInstanceJobs = (
  instance: Instance,
  { skip, open }: { skip: boolean; open: boolean },
) => {
  const { apolloErrorCatcher } = useContext(ErrorContext);
  const { data, previousData, refetch } = useCrownJobsQuery({
    variables: { tenantNamespace: instance.tenantNamespace },
    skip,
    pollInterval: skip ? 0 : open ? POLL_OPEN_MS : POLL_CLOSED_MS,
    fetchPolicy: 'cache-and-network',
    // While the popup is closed a failed refresh only leaves the count as it was.
    onError: open ? apolloErrorCatcher : undefined,
  });

  // A failed refresh has no data: keep showing the last list.
  const namespaceJobs =
    (data ?? previousData)?.crownJobList?.crownJobs ?? NO_JOBS;

  return useMemo(() => {
    const jobs = instanceJobs(namespaceJobs, instance.name);
    return {
      jobs,
      activeCount: jobs.filter(job => !isJobFinished(job)).length,
      refetch,
    };
  }, [namespaceJobs, instance.name, refetch]);
};
