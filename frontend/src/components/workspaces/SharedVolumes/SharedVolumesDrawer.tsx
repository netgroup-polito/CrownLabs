import { Badge, Drawer, Empty, Space, Table, Tooltip } from 'antd';
import { Button } from 'antd';
import type { SharedVolume } from '../../../utils';
import { approximate, convertToGiB } from '../../../utils';
import type { FC } from 'react';
import { useContext, useEffect, useState } from 'react';
import {
  UpdateType,
  type UpdatedWorkspaceSharedVolumesSubscription,
  useApplySharedVolumeMutation,
  useCreateSharedVolumeMutation,
  useDeleteSharedVolumeMutation,
  useWorkspaceSharedVolumesQuery,
} from '../../../generated-types';
import { ErrorContext } from '../../../errorHandling/ErrorContext';
import { makeGuiSharedVolume } from '../../../utilsLogic';
import type { FetchPolicy } from '@apollo/client';
import { ErrorTypes } from '../../../errorHandling/utils';
import { updatedWorkspaceSharedVolumes } from '../../../graphql-components/subscription';
import { EditOutlined, DeleteOutlined, PlusOutlined } from '@ant-design/icons';
import RowShVolStatus from './RowShVolStatus/RowShVolStatus';
import SharedVolumeForm, {
  Actions,
} from './SharedVolumeForms/SharedVolumeForm';
import { ModalAlert } from '../../common/ModalAlert';
import { getShVolPatchJson } from '../../../graphql-components/utils';

export interface ISharedVolumesDrawerProps {
  workspaceNamespace: string;
  isPersonal?: boolean;
}

const fetchPolicy_networkOnly: FetchPolicy = 'network-only';
const hoverColor = 'rgb(129, 181, 255)';

const SharedVolumeDrawer: FC<ISharedVolumesDrawerProps> = ({ ...props }) => {
  const { workspaceNamespace, isPersonal } = props;

  const { apolloErrorCatcher, makeErrorCatcher } = useContext(ErrorContext);

  const [open, setOpen] = useState(false);
  const [isCreateOpen, setCreateOpen] = useState(false);
  const [isEditOpen, setEditOpen] = useState(false);
  const [editShVolWorkspaceName, setEditShVolWorkspaceName] =
    useState<string>('');
  const [editName, setEditName] = useState<string>('');
  const [editSize, setEditSize] = useState<number>(1);
  const [showDeleteModalConfirm, setShowDeleteModalConfirm] = useState(false);
  const [selectedShVol, setSelectedShVol] = useState<SharedVolume>();

  const shouldFetch = !!workspaceNamespace && isPersonal === false;

  const {
    data,
    loading: loadingSharedVolumes,
    error: errorSharedVolumes,
    refetch: refetchSharedVolumes,
    subscribeToMore,
  } = useWorkspaceSharedVolumesQuery({
    variables: { workspaceNamespace },
    onError: apolloErrorCatcher,
    fetchPolicy: fetchPolicy_networkOnly,
    skip: !shouldFetch,
  });

  const dataShVols: SharedVolume[] =
    data?.sharedvolumeList?.sharedvolumes
      ?.filter((sv): sv is NonNullable<typeof sv> => sv != null)
      .map(sv => makeGuiSharedVolume(sv))
      .sort((a, b) => (a.prettyName ?? '').localeCompare(b.prettyName ?? '')) ??
    [];

  const [createShVolMutation, { loading: loadingCreateShVolMutation }] =
    useCreateSharedVolumeMutation({
      onError: apolloErrorCatcher,
    });

  const [applyShVolMutation, { loading: loadingApplyShVolMutation }] =
    useApplySharedVolumeMutation({
      onError: apolloErrorCatcher,
    });

  const [deleteShVolMutation, { loading: loadingDeleteShVolMutation }] =
    useDeleteSharedVolumeMutation({
      onError: apolloErrorCatcher,
    });

  const reloadSharedVolumes = async () => {
    await refetchSharedVolumes();
  };

  useEffect(() => {
    if (!shouldFetch || loadingSharedVolumes || errorSharedVolumes) return;

    const unsubscribe =
      subscribeToMore<UpdatedWorkspaceSharedVolumesSubscription>({
        document: updatedWorkspaceSharedVolumes,
        variables: { workspaceNamespace },
        onError: makeErrorCatcher(ErrorTypes.GenericError),
        updateQuery: (previous, { subscriptionData }) => {
          const update = subscriptionData.data?.updatedSharedVolume;
          const volume = update?.sharedVolume;
          const name = volume?.metadata?.name;
          const sharedvolumeList = previous.sharedvolumeList;

          if (!sharedvolumeList || !name) return previous;

          const matchesVolume = (
            item: (typeof sharedvolumeList.sharedvolumes)[number],
          ) => item?.metadata?.name === name;

          if (update?.updateType === UpdateType.Deleted) {
            return {
              ...previous,
              sharedvolumeList: {
                ...sharedvolumeList,
                sharedvolumes: sharedvolumeList.sharedvolumes.filter(
                  item => !matchesVolume(item),
                ),
              },
            };
          }

          if (
            update?.updateType !== UpdateType.Added &&
            update?.updateType !== UpdateType.Modified
          ) {
            return previous;
          }

          return {
            ...previous,
            sharedvolumeList: {
              ...sharedvolumeList,
              sharedvolumes: sharedvolumeList.sharedvolumes.some(matchesVolume)
                ? sharedvolumeList.sharedvolumes.map(item =>
                    matchesVolume(item) ? volume : item,
                  )
                : [...sharedvolumeList.sharedvolumes, volume],
            },
          };
        },
      });

    return unsubscribe;
  }, [
    shouldFetch,
    loadingSharedVolumes,
    errorSharedVolumes,
    subscribeToMore,
    workspaceNamespace,
    makeErrorCatcher,
  ]);

  const columns = [
    {
      title: 'Name',
      dataIndex: 'prettyName',
      key: 'prettyName',
      render: (prettyName: string, shvol: SharedVolume) => (
        <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
          <RowShVolStatus phase={shvol.phase} />
          <span>{prettyName}</span>
        </div>
      ),
    },
    {
      title: 'Size',
      dataIndex: 'size',
      key: 'size',
      render: (size: string) => <span>{size}B</span>,
    },
    {
      title: 'Action',
      dataIndex: 'id',
      key: 'action',
      render: (_: unknown, shvol: SharedVolume) => (
        <span style={{ display: 'flex', gap: '8px' }}>
          <EditOutlined
            style={{ cursor: 'pointer' }}
            onMouseEnter={e => (e.currentTarget.style.color = hoverColor)}
            onMouseLeave={e => (e.currentTarget.style.color = '')}
            onClick={() => {
              setEditShVolWorkspaceName(shvol.name);
              setEditName(shvol.prettyName);
              setEditSize(approximate(convertToGiB(shvol.size), 2) || 0.01);
              setEditOpen(true);
            }}
          />
          <Tooltip title="Remember that you cannot delete a Shared Volume that is mounted on a Template. Unmount it before deletion.">
            <DeleteOutlined
              style={{ cursor: 'pointer' }}
              onMouseEnter={e => (e.currentTarget.style.color = hoverColor)}
              onMouseLeave={e => (e.currentTarget.style.color = '')}
              onClick={() => {
                if (!loadingDeleteShVolMutation) {
                  setSelectedShVol(shvol);
                  setShowDeleteModalConfirm(true);
                }
              }}
            />
          </Tooltip>
        </span>
      ),
    },
  ];

  return (
    <div>
      {!loadingSharedVolumes && !errorSharedVolumes && dataShVols ? (
        <div
          className="flex justify-center items-center"
          style={{
            marginTop: '1em',
          }}
        >
          <Badge count={dataShVols.length}>
            <Button
              className="xs:block"
              type="primary"
              shape="round"
              size={'middle'}
              onClick={() => setOpen(true)}
            >
              Shared Volumes
            </Button>
          </Badge>

          {/*
            FIXME: Someone makes a scroll bar appear when the Drawer is opening.
          */}
          <Drawer
            title="Shared Volumes"
            placement="bottom"
            height={300}
            getContainer={false}
            open={open}
            onClose={() => setOpen(false)}
            rootStyle={{
              position: 'absolute',
              zIndex: 1000,
            }}
            extra={
              <Space>
                <Button
                  type="primary"
                  shape="circle"
                  icon={<PlusOutlined />}
                  size="middle"
                  onClick={() => setCreateOpen(true)}
                />
                <SharedVolumeForm
                  key="create-form"
                  open={isCreateOpen}
                  setOpen={setCreateOpen}
                  workspaceNamespace={workspaceNamespace}
                  workspaceName={''}
                  action={Actions.Create}
                  mutation={p =>
                    createShVolMutation({
                      variables: {
                        prettyName: p.prettyName,
                        size: p.size,
                        workspaceNamespace: p.wsNs,
                      },
                    })
                  }
                  loading={loadingCreateShVolMutation}
                  reload={reloadSharedVolumes}
                  initialSize={0.5}
                />
              </Space>
            }
          >
            {dataShVols.length ? (
              <>
                <Table columns={columns} dataSource={dataShVols} rowKey="id" />
                <SharedVolumeForm
                  key={`edit-form-${editName}`}
                  open={isEditOpen}
                  setOpen={setEditOpen}
                  workspaceNamespace={workspaceNamespace}
                  workspaceName={editShVolWorkspaceName}
                  action={Actions.Update}
                  initialName={editName}
                  initialSize={editSize}
                  mutation={p =>
                    applyShVolMutation({
                      variables: {
                        workspaceNamespace: p.wsNs,
                        name: p.wsName,
                        patchJson: getShVolPatchJson({
                          prettyName: p.prettyName,
                          size: p.size,
                        }),
                        manager: 'frontend-shvol-editor',
                      },
                    })
                  }
                  loading={loadingApplyShVolMutation}
                  reload={reloadSharedVolumes}
                />
                <ModalAlert
                  headTitle="Confirm Shared Volume deletion"
                  message={
                    <>
                      Do you really want to delete{' '}
                      <b>{selectedShVol?.prettyName}</b>?<br />
                      All data will be lost.
                    </>
                  }
                  description={`Remember that you cannot delete a Shared Volume that is mounted on a Template. Unmount it before deletion.`}
                  type="warning"
                  buttons={[
                    <Button
                      key={0}
                      shape="round"
                      className="mr-2 w-24"
                      type="primary"
                      onClick={() => setShowDeleteModalConfirm(false)}
                    >
                      Close
                    </Button>,
                    <Button
                      key={1}
                      shape="round"
                      className="ml-2 w-24"
                      color="red"
                      onClick={async () => {
                        if (selectedShVol) {
                          await deleteShVolMutation({
                            variables: {
                              workspaceNamespace: selectedShVol.namespace,
                              name: selectedShVol.name,
                            },
                          });
                          reloadSharedVolumes();
                        }
                        setShowDeleteModalConfirm(false);
                      }}
                    >
                      Delete
                    </Button>,
                  ]}
                  show={showDeleteModalConfirm}
                  setShow={setShowDeleteModalConfirm}
                />
              </>
            ) : (
              <Empty
                image={Empty.PRESENTED_IMAGE_SIMPLE}
                description="No Shared Volumes found"
              />
            )}
          </Drawer>
        </div>
      ) : null}
    </div>
  );
};

export default SharedVolumeDrawer;
