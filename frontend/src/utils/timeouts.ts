// Durations written as a number followed by a unit among m, h and d (e.g.
// 30m, 6h, 2d), as the timeouts of a Template and the time limits of the jobs.

export const TimeUnitOptions = [
  { label: 'Minutes', value: 'm' },
  { label: 'Hours', value: 'h' },
  { label: 'Days', value: 'd' },
];

export const parseTimeoutString = (s?: string) => {
  if (!s || s === 'never') return { value: 0, unit: 'd' };
  const m = String(s)
    .trim()
    .match(/^(\d+)\s*([mhd])$/i);
  if (!m) return { value: 0, unit: 'd' };

  const unitOpt = TimeUnitOptions.find(opt => opt.value === m[2].toLowerCase());

  return { value: Number(m[1]), unit: unitOpt ? unitOpt.value : 'd' };
};

/** The minutes of a duration, or undefined if it is empty, `never` or 0. */
export const timeoutMinutes = (s?: string): number | undefined => {
  const { value, unit } = parseTimeoutString(s);
  if (!value) return undefined;
  return value * (unit === 'd' ? 1440 : unit === 'h' ? 60 : 1);
};
