import { InfoCircleOutlined } from '@ant-design/icons';
import { Button, Form, Input, InputNumber, Modal, Tooltip } from 'antd';
import type { FC } from 'react';
import { useEffect, useState } from 'react';
import { findKeyByValue } from '../../../../utils';

// eslint-disable-next-line react-refresh/only-export-components
export enum Actions {
  Create = 'Create a new Shared Volume',
  Update = 'Update an existing Shared Volume',
}

export interface ISharedVolumesFormProps {
  workspaceNamespace: string;
  workspaceName: string;
  initialName?: string;
  initialSize?: number;
  open: boolean;
  setOpen: React.Dispatch<React.SetStateAction<boolean>>;
  action: Actions;
  mutation: (p: {
    wsName: string;
    wsNs: string;
    prettyName: string;
    size: string;
  }) => Promise<unknown>;
  loading: boolean;
  reload: () => void;
}

const SharedVolumeForm: FC<ISharedVolumesFormProps> = ({ ...props }) => {
  const {
    workspaceNamespace,
    workspaceName,
    initialName,
    initialSize,
    open,
    setOpen,
    action,
    mutation,
    reload,
  } = props;
  let loading = props.loading;
  const [form] = Form.useForm<{ name: string; size: number }>();
  const [validForm, setValidForm] = useState<boolean>(false);

  // Used to disable the submit button
  const handleChange = async () => {
    try {
      await form.validateFields();
      setValidForm(true);
    } catch (e) {
      // The field's own onChange validation starts right after onValuesChange
      // and makes this one `outOfDate`: it is rejected even when it found no
      // errors, so only actual field errors make the form invalid.
      const { errorFields, outOfDate } = e as {
        errorFields?: unknown[];
        outOfDate?: boolean;
      };
      setValidForm(!!outOfDate && !errorFields?.length);
    }
  };

  useEffect(() => {
    if (open) {
      form.resetFields();

      if (initialName || initialSize) {
        form.setFieldsValue({
          name: initialName || '',
          size: initialSize || 1,
        });
      }
      // Values set programmatically do not trigger onValuesChange: an existing
      // volume is valid, a new one still needs a name.
      setValidForm(!!initialName);
    }
  }, [form, open, initialName, initialSize]);

  return (
    <Modal
      title={action}
      style={{
        top: '25%',
        right: '15%',
        position: 'fixed',
      }}
      centered={false}
      open={open}
      onOk={() => setOpen(false)}
      onCancel={() => setOpen(false)}
      footer={[
        <Button key="cancel" onClick={() => setOpen(false)}>
          Cancel
        </Button>,
        <Button
          key="ok"
          type="primary"
          loading={loading}
          disabled={!validForm}
          onClick={async () => {
            let validValues;
            try {
              validValues = await form.validateFields();
            } catch {
              return;
            }
            const { name, size } = validValues;
            loading = true;
            await mutation({
              wsName: workspaceName,
              wsNs: workspaceNamespace,
              prettyName: name,
              size: String(size + 'Gi'),
            });
            reload();
            setOpen(false);
          }}
        >
          {findKeyByValue(Actions, action)}
        </Button>,
      ]}
    >
      <Form
        form={form}
        layout="vertical"
        autoComplete="off"
        onValuesChange={handleChange}
      >
        <Form.Item
          name="name"
          label="Name"
          rules={[
            { required: true, message: 'Missing Name' },
            {
              validator: (_, value) =>
                value && value.trim().length > 2
                  ? Promise.resolve()
                  : Promise.reject(
                      new Error('Name must be at least 3 characters long'),
                    ),
            },
          ]}
        >
          <Input />
        </Form.Item>
        <Form.Item
          name="size"
          rules={[{ required: true, message: 'Missing Size' }]}
          label={
            <>
              Size{' '}
              <Tooltip title="Max size is 20Gi, for larger Volumes please reach out to Crownlabs manager.">
                <InfoCircleOutlined style={{ marginLeft: '8px' }} />
              </Tooltip>
            </>
          }
        >
          <InputNumber
            min={initialSize}
            step={0.5}
            max={20}
            style={{ width: '120px' }}
            addonAfter="Gi"
          />
        </Form.Item>
      </Form>
    </Modal>
  );
};

export default SharedVolumeForm;
