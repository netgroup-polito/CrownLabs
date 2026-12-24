import { useContext, useEffect, useMemo } from 'react';
import { ErrorContext } from '../../../../errorHandling/ErrorContext';
import { ErrorTypes } from '../../../../errorHandling/utils';
import {
  UpdateType,
  useCrownJobsQuery,
  type UpdatedCrownJobsSubscription,
} from '../../../../generated-types';
import { updatedCrownJobs } from '../../../../graphql-components/subscription';
import type { Instance } from '../../../../utils';
import { instanceJobs, isJobFinished, type CrownJob } from './jobsUtils';

const NO_JOBS: (CrownJob | null)[] = [];

/** The jobs of an instance, kept up to date by the CrownJob subscription. */
export const useInstanceJobs = (instance: Instance, skip: boolean) => {
  const { tenantNamespace } = instance;
  const { apolloErrorCatcher, makeErrorCatcher } = useContext(ErrorContext);
  const { data, loading, error, refetch, subscribeToMore } = useCrownJobsQuery({
    variables: { tenantNamespace },
    skip,
    onError: apolloErrorCatcher,
    // The jobs may have changed while no instance was shown.
    fetchPolicy: 'cache-and-network',
  });

  useEffect(() => {
    if (skip || loading || error) return;

    const unsubscribe = subscribeToMore<UpdatedCrownJobsSubscription>({
      document: updatedCrownJobs,
      variables: { tenantNamespace },
      onError: makeErrorCatcher(ErrorTypes.GenericError),
      updateQuery: (previous, { subscriptionData }) => {
        const update = subscriptionData.data?.updatedCrownJob;
        const crownJob = update?.crownJob;
        const name = crownJob?.metadata?.name;
        const crownJobList = previous.crownJobList;

        if (!crownJobList || !crownJob || !name) return previous;

        const matches = (item: CrownJob | null) =>
          item?.metadata?.name === name;

        if (update.updateType === UpdateType.Deleted) {
          return {
            ...previous,
            crownJobList: {
              ...crownJobList,
              crownJobs: crownJobList.crownJobs.filter(item => !matches(item)),
            },
          };
        }

        if (
          update.updateType !== UpdateType.Added &&
          update.updateType !== UpdateType.Modified
        ) {
          return previous;
        }

        return {
          ...previous,
          crownJobList: {
            ...crownJobList,
            crownJobs: crownJobList.crownJobs.some(matches)
              ? crownJobList.crownJobs.map(item =>
                  matches(item) ? crownJob : item,
                )
              : [...crownJobList.crownJobs, crownJob],
          },
        };
      },
    });

    return unsubscribe;
  }, [
    skip,
    loading,
    error,
    subscribeToMore,
    tenantNamespace,
    makeErrorCatcher,
  ]);

  const namespaceJobs = data?.crownJobList?.crownJobs ?? NO_JOBS;

  return useMemo(() => {
    const jobs = instanceJobs(namespaceJobs, instance.name);
    return {
      jobs,
      activeCount: jobs.filter(job => !isJobFinished(job)).length,
      refetch,
    };
  }, [namespaceJobs, instance.name, refetch]);
};
