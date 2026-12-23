import { PlusOutlined } from '@ant-design/icons';
import { Input, Tag, Tooltip } from 'antd';
import { useRef, useState, type FC, type KeyboardEvent } from 'react';
import { ARGS_MAX_ITEMS, ARG_MAX_LENGTH } from './utils';

/** The characters of an argument that its pill shows. */
const SHOWN_LENGTH = 40;

const shown = (arg: string) => {
  const line = arg.replace(/\n/g, '⏎');
  return line.length > SHOWN_LENGTH ? `${line.slice(0, SHOWN_LENGTH)}…` : line;
};

// Enter neither submits the form nor writes a new line, which is Shift+Enter.
// While an input method composes a character, Enter only confirms that one.
const onEnter = (action: () => void) => (event: KeyboardEvent) => {
  if (event.key !== 'Enter' || event.shiftKey) return;
  if (event.nativeEvent.isComposing) return;
  event.preventDefault();
  action();
};

export interface IArgPillsProps {
  /** id, value and onChange are given by Form.Item */
  id?: string;
  value?: (string | null)[] | null;
  onChange?: (value: string[]) => void;
  readOnly?: boolean;
}

// A list of arguments, one pill for each: every argument is kept as it is
// (spaces included), in its order, repeated if needed. The tags mode of Select
// drops the repeated ones, and cannot edit one in its place.
const ArgPills: FC<IArgPillsProps> = ({ id, value, onChange, readOnly }) => {
  const args = (value ?? []).filter(arg => arg !== null);
  // The argument being written: its index, or args.length for a new one.
  const [editing, setEditing] = useState<number | null>(null);
  const [text, setText] = useState('');
  // A key that closes the input leaves the focus on the pill that adds.
  const closedByKey = useRef(false);

  const edit = (index: number | null, initial = '') => {
    setText(initial);
    setEditing(index);
  };

  // An argument left empty is removed, since the API refuses it. After a new
  // one, Enter goes on with the next.
  const commit = (byKey: boolean) => {
    if (editing === null) return;
    const next = [...args];
    next.splice(editing, 1, ...(text ? [text] : []));
    if (text !== (args[editing] ?? '')) onChange?.(next);
    const goesOn =
      byKey && next.length > args.length && next.length < ARGS_MAX_ITEMS;
    closedByKey.current = byKey && !goesOn;
    edit(goesOn ? next.length : null);
  };

  const input = (label: string) => (
    <Input.TextArea
      key="input"
      size="small"
      autoFocus
      autoSize
      className="font-mono"
      style={{
        minHeight: 24,
        width: `${Math.min(Math.max(text.length + 4, 22), 60)}ch`,
      }}
      placeholder="Type, then Enter"
      aria-label={label}
      maxLength={ARG_MAX_LENGTH}
      value={text}
      onChange={event => setText(event.target.value)}
      onPressEnter={onEnter(() => commit(true))}
      onKeyDown={event => {
        if (event.key !== 'Escape') return;
        // The argument stays as it was, and the window open.
        event.stopPropagation();
        closedByKey.current = true;
        edit(null);
      }}
      onBlur={() => commit(false)}
    />
  );

  return (
    <div id={id} className="flex flex-wrap items-center gap-1">
      {args.map((arg, index) =>
        index === editing ? (
          input(`Argument ${index + 1}`)
        ) : (
          <Tooltip key={index} title={shown(arg) === arg ? undefined : arg}>
            <Tag
              className="m-0 max-w-full truncate font-mono whitespace-pre"
              {...(!readOnly && {
                closable: { 'aria-label': `Remove argument ${index + 1}` },
                onClose: event => {
                  event.preventDefault();
                  onChange?.(args.filter((_, other) => other !== index));
                },
                role: 'button',
                tabIndex: 0,
                style: { cursor: 'text' },
                onClick: () => edit(index, arg),
                onKeyDown: onEnter(() => edit(index, arg)),
              })}
            >
              {shown(arg)}
            </Tag>
          </Tooltip>
        ),
      )}
      {!readOnly && editing === args.length && input('New argument')}
      {!readOnly && editing !== args.length && args.length < ARGS_MAX_ITEMS && (
        <Tag
          ref={node => {
            if (!node || !closedByKey.current) return;
            closedByKey.current = false;
            node.focus();
          }}
          className="m-0 border-dashed cursor-pointer"
          icon={<PlusOutlined />}
          role="button"
          tabIndex={0}
          onClick={() => edit(args.length)}
          onKeyDown={onEnter(() => edit(args.length))}
        >
          Add an argument
        </Tag>
      )}
    </div>
  );
};

export default ArgPills;
