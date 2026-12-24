import gql from 'graphql-tag';

export default gql`
  subscription updatedCrownJobs($tenantNamespace: String!) {
    updatedCrownJob: itPolitoCrownlabsV1alpha2CrownJobUpdate(
      namespace: $tenantNamespace
    ) {
      updateType
      crownJob: payload {
        metadata {
          name
          namespace
          creationTimestamp
          deletionTimestamp
        }
        spec {
          instance
          prettyName
          args
          maxRunTime
        }
        status {
          phase
          reason
          message
          queuePosition
          deadline
          runFolder
        }
      }
    }
  }
`;
