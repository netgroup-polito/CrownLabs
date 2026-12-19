import { MinusCircleOutlined, PlusOutlined } from '@ant-design/icons';
import { Button, Checkbox, Form, Input, Typography } from 'antd';
import type { FC, ReactNode } from 'react';
import { ARGS_MAX_ITEMS, ARG_MAX_LENGTH, type FormPath } from './utils';

const { Text } = Typography;

export interface IArgsEditorProps {
  /** the form path of the list of arguments */
  name: FormPath;
  /** the form path of the box that turns the list on */
  overrideName: FormPath;
  /** the label of the box */
  overrideLabel?: ReactNode;
  /** the arguments that the restore action puts back (e.g. the Template's) */
  defaultArgs?: string[];
  /** the label of the restore action */
  restoreLabel?: string;
  /** what the list means, shown under it while the box is on */
  listHelp?: ReactNode;
  /** what happens with the box off, shown under the box while it is off */
  offHelp?: ReactNode;
  disabled?: boolean;
}

// A list of arguments, one per item, each kept as it is (spaces included),
// in its order, repeated if needed. With the box off the arguments are absent.
const ArgsEditor: FC<IArgsEditorProps> = ({ ...props }) => {
  const {
    name,
    overrideName,
    overrideLabel = 'Replace the arguments',
    defaultArgs,
    restoreLabel = 'Use the default arguments',
    listHelp,
    offHelp,
    disabled,
  } = props;

  const form = Form.useFormInstance();
  const override: boolean = Form.useWatch(overrideName, form) ?? false;

  return (
    <>
      <Form.Item
        name={overrideName}
        valuePropName="checked"
        className="mb-2"
        extra={!override && offHelp}
      >
        <Checkbox disabled={disabled}>{overrideLabel}</Checkbox>
      </Form.Item>
      {override && (
        <Form.List name={name}>
          {(fields, { add, remove }) => (
            <>
              {fields.map(({ key, name: index, ...restField }) => (
                <div key={key} className="flex items-baseline gap-2">
                  <Text type="secondary" className="w-6 text-right">
                    {index + 1}.
                  </Text>
                  <Form.Item
                    {...restField}
                    name={index}
                    className="flex-1 mb-2"
                    rules={[
                      {
                        required: true,
                        message: 'An argument cannot be empty',
                      },
                    ]}
                  >
                    <Input
                      placeholder="Argument"
                      maxLength={ARG_MAX_LENGTH}
                      disabled={disabled}
                    />
                  </Form.Item>
                  {!disabled && (
                    <div className="text-red-500">
                      <MinusCircleOutlined
                        aria-label="Remove the argument"
                        onClick={() => remove(index)}
                      />
                    </div>
                  )}
                </div>
              ))}
              {fields.length === 0 && (
                <Text type="secondary" className="block mb-2">
                  No arguments
                </Text>
              )}
              {!disabled && (
                <div className="flex gap-2 mb-2">
                  <Button
                    type="dashed"
                    onClick={() => add('')}
                    disabled={fields.length >= ARGS_MAX_ITEMS}
                    icon={<PlusOutlined />}
                    className="flex-1"
                  >
                    Add an argument
                  </Button>
                  {!!defaultArgs?.length && (
                    <Button
                      onClick={() => form.setFieldValue(name, [...defaultArgs])}
                    >
                      {restoreLabel}
                    </Button>
                  )}
                </div>
              )}
              {listHelp && (
                <div className="ant-form-item-extra mb-4">{listHelp}</div>
              )}
            </>
          )}
        </Form.List>
      )}
    </>
  );
};

export default ArgsEditor;
