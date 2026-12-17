import type { FC } from 'react';
import { useContext, useMemo, useState } from 'react';
import type { ApolloError } from '@apollo/client';
import {
  Button,
  Checkbox,
  Col,
  Form,
  Input,
  Modal,
  Result,
  Row,
  Spin,
  Typography,
} from 'antd';
import { WarningOutlined } from '@ant-design/icons';
import {
  Role,
  useTenantsQuery,
  useWorkspaceQuery,
  useWorkspaceTemplatesForCopyQuery,
} from '../../../generated-types';
import { ErrorContext } from '../../../errorHandling/ErrorContext';
import type { WorkspaceEditData } from '../ModalCreateWorkspace';
import {
  copiedSettings,
  hasSharedVolumeMounts,
  pluralize,
  workspaceNameRules,
  type SourceTemplate,
} from './duplicateWorkspaceUtils';
import {
  useDuplicateWorkspace,
  type DuplicateWorkspaceOutcome,
} from './useDuplicateWorkspace';

export interface IModalDuplicateWorkspaceProps {
  /** The workspace to be duplicated (the modal is open when not null) */
  source: WorkspaceEditData | null;
  existingWorkspaceNames: string[];
  onClose: () => void;
  /** Invoked once the new workspace has been created */
  onDuplicated: (outcome: DuplicateWorkspaceOutcome) => void;
}

interface DuplicateFormValues {
  name: string;
  prettyName: string;
  copyManagers: boolean;
  copyTemplates: boolean;
}

const ModalDuplicateWorkspace: FC<IModalDuplicateWorkspaceProps> = ({
  source,
  existingWorkspaceNames,
  onClose,
  onDuplicated,
}) => {
  const [running, setRunning] = useState(false);

  return (
    <Modal
      title="Duplicate workspace"
      open={source !== null}
      onCancel={() => !running && onClose()}
      closable={!running}
      maskClosable={!running}
      keyboard={!running}
      footer={null}
      width={600}
      destroyOnHidden={true}
    >
      {source && (
        // Keyed by workspace, so that each duplication starts with a fresh form
        <DuplicateWorkspaceForm
          key={source.name}
          source={source}
          existingWorkspaceNames={existingWorkspaceNames}
          onClose={onClose}
          onDuplicated={onDuplicated}
          onRunningChange={setRunning}
        />
      )}
    </Modal>
  );
};

interface IDuplicateWorkspaceFormProps
  extends Omit<IModalDuplicateWorkspaceProps, 'source'> {
  source: WorkspaceEditData;
  onRunningChange: (running: boolean) => void;
}

const DuplicateWorkspaceForm: FC<IDuplicateWorkspaceFormProps> = ({
  source,
  existingWorkspaceNames,
  onClose,
  onDuplicated,
  onRunningChange,
}) => {
  const { apolloErrorCatcher } = useContext(ErrorContext);
  const [form] = Form.useForm<DuplicateFormValues>();
  const duplicateWorkspace = useDuplicateWorkspace();
  const [running, setRunning] = useState(false);
  const [progress, setProgress] = useState<string | null>(null);
  const [outcome, setOutcome] = useState<DuplicateWorkspaceOutcome | null>(
    null,
  );

  const sourceNamespace = `workspace-${source.name}`;

  const { data: workspaceData, loading: workspaceLoading } = useWorkspaceQuery({
    variables: { name: source.name },
    fetchPolicy: 'network-only',
    onError: apolloErrorCatcher,
  });
  const { data: templatesData, loading: templatesLoading } =
    useWorkspaceTemplatesForCopyQuery({
      variables: { workspaceNamespace: sourceNamespace },
      fetchPolicy: 'network-only',
      onError: apolloErrorCatcher,
    });
  const { data: tenantsData, loading: tenantsLoading } = useTenantsQuery({
    variables: {
      labels: `crownlabs.polito.it/${sourceNamespace}`,
      retrieveWorkspaces: true,
    },
    fetchPolicy: 'network-only',
    onError: apolloErrorCatcher,
  });
  const loading = workspaceLoading || templatesLoading || tenantsLoading;

  const templates = useMemo(
    () =>
      (templatesData?.templateList?.templates ?? []).filter(
        (template): template is SourceTemplate =>
          !!template?.spec && !!template.metadata?.name,
      ),
    [templatesData],
  );

  // Usernames of the managers of the source workspace
  const managers = useMemo(
    () =>
      (tenantsData?.tenants?.items ?? []).flatMap(tenant =>
        tenant?.metadata?.name &&
        tenant.spec?.workspaces?.some(
          ws => ws?.name === source.name && ws.role === Role.Manager,
        )
          ? [tenant.metadata.name]
          : [],
      ),
    [tenantsData, source.name],
  );

  // Computed once the data are loaded, since the form is mounted afterwards
  const initialValues = useMemo<DuplicateFormValues>(
    () => ({
      name: `${source.name}-copy`,
      prettyName: `${source.prettyName}-copy`,
      copyManagers: managers.length > 0,
      copyTemplates: templates.length > 0,
    }),
    [source, templates, managers],
  );

  const setRunningState = (value: boolean) => {
    setRunning(value);
    onRunningChange(value);
  };

  const handleSubmit = async (values: DuplicateFormValues) => {
    setRunningState(true);
    try {
      const sourceLabels = workspaceData?.workspace?.metadata?.labels as
        | { [key: string]: string }
        | null
        | undefined;
      const result = await duplicateWorkspace(
        {
          workspace: {
            name: values.name,
            prettyName: values.prettyName,
            ...copiedSettings(source, sourceLabels),
          },
          templates: values.copyTemplates ? templates : [],
          managerIds: values.copyManagers ? managers : [],
        },
        setProgress,
      );
      onDuplicated(result);
      if (result.failures.length > 0) {
        setOutcome(result);
      } else {
        onClose();
      }
    } catch (error) {
      // The workspace could not be created: nothing has been changed
      apolloErrorCatcher(error as ApolloError);
    } finally {
      setRunningState(false);
      setProgress(null);
    }
  };

  if (outcome) {
    return (
      <Result
        status="warning"
        title={`Workspace "${outcome.prettyName}" created with some errors`}
        subTitle={`Copied ${pluralize(outcome.copiedTemplates, 'template')} and added ${pluralize(outcome.addedManagers, 'manager')}. The following items could not be duplicated:`}
        extra={
          <Button type="primary" onClick={onClose}>
            Close
          </Button>
        }
      >
        <ul className="mb-0 pl-4">
          {outcome.failures.map(failure => (
            <li key={`${failure.kind}-${failure.name}`}>
              <b>
                {failure.kind} {failure.name}
              </b>
              : {failure.reason}
            </li>
          ))}
        </ul>
      </Result>
    );
  }

  if (loading) {
    return (
      <div className="flex justify-center py-8">
        <Spin size="large" />
      </div>
    );
  }

  return (
    <Form
      form={form}
      layout="vertical"
      initialValues={initialValues}
      onFinish={handleSubmit}
      disabled={running}
    >
      <Row gutter={16}>
        <Col xs={24} sm={12}>
          <Form.Item
            label="Origin workspace"
            tooltip="The workspace to be duplicated. Its quotas and self-enrollment setting are copied, while users enrolled in it are not."
          >
            <Input value={source.name} disabled />
          </Form.Item>
        </Col>
        <Col xs={24} sm={12}>
          <Form.Item
            label="New workspace"
            name="name"
            rules={workspaceNameRules(existingWorkspaceNames)}
            tooltip="Unique identifier for the workspace (lowercase, alphanumeric, hyphens only)"
          >
            <Input placeholder="my-workspace" />
          </Form.Item>
        </Col>
      </Row>

      <Form.Item
        label="Pretty Name"
        name="prettyName"
        rules={[{ required: true, message: 'Please input pretty name!' }]}
        tooltip="Human-readable name for the workspace"
      >
        <Input placeholder="My Workspace" />
      </Form.Item>

      <Form.Item name="copyManagers" valuePropName="checked" className="mb-1">
        <Checkbox disabled={managers.length === 0}>
          Import all managers
        </Checkbox>
      </Form.Item>

      <Form.Item
        name="copyTemplates"
        valuePropName="checked"
        extra={
          templates.some(hasSharedVolumeMounts) && (
            <>
              <WarningOutlined /> Shared volume mounts are not copied, since
              shared volumes belong to the origin workspace.
            </>
          )
        }
      >
        <Checkbox disabled={templates.length === 0}>
          Duplicate all templates
        </Checkbox>
      </Form.Item>

      <div className="flex items-center justify-end gap-2">
        {progress && (
          <span className="flex items-center gap-2 mr-auto">
            <Spin size="small" />
            <Typography.Text type="secondary">{progress}</Typography.Text>
          </span>
        )}
        <Button onClick={onClose} disabled={running}>
          Cancel
        </Button>
        <Button
          type="primary"
          htmlType="submit"
          loading={running}
          disabled={false}
        >
          Duplicate
        </Button>
      </div>
    </Form>
  );
};

export default ModalDuplicateWorkspace;
