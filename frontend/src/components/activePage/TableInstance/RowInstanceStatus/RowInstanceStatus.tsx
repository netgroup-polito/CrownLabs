import type { FC } from 'react';
import { Tooltip } from 'antd';
import {
  CheckCircleOutlined,
  LoadingOutlined,
  CloseCircleOutlined,
  WarningOutlined,
  PauseCircleOutlined,
} from '@ant-design/icons';
import { InstanceStatusPhase } from '../../../../generated-types';
import { findKeyByValue } from '../../../../utils';

export interface IRowInstanceStatusProps {
  status: InstanceStatusPhase;
  environments?: Array<{
    name: string;
    phase?: InstanceStatusPhase;
  }>;
}

const RowInstanceStatus: FC<IRowInstanceStatusProps> = ({ ...props }) => {
  const { status, environments } = props;

  const font20px = { fontSize: '20px' };
  const statusIcon = {
    [InstanceStatusPhase.Empty]: (
      <WarningOutlined className="warning-color-fg" style={font20px} />
    ),
    [InstanceStatusPhase.CreationLoopBackoff]: (
      <WarningOutlined className="warning-color-fg" style={font20px} />
    ),
    [InstanceStatusPhase.Running]: (
      <LoadingOutlined className="warning-color-fg" style={font20px} />
    ),
    [InstanceStatusPhase.Importing]: (
      <LoadingOutlined className="warning-color-fg" style={font20px} />
    ),
    [InstanceStatusPhase.ResourceQuotaExceeded]: (
      <CloseCircleOutlined className="danger-color-fg" style={font20px} />
    ),
    [InstanceStatusPhase.Ready]: (
      <CheckCircleOutlined className="success-color-fg" style={font20px} />
    ),
    [InstanceStatusPhase.Failed]: (
      <CloseCircleOutlined className="danger-color-fg" style={font20px} />
    ),
    [InstanceStatusPhase.Off]: (
      <PauseCircleOutlined className="warning-color-fg" style={font20px} />
    ),
    [InstanceStatusPhase.Starting]: (
      <LoadingOutlined className="warning-color-fg" style={font20px} />
    ),
    [InstanceStatusPhase.Stopping]: (
      <LoadingOutlined className="warning-color-fg" style={font20px} />
    ),
  };

  const getTooltipContent = () => {
    const mainStatus = findKeyByValue(
      InstanceStatusPhase,
      status || InstanceStatusPhase.Starting,
    );

    if (!environments || environments.length === 0) {
      return mainStatus;
    }

    return (
      <div>
        <div>
          <strong>Instance:</strong> {mainStatus}
        </div>
        {environments.length > 0 && (
          <>
            <div style={{ marginTop: '2px' }}>
              <strong>Environments:</strong>
            </div>
            {environments.map((env, index) => (
              <div key={index} style={{ marginLeft: '8px' }}>
                {env.name}:{' '}
                {findKeyByValue(
                  InstanceStatusPhase,
                  env.phase || InstanceStatusPhase.Starting,
                )}
              </div>
            ))}
          </>
        )}
      </div>
    );
  };

  return (
    <div className="flex gap-4 items-center">
      <Tooltip title={getTooltipContent()}>
        {statusIcon[status || InstanceStatusPhase.Starting]}
      </Tooltip>
    </div>
  );
};

export default RowInstanceStatus;
