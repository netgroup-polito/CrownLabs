import type { EnvironmentType } from '../../../generated-types';
import type { TemplateJob } from '../../../utils';

export type Interval = {
  max: number;
  min: number;
};

export type Resources = {
  cpu: Interval;
  disk: Interval;
  ram: Interval;
};

export type TemplateForm = {
  name: string;
  description: string;
  environments: TemplateFormEnv[];
  cleanup?: {
    deleteAfterCreation?: string;
    stopAfterInactivity?: string;
    deleteAfterInactivity?: string;
  };
  allowPublicExposure: boolean;
  nodeSelector?: Record<string, string> | null;
  /** the job section as the form edits it */
  job?: TemplateFormJob;
  /** on edit, the job section as it was read */
  savedJob?: TemplateJob | null;
};

export type TemplateFormJob = {
  enabled: boolean;
  environmentName?: string;
  editable: boolean;
  /** whether the arguments are set (otherwise absent) */
  override: boolean;
  args?: string[];
  maxRunTime?: string;
  /** empty keeps the value of the instance */
  resources?: {
    cpu?: number | null;
    memory?: number | null;
    nvidiaComGpu?: number | null;
    amdComGpu?: number | null;
  };
};

export type TemplateFormEnv = {
  name: string;
  environmentType: EnvironmentType;
  image: string;
  registry: string;
  gui: boolean;
  cpu: number;
  ram: number;
  persistent: boolean;
  reservedCpu: number;
  disk: number;
  sharedVolumeMounts: TemplateFormEnvShVol[];
  rewriteUrl?: boolean;
  disableControls?: boolean;
  containerStartupOptions?: ContainerStartupOptionsForm;
  storageClassName?: string;
  mountMyDriveVolume?: boolean;
  otherResources?: Record<string, number>;
};

export type ContainerStartupOptionsForm = {
  sourceArchiveURL?: string;
  contentPath?: string;
  startupArgs?: string[];
  enforceWorkdir?: boolean;
};

export type ChildFormItem = {
  parentFormName: number;
  restField: {
    fieldKey?: number | undefined;
  };
};

export interface TemplateFormEnvShVol {
  sharedVolume: string; // namespace/name
  mountPath: string;
  readOnly: boolean;
}
export type Image = {
  name: string;
  type: Array<EnvironmentType>;
  registry: string;
};

export type ImageList = {
  projectBaseName?: string;
  name: string;
  registryName: string;
  images: Array<{
    name: string;
    versions: Array<string>;
    versionDetails?: Array<{
      version: string;
      volumeSize?: string;
    }>;
  }>;
};
