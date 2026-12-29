import { Form, Tabs } from 'antd';
import { useState, useEffect, type FC } from 'react';
import { EnvironmentTabLabel } from './EnvironmentTabLabel';
import { EnvironmentType } from '../../../generated-types';
import type { SharedVolume } from '../../../utils';
import { Environment } from './Environment';
import type { Resources, TemplateFormEnv, Image, ImageList } from './types';

const getDefaultEnvironment = (envCount: number): TemplateFormEnv => {
  const name = `env-${envCount}`;

  return {
    name: name,
    image: '',
    registry: '',
    environmentType: EnvironmentType.VirtualMachine,
    persistent: false,
    gui: true,
    cpu: 1,
    ram: 1,
    disk: 0,
    reservedCpu: 50,
    sharedVolumeMounts: [],
    rewriteUrl: false,
    otherResources: {},
  };
};

interface IEnvironmentLabelProps {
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
  setInfoNumberTemplate: React.Dispatch<React.SetStateAction<number>>;
}

export const EnvironmentList: FC<IEnvironmentLabelProps> = ({
  clusterFlavorNames,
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
  setInfoNumberTemplate,
}) => {
  const form = Form.useFormInstance();
  const environments = Form.useWatch<TemplateFormEnv[] | undefined>(
    'environments',
  );

  const [activeTabItem, setActiveTabItem] = useState('0');

  // Update the count of environments with images actually set
  useEffect(() => {
    if (!environments) {
      setInfoNumberTemplate(0);
      return;
    }

    setInfoNumberTemplate(environments.length > 0 ? environments.length : 0);
  }, [environments, setInfoNumberTemplate]);

  const addEnv = () => {
    const envIndex = environments ? environments.length : 0;

    form.setFieldsValue({
      environments: [
        ...(environments || []),
        getDefaultEnvironment(envIndex + 1),
      ],
    });

    setActiveTabItem(envIndex.toString());
  };

  const removeEnv = (targetKey: string) => {
    if (!environments) return;

    const targetIndex = parseInt(targetKey);

    const filteredEnvironments = environments.filter(
      (_, envIdx) => targetIndex !== envIdx,
    );

    if (filteredEnvironments.length === 0) {
      form.setFieldsValue({ environments: [getDefaultEnvironment(1)] });
      setActiveTabItem('0');
      return;
    }

    form.setFieldsValue({ environments: filteredEnvironments });

    if (targetKey === activeTabItem) {
      if (targetIndex === 0) {
        setActiveTabItem('0');
      } else {
        setActiveTabItem((targetIndex - 1).toString());
      }
    }
  };

  const handleTabEdit = (targetKey: string, action: 'add' | 'remove') => {
    switch (action) {
      case 'add':
        addEnv();
        return;
      case 'remove':
        removeEnv(targetKey);
        return;
    }
  };

  return (
    <>
      {/* <div className="mb-2">
        <Typography.Text strong>Virtual Machines / Containers</Typography.Text>
      </div> */}

      <Form.List name="environments">
        {(fields, _) => (
          <>
            <Tabs
              type="editable-card"
              activeKey={activeTabItem}
              items={fields.map(({ key, name, ...restField }) => ({
                key: key.toString(),
                label: <EnvironmentTabLabel envIndex={name} />,
                children: (
                  <Environment
                    clusterFlavorNames={clusterFlavorNames}
                    restField={restField}
                    parentFormName={name}
                    availableImagesVM={availableImagesVM}
                    availableImagesContainer={availableImagesContainer}
                    resources={resources}
                    sharedVolumes={sharedVolumes}
                    isPersonal={isPersonal}
                    publicSnapshotImageList={publicSnapshotImageList}
                    loadingPublicSnapshotImageList={
                      loadingPublicSnapshotImageList
                    }
                    publicSnapshotImageListError={publicSnapshotImageListError}
                    loadingClusterFlavors={loadingClusterFlavors}
                    clusterFlavorsError={clusterFlavorsError}
                  />
                ),
              }))}
              onChange={setActiveTabItem}
              onEdit={(target, action) =>
                handleTabEdit(target.toString(), action)
              }
            />
          </>
        )}
      </Form.List>
    </>
  );
};
