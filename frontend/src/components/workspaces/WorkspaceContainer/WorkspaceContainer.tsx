import {
  CheckCircleOutlined,
  ExclamationCircleOutlined,
  PlusOutlined,
  UserSwitchOutlined,
} from '@ant-design/icons';
import { Badge, Modal, Tooltip } from 'antd';
import { Button } from 'antd';
import type { FC } from 'react';
import { useContext, useState } from 'react';
import { ErrorContext } from '../../../errorHandling/ErrorContext';
import { withApiMessage } from '../../../errorHandling/utils';
import type {
  EnvironmentListListItemInput,
  SharedVolumeMountsListItemInput,
} from '../../../generated-types';
import { useCreateTemplateMutation } from '../../../generated-types';
import type { Workspace } from '../../../utils';
import { WorkspaceRole, getOriginalK8sKey } from '../../../utils';
import { parseSharedVolumeId } from '../../../utilsLogic';
import UserListLogic from '../../accountPage/UserListLogic/UserListLogic';
import Box from '../../common/Box';
import ModalCreateTemplate from '../ModalCreateTemplate';
import type { Template } from '../ModalCreateTemplate/ModalCreateTemplate';
import { templateJobFromForm } from '../ModalCreateTemplate/templateJob';
import { startupOptionsFromForm } from '../ModalCreateTemplate/utils';
import { TemplatesTableLogic } from '../Templates/TemplatesTableLogic';
import QuotaDisplay from '../QuotaDisplay';
import WorkspaceImagesContextProvider from '../../../contexts/WorkspaceImagesContextProvider';
import { OwnedInstancesContext } from '../../../contexts/OwnedInstancesContext';

export interface IWorkspaceContainerProps {
  tenantNamespace: string;
  workspace: Workspace;
  isPersonalWorkspace?: boolean;
}

const WorkspaceContainer: FC<IWorkspaceContainerProps> = ({ ...props }) => {
  const [showUserListModal, setShowUserListModal] = useState<boolean>(false);

  const { tenantNamespace, workspace, isPersonalWorkspace: isPersonal } = props;
  const workspaceNamespace = isPersonal ? tenantNamespace : workspace.namespace;

  const { apolloErrorCatcher } = useContext(ErrorContext);
  const { totalQuota } = useContext(OwnedInstancesContext);
  const workspaceDiskQuota = totalQuota[workspace.name]?.disk;
  // No configured disk quota means disk-backed environments cannot be started.
  const diskMax = workspaceDiskQuota ?? 0;
  const [createTemplateMutation, { loading }] = useCreateTemplateMutation({
    onError: error => apolloErrorCatcher(withApiMessage(error)),
  });

  const [show, setShow] = useState(false);

  const submitHandler = (t: Template) => {
    const templateIdValue = `${workspace.name}-`;

    const environmentList: EnvironmentListListItemInput[] = [];
    for (const formEnv of t.environments) {
      const env: EnvironmentListListItemInput = {
        name: formEnv.name.trim(),
        environmentType: formEnv.environmentType,
        image: formEnv.image,
        mountMyDriveVolume: true,
        resources: {
          cpu: formEnv.cpu,
          reservedCPUPercentage: formEnv.reservedCpu,
          memory: `${formEnv.ram}Gi`,
          otherResources: Object.fromEntries(
            Object.entries(formEnv.otherResources || {}).map(([key, val]) => [
              getOriginalK8sKey(key),
              String(val ?? 0),
            ]),
          ),
        },
        guiEnabled: formEnv.gui,
        // preserve rewriteUrl flag from the form (matches old modal behaviour)
        rewriteURL: formEnv.rewriteUrl ?? false,
      };

      const containerStartupOptions = startupOptionsFromForm(formEnv);
      if (containerStartupOptions) {
        env.containerStartupOptions = containerStartupOptions;
      }

      // Handle persistent environments
      if (formEnv.persistent) {
        env.persistent = formEnv.persistent;
        env.resources.disk = `${formEnv.disk}Gi`;
      }

      // Handle shared volume mounts
      if (!isPersonal) {
        const sharedVolumeMounts: SharedVolumeMountsListItemInput[] = [];

        for (const formShVol of formEnv.sharedVolumeMounts) {
          const shVol: SharedVolumeMountsListItemInput = {
            mountPath: formShVol.mountPath,
            readOnly: formShVol.readOnly,
            sharedVolume: parseSharedVolumeId(formShVol.sharedVolume),
          };

          sharedVolumeMounts.push(shVol);
        }

        if (sharedVolumeMounts.length > 0) {
          env.sharedVolumeMounts = sharedVolumeMounts;
        }
      }

      environmentList.push(env);
    }

    const job = templateJobFromForm(t.job);

    return createTemplateMutation({
      variables: {
        workspaceId: workspace.name,
        workspaceNamespace: workspaceNamespace,
        templateId: templateIdValue,
        templateName: t.name?.trim() || '',
        descriptionTemplate: t.description,
        environmentList: environmentList,
        cleanupDeleteAfterCreation: t.cleanup?.deleteAfterCreation ?? 'never',
        cleanupStopAfterInactivity: t.cleanup?.stopAfterInactivity ?? 'never',
        cleanupDeleteAfterInactivity:
          t.cleanup?.deleteAfterInactivity ?? 'never',
        allowPublicExposure: t.allowPublicExposure,
        ...(t.nodeSelector !== null && { nodeSelector: t.nodeSelector }),
        // Only when jobs are on: otherwise the Template has no job section.
        ...(job && { job }),
      },
    }).catch(error => {
      console.error('WorkspaceContainer createTemplateMutation error:', error);
      throw error;
    });
  };

  const content = (
    <>
      <ModalCreateTemplate
        workspaceNamespace={workspaceNamespace}
        cpuInterval={{ max: 8, min: 1 }}
        ramInterval={{ max: 32, min: 1 }}
        diskInterval={{ max: diskMax, min: Math.min(10, diskMax) }}
        setShow={setShow}
        show={show}
        submitHandler={submitHandler}
        loading={loading}
        isPersonal={isPersonal}
        workspaceName={workspace.name}
      />
      <Box
        header={{
          className: 'h-50 md:h-34',
          center: (
            <div className="h-full flex justify-center items-center flex-col">
              <div className="w-full flex-grow flex justify-center items-center">
                {workspace.role === WorkspaceRole.manager && (
                  <div className="h-full w-18 md:w-24 flex-none flex justify-center items-center">
                    {!isPersonal && (
                      <Tooltip title="Manage users">
                        <Button
                          type="primary"
                          shape="circle"
                          size="large"
                          icon={<UserSwitchOutlined />}
                          onClick={() => setShowUserListModal(true)}
                        >
                          {workspace.waitingTenants && (
                            <Badge
                              count={workspace.waitingTenants}
                              color="yellow"
                              className="absolute -top-2.5 -right-2.5"
                            />
                          )}
                        </Button>
                      </Tooltip>
                    )}
                  </div>
                )}

                <div className="h-full flex-grow flex flex-col justify-center items-center px-5">
                  <p className="md:text-4xl text-2xl text-center mb-0">
                    <b>{workspace.prettyName}</b>
                    {workspace.jobQueue && (
                      <Tooltip
                        title={
                          workspace.jobQueue.ready
                            ? 'The job queue is ready'
                            : `The job queue is not ready: ${workspace.jobQueue.message}`
                        }
                      >
                        {workspace.jobQueue.ready ? (
                          <CheckCircleOutlined
                            className="success-color-fg ml-3 text-xl align-middle"
                            aria-label="Job queue ready"
                          />
                        ) : (
                          <ExclamationCircleOutlined
                            className="warning-color-fg ml-3 text-xl align-middle"
                            aria-label="Job queue not ready"
                          />
                        )}
                      </Tooltip>
                    )}
                  </p>
                </div>

                {/* Right Header Side: Displaying QuotaStatus and Action Button */}
                <div className="h-full flex-none flex justify-center items-center px-4">
                  <div
                    style={{
                      marginRight: '64px',
                      display: 'flex',
                      alignItems: 'center',
                    }}
                  >
                    <QuotaDisplay workspaceName={workspace.name} />
                  </div>

                  {workspace.role === WorkspaceRole.manager && (
                    <Tooltip title="Create template">
                      <Button
                        onClick={() => {
                          setShow(true);
                        }}
                        type="primary"
                        shape="circle"
                        size="large"
                        icon={<PlusOutlined />}
                      />
                    </Tooltip>
                  )}
                </div>
              </div>
            </div>
          ),
        }}
      >
        <div className="h-full overflow-auto">
          <TemplatesTableLogic
            tenantNamespace={tenantNamespace}
            role={workspace.role}
            workspaceNamespace={workspace.namespace}
            workspaceName={workspace.name}
            isPersonal={isPersonal}
          />
          <Modal
            destroyOnHidden={true}
            title={`Users in ${workspace.prettyName} `}
            width="800px"
            open={showUserListModal}
            footer={null}
            onCancel={() => setShowUserListModal(false)}
          >
            <UserListLogic workspace={workspace} />
          </Modal>
        </div>
      </Box>
    </>
  );

  return workspace.role === WorkspaceRole.manager ? (
    <WorkspaceImagesContextProvider workspaceNamespace={workspaceNamespace}>
      {content}
    </WorkspaceImagesContextProvider>
  ) : (
    content
  );
};

export default WorkspaceContainer;
