import {
  CloseCircleOutlined,
  DeleteOutlined,
  InfoCircleOutlined,
  LoadingOutlined,
} from '@ant-design/icons';
import { Badge, Button, Drawer, Empty, Table, Tooltip, message } from 'antd';
import { useContext, useMemo, useState, type FC } from 'react';
import {
  InstanceSnapshotStatusPhase,
  type WorkspaceImageFieldsFragment,
  useDeleteWorkspaceImageMutation,
  useWorkspaceImagesQuery,
} from '../../../generated-types';
import { ErrorContext } from '../../../errorHandling/ErrorContext';
import { ModalAlert } from '../../common/ModalAlert';
import { WorkspaceImagesContext } from '../../../contexts/WorkspaceImagesContext';

type WorkspaceImage = {
  id: string;
  resourceName: string;
  name: string;
  author: string;
  description: string;
  size: string;
  createdAt: string;
  phase?: InstanceSnapshotStatusPhase;
  deleteBlockedReason?: string;
};

const formatCreationDate = (value?: string | null) => {
  if (!value) return '—';

  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return '—';

  return new Intl.DateTimeFormat(undefined, {
    dateStyle: 'medium',
    timeStyle: 'short',
  }).format(date);
};

function deleteBlockedReason(image?: WorkspaceImageFieldsFragment | null) {
  const usage = image?.status?.conditions?.find(c => c?.type === 'InUse');
  if (
    usage?.status === 'False' &&
    image?.metadata?.uid &&
    image.metadata.resourceVersion
  )
    return undefined;
  if (usage?.status === 'True')
    return usage.message || 'A LocalVM template uses this image.';
  return 'Waiting for the operator to check template references.';
}

const ImagesDrawer: FC = () => {
  const { apolloErrorCatcher } = useContext(ErrorContext);
  const { data: cachedImages, workspaceNamespace } = useContext(
    WorkspaceImagesContext,
  );
  const [open, setOpen] = useState(false);
  const {
    data: currentImages,
    loading: loadingImages,
    error: imagesError,
    refetch,
  } = useWorkspaceImagesQuery({
    variables: { workspaceNamespace: workspaceNamespace ?? '' },
    skip: !open || !workspaceNamespace,
    fetchPolicy: 'network-only',
    pollInterval: open ? 10_000 : 0,
    onError: apolloErrorCatcher,
  });
  const data = open ? currentImages : cachedImages;
  const [selectedId, setSelectedId] = useState<string>();
  const [deletingImage, setDeletingImage] = useState(false);
  const [deleteWorkspaceImage] = useDeleteWorkspaceImageMutation({
    onError: error => {
      const conflict = error.graphQLErrors.some(
        ({ extensions = {} }) =>
          Number(extensions.http ?? extensions.statusCode) === 409 ||
          (extensions.k8s as { code?: number } | undefined)?.code === 409,
      );
      const network = error.networkError;
      if (
        conflict ||
        (network && 'statusCode' in network && network.statusCode === 409)
      ) {
        void message.warning(
          'This image changed. Review its current status before confirming deletion again.',
        );
        return;
      }
      apolloErrorCatcher(error);
    },
  });

  const images = useMemo<WorkspaceImage[]>(
    () =>
      (data?.imageList?.images ?? [])
        .filter(image => image?.metadata?.name)
        .map(image => ({
          id: image?.metadata?.uid ?? image?.metadata?.name ?? '',
          resourceName: image?.metadata?.name ?? '',
          name: image?.spec?.imageName ?? image?.metadata?.name ?? '',
          author:
            (image?.metadata?.labels as Record<string, string> | null)
              ?.crownlabsPolitoItTenant ??
            (image?.metadata?.labels as Record<string, string> | null)?.[
              'crownlabs.polito.it/tenant'
            ] ??
            'Unknown',
          description:
            image?.spec?.description?.trim() || 'No description provided.',
          size: image?.status?.artifact?.volumeSize
            ? String(image.status.artifact.volumeSize)
            : '—',
          createdAt: formatCreationDate(image?.metadata?.creationTimestamp),
          phase: image?.status?.phase,
          deleteBlockedReason: deleteBlockedReason(
            loadingImages || imagesError ? undefined : image,
          ),
        }))
        .sort((a, b) => a.name.localeCompare(b.name)),
    [data?.imageList?.images, loadingImages, imagesError],
  );

  const selectedImage = images.find(image => image.id === selectedId);
  const confirmDelete = async () => {
    if (
      deletingImage ||
      !selectedImage ||
      selectedImage.deleteBlockedReason ||
      !workspaceNamespace
    )
      return;

    setDeletingImage(true);
    try {
      const { data: latest } = await refetch();
      const image = latest.imageList?.images.find(
        item => item?.metadata?.uid === selectedImage.id,
      );
      const resourceVersion = image?.metadata?.resourceVersion;
      if (!resourceVersion || deleteBlockedReason(image)) return;

      const result = await deleteWorkspaceImage({
        variables: {
          workspaceNamespace,
          imageName: selectedImage.resourceName,
          uid: selectedImage.id,
          resourceVersion,
        },
      });
      if (!result.data?.deletedImage) {
        await refetch();
        return;
      }
      setSelectedId(undefined);
    } finally {
      setDeletingImage(false);
    }
  };

  const columns = [
    {
      title: 'Name',
      dataIndex: 'name',
      key: 'name',
      render: (name: string, image: WorkspaceImage) => (
        <span className="flex items-center gap-2">
          {name}
          <Tooltip
            title={
              <div>
                <div>{image.description}</div>
                <div className="mt-1">
                  <b>Author:</b> {image.author}
                </div>
              </div>
            }
            placement="top"
            trigger="hover"
            zIndex={2000}
            getPopupContainer={() => document.body}
          >
            <span
              className="inline-flex cursor-help"
              aria-label={`Description for ${image.name}`}
            >
              <InfoCircleOutlined />
            </span>
          </Tooltip>
          {image.phase === InstanceSnapshotStatusPhase.Completed ? (
            <span className="success-color-fg font-medium">ready</span>
          ) : image.phase === InstanceSnapshotStatusPhase.Failed ? (
            <Tooltip title="Image creation failed">
              <CloseCircleOutlined
                className="danger-color-fg"
                aria-label="Image creation failed"
              />
            </Tooltip>
          ) : (
            <Tooltip title="Image creation in progress">
              <LoadingOutlined
                className="warning-color-fg"
                aria-label="Image creation in progress"
                spin
              />
            </Tooltip>
          )}
        </span>
      ),
    },
    {
      title: 'Size',
      dataIndex: 'size',
      key: 'size',
    },
    {
      title: 'Created',
      dataIndex: 'createdAt',
      key: 'createdAt',
    },
    {
      title: 'Action',
      key: 'action',
      width: 90,
      render: (_: unknown, image: WorkspaceImage) => (
        <Tooltip title={image.deleteBlockedReason ?? 'Delete image'}>
          <span>
            <Button
              type="text"
              icon={<DeleteOutlined />}
              disabled={deletingImage || !!image.deleteBlockedReason}
              aria-label={`Delete ${image.name}`}
              onClick={() => setSelectedId(image.id)}
            />
          </span>
        </Tooltip>
      ),
    },
  ];

  return (
    <div
      className="flex justify-center items-center"
      style={{ marginTop: '1em' }}
    >
      <Badge count={images.length}>
        <Button
          className="xs:block"
          type="primary"
          shape="round"
          size="middle"
          onClick={() => setOpen(true)}
        >
          Images
        </Button>
      </Badge>

      <Drawer
        title="Images"
        placement="bottom"
        height={300}
        getContainer={false}
        open={open}
        onClose={() => {
          setOpen(false);
          setSelectedId(undefined);
        }}
        rootStyle={{
          position: 'absolute',
          zIndex: 1000,
        }}
      >
        {images.length || loadingImages ? (
          <Table
            columns={columns}
            dataSource={images}
            rowKey="id"
            pagination={false}
            loading={loadingImages}
          />
        ) : (
          <Empty
            image={Empty.PRESENTED_IMAGE_SIMPLE}
            description="No images found"
          />
        )}

        <ModalAlert
          headTitle="Confirm image deletion"
          message={
            <>
              Do you really want to delete <b>{selectedImage?.name}</b>?
              <br />
              The image and its associated data will no longer be available.
            </>
          }
          description={
            selectedImage?.deleteBlockedReason ??
            'This action cannot be undone.'
          }
          type="warning"
          buttons={[
            <Button
              key="close"
              shape="round"
              className="mr-2 w-24"
              type="default"
              disabled={deletingImage}
              onClick={() => setSelectedId(undefined)}
            >
              Close
            </Button>,
            <Button
              key="delete"
              shape="round"
              className="ml-2 w-24"
              type="primary"
              danger
              disabled={!selectedImage || !!selectedImage.deleteBlockedReason}
              loading={deletingImage}
              onClick={() => void confirmDelete().catch(() => undefined)}
            >
              Delete
            </Button>,
          ]}
          show={!!selectedImage}
          setShow={visible => {
            if (!visible && !deletingImage) setSelectedId(undefined);
          }}
        />
      </Drawer>
    </div>
  );
};

export default ImagesDrawer;
