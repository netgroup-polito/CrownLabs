import { Button, Checkbox, Typography } from 'antd';
import { useRef, type FC } from 'react';
import ArgPills from './ArgPills';

const { Text } = Typography;

export interface IArgsEditorProps {
  /** id, value and onChange are given by Form.Item */
  id?: string;
  /** the arguments, or none (undefined) if they are not overridden */
  value?: string[] | null;
  onChange?: (value?: string[]) => void;
  /** the arguments that the list starts from, and can go back to */
  defaultArgs?: string[];
}

const sameArgs = (a: string[], b: string[]) =>
  a.length === b.length && a.every((arg, index) => arg === b[index]);

// The startup arguments of a container, wherever they are set: a box, and with
// the box on the list of the arguments, possibly empty.
const ArgsEditor: FC<IArgsEditorProps> = ({ ...props }) => {
  const { id, value, onChange, defaultArgs = [] } = props;
  // The list comes back if the box is turned off and on again.
  const last = useRef(defaultArgs);

  const toggle = (override: boolean) => {
    if (value) last.current = value;
    onChange?.(override ? last.current : undefined);
  };

  return (
    <div id={id}>
      <Checkbox
        className="min-h-8 items-center"
        checked={Boolean(value)}
        onChange={event => toggle(event.target.checked)}
      >
        Override container startup arguments
      </Checkbox>
      {value && (
        <div className="ml-6 mb-1">
          <ArgPills value={value} onChange={onChange} />
          {value.length === 0 && (
            <Text type="secondary">
              No arguments: the default command of the image runs.
            </Text>
          )}
          {defaultArgs.length > 0 && !sameArgs(value, defaultArgs) && (
            <Button
              type="link"
              size="small"
              className="p-0"
              onClick={() => onChange?.(defaultArgs)}
            >
              Back to the default arguments
            </Button>
          )}
        </div>
      )}
    </div>
  );
};

export default ArgsEditor;
