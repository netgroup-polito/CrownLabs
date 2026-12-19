import { InputNumber, Select } from 'antd';
import { useEffect, useState, type FC } from 'react';
import { parseTimeoutString, TimeUnitOptions } from '../../../utils/timeouts';

export interface ITimeLimitInputProps {
  /** the time limit as a duration (e.g. 30m, 6h, 2d), or undefined for none */
  value?: string;
  onChange?: (value?: string) => void;
  id?: string;
  disabled?: boolean;
  placeholder?: string;
}

// A number and a unit, as the timeouts of the Template editor. Zero or an
// empty number means no time limit (undefined). At most four digits, as the
// CRDs allow.
const TimeLimitInput: FC<ITimeLimitInputProps> = ({ ...props }) => {
  const { value, onChange, id, disabled, placeholder = 'No limit' } = props;
  const parsed = parseTimeoutString(value);
  const [unit, setUnit] = useState(value ? parsed.unit : 'h');

  // Follow a value set from outside (e.g. when the form is reset).
  useEffect(() => {
    if (value) setUnit(parseTimeoutString(value).unit);
  }, [value]);

  const amount = value ? parsed.value : null;
  const emit = (n: number | null, u: string) =>
    onChange?.(n ? `${n}${u}` : undefined);

  return (
    <div className="flex gap-4 items-center">
      <InputNumber
        id={id}
        min={0}
        max={9999}
        precision={0}
        value={amount}
        placeholder={placeholder}
        disabled={disabled}
        onChange={n => emit(n, unit)}
      />
      <Select
        style={{ width: 130 }}
        value={unit}
        options={TimeUnitOptions}
        disabled={disabled}
        getPopupContainer={trigger => trigger.parentElement || document.body}
        onChange={u => {
          setUnit(u);
          emit(amount, u);
        }}
      />
    </div>
  );
};

export default TimeLimitInput;
