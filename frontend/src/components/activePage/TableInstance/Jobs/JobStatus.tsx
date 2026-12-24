import {
  CheckCircleOutlined,
  ClockCircleOutlined,
  CloseCircleOutlined,
  LoadingOutlined,
} from '@ant-design/icons';
import { Avatar, Tooltip } from 'antd';
import type { FC } from 'react';
import { CrownJobStatusPhase } from '../../../../generated-types';

export interface IJobStatusProps {
  phase?: CrownJobStatusPhase | null;
  queuePosition?: number | null;
}

const font20px = { fontSize: '20px' };

// The phase of a job, with the icons and colours of the instance status.
const statusIcon = {
  [CrownJobStatusPhase.Waiting]: (
    <ClockCircleOutlined className="warning-color-fg" style={font20px} />
  ),
  [CrownJobStatusPhase.Starting]: (
    <LoadingOutlined className="warning-color-fg" style={font20px} />
  ),
  [CrownJobStatusPhase.Running]: (
    <LoadingOutlined className="primary-color-fg" style={font20px} />
  ),
  [CrownJobStatusPhase.Succeeded]: (
    <CheckCircleOutlined className="success-color-fg" style={font20px} />
  ),
  [CrownJobStatusPhase.Failed]: (
    <CloseCircleOutlined className="danger-color-fg" style={font20px} />
  ),
};

// The left of a job's line: its position in the queue, if known, or its phase.
const JobStatus: FC<IJobStatusProps> = ({ phase, queuePosition }) =>
  queuePosition != null ? (
    <Tooltip title={`Number ${queuePosition} in the queue of the workspace`}>
      <Avatar size={24}>{queuePosition}</Avatar>
    </Tooltip>
  ) : (
    <Tooltip title={phase ?? 'Created'}>
      {phase ? (
        statusIcon[phase]
      ) : (
        <ClockCircleOutlined className="warning-color-fg" style={font20px} />
      )}
    </Tooltip>
  );

export default JobStatus;
