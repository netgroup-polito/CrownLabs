import {
  CodeOutlined,
  DesktopOutlined,
  PlayCircleOutlined,
  SelectOutlined,
  AppstoreAddOutlined,
  DockerOutlined,
  ClockCircleOutlined,
} from '@ant-design/icons';
import { Space, Tooltip, Dropdown, Badge } from 'antd';
import { Button } from 'antd';
import type { FetchResult } from '@apollo/client';
import type { FC } from 'react';
import { useCallback, useContext, useState } from 'react';
import SvgInfinite from '../../../../assets/infinite.svg?react';
import type { CreateInstanceMutation } from '../../../../generated-types';
import { useNodesLabelsQuery } from '../../../../generated-types';
import { TenantContext } from '../../../../contexts/TenantContext';
import { type IQuota } from '../../../../contexts/OwnedInstancesContext';
import {
  formatExtendedResourceLabel,
  getOriginalK8sKey,
  type Template,
} from '../../../../utils';
import { cleanupLabels, convertToGiB, WorkspaceRole } from '../../../../utils';
import { TemplatesTableRowSettings } from '../TemplatesTableRowSettings';
import NodeSelectorIcon from '../../../common/NodeSelectorIcon/NodeSelectorIcon';

export interface ITemplatesTableRowProps {
  template: Template;
  role: WorkspaceRole;
  tenantNamespace: string;
  workspaceAvailableQuota: IQuota;
  deleteTemplate: (id: string) => void;
  editTemplate: (template: Template) => void;
  createInstance: (
    id: string,
    labelSelector?: Record<string, string>,
  ) => Promise<
    FetchResult<
      CreateInstanceMutation,
      Record<string, unknown>,
      Record<string, unknown>
    >
  >;
  expandRow: (value: string, create: boolean) => void;
}
const canCreateInstance = (
  template: Template,
  availableQuota: IQuota,
): boolean => {
  if (!availableQuota) return true;

  const templateCpu = template.resources?.cpu || 0;
  const templateMemory = convertToGiB(template.resources?.memory || '0Gi');
  const templateDisk = convertToGiB(template.resources?.disk || '0Gi');

  const templateOtherResources = {
    ...template.environmentList?.[0]?.resources?.otherResources,
  };

  const normalizedQuotaOther: Record<string, number> = {};
  if (availableQuota.otherResources) {
    Object.entries(availableQuota.otherResources).forEach(([qKey, qVal]) => {
      const k8sKey = getOriginalK8sKey(qKey);
      normalizedQuotaOther[k8sKey] =
        (normalizedQuotaOther[k8sKey] || 0) + Number(qVal);
    });
  }

  let otherResourcesAllowed = true;
  for (const [key, val] of Object.entries(templateOtherResources)) {
    const required = Number(val) || 0;
    if (required <= 0) continue;

    const k8sKey = getOriginalK8sKey(key);
    const available = normalizedQuotaOther[k8sKey] || 0;

    if (available < required) {
      otherResourcesAllowed = false;
      break;
    }
  }

  return (
    availableQuota.instances >= 1 &&
    availableQuota.cpu >= templateCpu &&
    availableQuota.memory >= templateMemory &&
    availableQuota.disk >= templateDisk &&
    otherResourcesAllowed
  );
};

const TemplatesTableRow: FC<ITemplatesTableRowProps> = ({
  template,
  role,
  createInstance,
  deleteTemplate,
  editTemplate,
  expandRow,
  workspaceAvailableQuota,
}) => {
  const canCreate = canCreateInstance(template, workspaceAvailableQuota);

  const stopTimeout = template.cleanup?.stopAfterInactivity ?? 'never';
  const deleteTimeout = template.cleanup?.deleteAfterInactivity ?? 'never';
  const deleteCreationTimeout =
    template.cleanup?.deleteAfterCreation ?? 'never';
  const hasInactivity =
    (stopTimeout && stopTimeout !== 'never') ||
    (deleteTimeout && deleteTimeout !== 'never') ||
    (deleteCreationTimeout && deleteCreationTimeout !== 'never');

  const {
    data: labelsData,
    loading: loadingLabels,
    error: labelsError,
  } = useNodesLabelsQuery({ fetchPolicy: 'no-cache' });

  const { refreshClock } = useContext(TenantContext);
  const [createDisabled, setCreateDisabled] = useState(false);

  const createInstanceHandler = useCallback(() => {
    setCreateDisabled(true);
    createInstance(template.id)
      .then(() => {
        refreshClock();
        setTimeout(setCreateDisabled, 400, false);
        expandRow(template.id, true);
      })
      .catch(() => setCreateDisabled(false));
  }, [createInstance, expandRow, refreshClock, template.id]);

  const handleEditTemplate = () => {
    editTemplate(template);
  };

  return (
    <>
      <div className="w-full flex justify-between py-0">
        <div
          className="flex w-full items-center cursor-pointer"
          onClick={() => expandRow(template.id, false)}
        >
          <Space size="middle">
            <div className="flex items-center">
              {template.hasMultipleEnvironments ? (
                <Tooltip
                  placement="right"
                  title={
                    <div className="p-2">
                      <div className="font-semibold mb-2 text-center">
                        Multiple Environments ({template.environmentList.length}
                        )
                      </div>
                      {template.environmentList.map((env, index) => (
                        <div key={index} className="p-1">
                          <div className="flex items-center gap-2 mb-1">
                            <span className="font-medium">{env.name}</span>
                            {env.guiEnabled ? (
                              <div className="flex items-center gap-1.5">
                                <DesktopOutlined
                                  style={{ fontSize: '14px', color: '#1c7afd' }}
                                />
                                <span className="text-xs">VM GUI</span>
                                {env.persistent && (
                                  <>
                                    <SvgInfinite
                                      width="14px"
                                      className="success-color-fg ml-1"
                                    />
                                    <span className="text-xs">Persistent</span>
                                  </>
                                )}
                              </div>
                            ) : env.environmentType === 'Container' ? (
                              <div className="flex items-center gap-1.5">
                                <DockerOutlined
                                  style={{ fontSize: '14px', color: '#1c7afd' }}
                                />
                                <span className="text-xs">Container SSH</span>
                                {env.persistent && (
                                  <>
                                    <SvgInfinite
                                      width="14px"
                                      className="success-color-fg ml-1"
                                    />
                                    <span className="text-xs">Persistent</span>
                                  </>
                                )}
                              </div>
                            ) : (
                              <div className="flex items-center gap-1.5">
                                <CodeOutlined
                                  style={{ fontSize: '14px', color: '#1c7afd' }}
                                />
                                <span className="text-xs">VM SSH</span>
                                {env.persistent && (
                                  <>
                                    <SvgInfinite
                                      width="14px"
                                      className="success-color-fg ml-1"
                                    />
                                    <span className="text-xs">Persistent</span>
                                  </>
                                )}
                              </div>
                            )}
                            {hasInactivity && (
                              <Tooltip
                                title={
                                  <div className="text-left">
                                    {(stopTimeout !== 'never' ||
                                      deleteTimeout !== 'never' ||
                                      deleteCreationTimeout !== 'never') && (
                                      <>
                                        These instances will be: <br />
                                      </>
                                    )}
                                    {stopTimeout !== 'never' && (
                                      <>
                                        ▸ powered off after <b>{stopTimeout}</b>{' '}
                                        of inactivity
                                        <br />
                                      </>
                                    )}
                                    {deleteTimeout !== 'never' && (
                                      <>
                                        ▸ deleted after being stopped for{' '}
                                        <b>{deleteTimeout}</b>
                                        <br />
                                      </>
                                    )}
                                    {deleteCreationTimeout !== 'never' && (
                                      <>
                                        ▸ deleted after{' '}
                                        <b>{deleteCreationTimeout}</b> from
                                        creation
                                      </>
                                    )}
                                  </div>
                                }
                              >
                                <div className="flex items-center">
                                  <ClockCircleOutlined
                                    className="warning-color-fg ml-1"
                                    style={{ fontSize: '14px' }}
                                  />
                                </div>
                              </Tooltip>
                            )}
                          </div>
                        </div>
                      ))}
                    </div>
                  }
                >
                  <Badge
                    count={template.environmentList.length}
                    size="small"
                    color="green"
                    offset={[3, -3]}
                  >
                    <AppstoreAddOutlined
                      style={{ fontSize: '24px', color: '#1c7afd' }}
                    />
                  </Badge>
                </Tooltip>
              ) : template.gui ? (
                <DesktopOutlined
                  style={{ fontSize: '24px', color: '#1c7afd' }}
                />
              ) : (
                <CodeOutlined style={{ fontSize: '24px', color: '#1c7afd' }} />
              )}
              <label className="ml-3 cursor-pointer">
                <Space>
                  {template.description !== '' ? (
                    <Tooltip title={<span>{template.description}</span>}>
                      {template.name}
                    </Tooltip>
                  ) : (
                    template.name
                  )}
                  {!template.hasMultipleEnvironments &&
                    template.allowPublicExposure && (
                      <Tooltip title="Public Port Exposure - This template allows exposing internal ports to external networks for remote access">
                        <SelectOutlined className="text-fuchsia-400" />
                      </Tooltip>
                    )}
                  {template.hasMultipleEnvironments && (
                    <span className="text-xs text-gray-500 ml-2">
                      ({template.environmentList.length} environments)
                    </span>
                  )}
                </Space>
              </label>
              {template.persistent && (
                <Tooltip
                  title={
                    <>
                      <div className="text-center">
                        These Instances can be stopped and restarted without
                        being deleted.
                      </div>
                      <div className="text-center">
                        Your files won't be deleted in case of an internal
                        disservice of CrownLabs.
                      </div>
                    </>
                  }
                >
                  <div className="success-color-fg ml-3 flex items-center">
                    <SvgInfinite width="22px" />
                  </div>
                </Tooltip>
              )}
              {hasInactivity && (
                <Tooltip
                  title={
                    <div className="text-left">
                      {(stopTimeout !== 'never' ||
                        deleteTimeout !== 'never' ||
                        deleteCreationTimeout !== 'never') && (
                        <>
                          These instances will be: <br />
                        </>
                      )}
                      {stopTimeout !== 'never' && (
                        <>
                          ▸ powered off after <b>{stopTimeout}</b> of inactivity
                          <br />
                        </>
                      )}
                      {deleteTimeout !== 'never' && (
                        <>
                          ▸ deleted after being stopped for{' '}
                          <b>{deleteTimeout}</b>
                          <br />
                        </>
                      )}
                      {deleteCreationTimeout !== 'never' && (
                        <>
                          ▸ deleted after <b>{deleteCreationTimeout}</b> from
                          creation
                        </>
                      )}
                    </div>
                  }
                >
                  <div className="ml-3 flex warning-color-fg items-center">
                    <ClockCircleOutlined style={{ fontSize: '18px' }} />
                  </div>
                </Tooltip>
              )}
              {template.nodeSelector && (
                <div className="ml-3 flex items-center">
                  <NodeSelectorIcon
                    isOnWorkspace={true}
                    nodeSelector={template.nodeSelector}
                  />
                </div>
              )}
            </div>
          </Space>
        </div>
        <Space size="small">
          {template.instances.length ? (
            <Badge
              count={template.instances.length}
              color="blue"
              className="mx-2"
            />
          ) : (
            ''
          )}

          <Tooltip
            placement="left"
            title={
              <>
                {template.hasMultipleEnvironments ? (
                  <div>
                    <div className="font-semibold mb-2">
                      Multiple Environments ({template.environmentList.length}):
                    </div>
                    {template.environmentList.map((env, index) => {
                      const envOther = env.resources?.otherResources;
                      return (
                        <div
                          key={index}
                          className="mb-2 p-2 border-l-2 border-blue-300"
                        >
                          <div className="font-medium">Env: {env.name}</div>
                          <div>GUI: {env.guiEnabled ? 'Yes' : 'No'}</div>
                          <div>CPU: {env.resources.cpu} core(s)</div>
                          <div>
                            RAM:{' '}
                            {convertToGiB(env.resources.memory) ||
                              'unavailable'}{' '}
                            GiB
                          </div>
                          {env.persistent && (
                            <div>
                              DISK:{' '}
                              {convertToGiB(env.resources.disk) ||
                                'unavailable'}{' '}
                              GiB
                            </div>
                          )}
                          {Object.entries(envOther || {}).map(
                            ([key, val]: [string, number | string]) => {
                              const numericVal = Number(val);
                              return numericVal > 0 ? (
                                <div key={key}>
                                  {formatExtendedResourceLabel(key)}:{' '}
                                  {numericVal}
                                </div>
                              ) : null;
                            },
                          )}
                        </div>
                      );
                    })}
                    <div className="mt-2 pt-2 border-t border-gray-300">
                      <div className="font-medium">Total Resources:</div>
                      <div>Total CPU: {template.resources.cpu} core(s)</div>
                      <div>
                        Total RAM:{' '}
                        {convertToGiB(template.resources.memory) ||
                          'unavailable'}{' '}
                        GiB
                      </div>
                      {template.persistent && (
                        <div>
                          Total DISK:{' '}
                          {convertToGiB(template.resources.disk) ||
                            'unavailable'}{' '}
                          GiB
                        </div>
                      )}
                      {(() => {
                        const totalOther: Record<string, number> = {};
                        template.environmentList.forEach(env => {
                          if (env.resources?.otherResources) {
                            Object.entries(
                              env.resources.otherResources,
                            ).forEach(([k, v]) => {
                              const k8sKey = getOriginalK8sKey(k);
                              totalOther[k8sKey] =
                                (totalOther[k8sKey] || 0) + Number(v);
                            });
                          }
                        });
                        if (template.resources?.otherResources) {
                          Object.entries(
                            template.resources.otherResources,
                          ).forEach(([k, v]) => {
                            const k8sKey = getOriginalK8sKey(k);
                            if (!totalOther[k8sKey]) {
                              totalOther[k8sKey] = Number(v);
                            }
                          });
                        }

                        return Object.entries(totalOther).map(([key, val]) => {
                          const numericVal = Number(val);
                          return numericVal > 0 ? (
                            <div key={key}>
                              Total {formatExtendedResourceLabel(key)}:{' '}
                              {numericVal}
                            </div>
                          ) : null;
                        });
                      })()}
                    </div>
                  </div>
                ) : (
                  <>
                    <div>
                      CPU: {template.resources.cpu || 'unavailable'}vCPU(s)
                    </div>
                    <div>
                      RAM:{' '}
                      {convertToGiB(template.resources.memory) || 'unavailable'}
                      GiB
                    </div>
                    <div>
                      {template.persistent
                        ? ` DISK: ${
                            convertToGiB(template.resources.disk) ||
                            'unavailable'
                          }GiB`
                        : ''}
                    </div>
                    {(() => {
                      const singleOther = {
                        ...template.environmentList?.[0]?.resources
                          ?.otherResources,
                      };
                      return Object.entries(singleOther).map(([key, val]) => {
                        const numericVal = Number(val);
                        return numericVal > 0 ? (
                          <div key={key}>
                            {formatExtendedResourceLabel(key)}: {numericVal}
                          </div>
                        ) : null;
                      });
                    })()}
                  </>
                )}
              </>
            }
          >
            <Button type="link" color="orange" size="middle" className="px-0">
              Info
            </Button>
          </Tooltip>
          {template.deletionMessage ? (
            <Badge
              status="processing"
              text={<>Deletion pending. {template.deletionMessage}</>}
            />
          ) : role === WorkspaceRole.manager ? (
            <TemplatesTableRowSettings
              id={template.id}
              template={template}
              createInstance={createInstance}
              editTemplate={handleEditTemplate}
              deleteTemplate={deleteTemplate}
            />
          ) : (
            <Tooltip placement="top" title="Create Instance">
              <Button
                onClick={createInstanceHandler}
                className="xs:hidden block"
                type="link"
                color="primary"
                size="large"
                icon={<PlayCircleOutlined style={{ fontSize: '22px' }} />}
              />
            </Tooltip>
          )}
          {template.deletionMessage ? null : !canCreate ? (
            <Tooltip
              classNames={{ root: 'w-44' }}
              title={
                <div className="text-center">
                  <div>Not enough resources available.</div>
                  <div>Check your workspace quota usage.</div>
                </div>
              }
            >
              <span className="cursor-not-allowed">
                <Button
                  onClick={createInstanceHandler}
                  className="hidden xs:block pointer-events-none"
                  disabled={createDisabled || !canCreate}
                  type="primary"
                  shape="round"
                  size={'middle'}
                >
                  Create
                </Button>
              </span>
            </Tooltip>
          ) : template.nodeSelector &&
            JSON.stringify(template.nodeSelector) === '{}' ? (
            <Dropdown.Button
              menu={{
                items:
                  loadingLabels || labelsError
                    ? [
                        {
                          key: 'error',
                          label: loadingLabels
                            ? 'Loading labels...'
                            : 'Error loading labels',
                          disabled: true,
                        },
                      ]
                    : labelsData?.labels?.map(({ key, value }) => ({
                        key: JSON.stringify({ [key]: value }),
                        label: `${cleanupLabels(key)}=${value}`,
                        disabled: loadingLabels,
                        onClick: () => {
                          setCreateDisabled(true);
                          createInstance(template.id, JSON.parse(key))
                            .then(() => {
                              refreshClock();
                              setTimeout(setCreateDisabled, 400, false);
                              expandRow(template.id, true);
                            })
                            .catch(() => setCreateDisabled(false));
                        },
                      })) || [],
              }}
              onClick={createInstanceHandler}
              disabled={createDisabled || !canCreate}
              type="primary"
              size={'middle'}
            >
              Create
            </Dropdown.Button>
          ) : (
            <Button
              onClick={createInstanceHandler}
              className="hidden xs:block"
              disabled={createDisabled || !canCreate}
              type="primary"
              shape="round"
              size={'middle'}
            >
              Create
            </Button>
          )}
        </Space>
      </div>
    </>
  );
};

export default TemplatesTableRow;
