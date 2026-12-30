import gql from 'graphql-tag';

export default gql`
  subscription updatedWorkspaceTemplates(
    $workspaceNamespace: String!
    $templateId: String
  ) {
    updatedTemplate: itPolitoCrownlabsV1alpha2TemplateUpdate(
      namespace: $workspaceNamespace
      name: $templateId
    ) {
      updateType
      template: payload {
        spec {
          prettyName
          description
          allowPublicExposure
          cleanup {
            deleteAfterCreation
            stopAfterInactivity
            deleteAfterInactivity
          }
          nodeSelector
          environmentList {
            name
            environmentType
            mountMyDriveVolume
            image
            guiEnabled
            disableControls
            rewriteURL
            persistent
            containerStartupOptions {
              sourceArchiveURL
              contentPath
              startupArgs
              enforceWorkdir
            }
            resources {
              cpu
              disk
              memory
              reservedCPUPercentage
              otherResources
            }
            sharedVolumeMounts {
              sharedVolume {
                name
                namespace
              }
              mountPath
              readOnly
            }
          }
          workspaceCrownlabsPolitoItWorkspaceRef {
            name
          }
        }
        status {
          conditions {
            type
            status
            message
          }
        }
        metadata {
          uid
          resourceVersion
          deletionTimestamp
          name
          namespace
        }
      }
    }
  }
`;
