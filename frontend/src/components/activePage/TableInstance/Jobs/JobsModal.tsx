import { PlusOutlined } from '@ant-design/icons';
import { Button, Modal, Space, Switch, Typography } from 'antd';
import { useState, type FC } from 'react';
import type { Instance, TemplateJob } from '../../../../utils';
import JobForm from './JobForm';
import JobList from './JobList';
import { isJobFinished, type CrownJob } from './jobsUtils';

export interface IJobsModalProps {
  instance: Instance;
  job: TemplateJob;
  open: boolean;
  onClose: () => void;
  jobs: CrownJob[];
  refetch: () => Promise<unknown>;
}

// The jobs of an instance: "New job" opens the form; the active jobs are
// listed, the finished ones only on request.
const JobsModal: FC<IJobsModalProps> = ({ ...props }) => {
  const { instance, job, open, onClose, jobs, refetch } = props;
  const [creating, setCreating] = useState(false);
  const [showFinished, setShowFinished] = useState(false);

  const active = jobs.filter(item => !isJobFinished(item));
  const finished = jobs.filter(isJobFinished);

  const close = () => {
    setCreating(false);
    setShowFinished(false);
    onClose();
  };

  return (
    <Modal
      title={`Jobs: ${instance.prettyName || instance.name}`}
      width={720}
      open={open}
      onCancel={close}
      footer={<Button onClick={close}>Close</Button>}
      centered
      destroyOnHidden
    >
      {creating ? (
        <JobForm
          instance={instance}
          job={job}
          onCancel={() => setCreating(false)}
          onCreated={() => {
            setCreating(false);
            void refetch().catch(() => null);
          }}
        />
      ) : (
        <>
          <div className="flex flex-wrap justify-between items-center gap-2 mb-2">
            <Button
              type="primary"
              shape="round"
              icon={<PlusOutlined />}
              onClick={() => setCreating(true)}
            >
              New job
            </Button>
            <Space size="small">
              <Switch
                size="small"
                checked={showFinished}
                disabled={finished.length === 0}
                onChange={setShowFinished}
                aria-label="Show finished jobs"
              />
              <Typography.Text>
                Show finished jobs ({finished.length})
              </Typography.Text>
            </Space>
          </div>
          <JobList
            tenantNamespace={instance.tenantNamespace}
            jobs={showFinished ? [...active, ...finished] : active}
            emptyText={
              finished.length > 0 && !showFinished
                ? 'No active jobs'
                : 'No jobs for this instance yet'
            }
            onDeleted={refetch}
          />
        </>
      )}
    </Modal>
  );
};

export default JobsModal;
