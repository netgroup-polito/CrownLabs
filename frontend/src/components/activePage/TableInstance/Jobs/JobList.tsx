import { Button, List, Popconfirm, Space, Tooltip, Typography } from 'antd';
import { useContext, useState, type FC } from 'react';
import { ErrorContext } from '../../../../errorHandling/ErrorContext';
import { withApiMessage } from '../../../../errorHandling/utils';
import {
  CrownJobStatusPhase,
  useDeleteCrownJobMutation,
} from '../../../../generated-types';
import JobStatus from './JobStatus';
import { isJobFinished, type CrownJob } from './jobsUtils';

const { Text } = Typography;

export interface IJobListProps {
  tenantNamespace: string;
  jobs: CrownJob[];
  emptyText: string;
  onDeleted: () => Promise<unknown>;
}

const formatTime = (timestamp?: string | null) =>
  timestamp ? new Date(timestamp).toLocaleString() : '-';

const JobList: FC<IJobListProps> = ({ ...props }) => {
  const { tenantNamespace, jobs, emptyText, onDeleted } = props;
  const { apolloErrorCatcher } = useContext(ErrorContext);
  const [deleteCrownJob] = useDeleteCrownJobMutation({
    onError: error => apolloErrorCatcher(withApiMessage(error)),
  });
  const [deleting, setDeleting] = useState<string | null>(null);

  // Cancel and Delete both delete the CrownJob: a running job is stopped.
  const remove = async (name: string) => {
    setDeleting(name);
    const result = await deleteCrownJob({
      variables: { tenantNamespace, name },
    });
    if (!result.errors) await onDeleted().catch(() => null);
    setDeleting(null);
  };

  return (
    <div className="max-h-96 overflow-y-auto">
      <List
        dataSource={jobs}
        rowKey={job => job.metadata?.name ?? ''}
        locale={{ emptyText }}
        renderItem={job => {
          const name = job.metadata?.name ?? '';
          const { phase, reason, message, queuePosition, deadline, runFolder } =
            job.status ?? {};
          const finished = isJobFinished(job);
          const beingDeleted = Boolean(job.metadata?.deletionTimestamp);
          return (
            <List.Item className="px-0 flex-nowrap">
              <div className="w-10 shrink-0 self-start">
                <JobStatus phase={phase} queuePosition={queuePosition} />
              </div>
              <div className="w-full flex flex-col gap-1 pr-2">
                <div className="flex items-center justify-between gap-2">
                  <Space size="middle" wrap>
                    <Text strong>{job.spec?.prettyName || name}</Text>
                    <Tooltip title={reason}>
                      <Text type="secondary">{phase ?? 'Created'}</Text>
                    </Tooltip>
                  </Space>
                  <Popconfirm
                    title={finished ? 'Delete this job?' : 'Cancel this job?'}
                    description={
                      finished
                        ? 'The files in its output folder stay on the disk of the instance.'
                        : 'The job is stopped and deleted.'
                    }
                    okText={finished ? 'Delete' : 'Cancel the job'}
                    cancelText={finished ? 'Keep it' : 'Keep it running'}
                    disabled={beingDeleted}
                    onConfirm={() => remove(name)}
                  >
                    <Button
                      danger
                      size="small"
                      shape="round"
                      disabled={beingDeleted}
                      loading={deleting === name}
                    >
                      {beingDeleted
                        ? 'Deleting'
                        : finished
                          ? 'Delete'
                          : 'Cancel'}
                    </Button>
                  </Popconfirm>
                </div>
                {message && <Text>{message}</Text>}
                {deadline && phase === CrownJobStatusPhase.Running && (
                  <Text type="secondary">
                    If it is still running at {formatTime(deadline)}, it will be
                    stopped.
                  </Text>
                )}
                {runFolder && (
                  <Text type="secondary">
                    Output folder: <Text code>{runFolder}</Text>, on the disk of
                    the instance
                  </Text>
                )}
                <Text type="secondary" className="text-xs">
                  {name} · created {formatTime(job.metadata?.creationTimestamp)}
                </Text>
              </div>
            </List.Item>
          );
        }}
      />
    </div>
  );
};

export default JobList;
