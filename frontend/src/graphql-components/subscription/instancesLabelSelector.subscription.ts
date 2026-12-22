import gql from 'graphql-tag';

export default gql`
  subscription updatedInstancesLabelSelector($labels: String) {
    updateInstanceLabelSelector: itPolitoCrownlabsV1alpha2InstanceLabelsUpdate(
      labelSelector: $labels
    ) {
      updateType
      instance: payload {
        metadata {
          name
          namespace
          uid
          creationTimestamp
          labels
          annotations
        }
        status {
          phase
          url
          nodeName
          nodeSelector
          publicExposure {
            externalIP
            phase
            ports {
              name
              port
              protocol
              targetPort
            }
          }
          environments {
            name
            phase
            ip
            initialReadyTime
            vncEndpoint
          }
        }
        spec {
          running
          prettyName
          publicExposure {
            ports {
              name
              port
              protocol
              targetPort
            }
          }
          tenantCrownlabsPolitoItTenantRef {
            name
            tenantV1alpha2Wrapper {
              itPolitoCrownlabsV1alpha2Tenant {
                spec {
                  firstName
                  lastName
                }
              }
            }
          }
          templateCrownlabsPolitoItTemplateRef {
            name
            namespace
            templateWrapper {
              itPolitoCrownlabsV1alpha2Template {
                spec {
                  prettyName
                  description
                  allowPublicExposure
                  cleanup {
                    deleteAfterCreation
                    stopAfterInactivity
                    deleteAfterInactivity
                  }
                  environmentList {
                    name
                    guiMode
                    guiEnabled
                    persistent
                    environmentType
                  }
                }
              }
            }
          }
        }
      }
    }
  }
`;
