import { useEffect } from 'react';
import type { Instance } from '../utils';

// Names the browser tab after the instance, so that the tabs of different instances
// can be told apart. The environment is added only when the instance has more than
// one. The previous title comes back when the page closes.
export const useInstanceTabTitle = (
  instance: Instance | undefined,
  environment: string,
) => {
  const name = instance?.prettyName || instance?.name;
  const label = instance?.hasMultipleEnvironments
    ? `${name} · ${environment}`
    : name;
  const title = label ? `${label} – CrownLabs` : undefined;

  useEffect(() => {
    if (!title) return;
    const previous = document.title;
    document.title = title;
    return () => {
      document.title = previous;
    };
  }, [title]);
};
