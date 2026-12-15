import gql from 'graphql-tag';

export default gql`
  subscription updatedWorkspaceSharedVolumes($workspaceNamespace: String!) {
    updatedSharedVolume: itPolitoCrownlabsV1alpha2SharedVolumeUpdate(
      namespace: $workspaceNamespace
    ) {
      updateType
      sharedVolume: payload {
        metadata {
          name
          namespace
        }
        spec {
          prettyName
          size
        }
        status {
          phase
        }
      }
    }
  }
`;
