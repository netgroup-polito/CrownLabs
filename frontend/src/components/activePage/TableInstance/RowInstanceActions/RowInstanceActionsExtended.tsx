import type { FC, SetStateAction } from 'react';
import { useState } from 'react';
import { Badge, Popover, Tooltip, Typography, List } from 'antd';
import { Button } from 'antd';
import { InfoOutlined } from '@ant-design/icons';
import { SelectOutlined } from '@ant-design/icons';
import { type Instance, WorkspaceRole } from '../../../../utils';
import { PublicExposureModal } from '../PublicExposureModal/PublicExposureModal';
import {
  EnvironmentType,
  InstanceStatusPhase,
} from '../../../../generated-types';
import {
  hasClusterEnvironment,
  supportsEnvironmentSSH,
} from '../../../../utils/cluster';
const { Text } = Typography;

const getSSHTooltipText = (
  isInstanceReady: boolean,
  environmentType?: EnvironmentType | null,
) => {
  if (environmentType === EnvironmentType.Cluster)
    return 'Cluster connection credentials are not available through the dashboard yet.';
  if (environmentType === EnvironmentType.Standalone)
    return 'Standalone applications do not support SSH connection (yet!)';
  if (environmentType === EnvironmentType.Container)
    return 'Containers do not support SSH connection (yet!)';
  if (!isInstanceReady)
    return 'Instance must be ready in order to connect through SSH';
  return 'Show SSH connection instructions';
};

export interface IRowInstanceActionsExtendedProps {
  instance: Instance;
  time: string;
  viewMode: WorkspaceRole;
  setSshModal: React.Dispatch<SetStateAction<boolean>>;
}

const RowInstanceActionsExtended: FC<IRowInstanceActionsExtendedProps> = ({
  ...props
}) => {
  const { instance, time, viewMode, setSshModal } = props;
  const [showExposureModal, setShowExposureModal] = useState(false);
  const {
    environmentType,
    status,
    templatePrettyName,
    name,
    prettyName,
    nodeName,
    running,
    environments,
  } = instance;

  const hasCluster =
    environmentType === EnvironmentType.Cluster ||
    hasClusterEnvironment(environments ?? []);
  const sshEnvironments = hasCluster
    ? environments?.filter(supportsEnvironmentSSH)
    : undefined;
  const sshEnvironmentType =
    sshEnvironments?.[0]?.environmentType ?? environmentType;
  const sshDisabled = hasCluster
    ? !sshEnvironments?.some(env => env.phase === InstanceStatusPhase.Ready)
    : status !== InstanceStatusPhase.Ready ||
      !supportsEnvironmentSSH({ environmentType });

  // Disable Public Exposure if instance is not ready
  const publicExposureDisabled = status !== InstanceStatusPhase.Ready;

  const getPublicExposureTooltipText = () => {
    if (publicExposureDisabled) {
      return 'Instance must be ready in order to request a Public Exposure';
    }
    return 'Manage Public Exposure';
  };

  const infoContent = (
    <>
      <p className="m-0">
        <strong>Instance ID: </strong>
        <Text italic>{name}</Text>
      </p>
      {running && environments && environments.length > 0 && (
        <>
          <p className="m-0">
            <strong>Node: </strong>
            <Text type="warning">{nodeName ?? '[choosing...]'}</Text>
          </p>
          <List
            dataSource={environments}
            renderItem={env => (
              <List.Item className="py-1 px-0">
                <div className="w-full text-right">
                  <Text strong>Environment ID: </Text>
                  <Text>{env.name}</Text>
                  <p className="m-0 text-right">
                    <strong>IP: </strong>
                    <Text type="warning" copyable={!!env.ip}>
                      {env.ip ?? 'unknown'}
                    </Text>
                  </p>
                </div>
              </List.Item>
            )}
          />
        </>
      )}
      {viewMode === WorkspaceRole.manager && (
        <p className="m-0 lg:hidden">
          <strong>PrettyName: </strong>
          <Text italic>{prettyName ?? 'unknown'}</Text>
        </p>
      )}
      <p className="m-0 lg:hidden">
        <strong>Created: </strong> {time ?? 'unknown'} <Text italic>ago</Text>
      </p>
      {viewMode !== WorkspaceRole.manager && (
        <p className="m-0 md:hidden">
          <strong>Template: </strong>
          <Text italic>{templatePrettyName ?? 'unknown'}</Text>
        </p>
      )}
      {viewMode !== WorkspaceRole.manager && (
        <p className="m-0 2xl:hidden">
          <strong>Workspace: </strong>
          <Text italic>
            {instance.workspacePrettyName ||
              instance.workspaceName ||
              'unknown'}
          </Text>
        </p>
      )}
    </>
  );
  return (
    <>
      <div className="hidden sm:flex items-center gap-3 justify-center sm:w-12 xl:w-40">
        <Popover placement="top" content={infoContent} trigger="click">
          <Button shape="circle" className="hidden sm:block">
            <InfoOutlined />
          </Button>
        </Popover>

        <span className="hidden xl:inline-flex items-center">
          <Tooltip
            title={getSSHTooltipText(
              hasCluster ? !sshDisabled : status === InstanceStatusPhase.Ready,
              sshEnvironmentType,
            )}
          >
            <span className={sshDisabled ? 'cursor-not-allowed' : ''}>
              <Button
                disabled={sshDisabled}
                className={`${sshDisabled ? 'pointer-events-none' : ''}`}
                shape="round"
                onClick={() => setSshModal(true)}
              >
                SSH
              </Button>
            </span>
          </Tooltip>
        </span>

        {instance.allowPublicExposure ? (
          <Tooltip title={getPublicExposureTooltipText()}>
            <Badge
              count={(instance.publicExposure?.ports ?? []).length}
              showZero={false}
              size="small"
              offset={[4, 8]}
            >
              <Button
                className="hidden xl:inline-block"
                shape="circle"
                icon={<SelectOutlined style={{ fontSize: '16px' }} />}
                onClick={() =>
                  publicExposureDisabled
                    ? undefined
                    : setShowExposureModal(true)
                }
                disabled={publicExposureDisabled}
              />
            </Badge>
          </Tooltip>
        ) : (
          // Reserve the public exposure button slot to keep the column aligned across rows
          <span className="hidden xl:inline-block w-8" />
        )}
      </div>
      {instance.allowPublicExposure && showExposureModal && (
        <PublicExposureModal
          open={showExposureModal}
          onCancel={() => setShowExposureModal(false)}
          allowPublicExposure={instance.allowPublicExposure}
          existingExposure={instance.publicExposure}
          instanceId={instance.name}
          instancePrettyName={instance.prettyName || instance.name}
          tenantNamespace={instance.tenantNamespace}
        />
      )}
    </>
  );
};

export default RowInstanceActionsExtended;
