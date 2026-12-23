import { PlusOutlined } from '@ant-design/icons';
import { Button, Collapse, Modal } from 'antd';
import { useState, type FC } from 'react';
import type { Instance, TemplateJob } from '../../../../utils';
import JobForm from './JobForm';
import JobList from './JobList';
import { inQueueOrder, isJobFinished, type CrownJob } from './jobsUtils';

export interface IJobsModalProps {
  instance: Instance;
  job: TemplateJob;
  open: boolean;
  onClose: () => void;
  jobs: CrownJob[];
  refetch: () => Promise<unknown>;
}

// The jobs of an instance: "New job" opens the form; the active jobs are listed
// in the order of the queue, the finished ones in a section that opens.
const JobsModal: FC<IJobsModalProps> = ({ ...props }) => {
  const { instance, job, open, onClose, jobs, refetch } = props;
  const [creating, setCreating] = useState(false);

  const active = inQueueOrder(jobs.filter(item => !isJobFinished(item)));
  const finished = jobs.filter(isJobFinished);

  const close = () => {
    setCreating(false);
    onClose();
  };

  return (
    <Modal
      title={`Jobs: ${instance.prettyName || instance.name}`}
      width={720}
      open={open}
      onCancel={close}
      // The form has its own buttons.
      footer={creating ? null : <Button onClick={close}>Close</Button>}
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
          <Button
            type="primary"
            shape="round"
            icon={<PlusOutlined />}
            className="mb-2"
            onClick={() => setCreating(true)}
          >
            New job
          </Button>
          <JobList
            tenantNamespace={instance.tenantNamespace}
            jobs={active}
            emptyText={
              finished.length > 0
                ? 'No active jobs'
                : 'No jobs for this instance yet'
            }
            onDeleted={refetch}
          />
          {finished.length > 0 && (
            <Collapse
              ghost
              items={[
                {
                  key: 'finished',
                  label: `Finished jobs (${finished.length})`,
                  children: (
                    <JobList
                      tenantNamespace={instance.tenantNamespace}
                      jobs={finished}
                      emptyText="No finished jobs"
                      onDeleted={refetch}
                    />
                  ),
                },
              ]}
            />
          )}
        </>
      )}
    </Modal>
  );
};

export default JobsModal;
