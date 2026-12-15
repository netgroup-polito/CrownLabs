import type { FC } from 'react';
import { Tooltip } from 'antd';
import {
  CheckCircleOutlined,
  LoadingOutlined,
  CloseCircleOutlined,
  StopOutlined,
} from '@ant-design/icons';
import { findKeyByValue } from '../../../../utils';
import { SharedVolumeStatusPhase } from '../../../../generated-types';

export interface IRowShVolStatusProps {
  phase: SharedVolumeStatusPhase;
}

const RowShVolStatus: FC<IRowShVolStatusProps> = ({ ...props }) => {
  const { phase } = props;

  const font20px = { fontSize: '20px' };
  const statusIcon = {
    [SharedVolumeStatusPhase.Empty]: (
      <LoadingOutlined className="warning-color-fg" style={font20px} />
    ),
    [SharedVolumeStatusPhase.Pending]: (
      <LoadingOutlined className="warning-color-fg" style={font20px} />
    ),
    [SharedVolumeStatusPhase.Provisioning]: (
      <LoadingOutlined className="warning-color-fg" style={font20px} />
    ),
    [SharedVolumeStatusPhase.Ready]: (
      <CheckCircleOutlined className="success-color-fg" style={font20px} />
    ),
    [SharedVolumeStatusPhase.Deleting]: (
      <StopOutlined className="danger-color-fg" style={font20px} />
    ),
    [SharedVolumeStatusPhase.ResourceQuotaExceeded]: (
      <CloseCircleOutlined className="danger-color-fg" style={font20px} />
    ),
    [SharedVolumeStatusPhase.Error]: (
      <CloseCircleOutlined className="danger-color-fg" style={font20px} />
    ),
  };

  return (
    <div className="flex gap-4 items-center">
      <Tooltip
        title={findKeyByValue(
          SharedVolumeStatusPhase,
          phase || SharedVolumeStatusPhase.Pending,
        )}
      >
        {statusIcon[phase || SharedVolumeStatusPhase.Pending]}
      </Tooltip>
    </div>
  );
};

export default RowShVolStatus;
