import {
  CheckCircleOutlined,
  ClockCircleOutlined,
  CloseCircleOutlined,
  LoadingOutlined,
} from '@ant-design/icons';
import { Space, Tooltip, Typography } from 'antd';
import type { FC } from 'react';
import { CrownJobStatusPhase } from '../../../../generated-types';

export interface IJobStatusProps {
  phase?: CrownJobStatusPhase | null;
  reason?: string | null;
}

const font16px = { fontSize: '16px' };

// The phase of a job, with the icons and colours of the instance status.
const statusIcon = {
  [CrownJobStatusPhase.Waiting]: (
    <ClockCircleOutlined className="warning-color-fg" style={font16px} />
  ),
  [CrownJobStatusPhase.Starting]: (
    <LoadingOutlined className="warning-color-fg" style={font16px} />
  ),
  [CrownJobStatusPhase.Running]: (
    <LoadingOutlined className="primary-color-fg" style={font16px} />
  ),
  [CrownJobStatusPhase.Succeeded]: (
    <CheckCircleOutlined className="success-color-fg" style={font16px} />
  ),
  [CrownJobStatusPhase.Failed]: (
    <CloseCircleOutlined className="danger-color-fg" style={font16px} />
  ),
};

const JobStatus: FC<IJobStatusProps> = ({ phase, reason }) => (
  <Tooltip title={reason}>
    <Space size={4} align="center">
      {phase ? (
        statusIcon[phase]
      ) : (
        <ClockCircleOutlined className="warning-color-fg" style={font16px} />
      )}
      <Typography.Text strong>{phase ?? 'Created'}</Typography.Text>
    </Space>
  </Tooltip>
);

export default JobStatus;
