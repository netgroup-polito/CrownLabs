// Returns a human readable string of the time elapsed between now and timeStr
export const formatElapsedTime = (
  now: Date,
  timeStr?: string,
  fallback = 'unknown',
) => {
  if (!timeStr) return fallback;
  const time = new Date(timeStr);
  if (isNaN(time.getTime())) return fallback;

  let delta = (now.getTime() - time.getTime()) / 1000;
  const years = Math.floor(delta / (86400 * 365));
  delta -= years * (86400 * 365);
  const days = Math.floor(delta / 86400);
  delta -= days * 86400;
  const hours = Math.floor(delta / 3600) % 24;
  delta -= hours * 3600;
  const minutes = Math.floor(delta / 60) % 60;

  if (years < 0 || days < 0 || hours < 0 || minutes < 0) return 'now';
  if (years) return years + 'y ' + days + 'd';
  if (days) return days + 'd ' + hours + 'h';
  if (hours) return hours + 'h ' + minutes + 'm';
  if (minutes) return minutes + 'm';
  return 'now';
};
