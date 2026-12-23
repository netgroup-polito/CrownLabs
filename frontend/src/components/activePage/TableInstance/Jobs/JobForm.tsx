import { Button, Form, Input, Typography } from 'antd';
import { useContext, type FC } from 'react';
import { ErrorContext } from '../../../../errorHandling/ErrorContext';
import { withApiMessage } from '../../../../errorHandling/utils';
import {
  useCreateCrownJobMutation,
  useWorkspaceJobOptionsQuery,
} from '../../../../generated-types';
import type { Instance, TemplateJob } from '../../../../utils';
import { timeoutMinutes } from '../../../../utils/timeouts';
import ArgsEditor, { ArgPills, editorArgs } from '../../../common/ArgsEditor';
import TimeLimitInput from '../../../common/TimeLimitInput';
import { jobTimeLimit } from './jobsUtils';

const { Text, Paragraph } = Typography;

export interface IJobFormProps {
  instance: Instance;
  job: TemplateJob;
  onCreated: () => void;
  onCancel: () => void;
}

type JobFormValues = {
  prettyName?: string;
  override?: boolean;
  args?: string[];
  maxRunTime?: string;
};

// The arguments of a Template whose jobs cannot change them.
const FixedArgs: FC<{ args?: string[] }> = ({ args }) => {
  if (args === undefined) {
    return <Text type="secondary">The same as the instance.</Text>;
  }
  if (args.length === 0) {
    return (
      <Text type="secondary">
        No arguments: the default command of the image runs.
      </Text>
    );
  }
  return <ArgPills value={args} readOnly />;
};

const JobForm: FC<IJobFormProps> = ({ ...props }) => {
  const { instance, job, onCreated, onCancel } = props;
  const [form] = Form.useForm<JobFormValues>();
  const override = Form.useWatch('override', form);
  const { apolloErrorCatcher } = useContext(ErrorContext);
  const [createCrownJob, { loading }] = useCreateCrownJobMutation({
    onError: error => apolloErrorCatcher(withApiMessage(error)),
  });

  // If the Workspace cannot be read, the Template's limit is shown alone.
  const { data: workspaceData } = useWorkspaceJobOptionsQuery({
    variables: { name: instance.workspaceName },
    skip: !instance.workspaceName,
  });
  const limit = jobTimeLimit(
    job.maxRunTime,
    workspaceData?.workspace?.spec?.jobOptions?.queueLimits?.jobLimits
      ?.maxRunTime,
  );

  const onFinish = async (values: JobFormValues) => {
    const result = await createCrownJob({
      variables: {
        tenantNamespace: instance.tenantNamespace,
        instance: instance.name,
        prettyName: values.prettyName?.trim() || undefined,
        // A job may set its arguments only if the Template is editable.
        args: job.editable
          ? editorArgs(values.override, values.args)
          : undefined,
        maxRunTime: values.maxRunTime,
      },
    });
    if (!result.errors) onCreated();
  };

  return (
    <Form
      form={form}
      name="newJob"
      layout="vertical"
      requiredMark={false}
      // The Template's arguments, if set, are the default: the box starts on.
      initialValues={{
        override: job.args !== undefined,
        args: job.args ?? [],
      }}
      onFinish={onFinish}
    >
      <Form.Item name="prettyName" label="Description (optional)">
        <Input placeholder="e.g. Training with 10 epochs" maxLength={100} />
      </Form.Item>
      {job.editable ? (
        <Form.Item
          label="Arguments"
          extra={
            override
              ? 'Add the arguments one by one, for example: python3, train.py, --epochs, 12.'
              : 'The job runs with the same arguments as the instance.'
          }
        >
          <ArgsEditor
            name="args"
            overrideName="override"
            defaultArgs={job.args}
            overrideLabel="Give this job its own arguments"
            restoreLabel="Back to the arguments of the template"
          />
        </Form.Item>
      ) : (
        <Form.Item
          label="Arguments"
          extra="Set by the template: you cannot change them."
        >
          <FixedArgs args={job.args} />
        </Form.Item>
      )}
      <Form.Item
        name="maxRunTime"
        label="Time limit (optional)"
        extra={`If empty: ${limit ?? 'the default limit of CrownLabs'}, which is also the maximum. The time starts when the job leaves the queue, and a job that takes longer is stopped.`}
        rules={[
          {
            validator: async (_, value?: string) => {
              const max = timeoutMinutes(limit);
              const minutes = timeoutMinutes(value);
              if (max !== undefined && minutes !== undefined && minutes > max) {
                throw new Error(`At most ${limit}`);
              }
            },
          },
        ]}
      >
        <TimeLimitInput />
      </Form.Item>
      <Paragraph type="secondary">
        The job runs a copy of this instance, with the same disk: put the input
        files on the instance first. Each job saves its log (
        <Text code>log.txt</Text>) and its files in its own folder on that disk,{' '}
        <Text code>runs/job-…</Text>. The name of the folder is generated: the
        list of jobs shows it, and the job finds the folder in{' '}
        <Text code>CROWNLABS_RUN_FOLDER</Text>.
      </Paragraph>
      <div className="flex justify-end gap-2">
        <Button shape="round" onClick={onCancel}>
          Cancel
        </Button>
        <Button
          type="primary"
          shape="round"
          htmlType="submit"
          loading={loading}
        >
          Run
        </Button>
      </div>
    </Form>
  );
};

export default JobForm;
