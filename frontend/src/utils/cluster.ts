import { EnvironmentType, InstanceStatusPhase } from '../generated-types';

type EnvironmentKind = {
  environmentType?: EnvironmentType | null;
};

export const hasClusterEnvironment = (
  environments: readonly (EnvironmentKind | null | undefined)[],
): boolean =>
  environments.some(env => env?.environmentType === EnvironmentType.Cluster);

export const canControlInstancePower = (
  instance: EnvironmentKind & {
    persistent: boolean;
    environments?: readonly (EnvironmentKind | null | undefined)[];
  },
): boolean =>
  instance.persistent ||
  instance.environmentType === EnvironmentType.Cluster ||
  hasClusterEnvironment(instance.environments ?? []);

export const supportsEnvironmentSSH = (env: EnvironmentKind): boolean =>
  env.environmentType !== EnvironmentType.Cluster &&
  env.environmentType !== EnvironmentType.Container &&
  env.environmentType !== EnvironmentType.Standalone;

export const canConnectEnvironment = (
  env: EnvironmentKind & {
    phase?: InstanceStatusPhase | null;
    guiEnabled?: boolean | null;
  },
): boolean =>
  env.phase === InstanceStatusPhase.Ready &&
  (Boolean(env.guiEnabled) || supportsEnvironmentSSH(env));

export const getSafeEnvironmentWorkerCount = (
  env: EnvironmentKind & {
    cluster?: { workersCount?: number | null } | null;
  },
): number => {
  if (env.environmentType !== EnvironmentType.Cluster) return 1;

  const count = env.cluster?.workersCount;
  return count != null && Number.isInteger(count) && count >= 1 ? count : 1;
};

export const getEnvironmentWorkerCount = (
  env: EnvironmentKind & {
    cluster?: { workersCount?: number | null } | null;
  },
): number => {
  if (env.environmentType !== EnvironmentType.Cluster) return 1;

  const count = env.cluster?.workersCount;
  if (count == null || !Number.isInteger(count) || count < 1 || count > 10) {
    throw new Error(
      'Cluster environments require an integer worker count from 1 to 10.',
    );
  }
  return count;
};
