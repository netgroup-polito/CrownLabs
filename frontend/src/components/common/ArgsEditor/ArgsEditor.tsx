import { Button, Checkbox, Form } from 'antd';
import type { FC, ReactNode } from 'react';
import ArgPills from './ArgPills';
import type { FormPath } from './utils';

export interface IArgsEditorProps {
  /** the form path of the list of arguments */
  name: FormPath;
  /** the form path of the box that turns the list on */
  overrideName: FormPath;
  /** the label of the box */
  overrideLabel: ReactNode;
  /** the arguments that the restore action puts back (e.g. the Template's) */
  defaultArgs?: string[];
  /** the label of the restore action */
  restoreLabel?: string;
}

const sameArgs = (a: string[], b: string[]) =>
  a.length === b.length && a.every((arg, index) => arg === b[index]);

// A box, and with the box on a list of arguments, possibly empty. With the box
// off the arguments are absent.
const ArgsEditor: FC<IArgsEditorProps> = ({ ...props }) => {
  const { name, overrideName, overrideLabel, defaultArgs, restoreLabel } =
    props;

  const form = Form.useFormInstance();
  const override: boolean = Form.useWatch(overrideName, form) ?? false;
  const args: string[] = Form.useWatch(name, form) ?? [];

  return (
    <>
      <Form.Item name={overrideName} valuePropName="checked" className="mb-0">
        <Checkbox>{overrideLabel}</Checkbox>
      </Form.Item>
      {override && (
        <div className="ml-6 mb-1">
          <Form.Item
            name={name}
            className="mb-0"
            extra={
              args.length === 0 &&
              'No arguments: the default command of the image runs.'
            }
          >
            <ArgPills />
          </Form.Item>
          {!!defaultArgs?.length && !sameArgs(args, defaultArgs) && (
            <Button
              type="link"
              size="small"
              className="p-0"
              onClick={() => form.setFieldValue(name, [...defaultArgs])}
            >
              {restoreLabel}
            </Button>
          )}
        </div>
      )}
    </>
  );
};

export default ArgsEditor;
