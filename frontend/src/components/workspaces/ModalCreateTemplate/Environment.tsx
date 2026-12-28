import { InfoCircleOutlined } from '@ant-design/icons';
import {
  Checkbox,
  Form,
  Input,
  Select,
  Flex,
  Tooltip,
  InputNumber,
  Space,
  Cascader,
  ConfigProvider,
  Empty,
  Typography,
} from 'antd';
import { useContext, useEffect, useState, type FC } from 'react';
import {
  EnvironmentType,
  InstanceSnapshotStatusPhase,
} from '../../../generated-types';
import { WorkspaceImagesContext } from '../../../contexts/WorkspaceImagesContext';
import { SharedVolumeList } from './SharedVolumeList';
import type { SharedVolume } from '../../../utils';
import type {
  ChildFormItem,
  Resources,
  TemplateFormEnv,
  Image,
  ImageList,
} from './types';
import {
  formItemLayout,
  getImageNameNoVer,
  getSnapshotDateTime,
  isInImageList,
  volumeSizeToGiB,
} from './utils';
import type { DefaultOptionType } from 'antd/es/cascader';

// Environment type options
const environmentTypeOptions = [
  { value: EnvironmentType.VirtualMachine, label: 'Virtual Machine' },
  { value: EnvironmentType.CloudVm, label: 'Cloud VM' },
  { value: EnvironmentType.LocalVm, label: 'Local VM' },
  { value: EnvironmentType.Cluster, label: 'Kubernetes Cluster' },
  { value: EnvironmentType.Standalone, label: 'Container (Standalone)' },
  //{ value: EnvironmentType.Container, label: 'Container' },
];

// A disabled empty state keeps the source's side menu expandable.
const emptyImageOptions: DefaultOptionType[] = [
  {
    value: 'empty',
    label: (
      <Empty
        image={Empty.PRESENTED_IMAGE_SIMPLE}
        description="No images available"
      />
    ),
    disabled: true,
  },
];

const getImageNamesCascader = (images: Image[]) => {
  const imageMap: Record<
    string,
    {
      value: string;
      label: string;
      children: { value: string; label: string }[];
    }
  > = {};

  images.forEach(img => {
    const baseName = getImageNameNoVer(img.name);
    const version = img.name.slice(baseName.length + 1);

    if (!imageMap[baseName]) {
      imageMap[baseName] = {
        value: baseName,
        label: baseName,
        children: [],
      };
    }

    imageMap[baseName].children.push({
      value: version,
      label: version,
    });
  });

  const options = Object.values(imageMap).sort((a, b) =>
    a.label.localeCompare(b.label),
  );
  return options;
};

const getAvailableImagesForEnvironment = (
  envType: EnvironmentType | '' | undefined,
  availableImagesVM: Image[],
  availableImagesContainer: Image[],
) => {
  switch (envType) {
    case EnvironmentType.Container:
    case EnvironmentType.Standalone:
      return availableImagesContainer;
    case EnvironmentType.VirtualMachine:
    case EnvironmentType.CloudVm:
    default:
      return availableImagesVM;
  }
};

type EnvironmentProps = {
  clusterFlavorNames?: string[];
  availableImagesVM: Image[];
  availableImagesContainer: Image[];
  resources: Resources;
  sharedVolumes: SharedVolume[];
  isPersonal: boolean;
  publicSnapshotImageList?: ImageList;
  loadingPublicSnapshotImageList: boolean;
  publicSnapshotImageListError: boolean;
  loadingClusterFlavors: boolean;
  clusterFlavorsError: boolean;
} & ChildFormItem;

export const Environment: FC<EnvironmentProps> = ({
  clusterFlavorNames,
  parentFormName: name,
  restField,
  availableImagesVM,
  availableImagesContainer,
  resources,
  sharedVolumes,
  isPersonal,
  publicSnapshotImageList,
  loadingPublicSnapshotImageList,
  publicSnapshotImageListError,
  loadingClusterFlavors,
  clusterFlavorsError,
}) => {
  const form = Form.useFormInstance();

  const environments = Form.useWatch<TemplateFormEnv[] | undefined>(
    'environments',
  );

  const propInputField = {
    labelCol: { span: 24 },
    wrapperCol: { span: 24 },
    className: 'mb-0',
  };

  // Custom validator for unique environment names
  const validateUniqueName = (currIndex: number) => {
    return async (_: unknown, name: string) => {
      if (!environments || !name) return;

      const trimmedName = name.trim().toLowerCase();
      const duplicateIndex = environments.findIndex(
        (env, idx) =>
          idx !== currIndex && env.name.toLowerCase() === trimmedName,
      );

      if (duplicateIndex !== -1) {
        throw new Error(`Name "${name}" is already used`);
      }
    };
  };

  // Function to trigger validation of all name fields when any name changes
  const handleNameChange = (changedIndex: number) => {
    if (!environments) return;

    // Validate all other name fields to update their validation status
    environments.forEach((_: TemplateFormEnv, idx: number) => {
      if (idx !== changedIndex) {
        form.validateFields([['environments', idx, 'name']]).catch(() => {
          // Ignore validation errors, just trigger the validation
        });
      }
    });
  };

  const validateImageName = async (_: unknown, image: string) => {
    if (!environments || !image) return;

    const cleanImage = image.replace(/:$/, '');

    // Check if the image is in the list of available images (Local Registry)
    const availableImages = getAvailableImagesForEnvironment(
      currentEnvironmentType,
      availableImagesVM,
      availableImagesContainer,
    );

    const nameWithoutVersion = getImageNameNoVer(cleanImage);
    const versionsForName = availableImages
      .filter(img => getImageNameNoVer(img.name) === nameWithoutVersion)
      .map(img => img.name);

    const found = versionsForName.find(imgName => imgName === cleanImage);
    if (found) return;

    const dockerImageRegex =
      /^(?:(?=[^/]{1,253})(?!-)[a-zA-Z0-9.-]+(?<!-)(?::[0-9]+)?\/)?(?:(?=[^/]{1,253})(?!-)[a-zA-Z0-9._-]+(?<!-)\/)*(?=[^_.:/]{1,253})[a-zA-Z0-9._-]+(?::(?=[^.:/]{1,128})[a-zA-Z0-9._-]+)?$/;

    if (dockerImageRegex.test(cleanImage)) {
      return;
    }
    throw new Error(
      `Image "${cleanImage}" is not found from local registry and is not a valid registry URL`,
    );
  };
  const [imagesSearchOptions, setImagesSearchOptions] = useState<
    DefaultOptionType[]
  >([]);

  const handleSearch = (value: string) => {
    if (!value) {
      setImagesSearchOptions(getImageNamesCascader(currentAvailableImages));
      return;
    }

    const matchExists = currentAvailableImages.some(img =>
      img.name.toLowerCase().includes(value.toLowerCase()),
    );

    if (!matchExists) {
      const customOption = {
        value: value,
        label: value,
        isCustom: true,
        children: [{ value: '', label: '' }],
      };

      setImagesSearchOptions([
        customOption,
        ...getImageNamesCascader(currentAvailableImages),
      ]);
    } else {
      setImagesSearchOptions(getImageNamesCascader(currentAvailableImages));
    }
  };

  const currentEnvironment = environments?.[name];
  const currentEnvironmentType = currentEnvironment?.environmentType ?? '';
  const isCluster = currentEnvironmentType === EnvironmentType.Cluster;
  const isVirtualMachine =
    currentEnvironmentType === EnvironmentType.VirtualMachine;
  const isStandalone = currentEnvironmentType === EnvironmentType.Standalone;
  const isPersistent = currentEnvironment?.persistent ?? false;
  const canConfigureGui =
    currentEnvironmentType === EnvironmentType.VirtualMachine ||
    currentEnvironmentType === EnvironmentType.LocalVm;
  const {
    data: workspaceImages,
    loading: loadingWorkspaceImages,
    error: workspaceImagesError,
  } = useContext(WorkspaceImagesContext);

  const completedImageOptions = (images: typeof workspaceImages) => {
    const selectableImages = images?.imageList?.images ?? [];
    const imageNameOccurrences = new Map<string, number>();

    selectableImages.forEach(image => {
      const dataVolumeRef = image?.status?.artifact?.dataVolumeRef;
      const imageName = image?.spec?.imageName || image?.metadata?.name;
      if (
        image?.status?.phase === InstanceSnapshotStatusPhase.Completed &&
        dataVolumeRef?.name &&
        dataVolumeRef.namespace &&
        imageName
      ) {
        imageNameOccurrences.set(
          imageName,
          (imageNameOccurrences.get(imageName) ?? 0) + 1,
        );
      }
    });

    return selectableImages
      .flatMap(image => {
        const dataVolumeRef = image?.status?.artifact?.dataVolumeRef;
        const imageName = image?.spec?.imageName || image?.metadata?.name;
        if (
          image?.status?.phase !== InstanceSnapshotStatusPhase.Completed ||
          !dataVolumeRef?.name ||
          !dataVolumeRef.namespace ||
          !imageName
        )
          return [];

        const dateTime = getSnapshotDateTime(
          image?.metadata?.name,
          image?.spec?.imageName,
        );
        const hasDuplicateName = (imageNameOccurrences.get(imageName) ?? 0) > 1;

        // PVC has the same name and namespace as its DataVolume.
        return [
          {
            value: `${dataVolumeRef.namespace}/${dataVolumeRef.name}`,
            label:
              hasDuplicateName && dateTime
                ? `${imageName} (${dateTime})`
                : imageName,
            minimumDiskGiB: volumeSizeToGiB(
              image?.status?.artifact?.volumeSize,
            ),
          },
        ];
      })
      .sort((a, b) => a.label.localeCompare(b.label));
  };

  const completedWorkspaceImages = completedImageOptions(workspaceImages);
  const publicSnapshotImageOptions = (publicSnapshotImageList?.images ?? [])
    .flatMap(image =>
      image.versions.length
        ? image.versions.map(version => {
            const versionDetails = image.versionDetails?.find(
              details => details.version === version,
            );
            return {
              value: `${publicSnapshotImageList!.registryName}/${image.name}-${version}`,
              label: `${image.name} (${version})`,
              minimumDiskGiB: volumeSizeToGiB(versionDetails?.volumeSize),
            };
          })
        : [
            {
              value: `${publicSnapshotImageList!.registryName}/${image.name}`,
              label: image.name,
              minimumDiskGiB: volumeSizeToGiB(
                image.versionDetails?.find(details => details.version === '')
                  ?.volumeSize,
              ),
            },
          ],
    )
    .sort((a, b) => a.label.localeCompare(b.label));
  const publicSnapshotImageValues = new Set(
    publicSnapshotImageOptions.map(image => image.value),
  );
  const localImageOptions: DefaultOptionType[] = [
    {
      value: 'workspace',
      label: 'From this Workspace',
      children:
        loadingWorkspaceImages || workspaceImagesError
          ? [
              {
                value: 'unavailable',
                label: loadingWorkspaceImages
                  ? 'Loading images…'
                  : 'Unable to load images',
                disabled: true,
              },
            ]
          : completedWorkspaceImages.length
            ? completedWorkspaceImages
            : emptyImageOptions,
    },
    {
      value: 'public-registry',
      label: 'From the Public Registry',
      children:
        loadingPublicSnapshotImageList || publicSnapshotImageListError
          ? [
              {
                value: 'unavailable',
                label: loadingPublicSnapshotImageList
                  ? 'Loading images…'
                  : 'Unable to load images',
                disabled: true,
              },
            ]
          : publicSnapshotImageOptions.length
            ? publicSnapshotImageOptions
            : emptyImageOptions,
    },
  ];
  const currentAvailableImages = getAvailableImagesForEnvironment(
    currentEnvironmentType,
    availableImagesVM,
    availableImagesContainer,
  );
  const currentImageValue = Form.useWatch<string | undefined>([
    'environments',
    name,
    'image',
  ]);
  const selectedImageMinimumDisk = currentImageValue
    ? [...completedWorkspaceImages, ...publicSnapshotImageOptions].find(
        image => image.value === currentImageValue,
      )?.minimumDiskGiB
    : undefined;
  const localVmMinimumDisk = Math.max(
    resources.disk.min,
    selectedImageMinimumDisk ?? 0,
  );

  useEffect(() => {
    if (
      currentEnvironmentType !== EnvironmentType.LocalVm ||
      !environments?.[name] ||
      environments[name].disk >= localVmMinimumDisk
    )
      return;

    form.setFieldValue(['environments', name, 'disk'], localVmMinimumDisk);
  }, [currentEnvironmentType, environments, form, localVmMinimumDisk, name]);

  useEffect(() => {
    setImagesSearchOptions(getImageNamesCascader(currentAvailableImages));
  }, [currentAvailableImages]);

  const getImageAlert = (currIndex: number) => {
    if (!environments) return <></>;
    if (!environments[currIndex]) return <></>;
    if (!environments[currIndex].environmentType) return <></>;

    switch (environments[currIndex].environmentType) {
      case EnvironmentType.CloudVm:
        return <CloudVmAlert />;
      case EnvironmentType.Container:
        return <ContainerAlert />;
      case EnvironmentType.Standalone:
        return <StandaloneAlert />;
    }

    return <></>;
  };

  const getGUIDescription = (currIndex: number) => {
    if (!environments) return '';
    if (!environments[currIndex]) return '';

    switch (environments[currIndex].environmentType) {
      case EnvironmentType.Container:
      case EnvironmentType.Standalone:
        return 'Standalone and Container environments only work with GUI and not SSH access';
      case EnvironmentType.CloudVm:
        return 'CloudVM instances do not support GUI access';
    }

    return '';
  };

  const handleEnvTypeChange = (envIndex: number, envType: EnvironmentType) => {
    if (!environments) return;
    if (!environments[envIndex]) return;

    form.setFieldsValue({
      environments: environments.map((env, idx) => {
        if (idx === envIndex) {
          let gui = env.gui;
          let rewriteUrl = env.rewriteUrl;
          let persistent = env.persistent;
          let disk = env.disk;

          switch (envType) {
            case EnvironmentType.Container:
              gui = true;
              rewriteUrl = false;
              break;

            case EnvironmentType.Standalone:
              gui = true;
              rewriteUrl = true;
              break;

            case EnvironmentType.CloudVm:
            case EnvironmentType.LocalVm:
              gui = false;
              rewriteUrl = false;
              persistent = true;
              disk = Math.max(disk, resources.disk.min);
              break;

            case EnvironmentType.VirtualMachine:
              rewriteUrl = false;
              break;
            case EnvironmentType.Cluster:
              gui = false;
              rewriteUrl = false;
              persistent = false;
              disk = 0;
              break;
          }

          return {
            ...env,
            environmentType: envType,
            cluster:
              envType === EnvironmentType.Cluster
                ? (env.cluster ?? { workersCount: 1 })
                : undefined,
            ...(envType === EnvironmentType.Cluster
              ? {
                  sharedVolumeMounts: [],
                  otherResources: {},
                  mountMyDriveVolume: false,
                  storageClassName: undefined,
                  containerStartupOptions: undefined,
                }
              : env.environmentType === EnvironmentType.Cluster
                ? { mountMyDriveVolume: true }
                : {}),
            image:
              envType === EnvironmentType.Cluster ||
              env.environmentType === EnvironmentType.Cluster ||
              envType === EnvironmentType.LocalVm ||
              env.environmentType === EnvironmentType.LocalVm
                ? ''
                : env.image,
            gui: gui,
            rewriteUrl: rewriteUrl,
            persistent: persistent,
            disk: disk,
          };
        }
        return env;
      }),
    });
  };

  const handleResourceChange = (
    currIndex: number,
    field: 'cpu' | 'ram' | 'reservedCpu',
    value: number | null,
  ) => {
    if (value === null) return;
    if (!environments) return;
    if (!environments[currIndex]) return;

    form.setFieldsValue({
      environments: environments.map((env, idx) => {
        if (idx === currIndex) {
          return {
            ...env,
            [field]: value,
          };
        }
        return env;
      }),
    });
  };

  const getExternalImageExample = (currIndex: number): string | undefined => {
    if (!environments) return undefined;
    if (!environments[currIndex]) return undefined;

    switch (environments[currIndex].environmentType) {
      case EnvironmentType.Container:
        return 'Examples: ubuntu:22.04, docker.io/library/nginx:latest';
      case EnvironmentType.Standalone:
        return 'Examples: crownlabs/vscode-rust:v0.2.0, harbor.crownlabs.polito.it/sid/vscode-latex:latest ';
      case EnvironmentType.CloudVm:
        return 'Example: https://cloud-images.ubuntu.com/minimal/releases/noble/release/ubuntu-24.04-minimal-cloudimg-amd64.img';
      default:
        return undefined;
    }
  };

  const getExternalImagePlaceholder = (currIndex: number): string => {
    if (!environments) return 'Enter image name';
    if (!environments[currIndex]) return 'Enter image name';

    switch (environments[currIndex].environmentType) {
      case EnvironmentType.Container:
        return 'Enter image name (e.g., ubuntu:22.04)';
      case EnvironmentType.Standalone:
        return 'Enter image name (e.g., crownlabs/vscode-rust:v0.2.0, harbor.crownlabs.polito.it/sid/vscode-latex:latest)';
      case EnvironmentType.CloudVm:
        return 'Enter image URL (e.g., https://cloud-images.ubuntu.com/...)';
      default:
        return 'Enter image name';
    }
  };

  const handlePersistentChange = (checked: boolean) => {
    if (!environments) return;
    if (!environments[name]) return;

    form.setFieldsValue({
      environments: environments.map((env, idx) => {
        if (idx === name) {
          return {
            ...env,
            persistent: checked,
            disk: checked ? resources.disk.min : 0,
          };
        }
        return env;
      }),
    });
  };

  const getTypeLabelTooltip = (currIndex: number) => {
    const envType = environments?.[currIndex]?.environmentType ?? '';
    const text = (
      <span>
        <strong>{envType} Image Requirements</strong>
        {getImageAlert(currIndex)}
      </span>
    );

    return (
      <span>
        Type
        <Tooltip title={text}>
          {envType !== EnvironmentType.VirtualMachine && (
            <InfoCircleOutlined style={{ marginLeft: 4 }} />
          )}
        </Tooltip>
      </span>
    );
  };

  return (
    <>
      {/* Environment Name */}
      <Form.Item
        {...restField}
        name={[name, 'name']}
        label="Name"
        validateTrigger={['onChange', 'onBlur']}
        rules={[
          { required: true, message: 'Environment name is required' },
          {
            pattern: /^[a-z\d][a-z\d-]{2,10}[a-z\d]$/,
            message:
              'Name must be 4-12 characters: lowercase letters, digits, hyphens (no hyphens at start/end)',
          },
          { validator: validateUniqueName(name) },
        ]}
        validateDebounce={500}
        {...formItemLayout}
      >
        <Input
          placeholder="Environment Name"
          allowClear
          onChange={() => handleNameChange(name)}
        />
      </Form.Item>

      {/* Environment Type Selection */}
      <Form.Item
        label={getTypeLabelTooltip(name)}
        name={[name, 'environmentType']}
        required
        {...formItemLayout}
      >
        <Select
          placeholder="Select environment type"
          getPopupContainer={trigger => trigger.parentElement || document.body}
          onChange={value =>
            handleEnvTypeChange(name, value as EnvironmentType)
          }
        >
          {environmentTypeOptions.map(option => (
            <Select.Option key={option.value} value={option.value}>
              {option.label}
            </Select.Option>
          ))}
        </Select>
      </Form.Item>

      {/* VM Image Selection - Remove {...fullLayout} */}
      {isCluster ? (
        <>
          <ConfigProvider
            renderEmpty={() => (
              <Empty
                image={Empty.PRESENTED_IMAGE_SIMPLE}
                description="No data"
              />
            )}
          >
            <Form.Item
              {...restField}
              label="Cluster flavor"
              name={[name, 'image']}
              dependencies={[['environments', name, 'environmentType']]}
              rules={[
                { required: true, message: 'Select a cluster flavor' },
                {
                  validator: async (_, value: string | undefined) => {
                    if (
                      value &&
                      clusterFlavorNames !== undefined &&
                      !clusterFlavorNames.includes(value)
                    ) {
                      throw new Error(
                        'The selected ClusterFlavor is unavailable. Select an available flavor.',
                      );
                    }
                  },
                },
              ]}
              {...formItemLayout}
              getValueProps={(value?: string) => ({
                value: value || undefined,
              })}
            >
              <Select
                showSearch
                optionFilterProp="label"
                placeholder="Select a cluster flavour"
                options={(clusterFlavorNames ?? []).map(flavor => ({
                  label: flavor,
                  value: flavor,
                }))}
                loading={loadingClusterFlavors}
                disabled={
                  loadingClusterFlavors ||
                  clusterFlavorsError ||
                  clusterFlavorNames === undefined
                }
                getPopupContainer={trigger =>
                  trigger.parentElement || document.body
                }
              />
            </Form.Item>
          </ConfigProvider>
          <Form.Item
            {...restField}
            label="Workers"
            name={[name, 'cluster', 'workersCount']}
            rules={[
              {
                required: true,
                type: 'integer',
                min: 1,
                max: 10,
                message: 'Worker count must be an integer from 1 to 10.',
              },
            ]}
            {...formItemLayout}
          >
            <InputNumber min={1} max={10} step={1} />
          </Form.Item>
        </>
      ) : currentEnvironmentType === EnvironmentType.LocalVm ? (
        <ConfigProvider
          theme={{ components: { Cascader: { dropdownHeight: 'auto' } } }}
        >
          <Form.Item
            {...restField}
            label="Image"
            name={[name, 'image']}
            rules={[{ required: true, message: 'Select an image' }]}
            {...formItemLayout}
            getValueProps={(value?: string) => ({
              value: value
                ? [
                    publicSnapshotImageValues.has(value)
                      ? 'public-registry'
                      : 'workspace',
                    value,
                  ]
                : [],
            })}
            getValueFromEvent={(value: string[]) =>
              value?.length === 2 ? value[1] : ''
            }
          >
            <Cascader
              options={localImageOptions}
              placeholder="Select image source"
              expandTrigger="click"
              changeOnSelect={false}
              displayRender={(labels, selectedOptions) =>
                selectedOptions?.[0]?.value === 'public-registry' &&
                currentImageValue
                  ? currentImageValue.replace('/', ' / ')
                  : labels.join(' / ')
              }
              getPopupContainer={trigger =>
                trigger.parentElement || document.body
              }
            />
          </Form.Item>
        </ConfigProvider>
      ) : isVirtualMachine || isStandalone ? (
        <ConfigProvider
          theme={{
            components: {
              Cascader: {
                dropdownHeight: 'auto',
              },
            },
          }}
        >
          <Form.Item
            {...restField}
            label="Image"
            extra={
              currentImageValue &&
              !isInImageList(
                currentImageValue,
                currentEnvironmentType,
                availableImagesVM,
                availableImagesContainer,
              )
                ? 'Custom image detected, be sure it exists'
                : undefined
            }
            name={[name, 'image']}
            required
            validateTrigger="onChange"
            rules={[
              {
                required: true,
                message: 'Select an image',
              },
              {
                validator: validateImageName,
              },
            ]}
            validateDebounce={500}
            {...formItemLayout}
            getValueProps={value => {
              if (!value) return { value: [] };

              if (
                !isInImageList(
                  value,
                  currentEnvironmentType,
                  availableImagesVM,
                  availableImagesContainer,
                )
              ) {
                return { value: [value] };
              }

              const index = value.indexOf(':');
              if (index === -1) return { value: [value] };
              return { value: [value.slice(0, index), value.slice(index + 1)] };
            }}
            getValueFromEvent={(value: string[]) => {
              if (!value || value.length === 0) return '';

              // Case 1: User has selected an option from the Cascader (both image name and version are present)
              if (value.length === 2 && value[1] !== '') {
                return `${value[0]}:${value[1]}`;
              }

              // Case 2 and 3: Custom/external image (we take the first element and remove the trailing ":" if present)
              const rawImage = value[0];
              return typeof rawImage === 'string'
                ? rawImage.trim().replace(/:$/, '')
                : rawImage;
            }}
          >
            <Cascader
              options={imagesSearchOptions}
              placeholder="Select image and version"
              expandTrigger="hover"
              onSearch={handleSearch}
              showSearch={{
                filter: (inputValue, path) =>
                  path.some(
                    option =>
                      (option.label as string)
                        .toLowerCase()
                        .indexOf(inputValue.toLowerCase()) > -1,
                  ),
                render: (_inputValue, path) =>
                  path[0]?.isCustom ? (
                    <div>Click here to use custom image</div>
                  ) : (
                    path.map(option => option.label).join(' / ')
                  ),
              }}
              getPopupContainer={trigger =>
                trigger.parentElement || document.body
              }
              // Size the menu to its content (e.g. a single custom image entry), up
              // to a max height; columns are stretched to keep them equally tall
              classNames={{
                popup: {
                  root: '[&_.ant-cascader-menus]:items-stretch [&_.ant-cascader-menu]:max-h-[min(320px,40vh)]',
                },
              }}
              onChange={() => {
                setImagesSearchOptions(
                  getImageNamesCascader(currentAvailableImages),
                );
              }}
            />
          </Form.Item>
        </ConfigProvider>
      ) : (
        <>
          {/* External Image Input */}
          <Form.Item
            {...restField}
            label="External Image"
            name={[name, 'image']}
            required
            validateTrigger="onChange"
            labelCol={{ span: 6 }}
            rules={[
              {
                required: true,
                message: 'Enter an external image',
              },
            ]}
            extra={getExternalImageExample(name)}
          >
            <Input
              placeholder={getExternalImagePlaceholder(name)}
              suffix={
                <Tooltip title="Image format: [registry/]repository[:tag] or URL for CloudVM">
                  <InfoCircleOutlined style={{ color: 'rgba(0,0,0,.45)' }} />
                </Tooltip>
              }
            />
          </Form.Item>
        </>
      )}

      {!isCluster && (
        <Flex
          vertical={!isVirtualMachine}
          {...(isVirtualMachine
            ? { justify: 'space-evenly' }
            : { align: 'center' })}
          className="ml-6 gap-2"
        >
          {/* GUI Toggle - hidden for Standalone as it's always enabled */}
          {!isStandalone && (
            <Form.Item label="GUI" className="mb-0">
              <div className="flex items-center gap-2">
                <Form.Item
                  {...restField}
                  name={[name, 'gui']}
                  valuePropName="checked"
                  className="mb-0"
                >
                  <Checkbox disabled={!canConfigureGui} />
                </Form.Item>

                {currentEnvironmentType === EnvironmentType.LocalVm && (
                  <Tooltip title="Make sure the selected image contains an operating system with a graphical desktop installed.">
                    <InfoCircleOutlined aria-label="Local VM GUI requirements" />
                  </Tooltip>
                )}

                <div className="ant-form-item-extra text-xs">
                  {getGUIDescription(name)}
                </div>
              </div>
            </Form.Item>
          )}

          {/* Persistent Checkbox */}
          <Tooltip title="A persistent VM/container disk space won't be destroyed after being turned off.">
            <div>
              <Form.Item label="Persistent" className="mb-0">
                <div className="flex items-center ">
                  <Form.Item
                    {...restField}
                    name={[name, 'persistent']}
                    valuePropName="checked"
                    className="mb-0"
                  >
                    <Checkbox
                      disabled={
                        currentEnvironmentType === EnvironmentType.CloudVm ||
                        currentEnvironmentType === EnvironmentType.LocalVm
                      }
                      onChange={value =>
                        handlePersistentChange(value.target.checked)
                      }
                    />
                  </Form.Item>
                </div>
              </Form.Item>
            </div>
          </Tooltip>

          {/* Rewrite URL toggle - only for Standalone */}
          {/* {getEnvironmentType(name) === EnvironmentType.Standalone && (
        <Form.Item label="Rewrite URL" className="mb-0">
          <div className="flex items-center gap-2">
            <Form.Item
              {...restField}
              name={[name, 'rewriteUrl']}
              valuePropName="checked"
              className="mb-0"
            >
              <Checkbox disabled />
            </Form.Item>

            <div className="ant-form-item-extra text-xs">
              Rewrite incoming URLs to the application URL (required for Standalone).
            </div>
          </div>
        </Form.Item>
      )} */}
        </Flex>
      )}

      {isCluster && (
        <Typography.Text type="secondary" className="block ml-2 mb-2">
          CPU and RAM are assigned per worker.
        </Typography.Text>
      )}
      <Space direction="horizontal" className="ml-2 mb-4">
        {/* CPU Input */}
        <Form.Item
          {...restField}
          label={
            <>
              CPU{' '}
              <Tooltip
                title={
                  isCluster
                    ? 'Number of virtual CPUs allocated to each worker'
                    : 'Number of virtual CPUs allocated to the environment'
                }
              >
                <InfoCircleOutlined className="ml-1" />
              </Tooltip>
            </>
          }
          name={[name, 'cpu']}
          rules={
            isCluster
              ? [
                  {
                    required: true,
                    type: 'integer',
                    min: resources.cpu.min,
                    max: resources.cpu.max,
                  },
                ]
              : []
          }
          {...propInputField}
        >
          <InputNumber
            step={1}
            style={{ width: '120px', textAlignLast: 'center' }}
            min={resources.cpu.min}
            max={resources.cpu.max}
            onChange={value => handleResourceChange(name, 'cpu', value)}
            addonAfter="vCPU"
          />
        </Form.Item>

        {/* RAM Input */}
        <Form.Item
          {...restField}
          name={[name, 'ram']}
          rules={
            isCluster
              ? [
                  {
                    required: true,
                    type: 'number',
                    min: resources.ram.min,
                    max: resources.ram.max,
                  },
                ]
              : []
          }
          label={
            <>
              RAM{' '}
              <Tooltip
                title={
                  isCluster
                    ? 'Amount of RAM allocated to each worker'
                    : 'Amount of RAM allocated to the environment'
                }
              >
                <InfoCircleOutlined className="ml-1" />
              </Tooltip>
            </>
          }
          {...propInputField}
        >
          <InputNumber
            style={{ width: '120px', textAlignLast: 'center' }}
            min={resources.ram.min}
            max={resources.ram.max}
            step={0.25}
            onChange={value => handleResourceChange(name, 'ram', value)}
            addonAfter="GiB"
          />
        </Form.Item>

        {/* Disk */}
        {!isCluster && (
          <Form.Item
            {...restField}
            name={[name, 'disk']}
            dependencies={[['environments', name, 'persistent']]}
            rules={[
              {
                validator: async (_, value: number | null | undefined) => {
                  if (
                    form.getFieldValue(['environments', name, 'persistent']) &&
                    resources.disk.max === 0
                  ) {
                    throw new Error(
                      'Persistent environments require a workspace disk quota.',
                    );
                  }
                  if (
                    currentEnvironmentType === EnvironmentType.LocalVm &&
                    localVmMinimumDisk > resources.disk.max
                  ) {
                    throw new Error(
                      `The selected image requires at least ${localVmMinimumDisk} GiB, but the maximum disk size is ${resources.disk.max} GiB.`,
                    );
                  }
                  if (
                    value !== null &&
                    value !== undefined &&
                    value > resources.disk.max
                  ) {
                    throw new Error(
                      `Disk cannot exceed the maximum of ${resources.disk.max} GiB.`,
                    );
                  }
                  if (currentEnvironmentType !== EnvironmentType.LocalVm)
                    return;
                  if ((value ?? 0) < localVmMinimumDisk) {
                    throw new Error(
                      `Disk must be at least ${localVmMinimumDisk} GiB for the selected image.`,
                    );
                  }
                },
              },
            ]}
            label={
              <>
                Disk{' '}
                <Tooltip
                  title={
                    <div>
                      <div>
                        {currentEnvironmentType === EnvironmentType.LocalVm &&
                        selectedImageMinimumDisk !== undefined
                          ? `The selected image requires a disk of at least ${localVmMinimumDisk} GiB.`
                          : 'Amount of disk space allocated to the environment, if persistent.'}
                      </div>
                      <div>Maximum disk size: {resources.disk.max} GiB.</div>
                    </div>
                  }
                >
                  <InfoCircleOutlined className="ml-1" />
                </Tooltip>
              </>
            }
            {...propInputField}
          >
            <InputNumber
              step={1}
              style={{ width: '120px', textAlignLast: 'center' }}
              addonAfter="GiB"
              disabled={!isPersistent}
              min={
                currentEnvironmentType === EnvironmentType.LocalVm
                  ? localVmMinimumDisk
                  : isVirtualMachine
                    ? isPersistent
                      ? resources.disk.min
                      : 0
                    : 0
              }
            />
          </Form.Item>
        )}

        {/* Reserved CPU Percentage */}
        <Form.Item
          {...restField}
          name={[name, 'reservedCpu']}
          label={
            <>
              Reserved CPU{' '}
              <Tooltip
                title={
                  isCluster
                    ? "Percentage of each worker's CPU reserved as its Kubernetes CPU request. Does not affect control-plane resources."
                    : 'Percentage of CPU reserved for the environment'
                }
              >
                <InfoCircleOutlined className="ml-1" />
              </Tooltip>
            </>
          }
          {...propInputField}
        >
          <InputNumber
            onChange={value => handleResourceChange(name, 'reservedCpu', value)}
            step={1}
            style={{ width: '120px', textAlignLast: 'center' }}
            addonAfter="%"
            max={100}
            min={1}
          />
        </Form.Item>
      </Space>
      {isCluster && (
        <Form.Item shouldUpdate className="ml-2 mb-4">
          {() => {
            const workers =
              form.getFieldValue([
                'environments',
                name,
                'cluster',
                'workersCount',
              ]) ?? 0;
            const cpu = form.getFieldValue(['environments', name, 'cpu']) ?? 0;
            const ram = form.getFieldValue(['environments', name, 'ram']) ?? 0;
            return (
              <Typography.Text strong>
                Total resources: {cpu * workers} vCPU, {ram * workers} GiB RAM
              </Typography.Text>
            );
          }}
        </Form.Item>
      )}

      {/* Extended Resources Row Layout */}
      {!isCluster && (
        <Space direction="horizontal" className="ml-2 mb-4">
          {/* NVIDIA GPU Quantity Selector */}
          <Form.Item
            {...restField}
            name={[name, 'otherResources', 'nvidiaComGpu']}
            label={
              <>
                NVIDIA GPU{' '}
                <Tooltip title="Number of dedicated NVIDIA GPUs to assign to this environment">
                  <InfoCircleOutlined className="ml-1" />
                </Tooltip>
              </>
            }
            {...propInputField}
          >
            <InputNumber
              step={1}
              style={{ width: '120px', textAlignLast: 'center' }}
              min={0}
              max={4}
              addonAfter="#"
            />
          </Form.Item>

          {/* AMD GPU Quantity Selector */}
          <Form.Item
            {...restField}
            name={[name, 'otherResources', 'amdComGpu']}
            label={
              <>
                AMD GPU{' '}
                <Tooltip title="Number of dedicated AMD GPUs to assign to this environment">
                  <InfoCircleOutlined className="ml-1" />
                </Tooltip>
              </>
            }
            {...propInputField}
          >
            <InputNumber
              step={1}
              style={{ width: '120px', textAlignLast: 'center' }}
              min={0}
              max={4}
              addonAfter="#"
            />
          </Form.Item>
        </Space>
      )}

      {!isPersonal && !isCluster && (
        <SharedVolumeList parentFormName={name} sharedVolumes={sharedVolumes} />
      )}
    </>
  );
};

const ContainerAlert = () => {
  return (
    <p>
      Must be compliant with{' '}
      <a
        href="https://github.com/netgroup-polito/CrownLabs/tree/master/provisioning/containers"
        target="_blank"
        rel="noopener noreferrer"
      >
        CrownLabs container guidelines
      </a>
      . GUI-based container applications with desktop environment access via web
      browser.
    </p>
  );
};

const StandaloneAlert = () => {
  return (
    <p>
      Must be compliant with{' '}
      <a
        href="https://github.com/netgroup-polito/CrownLabs/tree/master/provisioning/standalone"
        target="_blank"
        rel="noopener noreferrer"
      >
        CrownLabs standalone guidelines
      </a>
      . Web-based applications exposed over HTTP, perfect for web services,
      IDEs, and tools with web interfaces.
    </p>
  );
};

const CloudVmAlert = () => {
  return (
    <p>
      Can be any cloud-init compatible image, but will only be accessible via
      SSH. It requires an appropriate disk and it must be persistent. Suitable
      for server workloads and CLI applications.
    </p>
  );
};
