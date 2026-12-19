import { Button, Form, Input, Space, Typography } from 'antd';
import { useContext, type FC } from 'react';
import { ErrorContext } from '../../../../errorHandling/ErrorContext';
import { withApiMessage } from '../../../../errorHandling/utils';
import {
  useCreateCrownJobMutation,
  useWorkspaceJobOptionsQuery,
} from '../../../../generated-types';
import type { Instance, TemplateJob } from '../../../../utils';
import { timeoutMinutes } from '../../../../utils/timeouts';
import ArgsEditor, { editorArgs } from '../../../common/ArgsEditor';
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
    return (
      <Text type="secondary">
        The job keeps the arguments of the environment.
      </Text>
    );
  }
  if (args.length === 0) {
    return (
      <Text type="secondary">
        No arguments: the job runs the default command of the image.
      </Text>
    );
  }
  return (
    <Space wrap size={[4, 4]}>
      {args.map((arg, index) => (
        <Text key={index} code>
          {arg}
        </Text>
      ))}
    </Space>
  );
};

const JobForm: FC<IJobFormProps> = ({ ...props }) => {
  const { instance, job, onCreated, onCancel } = props;
  const [form] = Form.useForm<JobFormValues>();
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
        <Form.Item label="Arguments" className="mb-0">
          <ArgsEditor
            name="args"
            overrideName="override"
            defaultArgs={job.args}
            restoreLabel="Use the Template's arguments"
            offHelp="The job keeps the arguments of the environment."
            listHelp="These arguments replace those of the image, whose entrypoint is kept. An empty list runs the default command of the image."
          />
        </Form.Item>
      ) : (
        <Form.Item label="Arguments" extra="Set by the Template.">
          <FixedArgs args={job.args} />
        </Form.Item>
      )}
      <Form.Item
        name="maxRunTime"
        label="Time limit (optional)"
        extra={`Up to ${limit ?? "the operator's default"}, counted from the start of the job (set-up included).`}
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
