import { InfoCircleOutlined } from '@ant-design/icons';
import {
  Checkbox,
  Form,
  InputNumber,
  Select,
  Space,
  Switch,
  Tooltip,
  Typography,
} from 'antd';
import { useEffect, useMemo, type FC } from 'react';
import type { JobLimits } from '../../../generated-types';
import type { TemplateJob } from '../../../utils';
import { timeoutMinutes } from '../../../utils/timeouts';
import ArgsEditor from '../../common/ArgsEditor';
import TimeLimitInput from '../../common/TimeLimitInput';
import {
  jobEnvironmentProblem,
  jobLimitOf,
  splitJobResources,
} from './templateJob';
import type { Interval, TemplateFormEnv } from './types';
import { formItemLayout } from './utils';

const { Text } = Typography;

const resourceInputField = {
  labelCol: { span: 24 },
  wrapperCol: { span: 24 },
};

export interface IJobSectionProps {
  /** the jobLimits of the Workspace: the maxima of a job */
  jobLimits?: JobLimits | null;
  /** on edit, the job section as it was read */
  savedJob?: TemplateJob | null;
  cpuInterval: Interval;
  ramInterval: Interval;
}

const RESOURCE_FIELDS = [
  { key: 'cpu', label: 'CPU', unit: 'vCPU', step: 0.5, min: 0.1 },
  { key: 'memory', label: 'RAM', unit: 'GiB', step: 0.25, min: 0.25 },
  { key: 'nvidiaComGpu', label: 'NVIDIA GPU', unit: '#', step: 1, min: 0 },
  { key: 'amdComGpu', label: 'AMD GPU', unit: '#', step: 1, min: 0 },
] as const;

// The job section of a Template: shown only when the Workspace has job
// options, since without them it has no queue and the jobs are refused.
export const JobSection: FC<IJobSectionProps> = ({ ...props }) => {
  const { jobLimits, savedJob, cpuInterval, ramInterval } = props;
  const form = Form.useFormInstance();
  const enabled: boolean = Form.useWatch(['job', 'enabled'], form) ?? false;
  const editable: boolean = Form.useWatch(['job', 'editable'], form) ?? false;
  const override: boolean = Form.useWatch(['job', 'override'], form) ?? false;
  const environments: (TemplateFormEnv | undefined)[] | undefined =
    Form.useWatch('environments', form);

  const options = useMemo(
    () =>
      (environments ?? [])
        .filter((env): env is TemplateFormEnv => Boolean(env?.name))
        .map(env => {
          const problem = jobEnvironmentProblem(env);
          return {
            value: env.name,
            disabled: problem !== null,
            label: problem ? `${env.name} (${problem})` : env.name,
          };
        }),
    [environments],
  );
  const fitting = options.filter(option => !option.disabled);
  const onlyFitting = fitting.length === 1 ? fitting[0].value : undefined;

  // preserve: the choice is known also before its field is mounted.
  const chosen: string | undefined = Form.useWatch(['job', 'environmentName'], {
    form,
    preserve: true,
  });
  // While an environment has no name, the chosen one may be being renamed.
  const allNamed = options.length === (environments ?? []).length;
  const chosenIsGone =
    allNamed && !options.some(option => option.value === chosen);

  // The only environment that fits is chosen, and its selector hidden. A
  // choice that is still in the list is kept, even while it does not fit:
  // the jobs do not move to another environment without the user.
  useEffect(() => {
    if (enabled && onlyFitting && chosenIsGone) {
      form.setFieldValue(['job', 'environmentName'], onlyFitting);
    }
  }, [enabled, onlyFitting, chosenIsGone, form]);

  // The environments that fit decide whether the choice is valid, so an error
  // of the field, which may be hidden, is checked again when they change.
  const fittingNames = fitting.map(option => option.value).join();
  useEffect(() => {
    if (form.getFieldError(['job', 'environmentName']).length > 0) {
      form.validateFields([['job', 'environmentName']]).catch(() => {});
    }
  }, [fittingNames, form]);

  const maxRunTime = jobLimits?.maxRunTime ?? undefined;
  const typedRunTime: string | undefined = Form.useWatch(
    ['job', 'maxRunTime'],
    form,
  );
  // The operator caps a longer time limit at the Workspace's: a warning only.
  const maxMinutes = timeoutMinutes(maxRunTime);
  const typedMinutes = timeoutMinutes(typedRunTime);
  const aboveMaxRunTime =
    maxMinutes !== undefined &&
    typedMinutes !== undefined &&
    typedMinutes > maxMinutes;
  const kept = Object.entries(splitJobResources(savedJob?.resources).kept);
  // What a job gets where its own value is left empty.
  const chosenEnvironment = (environments ?? []).find(
    env => env && env.name === chosen,
  );
  const instanceValue = (key: (typeof RESOURCE_FIELDS)[number]['key']) => {
    if (!chosenEnvironment) return undefined;
    const { cpu, ram, otherResources } = chosenEnvironment;
    // A field of the environment that is being edited may be empty.
    if (key === 'cpu') return String(cpu ?? '');
    if (key === 'memory') return String(ram ?? '');
    return String(otherResources?.[key] ?? 0);
  };
  const maxOf = (key: (typeof RESOURCE_FIELDS)[number]['key']) =>
    jobLimitOf(jobLimits, key) ??
    (key === 'cpu' ? cpuInterval.max : key === 'memory' ? ramInterval.max : 4);

  return (
    <>
      <Form.Item
        name={['job', 'enabled']}
        valuePropName="checked"
        label="Allow jobs from this template"
        {...formItemLayout}
      >
        <Switch />
      </Form.Item>
      {enabled && (
        <>
          <Form.Item
            name={['job', 'environmentName']}
            label="Environment"
            hidden={onlyFitting !== undefined && onlyFitting === chosen}
            extra="A job runs a copy of the instance of this environment, on its disk."
            rules={[
              {
                validator: async (_, value?: string) => {
                  if (fitting.length === 0) {
                    throw new Error(
                      'No environment can run jobs: they need a persistent Container or Standalone environment.',
                    );
                  }
                  if (!fitting.some(option => option.value === value)) {
                    throw new Error('Choose the environment that jobs run in');
                  }
                },
              },
            ]}
            {...formItemLayout}
          >
            <Select
              options={options}
              placeholder="Choose an environment"
              getPopupContainer={trigger =>
                trigger.parentElement || document.body
              }
            />
          </Form.Item>
          {onlyFitting && onlyFitting === chosen && (
            <Typography.Paragraph type="secondary" className="ml-4">
              A job runs a copy of the instance of{' '}
              <Text code>{onlyFitting}</Text>, on its disk.
            </Typography.Paragraph>
          )}
          <Form.Item
            label={
              <>
                Arguments
                <Tooltip title="The arguments given to the image when a job starts. Add them one by one, for example: python3, train.py, --epochs, 12.">
                  <InfoCircleOutlined className="ml-1" />
                </Tooltip>
              </>
            }
            extra={
              override
                ? editable
                  ? 'Students start from these arguments, and can change them for each job.'
                  : 'Every job runs with these arguments. Students see them, but cannot change them.'
                : editable
                  ? 'A job runs with the same arguments as the instance, unless the student sets others.'
                  : 'Every job runs with the same arguments as the instance.'
            }
            {...formItemLayout}
          >
            <ArgsEditor
              name={['job', 'args']}
              overrideName={['job', 'override']}
              overrideLabel="Give the jobs their own arguments"
            />
            <Form.Item
              name={['job', 'editable']}
              valuePropName="checked"
              className="mb-0"
            >
              <Checkbox>Students can change them</Checkbox>
            </Form.Item>
          </Form.Item>
          <Form.Item
            name={['job', 'maxRunTime']}
            label="Time limit of a job"
            extra={
              aboveMaxRunTime ? (
                <Text type="warning">
                  The workspace allows at most {maxRunTime}: the jobs will be
                  stopped after {maxRunTime}.
                </Text>
              ) : maxRunTime ? (
                `If empty: ${maxRunTime}, the maximum of the workspace. A job that takes longer is stopped.`
              ) : (
                'If empty: the default limit of CrownLabs. A job that takes longer is stopped.'
              )
            }
            {...formItemLayout}
          >
            <TimeLimitInput />
          </Form.Item>
          <Typography.Paragraph className="mb-0">
            Resources of each job{' '}
            <Tooltip title="In grey, the resources of the instance: a job gets the same, unless you set others here. With 0 GPUs a job gets none, even if the instance has one.">
              <InfoCircleOutlined className="ml-1" />
            </Tooltip>
          </Typography.Paragraph>
          <Space direction="horizontal" wrap className="ml-2 mb-4">
            {RESOURCE_FIELDS.map(field => (
              <Form.Item
                key={field.key}
                name={['job', 'resources', field.key]}
                label={field.label}
                {...resourceInputField}
              >
                <InputNumber
                  step={field.step}
                  style={{ width: '120px', textAlignLast: 'center' }}
                  min={field.min}
                  max={maxOf(field.key)}
                  placeholder={instanceValue(field.key)}
                  addonAfter={field.unit}
                />
              </Form.Item>
            ))}
          </Space>
          {kept.length > 0 && (
            <Typography.Paragraph type="secondary">
              Also kept as they are:{' '}
              {kept.map(([name, value]) => (
                <Text key={name} code>
                  {`${name}: ${value}`}
                </Text>
              ))}
            </Typography.Paragraph>
          )}
        </>
      )}
    </>
  );
};
