import { gql } from '@apollo/client';
import * as Apollo from '@apollo/client';
export type Maybe<T> = T | null;
export type InputMaybe<T> = Maybe<T>;
export type Exact<T extends { [key: string]: unknown }> = { [K in keyof T]: T[K] };
export type MakeOptional<T, K extends keyof T> = Omit<T, K> & { [SubKey in K]?: Maybe<T[SubKey]> };
export type MakeMaybe<T, K extends keyof T> = Omit<T, K> & { [SubKey in K]: Maybe<T[SubKey]> };
export type MakeEmpty<T extends { [key: string]: unknown }, K extends keyof T> = { [_ in K]?: never };
export type Incremental<T> = T | { [P in keyof T]?: P extends ' $fragmentName' | '__typename' ? T[P] : never };
const defaultOptions = {} as const;
/** All built-in and custom scalars, mapped to their actual values */
export type Scalars = {
  ID: { input: string; output: string; }
  String: { input: string; output: string; }
  Boolean: { input: boolean; output: boolean; }
  Int: { input: number; output: number; }
  Float: { input: number; output: number; }
  /** The `BigInt` scalar type represents non-fractional signed whole numeric values. */
  BigInt: { input: any; output: any; }
  /** The `JSON` scalar type represents JSON values as specified by [ECMA-404](http://www.ecma-international.org/publications/files/ECMA-ST/ECMA-404.pdf). */
  JSON: { input: any; output: any; }
};

/** AddonSpec describes an additional Helm chart to be installed on the cluster. */
export type AddonListListItem = {
  __typename?: 'AddonListListItem';
  /** The name of the Helm chart to be installed. */
  chartName: Scalars['String']['output'];
  /** The name of the addon. */
  name: Scalars['String']['output'];
  /** The namespace in which the Helm chart should be installed. */
  namespace: Scalars['String']['output'];
  /** The URL of the Helm chart repository. */
  repoURL: Scalars['String']['output'];
  /**
   * ValuesTemplate is an inline YAML representing the values for the Helm chart.
   * This YAML supports Go templating to reference
   * fields from each selected workload Cluster and programmatically create and
   * set values.
   */
  values?: Maybe<Scalars['String']['output']>;
  /** The version of the Helm chart to be installed. */
  version: Scalars['String']['output'];
};

/** AddonSpec describes an additional Helm chart to be installed on the cluster. */
export type AddonListListItemInput = {
  /** The name of the Helm chart to be installed. */
  chartName: Scalars['String']['input'];
  /** The name of the addon. */
  name: Scalars['String']['input'];
  /** The namespace in which the Helm chart should be installed. */
  namespace: Scalars['String']['input'];
  /** The URL of the Helm chart repository. */
  repoURL: Scalars['String']['input'];
  /**
   * ValuesTemplate is an inline YAML representing the values for the Helm chart.
   * This YAML supports Go templating to reference
   * fields from each selected workload Cluster and programmatically create and
   * set values.
   */
  values?: InputMaybe<Scalars['String']['input']>;
  /** The version of the Helm chart to be installed. */
  version: Scalars['String']['input'];
};

/** The CPU and memory limits assigned to the kube-apiserver. */
export type ApiServerResources = {
  __typename?: 'ApiServerResources';
  /** The CPU limit assigned to the component. */
  cpu: Scalars['JSON']['output'];
  /** The memory limit assigned to the component. */
  memory: Scalars['JSON']['output'];
};

/** The CPU and memory limits assigned to the kube-apiserver. */
export type ApiServerResourcesInput = {
  /** The CPU limit assigned to the component. */
  cpu: Scalars['JSON']['input'];
  /** The memory limit assigned to the component. */
  memory: Scalars['JSON']['input'];
};

/** Artifact contains references to the generated resources. */
export type Artifact = {
  __typename?: 'Artifact';
  /** DataVolumeRef points to the generated DataVolume. */
  dataVolumeRef: DataVolumeRef;
  /** VolumeSize reports the dimension of the generated datavolume. */
  volumeSize: Scalars['JSON']['output'];
};

/** Artifact contains references to the generated resources. */
export type ArtifactInput = {
  /** DataVolumeRef points to the generated DataVolume. */
  dataVolumeRef: DataVolumeRefInput;
  /** VolumeSize reports the dimension of the generated datavolume. */
  volumeSize: Scalars['JSON']['input'];
};

export enum AutoEnroll {
  Empty = '_EMPTY_',
  Immediate = 'immediate',
  WithApproval = 'withApproval'
}

/** Timestamps of the Instance automation phases (check, termination and submission). */
export type Automation = {
  __typename?: 'Automation';
  /** The last time the Instance desired status was checked. */
  lastCheckTime?: Maybe<Scalars['String']['output']>;
  /** The time the Instance content submission has been completed. */
  submissionTime?: Maybe<Scalars['String']['output']>;
  /** The (possibly expected) termination time of the Instance. */
  terminationTime?: Maybe<Scalars['String']['output']>;
};

/** Timestamps of the Instance automation phases (check, termination and submission). */
export type AutomationInput = {
  /** The last time the Instance desired status was checked. */
  lastCheckTime?: InputMaybe<Scalars['String']['input']>;
  /** The time the Instance content submission has been completed. */
  submissionTime?: InputMaybe<Scalars['String']['input']>;
  /** The (possibly expected) termination time of the Instance. */
  terminationTime?: InputMaybe<Scalars['String']['input']>;
};

/** Automatic actions to enforce termination policies. */
export type Cleanup = {
  __typename?: 'Cleanup';
  /**
   * The maximum lifetime of an Instance referencing the current Template.
   * Once this period is expired, the Instance will be automatically deleted
   * regardless of whether it is still in use or not.
   * If set to "never", the instance will not be automatically terminated.
   */
  deleteAfterCreation: Scalars['String']['output'];
  /**
   * The maximum period of time a persistent instance can remain powered off
   * after being stopped for inactivity, before being completely deleted.
   */
  deleteAfterInactivity: Scalars['String']['output'];
  /**
   * The maximum period of inactivity after which an Instance referencing
   * the current Template will be automatically stopped, or deleted
   * (if not persistent) to save resources.
   */
  stopAfterInactivity: Scalars['String']['output'];
};

/** Automatic actions to enforce termination policies. */
export type CleanupInput = {
  /**
   * The maximum lifetime of an Instance referencing the current Template.
   * Once this period is expired, the Instance will be automatically deleted
   * regardless of whether it is still in use or not.
   * If set to "never", the instance will not be automatically terminated.
   */
  deleteAfterCreation: Scalars['String']['input'];
  /**
   * The maximum period of time a persistent instance can remain powered off
   * after being stopped for inactivity, before being completely deleted.
   */
  deleteAfterInactivity: Scalars['String']['input'];
  /**
   * The maximum period of inactivity after which an Instance referencing
   * the current Template will be automatically stopped, or deleted
   * (if not persistent) to save resources.
   */
  stopAfterInactivity: Scalars['String']['input'];
};

/** The specification of the cluster to be created when instantiating the environment. */
export type Cluster = {
  __typename?: 'Cluster';
  /** The number of worker nodes in the cluster. */
  workersCount: Scalars['Int']['output'];
};

/** ClusterFlavorSpec is the specification of the desired state of the ClusterFlavor. */
export type ClusterFlavorSpec = {
  __typename?: 'ClusterFlavorSpec';
  /**
   * The set of additional Helm charts to be installed on the cluster.
   * Addon names must be unique.
   */
  addonList?: Maybe<Array<Maybe<AddonListListItem>>>;
  /** The specification of the control plane nodes of the cluster. */
  controlPlane: ControlPlane;
  /** The Kubernetes version to be installed on the cluster, e.g. "v1.30.1". */
  version: Scalars['String']['output'];
  /** The specification of the worker nodes of the cluster. */
  workers: Workers;
};

/** ClusterFlavorSpec is the specification of the desired state of the ClusterFlavor. */
export type ClusterFlavorSpecInput = {
  /**
   * The set of additional Helm charts to be installed on the cluster.
   * Addon names must be unique.
   */
  addonList?: InputMaybe<Array<InputMaybe<AddonListListItemInput>>>;
  /** The specification of the control plane nodes of the cluster. */
  controlPlane: ControlPlaneInput;
  /** The Kubernetes version to be installed on the cluster, e.g. "v1.30.1". */
  version: Scalars['String']['input'];
  /** The specification of the worker nodes of the cluster. */
  workers: WorkersInput;
};

/** The specification of the cluster to be created when instantiating the environment. */
export type ClusterInput = {
  /** The number of worker nodes in the cluster. */
  workersCount: Scalars['Int']['input'];
};

/** Condition contains details for one aspect of the current state of this API Resource. */
export type Conditions2ListItem = {
  __typename?: 'Conditions2ListItem';
  /**
   * lastTransitionTime is the last time the condition transitioned from one status to another.
   * This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.
   */
  lastTransitionTime: Scalars['String']['output'];
  /**
   * message is a human readable message indicating details about the transition.
   * This may be an empty string.
   */
  message: Scalars['String']['output'];
  /**
   * observedGeneration represents the .metadata.generation that the condition was set based upon.
   * For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
   * with respect to the current state of the instance.
   */
  observedGeneration?: Maybe<Scalars['BigInt']['output']>;
  /**
   * reason contains a programmatic identifier indicating the reason for the condition's last transition.
   * Producers of specific condition types may define expected values and meanings for this field,
   * and whether the values are considered a guaranteed API.
   * The value should be a CamelCase string.
   * This field may not be empty.
   */
  reason: Scalars['String']['output'];
  /** status of the condition, one of True, False, Unknown. */
  status: Status3;
  /** type of condition in CamelCase or in foo.example.com/CamelCase. */
  type: Scalars['String']['output'];
};

/** Condition contains details for one aspect of the current state of this API Resource. */
export type Conditions2ListItemInput = {
  /**
   * lastTransitionTime is the last time the condition transitioned from one status to another.
   * This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.
   */
  lastTransitionTime: Scalars['String']['input'];
  /**
   * message is a human readable message indicating details about the transition.
   * This may be an empty string.
   */
  message: Scalars['String']['input'];
  /**
   * observedGeneration represents the .metadata.generation that the condition was set based upon.
   * For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
   * with respect to the current state of the instance.
   */
  observedGeneration?: InputMaybe<Scalars['BigInt']['input']>;
  /**
   * reason contains a programmatic identifier indicating the reason for the condition's last transition.
   * Producers of specific condition types may define expected values and meanings for this field,
   * and whether the values are considered a guaranteed API.
   * The value should be a CamelCase string.
   * This field may not be empty.
   */
  reason: Scalars['String']['input'];
  /** status of the condition, one of True, False, Unknown. */
  status: Status3;
  /** type of condition in CamelCase or in foo.example.com/CamelCase. */
  type: Scalars['String']['input'];
};

/** Condition contains details for one aspect of the current state of this API Resource. */
export type ConditionsListItem = {
  __typename?: 'ConditionsListItem';
  /**
   * lastTransitionTime is the last time the condition transitioned from one status to another.
   * This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.
   */
  lastTransitionTime: Scalars['String']['output'];
  /**
   * message is a human readable message indicating details about the transition.
   * This may be an empty string.
   */
  message: Scalars['String']['output'];
  /**
   * observedGeneration represents the .metadata.generation that the condition was set based upon.
   * For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
   * with respect to the current state of the instance.
   */
  observedGeneration?: Maybe<Scalars['BigInt']['output']>;
  /**
   * reason contains a programmatic identifier indicating the reason for the condition's last transition.
   * Producers of specific condition types may define expected values and meanings for this field,
   * and whether the values are considered a guaranteed API.
   * The value should be a CamelCase string.
   * This field may not be empty.
   */
  reason: Scalars['String']['output'];
  /** status of the condition, one of True, False, Unknown. */
  status: Status3;
  /** type of condition in CamelCase or in foo.example.com/CamelCase. */
  type: Scalars['String']['output'];
};

/** Condition contains details for one aspect of the current state of this API Resource. */
export type ConditionsListItemInput = {
  /**
   * lastTransitionTime is the last time the condition transitioned from one status to another.
   * This should be when the underlying condition changed.  If that is not known, then using the time when the API field changed is acceptable.
   */
  lastTransitionTime: Scalars['String']['input'];
  /**
   * message is a human readable message indicating details about the transition.
   * This may be an empty string.
   */
  message: Scalars['String']['input'];
  /**
   * observedGeneration represents the .metadata.generation that the condition was set based upon.
   * For instance, if .metadata.generation is currently 12, but the .status.conditions[x].observedGeneration is 9, the condition is out of date
   * with respect to the current state of the instance.
   */
  observedGeneration?: InputMaybe<Scalars['BigInt']['input']>;
  /**
   * reason contains a programmatic identifier indicating the reason for the condition's last transition.
   * Producers of specific condition types may define expected values and meanings for this field,
   * and whether the values are considered a guaranteed API.
   * The value should be a CamelCase string.
   * This field may not be empty.
   */
  reason: Scalars['String']['input'];
  /** status of the condition, one of True, False, Unknown. */
  status: Status3;
  /** type of condition in CamelCase or in foo.example.com/CamelCase. */
  type: Scalars['String']['input'];
};

/** Options to customize container startup */
export type ContainerStartupOptions = {
  __typename?: 'ContainerStartupOptions';
  /**
   * Path on which storage (EmptyDir/Storage) will be mounted
   * and into which, if given in SourceArchiveURL, will be extracted the archive
   */
  contentPath?: Maybe<Scalars['String']['output']>;
  /** Whether forcing the container working directory to be the same as the contentPath (or default mydrive path if not specified) */
  enforceWorkdir?: Maybe<Scalars['Boolean']['output']>;
  /** URL from which GET the archive to be extracted into ContentPath */
  sourceArchiveURL?: Maybe<Scalars['String']['output']>;
  /** Arguments to be passed to the application container on startup */
  startupArgs?: Maybe<Array<Maybe<Scalars['String']['output']>>>;
};

/** Options to customize container startup */
export type ContainerStartupOptionsInput = {
  /**
   * Path on which storage (EmptyDir/Storage) will be mounted
   * and into which, if given in SourceArchiveURL, will be extracted the archive
   */
  contentPath?: InputMaybe<Scalars['String']['input']>;
  /** Whether forcing the container working directory to be the same as the contentPath (or default mydrive path if not specified) */
  enforceWorkdir?: InputMaybe<Scalars['Boolean']['input']>;
  /** URL from which GET the archive to be extracted into ContentPath */
  sourceArchiveURL?: InputMaybe<Scalars['String']['input']>;
  /** Arguments to be passed to the application container on startup */
  startupArgs?: InputMaybe<Array<InputMaybe<Scalars['String']['input']>>>;
};

/** The specification of the control plane nodes of the cluster. */
export type ControlPlane = {
  __typename?: 'ControlPlane';
  /** The CPU and memory limits assigned to the kube-apiserver. */
  apiServerResources?: Maybe<ApiServerResources>;
  /** The CPU and memory limits assigned to the kube-controller-manager. */
  controllerManagerResources?: Maybe<ControllerManagerResources>;
  /** The datastore backend used by the control plane (e.g. "etcd", "sqlite"). */
  dataStoreName: Scalars['String']['output'];
  /** The CPU and memory limits assigned to the konnectivity-server. */
  konnectivityResources?: Maybe<KonnectivityResources>;
  /** The number of control plane replicas (use an odd number greater than 1 for HA setups). */
  replicas: Scalars['Int']['output'];
  /** The CPU and memory limits assigned to the kube-scheduler. */
  schedulerResources?: Maybe<SchedulerResources>;
};

/** The specification of the control plane nodes of the cluster. */
export type ControlPlaneInput = {
  /** The CPU and memory limits assigned to the kube-apiserver. */
  apiServerResources?: InputMaybe<ApiServerResourcesInput>;
  /** The CPU and memory limits assigned to the kube-controller-manager. */
  controllerManagerResources?: InputMaybe<ControllerManagerResourcesInput>;
  /** The datastore backend used by the control plane (e.g. "etcd", "sqlite"). */
  dataStoreName: Scalars['String']['input'];
  /** The CPU and memory limits assigned to the konnectivity-server. */
  konnectivityResources?: InputMaybe<KonnectivityResourcesInput>;
  /** The number of control plane replicas (use an odd number greater than 1 for HA setups). */
  replicas: Scalars['Int']['input'];
  /** The CPU and memory limits assigned to the kube-scheduler. */
  schedulerResources?: InputMaybe<SchedulerResourcesInput>;
};

/** The CPU and memory limits assigned to the kube-controller-manager. */
export type ControllerManagerResources = {
  __typename?: 'ControllerManagerResources';
  /** The CPU limit assigned to the component. */
  cpu: Scalars['JSON']['output'];
  /** The memory limit assigned to the component. */
  memory: Scalars['JSON']['output'];
};

/** The CPU and memory limits assigned to the kube-controller-manager. */
export type ControllerManagerResourcesInput = {
  /** The CPU limit assigned to the component. */
  cpu: Scalars['JSON']['input'];
  /** The memory limit assigned to the component. */
  memory: Scalars['JSON']['input'];
};

/** CrownJobSpec defines the desired state of CrownJob. */
export type CrownJobSpec = {
  __typename?: 'CrownJobSpec';
  /**
   * Args are the arguments of the container of the job (e.g., ["python", "train.py"]).
   * If absent, the job keeps the arguments of its container: the startupArgs
   * of the environment, or else the CMD of the image. If set, even empty
   * ([]), the list replaces the arguments of the container, as it is: an
   * empty list sets no arguments, and Kubernetes then uses the CMD of the
   * image. Absent and [] are different. The entrypoint of the image is never
   * changed.
   * It may be set (the empty list included) only if the job section of the
   * Template is editable (this is checked by the operator); the args of the
   * Template are then not used.
   */
  args?: Maybe<Array<Maybe<Scalars['String']['output']>>>;
  /**
   * Instance is the name of the Instance, in the namespace of the CrownJob,
   * whose environment is copied to run the job.
   */
  instance: Scalars['String']['output'];
  /**
   * MaxRunTime is the maximum time this job may run, as a positive number of
   * at most four digits followed by a unit among m, h and d (e.g., 30m, 6h, 2d).
   * It is counted from the start of the pod of the job, so its set-up
   * (mounting the disk, downloading the image) is included.
   * It can only lower the maxRunTime of the Template (this is checked by the
   * operator). If empty, the maxRunTime of the Template applies.
   */
  maxRunTime?: Maybe<Scalars['String']['output']>;
  /**
   * PrettyName is a human-readable name of the job, as free text (e.g.,
   * chosen by the user when starting it).
   */
  prettyName?: Maybe<Scalars['String']['output']>;
};

/** CrownJobSpec defines the desired state of CrownJob. */
export type CrownJobSpecInput = {
  /**
   * Args are the arguments of the container of the job (e.g., ["python", "train.py"]).
   * If absent, the job keeps the arguments of its container: the startupArgs
   * of the environment, or else the CMD of the image. If set, even empty
   * ([]), the list replaces the arguments of the container, as it is: an
   * empty list sets no arguments, and Kubernetes then uses the CMD of the
   * image. Absent and [] are different. The entrypoint of the image is never
   * changed.
   * It may be set (the empty list included) only if the job section of the
   * Template is editable (this is checked by the operator); the args of the
   * Template are then not used.
   */
  args?: InputMaybe<Array<InputMaybe<Scalars['String']['input']>>>;
  /**
   * Instance is the name of the Instance, in the namespace of the CrownJob,
   * whose environment is copied to run the job.
   */
  instance: Scalars['String']['input'];
  /**
   * MaxRunTime is the maximum time this job may run, as a positive number of
   * at most four digits followed by a unit among m, h and d (e.g., 30m, 6h, 2d).
   * It is counted from the start of the pod of the job, so its set-up
   * (mounting the disk, downloading the image) is included.
   * It can only lower the maxRunTime of the Template (this is checked by the
   * operator). If empty, the maxRunTime of the Template applies.
   */
  maxRunTime?: InputMaybe<Scalars['String']['input']>;
  /**
   * PrettyName is a human-readable name of the job, as free text (e.g.,
   * chosen by the user when starting it).
   */
  prettyName?: InputMaybe<Scalars['String']['input']>;
};

/** CrownJobStatus defines the observed state of CrownJob. */
export type CrownJobStatus = {
  __typename?: 'CrownJobStatus';
  /**
   * Deadline is the time at which the job will be stopped if it is still running:
   * the start of its pod plus its maximum run time.
   */
  deadline?: Maybe<Scalars['String']['output']>;
  /** Message is a plain sentence for the user describing the current phase and its reason. */
  message?: Maybe<Scalars['String']['output']>;
  /** Phase is the current phase of the job. */
  phase?: Maybe<CrownJobStatusPhase>;
  /** QueuePosition is the position of the job in the queue of the Workspace while it is waiting. */
  queuePosition?: Maybe<Scalars['Int']['output']>;
  /**
   * Reason is the reason for the current phase, as a single CamelCase word
   * (e.g., InQueue, QuotaReached, ExitCode, TimeLimit, Canceled, CannotStart).
   */
  reason?: Maybe<Scalars['String']['output']>;
  /**
   * RunFolder is the path, on the disk of the Instance, of the folder that
   * holds the logs and outputs of this run (e.g., runs/<name>).
   */
  runFolder?: Maybe<Scalars['String']['output']>;
};

/** CrownJobStatus defines the observed state of CrownJob. */
export type CrownJobStatusInput = {
  /**
   * Deadline is the time at which the job will be stopped if it is still running:
   * the start of its pod plus its maximum run time.
   */
  deadline?: InputMaybe<Scalars['String']['input']>;
  /** Message is a plain sentence for the user describing the current phase and its reason. */
  message?: InputMaybe<Scalars['String']['input']>;
  /** Phase is the current phase of the job. */
  phase?: InputMaybe<CrownJobStatusPhase>;
  /** QueuePosition is the position of the job in the queue of the Workspace while it is waiting. */
  queuePosition?: InputMaybe<Scalars['Int']['input']>;
  /**
   * Reason is the reason for the current phase, as a single CamelCase word
   * (e.g., InQueue, QuotaReached, ExitCode, TimeLimit, Canceled, CannotStart).
   */
  reason?: InputMaybe<Scalars['String']['input']>;
  /**
   * RunFolder is the path, on the disk of the Instance, of the folder that
   * holds the logs and outputs of this run (e.g., runs/<name>).
   */
  runFolder?: InputMaybe<Scalars['String']['input']>;
};

export enum CrownJobStatusPhase {
  Failed = 'Failed',
  Running = 'Running',
  Starting = 'Starting',
  Succeeded = 'Succeeded',
  Waiting = 'Waiting'
}

/** Optional urls for advanced integration features. */
export type CustomizationUrls = {
  __typename?: 'CustomizationUrls';
  /** URL to which POST an archive with the contents found (at instance termination) in Template.ContainerStartupOptions.ContentPath. */
  contentDestination?: Maybe<Scalars['String']['output']>;
  /** URL from which GET the archive to be extracted into Template.ContainerStartupOptions.ContentPath. This field, if set, OVERRIDES Template.ContainerStartupOptions.SourceArchiveURL. */
  contentOrigin?: Maybe<Scalars['String']['output']>;
  /** URL which is periodically checked (with a GET request) to determine automatic instance shutdown. Should return any 2xx status code if the instance has to keep running, any 4xx otherwise. In case of 2xx response, it should output a JSON with a `deadline` field containing a ISO_8601 compliant date/time string of the expected instance termination time. See instautoctrl.StatusCheckResponse for exact definition. */
  statusCheck?: Maybe<Scalars['String']['output']>;
};

/** Optional urls for advanced integration features. */
export type CustomizationUrlsInput = {
  /** URL to which POST an archive with the contents found (at instance termination) in Template.ContainerStartupOptions.ContentPath. */
  contentDestination?: InputMaybe<Scalars['String']['input']>;
  /** URL from which GET the archive to be extracted into Template.ContainerStartupOptions.ContentPath. This field, if set, OVERRIDES Template.ContainerStartupOptions.SourceArchiveURL. */
  contentOrigin?: InputMaybe<Scalars['String']['input']>;
  /** URL which is periodically checked (with a GET request) to determine automatic instance shutdown. Should return any 2xx status code if the instance has to keep running, any 4xx otherwise. In case of 2xx response, it should output a JSON with a `deadline` field containing a ISO_8601 compliant date/time string of the expected instance termination time. See instautoctrl.StatusCheckResponse for exact definition. */
  statusCheck?: InputMaybe<Scalars['String']['input']>;
};

/** DataVolumeRef points to the generated DataVolume. */
export type DataVolumeRef = {
  __typename?: 'DataVolumeRef';
  /** The name of the resource to be referenced. */
  name: Scalars['String']['output'];
  /**
   * The namespace containing the resource to be referenced. It should be left
   * empty in case of cluster-wide resources.
   */
  namespace?: Maybe<Scalars['String']['output']>;
};

/** DataVolumeRef points to the generated DataVolume. */
export type DataVolumeRefInput = {
  /** The name of the resource to be referenced. */
  name: Scalars['String']['input'];
  /**
   * The namespace containing the resource to be referenced. It should be left
   * empty in case of cluster-wide resources.
   */
  namespace?: InputMaybe<Scalars['String']['input']>;
};

export enum DaysListItem {
  Fri = 'Fri',
  Mon = 'Mon',
  Sat = 'Sat',
  Sun = 'Sun',
  Thu = 'Thu',
  Tue = 'Tue',
  Wed = 'Wed'
}

/** Environment defines the characteristics of an environment composing the Template. */
export type EnvironmentListListItem = {
  __typename?: 'EnvironmentListListItem';
  /** The specification of the cluster to be created when instantiating the environment. */
  cluster?: Maybe<Cluster>;
  /** Options to customize container startup */
  containerStartupOptions?: Maybe<ContainerStartupOptions>;
  /** For VNC based containers, hide the noVNC control bar when true */
  disableControls?: Maybe<Scalars['Boolean']['output']>;
  /**
   * The type of environment to be instantiated, among VirtualMachine,
   * Container, CloudVM, LocalVM, Standalone and Cluster.
   */
  environmentType: EnvironmentType;
  /**
   * Whether the environment is characterized by a graphical desktop or not.
   *
   * Deprecated: use guiMode, which takes precedence when set.
   */
  guiEnabled?: Maybe<Scalars['Boolean']['output']>;
  /**
   * How the graphical desktop of the environment is reached: Native (QEMU's VNC server,
   * VM environments only) or Web (the TigerVNC/noVNC stack installed in the image).
   * When unset, guiEnabled decides: true means Web, false means no graphical desktop.
   */
  guiMode?: Maybe<GuiMode>;
  /**
   * The VM or container to be started when instantiating the environment.
   * For Cluster environments, it references the ClusterFlavor to use,
   * in the form <namespace>/<clusterflavor-name>.
   */
  image: Scalars['String']['output'];
  /** The mode associated with the environment (Standard, Exam, Exercise) */
  mode?: Maybe<Mode>;
  /** Whether the instance has to have the user's MyDrive volume */
  mountMyDriveVolume: Scalars['Boolean']['output'];
  /**
   * The name identifying the specific environment.
   * The name must be unique within the Template and must follow the Kubernetes
   * naming conventions, i.e. it must consist of lower case alphanumeric characters,
   * '-' or '.', must start and end with an alphanumeric character.
   */
  name: Scalars['String']['output'];
  /**
   * Whether the environment should be persistent (i.e. preserved when the
   * corresponding instance is terminated) or not.
   */
  persistent?: Maybe<Scalars['Boolean']['output']>;
  /**
   * The amount of computational resources associated with the environment.
   * For Cluster environments, these resources are assigned to each worker node.
   */
  resources: Resources;
  /** Whether the environment needs the URL Rewrite or not. */
  rewriteURL?: Maybe<Scalars['Boolean']['output']>;
  /** The list of information about Shared Volumes that has to be mounted to the instance. */
  sharedVolumeMounts?: Maybe<Array<Maybe<SharedVolumeMountsListItem>>>;
  /** Name of the storage class to be used for the persistent volume (when needed) */
  storageClassName?: Maybe<Scalars['String']['output']>;
};

/** Environment defines the characteristics of an environment composing the Template. */
export type EnvironmentListListItemInput = {
  /** The specification of the cluster to be created when instantiating the environment. */
  cluster?: InputMaybe<ClusterInput>;
  /** Options to customize container startup */
  containerStartupOptions?: InputMaybe<ContainerStartupOptionsInput>;
  /** For VNC based containers, hide the noVNC control bar when true */
  disableControls?: InputMaybe<Scalars['Boolean']['input']>;
  /**
   * The type of environment to be instantiated, among VirtualMachine,
   * Container, CloudVM, LocalVM, Standalone and Cluster.
   */
  environmentType: EnvironmentType;
  /**
   * Whether the environment is characterized by a graphical desktop or not.
   *
   * Deprecated: use guiMode, which takes precedence when set.
   */
  guiEnabled?: InputMaybe<Scalars['Boolean']['input']>;
  /**
   * How the graphical desktop of the environment is reached: Native (QEMU's VNC server,
   * VM environments only) or Web (the TigerVNC/noVNC stack installed in the image).
   * When unset, guiEnabled decides: true means Web, false means no graphical desktop.
   */
  guiMode?: InputMaybe<GuiMode>;
  /**
   * The VM or container to be started when instantiating the environment.
   * For Cluster environments, it references the ClusterFlavor to use,
   * in the form <namespace>/<clusterflavor-name>.
   */
  image: Scalars['String']['input'];
  /** The mode associated with the environment (Standard, Exam, Exercise) */
  mode?: InputMaybe<Mode>;
  /** Whether the instance has to have the user's MyDrive volume */
  mountMyDriveVolume: Scalars['Boolean']['input'];
  /**
   * The name identifying the specific environment.
   * The name must be unique within the Template and must follow the Kubernetes
   * naming conventions, i.e. it must consist of lower case alphanumeric characters,
   * '-' or '.', must start and end with an alphanumeric character.
   */
  name: Scalars['String']['input'];
  /**
   * Whether the environment should be persistent (i.e. preserved when the
   * corresponding instance is terminated) or not.
   */
  persistent?: InputMaybe<Scalars['Boolean']['input']>;
  /**
   * The amount of computational resources associated with the environment.
   * For Cluster environments, these resources are assigned to each worker node.
   */
  resources: ResourcesInput;
  /** Whether the environment needs the URL Rewrite or not. */
  rewriteURL?: InputMaybe<Scalars['Boolean']['input']>;
  /** The list of information about Shared Volumes that has to be mounted to the instance. */
  sharedVolumeMounts?: InputMaybe<Array<InputMaybe<SharedVolumeMountsListItemInput>>>;
  /** Name of the storage class to be used for the persistent volume (when needed) */
  storageClassName?: InputMaybe<Scalars['String']['input']>;
};

export enum EnvironmentType {
  CloudVm = 'CloudVM',
  Cluster = 'Cluster',
  Container = 'Container',
  LocalVm = 'LocalVM',
  Standalone = 'Standalone',
  VirtualMachine = 'VirtualMachine'
}

/** InstanceStatusEnv reflects the status of an instance's environment. */
export type EnvironmentsListItem = {
  __typename?: 'EnvironmentsListItem';
  /** Timestamps of the Instance automation phases (check, termination and submission). */
  automation?: Maybe<Automation>;
  /**
   * Whether the Gateway or any other entity has accepted the exposition of the Instance to the outside world.
   * This is required for the Instance to be exposed to the outside world.
   * If not set, the Instance will not be exposed to the outside world.
   */
  expositionAccepted?: Maybe<Scalars['Boolean']['output']>;
  /**
   * The amount of time the Instance required to become ready for the first time
   * upon creation.
   */
  initialReadyTime?: Maybe<Scalars['String']['output']>;
  /**
   * The internal IP address associated with the remote environment, which can
   * be used to access it through the SSH protocol (leveraging the SSH bastion
   * in case it is not contacted from another CrownLabs Instance).
   */
  ip?: Maybe<Scalars['String']['output']>;
  /**
   * The name identifying the specific environment.
   * It is equivalent to the name of a template's environment.
   */
  name: Scalars['String']['output'];
  /**
   * The current status Instance, with reference to the associated environment
   * (e.g. VM). This conveys which resource is being created, as well as
   * whether the associated VM is being scheduled, is running or ready to
   * accept incoming connections.
   */
  phase?: Maybe<EnvironmentsListItemPhase>;
  /**
   * The websocket endpoint of the graphical desktop served by QEMU's native VNC
   * server. Set only for VM environments with guiMode Native, which are not
   * reachable as a web page through the instance URL.
   */
  vncEndpoint?: Maybe<Scalars['String']['output']>;
};

/** InstanceStatusEnv reflects the status of an instance's environment. */
export type EnvironmentsListItemInput = {
  /** Timestamps of the Instance automation phases (check, termination and submission). */
  automation?: InputMaybe<AutomationInput>;
  /**
   * Whether the Gateway or any other entity has accepted the exposition of the Instance to the outside world.
   * This is required for the Instance to be exposed to the outside world.
   * If not set, the Instance will not be exposed to the outside world.
   */
  expositionAccepted?: InputMaybe<Scalars['Boolean']['input']>;
  /**
   * The amount of time the Instance required to become ready for the first time
   * upon creation.
   */
  initialReadyTime?: InputMaybe<Scalars['String']['input']>;
  /**
   * The internal IP address associated with the remote environment, which can
   * be used to access it through the SSH protocol (leveraging the SSH bastion
   * in case it is not contacted from another CrownLabs Instance).
   */
  ip?: InputMaybe<Scalars['String']['input']>;
  /**
   * The name identifying the specific environment.
   * It is equivalent to the name of a template's environment.
   */
  name: Scalars['String']['input'];
  /**
   * The current status Instance, with reference to the associated environment
   * (e.g. VM). This conveys which resource is being created, as well as
   * whether the associated VM is being scheduled, is running or ready to
   * accept incoming connections.
   */
  phase?: InputMaybe<EnvironmentsListItemPhase>;
  /**
   * The websocket endpoint of the graphical desktop served by QEMU's native VNC
   * server. Set only for VM environments with guiMode Native, which are not
   * reachable as a web page through the instance URL.
   */
  vncEndpoint?: InputMaybe<Scalars['String']['input']>;
};

export enum EnvironmentsListItemPhase {
  CreationLoopBackoff = 'CreationLoopBackoff',
  Failed = 'Failed',
  Importing = 'Importing',
  Off = 'Off',
  Ready = 'Ready',
  ResourceQuotaExceeded = 'ResourceQuotaExceeded',
  Running = 'Running',
  Starting = 'Starting',
  Stopping = 'Stopping',
  Empty = '_EMPTY_'
}

export enum GuiMode {
  Native = 'Native',
  Web = 'Web'
}

/** ImageListSpec is the specification of the desired state of the ImageList. */
export type ImageListSpec = {
  __typename?: 'ImageListSpec';
  /** The list of VM images currently available in CrownLabs. */
  images: Array<Maybe<ImagesListItem>>;
  /** The base name of the project in which the images are stored. */
  projectBaseName?: Maybe<Scalars['String']['output']>;
  /** The host name that can be used to access the registry. */
  registryName: Scalars['String']['output'];
};

/** ImageListSpec is the specification of the desired state of the ImageList. */
export type ImageListSpecInput = {
  /** The list of VM images currently available in CrownLabs. */
  images: Array<InputMaybe<ImagesListItemInput>>;
  /** The base name of the project in which the images are stored. */
  projectBaseName?: InputMaybe<Scalars['String']['input']>;
  /** The host name that can be used to access the registry. */
  registryName: Scalars['String']['input'];
};

/** ImageListItem describes a single VM image. */
export type ImagesListItem = {
  __typename?: 'ImagesListItem';
  /** The name identifying a single image. */
  name: Scalars['String']['output'];
  /** Optional metadata for individual versions. Entries may be missing when the source has no metadata. */
  versionDetails?: Maybe<Array<Maybe<VersionDetailsListItem>>>;
  /** The list of versions the image is available in. */
  versions: Array<Maybe<Scalars['String']['output']>>;
};

/** ImageListItem describes a single VM image. */
export type ImagesListItemInput = {
  /** The name identifying a single image. */
  name: Scalars['String']['input'];
  /** Optional metadata for individual versions. Entries may be missing when the source has no metadata. */
  versionDetails?: InputMaybe<Array<InputMaybe<VersionDetailsListItemInput>>>;
  /** The list of versions the image is available in. */
  versions: Array<InputMaybe<Scalars['String']['input']>>;
};

/** InstanceSnapshotSpec defines the desired state of InstanceSnapshot. */
export type InstanceSnapshotSpec = {
  __typename?: 'InstanceSnapshotSpec';
  /** Description is an optional human-readable description of the snapshot. */
  description?: Maybe<Scalars['String']['output']>;
  /** Environment represents the name of the environment to be snapshotted. */
  environment: Scalars['String']['output'];
  /** ImageName is an optional user-defined name for the snapshot image. */
  imageName?: Maybe<Scalars['String']['output']>;
  /** Instance is the reference to the persistent VM instance to be snapshotted. */
  instanceRef: InstanceSnapshotSpecInstanceRef;
};

/** InstanceSnapshotSpec defines the desired state of InstanceSnapshot. */
export type InstanceSnapshotSpecInput = {
  /** Description is an optional human-readable description of the snapshot. */
  description?: InputMaybe<Scalars['String']['input']>;
  /** Environment represents the name of the environment to be snapshotted. */
  environment: Scalars['String']['input'];
  /** ImageName is an optional user-defined name for the snapshot image. */
  imageName?: InputMaybe<Scalars['String']['input']>;
  /** Instance is the reference to the persistent VM instance to be snapshotted. */
  instanceRef: InstanceSnapshotSpecInstanceRefInput;
};

/** Instance is the reference to the persistent VM instance to be snapshotted. */
export type InstanceSnapshotSpecInstanceRef = {
  __typename?: 'InstanceSnapshotSpecInstanceRef';
  /** The name of the resource to be referenced. */
  name: Scalars['String']['output'];
  /**
   * The namespace containing the resource to be referenced. It should be left
   * empty in case of cluster-wide resources.
   */
  namespace?: Maybe<Scalars['String']['output']>;
};

/** Instance is the reference to the persistent VM instance to be snapshotted. */
export type InstanceSnapshotSpecInstanceRefInput = {
  /** The name of the resource to be referenced. */
  name: Scalars['String']['input'];
  /**
   * The namespace containing the resource to be referenced. It should be left
   * empty in case of cluster-wide resources.
   */
  namespace?: InputMaybe<Scalars['String']['input']>;
};

/** InstanceSnapshotStatus defines the observed state of InstanceSnapshot. */
export type InstanceSnapshotStatus = {
  __typename?: 'InstanceSnapshotStatus';
  /** Artifact contains references to the generated resources. */
  artifact?: Maybe<Artifact>;
  /** Conditions hold the latest available observations of the snapshot state. */
  conditions?: Maybe<Array<Maybe<Conditions2ListItem>>>;
  /** Phase is the current phase of the snapshot. */
  phase: InstanceSnapshotStatusPhase;
};

/** InstanceSnapshotStatus defines the observed state of InstanceSnapshot. */
export type InstanceSnapshotStatusInput = {
  /** Artifact contains references to the generated resources. */
  artifact?: InputMaybe<ArtifactInput>;
  /** Conditions hold the latest available observations of the snapshot state. */
  conditions?: InputMaybe<Array<InputMaybe<Conditions2ListItemInput>>>;
  /** Phase is the current phase of the snapshot. */
  phase: InstanceSnapshotStatusPhase;
};

export enum InstanceSnapshotStatusPhase {
  Completed = 'Completed',
  Failed = 'Failed',
  Pending = 'Pending',
  Processing = 'Processing',
  Empty = '_EMPTY_'
}

/** InstanceSpec is the specification of the desired state of the Instance. */
export type InstanceSpec = {
  __typename?: 'InstanceSpec';
  contentUrls?: Maybe<Scalars['JSON']['output']>;
  /** Optional urls for advanced integration features. */
  customizationUrls?: Maybe<CustomizationUrls>;
  /** Labels that are used for the selection of the node. */
  nodeSelector?: Maybe<Scalars['JSON']['output']>;
  /**
   * Custom name the user can assign and change at any time
   * in order to more easily identify the instance.
   */
  prettyName?: Maybe<Scalars['String']['output']>;
  /**
   * Optional specification of the Instance service exposure.
   * If set, it will be used to expose the Instance services to the outside world.
   * LoadBalancer will be created with the specified ports thanks to MetalLB and annotations.
   */
  publicExposure?: Maybe<InstanceSpecPublicExposure>;
  /**
   * Whether the current instance is running or not.
   * The meaning of this flag is different depending on whether the instance
   * refers to a persistent environment or not. If the first case, it allows to
   * stop the environment (e.g. the underlying VM) without deleting the associated
   * disk. Setting the flag to true will restart the environment, attaching it
   * to the same disk used previously. Differently, if the environment is not
   * persistent, it only tears down the exposition objects, making the instance
   * effectively unreachable from outside the cluster, but allowing the
   * subsequent recreation without data loss.
   */
  running?: Maybe<Scalars['Boolean']['output']>;
  /** Optional urls for advanced integration features. */
  statusCheckUrl?: Maybe<Scalars['String']['output']>;
  /** The reference to the Template to be instantiated. */
  templateCrownlabsPolitoItTemplateRef: TemplateCrownlabsPolitoItTemplateRef;
  /** The reference to the Tenant which owns the Instance object. */
  tenantCrownlabsPolitoItTenantRef: TenantCrownlabsPolitoItTenantRef;
};

/** InstanceSpec is the specification of the desired state of the Instance. */
export type InstanceSpecInput = {
  contentUrls?: InputMaybe<Scalars['JSON']['input']>;
  /** Optional urls for advanced integration features. */
  customizationUrls?: InputMaybe<CustomizationUrlsInput>;
  /** Labels that are used for the selection of the node. */
  nodeSelector?: InputMaybe<Scalars['JSON']['input']>;
  /**
   * Custom name the user can assign and change at any time
   * in order to more easily identify the instance.
   */
  prettyName?: InputMaybe<Scalars['String']['input']>;
  /**
   * Optional specification of the Instance service exposure.
   * If set, it will be used to expose the Instance services to the outside world.
   * LoadBalancer will be created with the specified ports thanks to MetalLB and annotations.
   */
  publicExposure?: InputMaybe<InstanceSpecPublicExposureInput>;
  /**
   * Whether the current instance is running or not.
   * The meaning of this flag is different depending on whether the instance
   * refers to a persistent environment or not. If the first case, it allows to
   * stop the environment (e.g. the underlying VM) without deleting the associated
   * disk. Setting the flag to true will restart the environment, attaching it
   * to the same disk used previously. Differently, if the environment is not
   * persistent, it only tears down the exposition objects, making the instance
   * effectively unreachable from outside the cluster, but allowing the
   * subsequent recreation without data loss.
   */
  running?: InputMaybe<Scalars['Boolean']['input']>;
  /** Optional urls for advanced integration features. */
  statusCheckUrl?: InputMaybe<Scalars['String']['input']>;
  /** The reference to the Template to be instantiated. */
  templateCrownlabsPolitoItTemplateRef: TemplateCrownlabsPolitoItTemplateRefInput;
  /** The reference to the Tenant which owns the Instance object. */
  tenantCrownlabsPolitoItTenantRef: TenantCrownlabsPolitoItTenantRefInput;
};

/**
 * Optional specification of the Instance service exposure.
 * If set, it will be used to expose the Instance services to the outside world.
 * LoadBalancer will be created with the specified ports thanks to MetalLB and annotations.
 */
export type InstanceSpecPublicExposure = {
  __typename?: 'InstanceSpecPublicExposure';
  /**
   * The list of ports to expose.
   * If 'Port' is set to 0, a random port from the ephemeral range will be assigned.
   * If no ports are specified, the service will not be exposed with a LoadBalancer
   */
  ports: Array<Maybe<PortsListItem>>;
};

/**
 * Optional specification of the Instance service exposure.
 * If set, it will be used to expose the Instance services to the outside world.
 * LoadBalancer will be created with the specified ports thanks to MetalLB and annotations.
 */
export type InstanceSpecPublicExposureInput = {
  /**
   * The list of ports to expose.
   * If 'Port' is set to 0, a random port from the ephemeral range will be assigned.
   * If no ports are specified, the service will not be exposed with a LoadBalancer
   */
  ports: Array<InputMaybe<PortsListItemInput>>;
};

/** InstanceStatus reflects the most recently observed status of the Instance. */
export type InstanceStatus = {
  __typename?: 'InstanceStatus';
  /** Timestamps of the Instance automation phases (check, termination and submission). */
  automation?: Maybe<Automation>;
  /** Environments contains the status of the instance's environments. */
  environments?: Maybe<Array<Maybe<EnvironmentsListItem>>>;
  /**
   * The amount of time the Instance required to become ready for the first time
   * upon creation.
   */
  initialReadyTime?: Maybe<Scalars['String']['output']>;
  /**
   * The internal IP address associated with the remote environment, which can
   * be used to access it through the SSH protocol (leveraging the SSH bastion
   * in case it is not contacted from another CrownLabs Instance).
   */
  ip?: Maybe<Scalars['String']['output']>;
  /** URL where the MyDrive is deployed */
  myDriveUrl?: Maybe<Scalars['String']['output']>;
  /** The node on which the Instance is running. */
  nodeName?: Maybe<Scalars['String']['output']>;
  /** The actual nodeSelector assigned to the Instance. */
  nodeSelector?: Maybe<Scalars['JSON']['output']>;
  /** The current phase of the Instance based on all environments. */
  phase?: Maybe<InstanceStatusPhase>;
  /** The status of the Instance service exposure, if any. */
  publicExposure?: Maybe<InstanceStatusPublicExposure>;
  /**
   * The URL that consitutes the root for the urls of each environment within the instance.
   * It is possible to access the remote desktop of the instance
   * (in case of graphical environments served as web pages: environments with
   * guiMode Native expose their desktop through vncEndpoint instead).
   */
  url?: Maybe<Scalars['String']['output']>;
};

/** InstanceStatus reflects the most recently observed status of the Instance. */
export type InstanceStatusInput = {
  /** Timestamps of the Instance automation phases (check, termination and submission). */
  automation?: InputMaybe<AutomationInput>;
  /** Environments contains the status of the instance's environments. */
  environments?: InputMaybe<Array<InputMaybe<EnvironmentsListItemInput>>>;
  /**
   * The amount of time the Instance required to become ready for the first time
   * upon creation.
   */
  initialReadyTime?: InputMaybe<Scalars['String']['input']>;
  /**
   * The internal IP address associated with the remote environment, which can
   * be used to access it through the SSH protocol (leveraging the SSH bastion
   * in case it is not contacted from another CrownLabs Instance).
   */
  ip?: InputMaybe<Scalars['String']['input']>;
  /** URL where the MyDrive is deployed */
  myDriveUrl?: InputMaybe<Scalars['String']['input']>;
  /** The node on which the Instance is running. */
  nodeName?: InputMaybe<Scalars['String']['input']>;
  /** The actual nodeSelector assigned to the Instance. */
  nodeSelector?: InputMaybe<Scalars['JSON']['input']>;
  /** The current phase of the Instance based on all environments. */
  phase?: InputMaybe<InstanceStatusPhase>;
  /** The status of the Instance service exposure, if any. */
  publicExposure?: InputMaybe<InstanceStatusPublicExposureInput>;
  /**
   * The URL that consitutes the root for the urls of each environment within the instance.
   * It is possible to access the remote desktop of the instance
   * (in case of graphical environments served as web pages: environments with
   * guiMode Native expose their desktop through vncEndpoint instead).
   */
  url?: InputMaybe<Scalars['String']['input']>;
};

export enum InstanceStatusPhase {
  CreationLoopBackoff = 'CreationLoopBackoff',
  Failed = 'Failed',
  Importing = 'Importing',
  Off = 'Off',
  Ready = 'Ready',
  ResourceQuotaExceeded = 'ResourceQuotaExceeded',
  Running = 'Running',
  Starting = 'Starting',
  Stopping = 'Stopping',
  Empty = '_EMPTY_'
}

/** The status of the Instance service exposure, if any. */
export type InstanceStatusPublicExposure = {
  __typename?: 'InstanceStatusPublicExposure';
  /** The external IP address assigned to the LoadBalancer service. */
  externalIP?: Maybe<Scalars['String']['output']>;
  /** Message provides more details about the status, especially in case of an error. */
  message?: Maybe<Scalars['String']['output']>;
  /** The current phase of the public exposure. */
  phase?: Maybe<InstanceStatusPublicExposurePhase>;
  /** The list of port mappings with the actually assigned public ports in 'Port' field. */
  ports?: Maybe<Array<Maybe<Ports2ListItem>>>;
};

/** The status of the Instance service exposure, if any. */
export type InstanceStatusPublicExposureInput = {
  /** The external IP address assigned to the LoadBalancer service. */
  externalIP?: InputMaybe<Scalars['String']['input']>;
  /** Message provides more details about the status, especially in case of an error. */
  message?: InputMaybe<Scalars['String']['input']>;
  /** The current phase of the public exposure. */
  phase?: InputMaybe<InstanceStatusPublicExposurePhase>;
  /** The list of port mappings with the actually assigned public ports in 'Port' field. */
  ports?: InputMaybe<Array<InputMaybe<Ports2ListItemInput>>>;
};

export enum InstanceStatusPublicExposurePhase {
  Error = 'Error',
  Provisioning = 'Provisioning',
  Ready = 'Ready',
  Empty = '_EMPTY_'
}

/** DeleteOptions may be provided when deleting an API object. */
export type IoK8sApimachineryPkgApisMetaV1DeleteOptionsInput = {
  /** APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources */
  apiVersion?: InputMaybe<Scalars['String']['input']>;
  /** When present, indicates that modifications should not be persisted. An invalid or unrecognized dryRun directive will result in an error response and no further processing of the request. Valid values are: - All: all dry run stages will be processed */
  dryRun?: InputMaybe<Array<InputMaybe<Scalars['String']['input']>>>;
  /** The duration in seconds before the object should be deleted. Value must be non-negative integer. The value zero indicates delete immediately. If this value is nil, the default grace period for the specified type will be used. Defaults to a per object value if not specified. zero means delete immediately. */
  gracePeriodSeconds?: InputMaybe<Scalars['BigInt']['input']>;
  /** if set to true, it will trigger an unsafe deletion of the resource in case the normal deletion flow fails with a corrupt object error. A resource is considered corrupt if it can not be retrieved from the underlying storage successfully because of a) its data can not be transformed e.g. decryption failure, or b) it fails to decode into an object. NOTE: unsafe deletion ignores finalizer constraints, skips precondition checks, and removes the object from the storage. WARNING: This may potentially break the cluster if the workload associated with the resource being unsafe-deleted relies on normal deletion flow. Use only if you REALLY know what you are doing. The default value is false, and the user must opt in to enable it */
  ignoreStoreReadErrorWithClusterBreakingPotential?: InputMaybe<Scalars['Boolean']['input']>;
  /** Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds */
  kind?: InputMaybe<Scalars['String']['input']>;
  /** Deprecated: please use the PropagationPolicy, this field will be deprecated in 1.7. Should the dependent objects be orphaned. If true/false, the "orphan" finalizer will be added to/removed from the object's finalizers list. Either this field or PropagationPolicy may be set, but not both. */
  orphanDependents?: InputMaybe<Scalars['Boolean']['input']>;
  /** Preconditions must be fulfilled before an operation (update, delete, etc.) is carried out. */
  preconditions?: InputMaybe<IoK8sApimachineryPkgApisMetaV1PreconditionsInput>;
  /** Whether and how garbage collection will be performed. Either this field or OrphanDependents may be set, but not both. The default policy is decided by the existing finalizer set in the metadata.finalizers and the resource-specific default policy. Acceptable values are: 'Orphan' - orphan the dependents; 'Background' - allow the garbage collector to delete the dependents in the background; 'Foreground' - a cascading policy that deletes all dependents in the foreground. */
  propagationPolicy?: InputMaybe<Scalars['String']['input']>;
};

/** ListMeta describes metadata that synthetic resources must have, including lists and various status objects. A resource may have only one of {ObjectMeta, ListMeta}. */
export type IoK8sApimachineryPkgApisMetaV1ListMeta = {
  __typename?: 'IoK8sApimachineryPkgApisMetaV1ListMeta';
  /** continue may be set if the user set a limit on the number of items returned, and indicates that the server has more data available. The value is opaque and may be used to issue another request to the endpoint that served this list to retrieve the next set of available objects. Continuing a consistent list may not be possible if the server configuration has changed or more than a few minutes have passed. The resourceVersion field returned when using this continue value will be identical to the value in the first response, unless you have received this token from an error message. */
  continue?: Maybe<Scalars['String']['output']>;
  /** remainingItemCount is the number of subsequent items in the list which are not included in this list response. If the list request contained label or field selectors, then the number of remaining items is unknown and the field will be left unset and omitted during serialization. If the list is complete (either because it is not chunking or because this is the last chunk), then there are no more remaining items and this field will be left unset and omitted during serialization. Servers older than v1.15 do not set this field. The intended use of the remainingItemCount is *estimating* the size of a collection. Clients should not rely on the remainingItemCount to be set or to be exact. */
  remainingItemCount?: Maybe<Scalars['BigInt']['output']>;
  /** String that identifies the server's internal version of this object that can be used by clients to determine when objects have changed. Value must be treated as opaque by clients and passed unmodified back to the server. Populated by the system. Read-only. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#concurrency-control-and-consistency */
  resourceVersion?: Maybe<Scalars['String']['output']>;
  /** Deprecated: selfLink is a legacy read-only field that is no longer populated by the system. */
  selfLink?: Maybe<Scalars['String']['output']>;
};

/** ManagedFieldsEntry is a workflow-id, a FieldSet and the group version of the resource that the fieldset applies to. */
export type IoK8sApimachineryPkgApisMetaV1ManagedFieldsEntry = {
  __typename?: 'IoK8sApimachineryPkgApisMetaV1ManagedFieldsEntry';
  /** APIVersion defines the version of this resource that this field set applies to. The format is "group/version" just like the top-level APIVersion field. It is necessary to track the version of a field set because it cannot be automatically converted. */
  apiVersion?: Maybe<Scalars['String']['output']>;
  /** FieldsType is the discriminator for the different fields format and version. There is currently only one possible value: "FieldsV1" */
  fieldsType?: Maybe<Scalars['String']['output']>;
  /**
   * FieldsV1 stores a set of fields in a data structure like a Trie, in JSON format.
   *
   * Each key is either a '.' representing the field itself, and will always map to an empty set, or a string representing a sub-field or item. The string will follow one of these four formats: 'f:<name>', where <name> is the name of a field in a struct, or key in a map 'v:<value>', where <value> is the exact json formatted value of a list item 'i:<index>', where <index> is position of a item in a list 'k:<keys>', where <keys> is a map of  a list item's key fields to their unique values If a key maps to an empty Fields value, the field that key represents is part of the set.
   *
   * The exact format is defined in sigs.k8s.io/structured-merge-diff
   */
  fieldsV1?: Maybe<Scalars['JSON']['output']>;
  /** Manager is an identifier of the workflow managing these fields. */
  manager?: Maybe<Scalars['String']['output']>;
  /** Operation is the type of operation which lead to this ManagedFieldsEntry being created. The only valid values for this field are 'Apply' and 'Update'. */
  operation?: Maybe<Scalars['String']['output']>;
  /** Subresource is the name of the subresource used to update that object, or empty string if the object was updated through the main resource. The value of this field is used to distinguish between managers, even if they share the same name. For example, a status update will be distinct from a regular update using the same manager name. Note that the APIVersion field is not related to the Subresource field and it always corresponds to the version of the main resource. */
  subresource?: Maybe<Scalars['String']['output']>;
  /** Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers. */
  time?: Maybe<Scalars['String']['output']>;
};

/** ManagedFieldsEntry is a workflow-id, a FieldSet and the group version of the resource that the fieldset applies to. */
export type IoK8sApimachineryPkgApisMetaV1ManagedFieldsEntryInput = {
  /** APIVersion defines the version of this resource that this field set applies to. The format is "group/version" just like the top-level APIVersion field. It is necessary to track the version of a field set because it cannot be automatically converted. */
  apiVersion?: InputMaybe<Scalars['String']['input']>;
  /** FieldsType is the discriminator for the different fields format and version. There is currently only one possible value: "FieldsV1" */
  fieldsType?: InputMaybe<Scalars['String']['input']>;
  /**
   * FieldsV1 stores a set of fields in a data structure like a Trie, in JSON format.
   *
   * Each key is either a '.' representing the field itself, and will always map to an empty set, or a string representing a sub-field or item. The string will follow one of these four formats: 'f:<name>', where <name> is the name of a field in a struct, or key in a map 'v:<value>', where <value> is the exact json formatted value of a list item 'i:<index>', where <index> is position of a item in a list 'k:<keys>', where <keys> is a map of  a list item's key fields to their unique values If a key maps to an empty Fields value, the field that key represents is part of the set.
   *
   * The exact format is defined in sigs.k8s.io/structured-merge-diff
   */
  fieldsV1?: InputMaybe<Scalars['JSON']['input']>;
  /** Manager is an identifier of the workflow managing these fields. */
  manager?: InputMaybe<Scalars['String']['input']>;
  /** Operation is the type of operation which lead to this ManagedFieldsEntry being created. The only valid values for this field are 'Apply' and 'Update'. */
  operation?: InputMaybe<Scalars['String']['input']>;
  /** Subresource is the name of the subresource used to update that object, or empty string if the object was updated through the main resource. The value of this field is used to distinguish between managers, even if they share the same name. For example, a status update will be distinct from a regular update using the same manager name. Note that the APIVersion field is not related to the Subresource field and it always corresponds to the version of the main resource. */
  subresource?: InputMaybe<Scalars['String']['input']>;
  /** Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers. */
  time?: InputMaybe<Scalars['String']['input']>;
};

/** ObjectMeta is metadata that all persisted resources must have, which includes all objects users must create. */
export type IoK8sApimachineryPkgApisMetaV1ObjectMeta = {
  __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta';
  /** Annotations is an unstructured key value map stored with a resource that may be set by external tools to store and retrieve arbitrary metadata. They are not queryable and should be preserved when modifying objects. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/annotations */
  annotations?: Maybe<Scalars['JSON']['output']>;
  /** Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers. */
  creationTimestamp?: Maybe<Scalars['String']['output']>;
  /** Number of seconds allowed for this object to gracefully terminate before it will be removed from the system. Only set when deletionTimestamp is also set. May only be shortened. Read-only. */
  deletionGracePeriodSeconds?: Maybe<Scalars['BigInt']['output']>;
  /** Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers. */
  deletionTimestamp?: Maybe<Scalars['String']['output']>;
  /** Must be empty before the object is deleted from the registry. Each entry is an identifier for the responsible component that will remove the entry from the list. If the deletionTimestamp of the object is non-nil, entries in this list can only be removed. Finalizers may be processed and removed in any order.  Order is NOT enforced because it introduces significant risk of stuck finalizers. finalizers is a shared field, any actor with permission can reorder it. If the finalizer list is processed in order, then this can lead to a situation in which the component responsible for the first finalizer in the list is waiting for a signal (field value, external system, or other) produced by a component responsible for a finalizer later in the list, resulting in a deadlock. Without enforced ordering finalizers are free to order amongst themselves and are not vulnerable to ordering changes in the list. */
  finalizers?: Maybe<Array<Maybe<Scalars['String']['output']>>>;
  /**
   * GenerateName is an optional prefix, used by the server, to generate a unique name ONLY IF the Name field has not been provided. If this field is used, the name returned to the client will be different than the name passed. This value will also be combined with a unique suffix. The provided value has the same validation rules as the Name field, and may be truncated by the length of the suffix required to make the value unique on the server.
   *
   * If this field is specified and the generated name exists, the server will return a 409.
   *
   * Applied only if Name is not specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#idempotency
   */
  generateName?: Maybe<Scalars['String']['output']>;
  /** A sequence number representing a specific generation of the desired state. Populated by the system. Read-only. */
  generation?: Maybe<Scalars['BigInt']['output']>;
  /** Map of string keys and values that can be used to organize and categorize (scope and select) objects. May match selectors of replication controllers and services. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/labels */
  labels?: Maybe<Scalars['JSON']['output']>;
  /** ManagedFields maps workflow-id and version to the set of fields that are managed by that workflow. This is mostly for internal housekeeping, and users typically shouldn't need to set or understand this field. A workflow can be the user's name, a controller's name, or the name of a specific apply path like "ci-cd". The set of fields is always in the version that the workflow used when modifying the object. */
  managedFields?: Maybe<Array<Maybe<IoK8sApimachineryPkgApisMetaV1ManagedFieldsEntry>>>;
  /** Name must be unique within a namespace. Is required when creating resources, although some resources may allow a client to request the generation of an appropriate name automatically. Name is primarily intended for creation idempotence and configuration definition. Cannot be updated. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names#names */
  name?: Maybe<Scalars['String']['output']>;
  /**
   * Namespace defines the space within which each name must be unique. An empty namespace is equivalent to the "default" namespace, but "default" is the canonical representation. Not all objects are required to be scoped to a namespace - the value of this field for those objects will be empty.
   *
   * Must be a DNS_LABEL. Cannot be updated. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/namespaces
   */
  namespace?: Maybe<Scalars['String']['output']>;
  /** List of objects depended by this object. If ALL objects in the list have been deleted, this object will be garbage collected. If this object is managed by a controller, then an entry in this list will point to this controller, with the controller field set to true. There cannot be more than one managing controller. */
  ownerReferences?: Maybe<Array<Maybe<IoK8sApimachineryPkgApisMetaV1OwnerReference>>>;
  /**
   * An opaque value that represents the internal version of this object that can be used by clients to determine when objects have changed. May be used for optimistic concurrency, change detection, and the watch operation on a resource or set of resources. Clients must treat these values as opaque and passed unmodified back to the server. They may only be valid for a particular resource or set of resources.
   *
   * Populated by the system. Read-only. Value must be treated as opaque by clients and . More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#concurrency-control-and-consistency
   */
  resourceVersion?: Maybe<Scalars['String']['output']>;
  /** Deprecated: selfLink is a legacy read-only field that is no longer populated by the system. */
  selfLink?: Maybe<Scalars['String']['output']>;
  /**
   * UID is the unique in time and space value for this object. It is typically generated by the server on successful creation of a resource and is not allowed to change on PUT operations.
   *
   * Populated by the system. Read-only. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names#uids
   */
  uid?: Maybe<Scalars['String']['output']>;
};

/** ObjectMeta is metadata that all persisted resources must have, which includes all objects users must create. */
export type IoK8sApimachineryPkgApisMetaV1ObjectMetaInput = {
  /** Annotations is an unstructured key value map stored with a resource that may be set by external tools to store and retrieve arbitrary metadata. They are not queryable and should be preserved when modifying objects. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/annotations */
  annotations?: InputMaybe<Scalars['JSON']['input']>;
  /** Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers. */
  creationTimestamp?: InputMaybe<Scalars['String']['input']>;
  /** Number of seconds allowed for this object to gracefully terminate before it will be removed from the system. Only set when deletionTimestamp is also set. May only be shortened. Read-only. */
  deletionGracePeriodSeconds?: InputMaybe<Scalars['BigInt']['input']>;
  /** Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers. */
  deletionTimestamp?: InputMaybe<Scalars['String']['input']>;
  /** Must be empty before the object is deleted from the registry. Each entry is an identifier for the responsible component that will remove the entry from the list. If the deletionTimestamp of the object is non-nil, entries in this list can only be removed. Finalizers may be processed and removed in any order.  Order is NOT enforced because it introduces significant risk of stuck finalizers. finalizers is a shared field, any actor with permission can reorder it. If the finalizer list is processed in order, then this can lead to a situation in which the component responsible for the first finalizer in the list is waiting for a signal (field value, external system, or other) produced by a component responsible for a finalizer later in the list, resulting in a deadlock. Without enforced ordering finalizers are free to order amongst themselves and are not vulnerable to ordering changes in the list. */
  finalizers?: InputMaybe<Array<InputMaybe<Scalars['String']['input']>>>;
  /**
   * GenerateName is an optional prefix, used by the server, to generate a unique name ONLY IF the Name field has not been provided. If this field is used, the name returned to the client will be different than the name passed. This value will also be combined with a unique suffix. The provided value has the same validation rules as the Name field, and may be truncated by the length of the suffix required to make the value unique on the server.
   *
   * If this field is specified and the generated name exists, the server will return a 409.
   *
   * Applied only if Name is not specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#idempotency
   */
  generateName?: InputMaybe<Scalars['String']['input']>;
  /** A sequence number representing a specific generation of the desired state. Populated by the system. Read-only. */
  generation?: InputMaybe<Scalars['BigInt']['input']>;
  /** Map of string keys and values that can be used to organize and categorize (scope and select) objects. May match selectors of replication controllers and services. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/labels */
  labels?: InputMaybe<Scalars['JSON']['input']>;
  /** ManagedFields maps workflow-id and version to the set of fields that are managed by that workflow. This is mostly for internal housekeeping, and users typically shouldn't need to set or understand this field. A workflow can be the user's name, a controller's name, or the name of a specific apply path like "ci-cd". The set of fields is always in the version that the workflow used when modifying the object. */
  managedFields?: InputMaybe<Array<InputMaybe<IoK8sApimachineryPkgApisMetaV1ManagedFieldsEntryInput>>>;
  /** Name must be unique within a namespace. Is required when creating resources, although some resources may allow a client to request the generation of an appropriate name automatically. Name is primarily intended for creation idempotence and configuration definition. Cannot be updated. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names#names */
  name?: InputMaybe<Scalars['String']['input']>;
  /**
   * Namespace defines the space within which each name must be unique. An empty namespace is equivalent to the "default" namespace, but "default" is the canonical representation. Not all objects are required to be scoped to a namespace - the value of this field for those objects will be empty.
   *
   * Must be a DNS_LABEL. Cannot be updated. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/namespaces
   */
  namespace?: InputMaybe<Scalars['String']['input']>;
  /** List of objects depended by this object. If ALL objects in the list have been deleted, this object will be garbage collected. If this object is managed by a controller, then an entry in this list will point to this controller, with the controller field set to true. There cannot be more than one managing controller. */
  ownerReferences?: InputMaybe<Array<InputMaybe<IoK8sApimachineryPkgApisMetaV1OwnerReferenceInput>>>;
  /**
   * An opaque value that represents the internal version of this object that can be used by clients to determine when objects have changed. May be used for optimistic concurrency, change detection, and the watch operation on a resource or set of resources. Clients must treat these values as opaque and passed unmodified back to the server. They may only be valid for a particular resource or set of resources.
   *
   * Populated by the system. Read-only. Value must be treated as opaque by clients and . More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#concurrency-control-and-consistency
   */
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
  /** Deprecated: selfLink is a legacy read-only field that is no longer populated by the system. */
  selfLink?: InputMaybe<Scalars['String']['input']>;
  /**
   * UID is the unique in time and space value for this object. It is typically generated by the server on successful creation of a resource and is not allowed to change on PUT operations.
   *
   * Populated by the system. Read-only. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names#uids
   */
  uid?: InputMaybe<Scalars['String']['input']>;
};

/** OwnerReference contains enough information to let you identify an owning object. An owning object must be in the same namespace as the dependent, or be cluster-scoped, so there is no namespace field. */
export type IoK8sApimachineryPkgApisMetaV1OwnerReference = {
  __typename?: 'IoK8sApimachineryPkgApisMetaV1OwnerReference';
  /** API version of the referent. */
  apiVersion: Scalars['String']['output'];
  /** If true, AND if the owner has the "foregroundDeletion" finalizer, then the owner cannot be deleted from the key-value store until this reference is removed. See https://kubernetes.io/docs/concepts/architecture/garbage-collection/#foreground-deletion for how the garbage collector interacts with this field and enforces the foreground deletion. Defaults to false. To set this field, a user needs "delete" permission of the owner, otherwise 422 (Unprocessable Entity) will be returned. */
  blockOwnerDeletion?: Maybe<Scalars['Boolean']['output']>;
  /** If true, this reference points to the managing controller. */
  controller?: Maybe<Scalars['Boolean']['output']>;
  /** Kind of the referent. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds */
  kind: Scalars['String']['output'];
  /** Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names#names */
  name: Scalars['String']['output'];
  /** UID of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names#uids */
  uid: Scalars['String']['output'];
};

/** OwnerReference contains enough information to let you identify an owning object. An owning object must be in the same namespace as the dependent, or be cluster-scoped, so there is no namespace field. */
export type IoK8sApimachineryPkgApisMetaV1OwnerReferenceInput = {
  /** API version of the referent. */
  apiVersion: Scalars['String']['input'];
  /** If true, AND if the owner has the "foregroundDeletion" finalizer, then the owner cannot be deleted from the key-value store until this reference is removed. See https://kubernetes.io/docs/concepts/architecture/garbage-collection/#foreground-deletion for how the garbage collector interacts with this field and enforces the foreground deletion. Defaults to false. To set this field, a user needs "delete" permission of the owner, otherwise 422 (Unprocessable Entity) will be returned. */
  blockOwnerDeletion?: InputMaybe<Scalars['Boolean']['input']>;
  /** If true, this reference points to the managing controller. */
  controller?: InputMaybe<Scalars['Boolean']['input']>;
  /** Kind of the referent. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds */
  kind: Scalars['String']['input'];
  /** Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names#names */
  name: Scalars['String']['input'];
  /** UID of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names#uids */
  uid: Scalars['String']['input'];
};

/** Preconditions must be fulfilled before an operation (update, delete, etc.) is carried out. */
export type IoK8sApimachineryPkgApisMetaV1PreconditionsInput = {
  /** Specifies the target ResourceVersion */
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
  /** Specifies the target UID. */
  uid?: InputMaybe<Scalars['String']['input']>;
};

/** Status is a return value for calls that don't return other objects. */
export type IoK8sApimachineryPkgApisMetaV1Status = {
  __typename?: 'IoK8sApimachineryPkgApisMetaV1Status';
  /** APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources */
  apiVersion?: Maybe<Scalars['String']['output']>;
  /** Suggested HTTP return code for this status, 0 if not set. */
  code?: Maybe<Scalars['Int']['output']>;
  /** StatusDetails is a set of additional properties that MAY be set by the server to provide additional information about a response. The Reason field of a Status object defines what attributes will be set. Clients must ignore fields that do not match the defined type of each attribute, and should assume that any attribute may be empty, invalid, or under defined. */
  details?: Maybe<IoK8sApimachineryPkgApisMetaV1StatusDetails>;
  /** Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds */
  kind?: Maybe<Scalars['String']['output']>;
  /** A human-readable description of the status of this operation. */
  message?: Maybe<Scalars['String']['output']>;
  /** ListMeta describes metadata that synthetic resources must have, including lists and various status objects. A resource may have only one of {ObjectMeta, ListMeta}. */
  metadata?: Maybe<IoK8sApimachineryPkgApisMetaV1ListMeta>;
  /** A machine-readable description of why this operation is in the "Failure" status. If this value is empty there is no information available. A Reason clarifies an HTTP status code but does not override it. */
  reason?: Maybe<Scalars['String']['output']>;
  /** Status of the operation. One of: "Success" or "Failure". More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#spec-and-status */
  status?: Maybe<Scalars['String']['output']>;
};

/** StatusCause provides more information about an api.Status failure, including cases when multiple errors are encountered. */
export type IoK8sApimachineryPkgApisMetaV1StatusCause = {
  __typename?: 'IoK8sApimachineryPkgApisMetaV1StatusCause';
  /**
   * The field of the resource that has caused this error, as named by its JSON serialization. May include dot and postfix notation for nested attributes. Arrays are zero-indexed.  Fields may appear more than once in an array of causes due to fields having multiple errors. Optional.
   *
   * Examples:
   *   "name" - the field "name" on the current resource
   *   "items[0].name" - the field "name" on the first array entry in "items"
   */
  field?: Maybe<Scalars['String']['output']>;
  /** A human-readable description of the cause of the error.  This field may be presented as-is to a reader. */
  message?: Maybe<Scalars['String']['output']>;
  /** A machine-readable description of the cause of the error. If this value is empty there is no information available. */
  reason?: Maybe<Scalars['String']['output']>;
};

/** StatusDetails is a set of additional properties that MAY be set by the server to provide additional information about a response. The Reason field of a Status object defines what attributes will be set. Clients must ignore fields that do not match the defined type of each attribute, and should assume that any attribute may be empty, invalid, or under defined. */
export type IoK8sApimachineryPkgApisMetaV1StatusDetails = {
  __typename?: 'IoK8sApimachineryPkgApisMetaV1StatusDetails';
  /** The Causes array includes more details associated with the StatusReason failure. Not all StatusReasons may provide detailed causes. */
  causes?: Maybe<Array<Maybe<IoK8sApimachineryPkgApisMetaV1StatusCause>>>;
  /** The group attribute of the resource associated with the status StatusReason. */
  group?: Maybe<Scalars['String']['output']>;
  /** The kind attribute of the resource associated with the status StatusReason. On some operations may differ from the requested resource Kind. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds */
  kind?: Maybe<Scalars['String']['output']>;
  /** The name attribute of the resource associated with the status StatusReason (when there is a single name which can be described). */
  name?: Maybe<Scalars['String']['output']>;
  /** If specified, the time in seconds before the operation should be retried. Some errors may indicate the client must take an alternate action - for those errors this field may indicate how long to wait before taking the alternate action. */
  retryAfterSeconds?: Maybe<Scalars['Int']['output']>;
  /** UID of the resource. (when there is a single resource which can be described). More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names#uids */
  uid?: Maybe<Scalars['String']['output']>;
};

/** ImageList describes the available VM images in the CrownLabs registry. */
export type ItPolitoCrownlabsV1alpha1ImageList = {
  __typename?: 'ItPolitoCrownlabsV1alpha1ImageList';
  /** APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources */
  apiVersion?: Maybe<Scalars['String']['output']>;
  /** Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds */
  kind?: Maybe<Scalars['String']['output']>;
  /** ObjectMeta is metadata that all persisted resources must have, which includes all objects users must create. */
  metadata?: Maybe<IoK8sApimachineryPkgApisMetaV1ObjectMeta>;
  /** ImageListSpec is the specification of the desired state of the ImageList. */
  spec?: Maybe<ImageListSpec>;
  /** ImageListStatus reflects the most recently observed status of the ImageList. */
  status?: Maybe<Scalars['JSON']['output']>;
};

/** ImageList describes the available VM images in the CrownLabs registry. */
export type ItPolitoCrownlabsV1alpha1ImageListInput = {
  /** APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources */
  apiVersion?: InputMaybe<Scalars['String']['input']>;
  /** Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds */
  kind?: InputMaybe<Scalars['String']['input']>;
  /** ObjectMeta is metadata that all persisted resources must have, which includes all objects users must create. */
  metadata?: InputMaybe<IoK8sApimachineryPkgApisMetaV1ObjectMetaInput>;
  /** ImageListSpec is the specification of the desired state of the ImageList. */
  spec?: InputMaybe<ImageListSpecInput>;
  /** ImageListStatus reflects the most recently observed status of the ImageList. */
  status?: InputMaybe<Scalars['JSON']['input']>;
};

/** ImageListList is a list of ImageList */
export type ItPolitoCrownlabsV1alpha1ImageListList = {
  __typename?: 'ItPolitoCrownlabsV1alpha1ImageListList';
  /** APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources */
  apiVersion?: Maybe<Scalars['String']['output']>;
  /** List of imagelists. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md */
  items: Array<Maybe<ItPolitoCrownlabsV1alpha1ImageList>>;
  /** Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds */
  kind?: Maybe<Scalars['String']['output']>;
  /** ListMeta describes metadata that synthetic resources must have, including lists and various status objects. A resource may have only one of {ObjectMeta, ListMeta}. */
  metadata?: Maybe<IoK8sApimachineryPkgApisMetaV1ListMeta>;
};

export type ItPolitoCrownlabsV1alpha1ImageListUpdate = {
  __typename?: 'ItPolitoCrownlabsV1alpha1ImageListUpdate';
  payload?: Maybe<ItPolitoCrownlabsV1alpha1ImageList>;
  updateType?: Maybe<UpdateType>;
};

/** Workspace describes a workspace in CrownLabs. */
export type ItPolitoCrownlabsV1alpha1Workspace = {
  __typename?: 'ItPolitoCrownlabsV1alpha1Workspace';
  /** APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources */
  apiVersion?: Maybe<Scalars['String']['output']>;
  /** Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds */
  kind?: Maybe<Scalars['String']['output']>;
  /** ObjectMeta is metadata that all persisted resources must have, which includes all objects users must create. */
  metadata?: Maybe<IoK8sApimachineryPkgApisMetaV1ObjectMeta>;
  /** WorkspaceSpec is the specification of the desired state of the Workspace. */
  spec?: Maybe<WorkspaceSpec>;
  /** WorkspaceStatus reflects the most recently observed status of the Workspace. */
  status?: Maybe<WorkspaceStatus>;
};

/** Workspace describes a workspace in CrownLabs. */
export type ItPolitoCrownlabsV1alpha1WorkspaceInput = {
  /** APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources */
  apiVersion?: InputMaybe<Scalars['String']['input']>;
  /** Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds */
  kind?: InputMaybe<Scalars['String']['input']>;
  /** ObjectMeta is metadata that all persisted resources must have, which includes all objects users must create. */
  metadata?: InputMaybe<IoK8sApimachineryPkgApisMetaV1ObjectMetaInput>;
  /** WorkspaceSpec is the specification of the desired state of the Workspace. */
  spec?: InputMaybe<WorkspaceSpecInput>;
  /** WorkspaceStatus reflects the most recently observed status of the Workspace. */
  status?: InputMaybe<WorkspaceStatusInput>;
};

/** WorkspaceList is a list of Workspace */
export type ItPolitoCrownlabsV1alpha1WorkspaceList = {
  __typename?: 'ItPolitoCrownlabsV1alpha1WorkspaceList';
  /** APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources */
  apiVersion?: Maybe<Scalars['String']['output']>;
  /** List of workspaces. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md */
  items: Array<Maybe<ItPolitoCrownlabsV1alpha1Workspace>>;
  /** Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds */
  kind?: Maybe<Scalars['String']['output']>;
  /** ListMeta describes metadata that synthetic resources must have, including lists and various status objects. A resource may have only one of {ObjectMeta, ListMeta}. */
  metadata?: Maybe<IoK8sApimachineryPkgApisMetaV1ListMeta>;
};

export type ItPolitoCrownlabsV1alpha1WorkspaceUpdate = {
  __typename?: 'ItPolitoCrownlabsV1alpha1WorkspaceUpdate';
  payload?: Maybe<ItPolitoCrownlabsV1alpha1Workspace>;
  updateType?: Maybe<UpdateType>;
};

/** ClusterFlavor describes a reusable blueprint for provisioning a Kubernetes cluster in CrownLabs. */
export type ItPolitoCrownlabsV1alpha2ClusterFlavor = {
  __typename?: 'ItPolitoCrownlabsV1alpha2ClusterFlavor';
  /** APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources */
  apiVersion?: Maybe<Scalars['String']['output']>;
  /** Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds */
  kind?: Maybe<Scalars['String']['output']>;
  /** ObjectMeta is metadata that all persisted resources must have, which includes all objects users must create. */
  metadata?: Maybe<IoK8sApimachineryPkgApisMetaV1ObjectMeta>;
  /** ClusterFlavorSpec is the specification of the desired state of the ClusterFlavor. */
  spec: ClusterFlavorSpec;
};

/** ClusterFlavor describes a reusable blueprint for provisioning a Kubernetes cluster in CrownLabs. */
export type ItPolitoCrownlabsV1alpha2ClusterFlavorInput = {
  /** APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources */
  apiVersion?: InputMaybe<Scalars['String']['input']>;
  /** Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds */
  kind?: InputMaybe<Scalars['String']['input']>;
  /** ObjectMeta is metadata that all persisted resources must have, which includes all objects users must create. */
  metadata?: InputMaybe<IoK8sApimachineryPkgApisMetaV1ObjectMetaInput>;
  /** ClusterFlavorSpec is the specification of the desired state of the ClusterFlavor. */
  spec: ClusterFlavorSpecInput;
};

/** ClusterFlavorList is a list of ClusterFlavor */
export type ItPolitoCrownlabsV1alpha2ClusterFlavorList = {
  __typename?: 'ItPolitoCrownlabsV1alpha2ClusterFlavorList';
  /** APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources */
  apiVersion?: Maybe<Scalars['String']['output']>;
  /** List of clusterflavors. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md */
  items: Array<Maybe<ItPolitoCrownlabsV1alpha2ClusterFlavor>>;
  /** Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds */
  kind?: Maybe<Scalars['String']['output']>;
  /** ListMeta describes metadata that synthetic resources must have, including lists and various status objects. A resource may have only one of {ObjectMeta, ListMeta}. */
  metadata?: Maybe<IoK8sApimachineryPkgApisMetaV1ListMeta>;
};

/**
 * CrownJob is the Schema for the crownjobs API.
 * Each CrownJob is one run of a batch job started from an Instance.
 */
export type ItPolitoCrownlabsV1alpha2CrownJob = {
  __typename?: 'ItPolitoCrownlabsV1alpha2CrownJob';
  /** APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources */
  apiVersion?: Maybe<Scalars['String']['output']>;
  /** Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds */
  kind?: Maybe<Scalars['String']['output']>;
  /** ObjectMeta is metadata that all persisted resources must have, which includes all objects users must create. */
  metadata?: Maybe<IoK8sApimachineryPkgApisMetaV1ObjectMeta>;
  /** CrownJobSpec defines the desired state of CrownJob. */
  spec: CrownJobSpec;
  /** CrownJobStatus defines the observed state of CrownJob. */
  status?: Maybe<CrownJobStatus>;
};

/**
 * CrownJob is the Schema for the crownjobs API.
 * Each CrownJob is one run of a batch job started from an Instance.
 */
export type ItPolitoCrownlabsV1alpha2CrownJobInput = {
  /** APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources */
  apiVersion?: InputMaybe<Scalars['String']['input']>;
  /** Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds */
  kind?: InputMaybe<Scalars['String']['input']>;
  /** ObjectMeta is metadata that all persisted resources must have, which includes all objects users must create. */
  metadata?: InputMaybe<IoK8sApimachineryPkgApisMetaV1ObjectMetaInput>;
  /** CrownJobSpec defines the desired state of CrownJob. */
  spec: CrownJobSpecInput;
  /** CrownJobStatus defines the observed state of CrownJob. */
  status?: InputMaybe<CrownJobStatusInput>;
};

/** CrownJobList is a list of CrownJob */
export type ItPolitoCrownlabsV1alpha2CrownJobList = {
  __typename?: 'ItPolitoCrownlabsV1alpha2CrownJobList';
  /** APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources */
  apiVersion?: Maybe<Scalars['String']['output']>;
  /** List of crownjobs. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md */
  items: Array<Maybe<ItPolitoCrownlabsV1alpha2CrownJob>>;
  /** Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds */
  kind?: Maybe<Scalars['String']['output']>;
  /** ListMeta describes metadata that synthetic resources must have, including lists and various status objects. A resource may have only one of {ObjectMeta, ListMeta}. */
  metadata?: Maybe<IoK8sApimachineryPkgApisMetaV1ListMeta>;
};

export type ItPolitoCrownlabsV1alpha2CrownJobUpdate = {
  __typename?: 'ItPolitoCrownlabsV1alpha2CrownJobUpdate';
  payload?: Maybe<ItPolitoCrownlabsV1alpha2CrownJob>;
  updateType?: Maybe<UpdateType>;
};

/** Instance describes the instance of a CrownLabs environment Template. */
export type ItPolitoCrownlabsV1alpha2Instance = {
  __typename?: 'ItPolitoCrownlabsV1alpha2Instance';
  /** APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources */
  apiVersion?: Maybe<Scalars['String']['output']>;
  /** Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds */
  kind?: Maybe<Scalars['String']['output']>;
  /** ObjectMeta is metadata that all persisted resources must have, which includes all objects users must create. */
  metadata?: Maybe<IoK8sApimachineryPkgApisMetaV1ObjectMeta>;
  /** InstanceSpec is the specification of the desired state of the Instance. */
  spec?: Maybe<InstanceSpec>;
  /** InstanceStatus reflects the most recently observed status of the Instance. */
  status?: Maybe<InstanceStatus>;
};

/** Instance describes the instance of a CrownLabs environment Template. */
export type ItPolitoCrownlabsV1alpha2InstanceInput = {
  /** APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources */
  apiVersion?: InputMaybe<Scalars['String']['input']>;
  /** Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds */
  kind?: InputMaybe<Scalars['String']['input']>;
  /** ObjectMeta is metadata that all persisted resources must have, which includes all objects users must create. */
  metadata?: InputMaybe<IoK8sApimachineryPkgApisMetaV1ObjectMetaInput>;
  /** InstanceSpec is the specification of the desired state of the Instance. */
  spec?: InputMaybe<InstanceSpecInput>;
  /** InstanceStatus reflects the most recently observed status of the Instance. */
  status?: InputMaybe<InstanceStatusInput>;
};

/** InstanceList is a list of Instance */
export type ItPolitoCrownlabsV1alpha2InstanceList = {
  __typename?: 'ItPolitoCrownlabsV1alpha2InstanceList';
  /** APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources */
  apiVersion?: Maybe<Scalars['String']['output']>;
  /** List of instances. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md */
  items: Array<Maybe<ItPolitoCrownlabsV1alpha2Instance>>;
  /** Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds */
  kind?: Maybe<Scalars['String']['output']>;
  /** ListMeta describes metadata that synthetic resources must have, including lists and various status objects. A resource may have only one of {ObjectMeta, ListMeta}. */
  metadata?: Maybe<IoK8sApimachineryPkgApisMetaV1ListMeta>;
};

/** InstanceSnapshot is the Schema for the instancesnapshots API. */
export type ItPolitoCrownlabsV1alpha2InstanceSnapshot = {
  __typename?: 'ItPolitoCrownlabsV1alpha2InstanceSnapshot';
  /** APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources */
  apiVersion?: Maybe<Scalars['String']['output']>;
  /** Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds */
  kind?: Maybe<Scalars['String']['output']>;
  /** ObjectMeta is metadata that all persisted resources must have, which includes all objects users must create. */
  metadata?: Maybe<IoK8sApimachineryPkgApisMetaV1ObjectMeta>;
  /** InstanceSnapshotSpec defines the desired state of InstanceSnapshot. */
  spec?: Maybe<InstanceSnapshotSpec>;
  /** InstanceSnapshotStatus defines the observed state of InstanceSnapshot. */
  status?: Maybe<InstanceSnapshotStatus>;
};

/** InstanceSnapshot is the Schema for the instancesnapshots API. */
export type ItPolitoCrownlabsV1alpha2InstanceSnapshotInput = {
  /** APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources */
  apiVersion?: InputMaybe<Scalars['String']['input']>;
  /** Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds */
  kind?: InputMaybe<Scalars['String']['input']>;
  /** ObjectMeta is metadata that all persisted resources must have, which includes all objects users must create. */
  metadata?: InputMaybe<IoK8sApimachineryPkgApisMetaV1ObjectMetaInput>;
  /** InstanceSnapshotSpec defines the desired state of InstanceSnapshot. */
  spec?: InputMaybe<InstanceSnapshotSpecInput>;
  /** InstanceSnapshotStatus defines the observed state of InstanceSnapshot. */
  status?: InputMaybe<InstanceSnapshotStatusInput>;
};

/** InstanceSnapshotList is a list of InstanceSnapshot */
export type ItPolitoCrownlabsV1alpha2InstanceSnapshotList = {
  __typename?: 'ItPolitoCrownlabsV1alpha2InstanceSnapshotList';
  /** APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources */
  apiVersion?: Maybe<Scalars['String']['output']>;
  /** List of instancesnapshots. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md */
  items: Array<Maybe<ItPolitoCrownlabsV1alpha2InstanceSnapshot>>;
  /** Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds */
  kind?: Maybe<Scalars['String']['output']>;
  /** ListMeta describes metadata that synthetic resources must have, including lists and various status objects. A resource may have only one of {ObjectMeta, ListMeta}. */
  metadata?: Maybe<IoK8sApimachineryPkgApisMetaV1ListMeta>;
};

export type ItPolitoCrownlabsV1alpha2InstanceSnapshotUpdate = {
  __typename?: 'ItPolitoCrownlabsV1alpha2InstanceSnapshotUpdate';
  payload?: Maybe<ItPolitoCrownlabsV1alpha2InstanceSnapshot>;
  updateType?: Maybe<UpdateType>;
};

export type ItPolitoCrownlabsV1alpha2InstanceUpdate = {
  __typename?: 'ItPolitoCrownlabsV1alpha2InstanceUpdate';
  payload?: Maybe<ItPolitoCrownlabsV1alpha2Instance>;
  updateType?: Maybe<UpdateType>;
};

/** SharedVolume describes a shared volume between tenants in CrownLabs. */
export type ItPolitoCrownlabsV1alpha2SharedVolume = {
  __typename?: 'ItPolitoCrownlabsV1alpha2SharedVolume';
  /** APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources */
  apiVersion?: Maybe<Scalars['String']['output']>;
  /** Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds */
  kind?: Maybe<Scalars['String']['output']>;
  /** ObjectMeta is metadata that all persisted resources must have, which includes all objects users must create. */
  metadata?: Maybe<IoK8sApimachineryPkgApisMetaV1ObjectMeta>;
  /** SharedVolumeSpec is the specification of the desired state of the Shared Volume. */
  spec?: Maybe<SharedVolumeSpec>;
  /** SharedVolumeStatus reflects the most recently observed status of the Shared Volume. */
  status?: Maybe<SharedVolumeStatus>;
};

/** SharedVolume describes a shared volume between tenants in CrownLabs. */
export type ItPolitoCrownlabsV1alpha2SharedVolumeInput = {
  /** APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources */
  apiVersion?: InputMaybe<Scalars['String']['input']>;
  /** Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds */
  kind?: InputMaybe<Scalars['String']['input']>;
  /** ObjectMeta is metadata that all persisted resources must have, which includes all objects users must create. */
  metadata?: InputMaybe<IoK8sApimachineryPkgApisMetaV1ObjectMetaInput>;
  /** SharedVolumeSpec is the specification of the desired state of the Shared Volume. */
  spec?: InputMaybe<SharedVolumeSpecInput>;
  /** SharedVolumeStatus reflects the most recently observed status of the Shared Volume. */
  status?: InputMaybe<SharedVolumeStatusInput>;
};

/** SharedVolumeList is a list of SharedVolume */
export type ItPolitoCrownlabsV1alpha2SharedVolumeList = {
  __typename?: 'ItPolitoCrownlabsV1alpha2SharedVolumeList';
  /** APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources */
  apiVersion?: Maybe<Scalars['String']['output']>;
  /** List of sharedvolumes. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md */
  items: Array<Maybe<ItPolitoCrownlabsV1alpha2SharedVolume>>;
  /** Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds */
  kind?: Maybe<Scalars['String']['output']>;
  /** ListMeta describes metadata that synthetic resources must have, including lists and various status objects. A resource may have only one of {ObjectMeta, ListMeta}. */
  metadata?: Maybe<IoK8sApimachineryPkgApisMetaV1ListMeta>;
};

export type ItPolitoCrownlabsV1alpha2SharedVolumeUpdate = {
  __typename?: 'ItPolitoCrownlabsV1alpha2SharedVolumeUpdate';
  payload?: Maybe<ItPolitoCrownlabsV1alpha2SharedVolume>;
  updateType?: Maybe<UpdateType>;
};

/** Template describes the template of a CrownLabs environment to be instantiated. */
export type ItPolitoCrownlabsV1alpha2Template = {
  __typename?: 'ItPolitoCrownlabsV1alpha2Template';
  /** APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources */
  apiVersion?: Maybe<Scalars['String']['output']>;
  /** Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds */
  kind?: Maybe<Scalars['String']['output']>;
  /** ObjectMeta is metadata that all persisted resources must have, which includes all objects users must create. */
  metadata?: Maybe<IoK8sApimachineryPkgApisMetaV1ObjectMeta>;
  /** TemplateSpec is the specification of the desired state of the Template. */
  spec?: Maybe<TemplateSpec>;
  /** TemplateStatus reflects the most recently observed status of the Template. */
  status?: Maybe<Scalars['JSON']['output']>;
};

/** Template describes the template of a CrownLabs environment to be instantiated. */
export type ItPolitoCrownlabsV1alpha2TemplateInput = {
  /** APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources */
  apiVersion?: InputMaybe<Scalars['String']['input']>;
  /** Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds */
  kind?: InputMaybe<Scalars['String']['input']>;
  /** ObjectMeta is metadata that all persisted resources must have, which includes all objects users must create. */
  metadata?: InputMaybe<IoK8sApimachineryPkgApisMetaV1ObjectMetaInput>;
  /** TemplateSpec is the specification of the desired state of the Template. */
  spec?: InputMaybe<TemplateSpecInput>;
  /** TemplateStatus reflects the most recently observed status of the Template. */
  status?: InputMaybe<Scalars['JSON']['input']>;
};

/** TemplateList is a list of Template */
export type ItPolitoCrownlabsV1alpha2TemplateList = {
  __typename?: 'ItPolitoCrownlabsV1alpha2TemplateList';
  /** APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources */
  apiVersion?: Maybe<Scalars['String']['output']>;
  /** List of templates. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md */
  items: Array<Maybe<ItPolitoCrownlabsV1alpha2Template>>;
  /** Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds */
  kind?: Maybe<Scalars['String']['output']>;
  /** ListMeta describes metadata that synthetic resources must have, including lists and various status objects. A resource may have only one of {ObjectMeta, ListMeta}. */
  metadata?: Maybe<IoK8sApimachineryPkgApisMetaV1ListMeta>;
};

export type ItPolitoCrownlabsV1alpha2TemplateUpdate = {
  __typename?: 'ItPolitoCrownlabsV1alpha2TemplateUpdate';
  payload?: Maybe<ItPolitoCrownlabsV1alpha2Template>;
  updateType?: Maybe<UpdateType>;
};

/** Tenant describes a user of CrownLabs. */
export type ItPolitoCrownlabsV1alpha2Tenant = {
  __typename?: 'ItPolitoCrownlabsV1alpha2Tenant';
  /** APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources */
  apiVersion?: Maybe<Scalars['String']['output']>;
  /** Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds */
  kind?: Maybe<Scalars['String']['output']>;
  /** ObjectMeta is metadata that all persisted resources must have, which includes all objects users must create. */
  metadata?: Maybe<IoK8sApimachineryPkgApisMetaV1ObjectMeta>;
  /** TenantSpec is the specification of the desired state of the Tenant. */
  spec?: Maybe<TenantSpec>;
  /** TenantStatus reflects the most recently observed status of the Tenant. */
  status?: Maybe<TenantStatus>;
};

/** Tenant describes a user of CrownLabs. */
export type ItPolitoCrownlabsV1alpha2TenantInput = {
  /** APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources */
  apiVersion?: InputMaybe<Scalars['String']['input']>;
  /** Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds */
  kind?: InputMaybe<Scalars['String']['input']>;
  /** ObjectMeta is metadata that all persisted resources must have, which includes all objects users must create. */
  metadata?: InputMaybe<IoK8sApimachineryPkgApisMetaV1ObjectMetaInput>;
  /** TenantSpec is the specification of the desired state of the Tenant. */
  spec?: InputMaybe<TenantSpecInput>;
  /** TenantStatus reflects the most recently observed status of the Tenant. */
  status?: InputMaybe<TenantStatusInput>;
};

/** TenantList is a list of Tenant */
export type ItPolitoCrownlabsV1alpha2TenantList = {
  __typename?: 'ItPolitoCrownlabsV1alpha2TenantList';
  /** APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources */
  apiVersion?: Maybe<Scalars['String']['output']>;
  /** List of tenants. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md */
  items: Array<Maybe<ItPolitoCrownlabsV1alpha2Tenant>>;
  /** Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds */
  kind?: Maybe<Scalars['String']['output']>;
  /** ListMeta describes metadata that synthetic resources must have, including lists and various status objects. A resource may have only one of {ObjectMeta, ListMeta}. */
  metadata?: Maybe<IoK8sApimachineryPkgApisMetaV1ListMeta>;
};

export type ItPolitoCrownlabsV1alpha2TenantUpdate = {
  __typename?: 'ItPolitoCrownlabsV1alpha2TenantUpdate';
  payload?: Maybe<ItPolitoCrownlabsV1alpha2Tenant>;
  updateType?: Maybe<UpdateType>;
};

/**
 * How batch jobs are started from the Instances of this Template.
 * If omitted, no job can be started from this Template.
 */
export type Job = {
  __typename?: 'Job';
  /**
   * The arguments of the container of the jobs (e.g., ["python", "train.py"]),
   * used if editable is false.
   * If absent, a job keeps the arguments of its container: the startupArgs
   * of the environment, or else the CMD of the image. If set, even empty,
   * the list replaces the arguments of the container, as it is: an empty
   * list sets no arguments, and Kubernetes then uses the CMD of the image.
   * The entrypoint of the image is never changed. The image can detect that
   * it runs in a job through the environment variable CROWNLABS_JOB=true.
   * If editable is true, the operator never reads this field: it is only
   * the default that the dashboard shows and lets the user restore.
   */
  args?: Maybe<Array<Maybe<Scalars['String']['output']>>>;
  /**
   * Whether a job may set its own arguments (spec.args of the CrownJob).
   * If false, the jobs use the args of this Template, and a CrownJob may not
   * set args. If true, the jobs use the args of the CrownJob, and the args
   * of this Template are only a default for the dashboard.
   */
  editable?: Maybe<Scalars['Boolean']['output']>;
  /**
   * The name of the environment (in environmentList) whose instance is copied
   * to run the job. It must be a persistent environment of type Container or
   * Standalone.
   */
  environmentName: Scalars['String']['output'];
  /**
   * The maximum time a job may run, as a positive number of at most four
   * digits followed by a unit among m, h and d (e.g., 30m, 6h, 2d). It is
   * counted from the start of the pod of the job, so its set-up (mounting
   * the disk, downloading the image) is included. A job still running after
   * this time is stopped.
   * In the job section of a Template, it is the time limit of the jobs
   * started from the Template: the operator applies the smaller of this
   * value and the maxRunTime of the Workspace, and the maxRunTime of the
   * Workspace if this one is absent.
   * In the jobLimits of a Workspace, it is the most that one job may run.
   * If absent in both the Template and the Workspace, the default of the
   * operator applies.
   */
  maxRunTime?: Maybe<Scalars['String']['output']>;
  /**
   * The resources of a job, by resource name (e.g., cpu, memory,
   * nvidia.com/gpu).
   * In the job section of a Template, they are the resources of each job
   * started from the Template: a listed resource replaces the value of the
   * Instance for the job, with requests equal to limits; the resources not
   * listed keep the values of the Instance; a quantity of 0 of an extended
   * resource (a name with a "/", e.g., nvidia.com/gpu: 0) means that the job
   * does not ask for it, even if the Instance does.
   * In the jobLimits of a Workspace, they are the most that one job may ask
   * for (this is checked by the operator).
   */
  resources?: Maybe<Scalars['JSON']['output']>;
};

/**
 * How batch jobs are started from the Instances of this Template.
 * If omitted, no job can be started from this Template.
 */
export type JobInput = {
  /**
   * The arguments of the container of the jobs (e.g., ["python", "train.py"]),
   * used if editable is false.
   * If absent, a job keeps the arguments of its container: the startupArgs
   * of the environment, or else the CMD of the image. If set, even empty,
   * the list replaces the arguments of the container, as it is: an empty
   * list sets no arguments, and Kubernetes then uses the CMD of the image.
   * The entrypoint of the image is never changed. The image can detect that
   * it runs in a job through the environment variable CROWNLABS_JOB=true.
   * If editable is true, the operator never reads this field: it is only
   * the default that the dashboard shows and lets the user restore.
   */
  args?: InputMaybe<Array<InputMaybe<Scalars['String']['input']>>>;
  /**
   * Whether a job may set its own arguments (spec.args of the CrownJob).
   * If false, the jobs use the args of this Template, and a CrownJob may not
   * set args. If true, the jobs use the args of the CrownJob, and the args
   * of this Template are only a default for the dashboard.
   */
  editable?: InputMaybe<Scalars['Boolean']['input']>;
  /**
   * The name of the environment (in environmentList) whose instance is copied
   * to run the job. It must be a persistent environment of type Container or
   * Standalone.
   */
  environmentName: Scalars['String']['input'];
  /**
   * The maximum time a job may run, as a positive number of at most four
   * digits followed by a unit among m, h and d (e.g., 30m, 6h, 2d). It is
   * counted from the start of the pod of the job, so its set-up (mounting
   * the disk, downloading the image) is included. A job still running after
   * this time is stopped.
   * In the job section of a Template, it is the time limit of the jobs
   * started from the Template: the operator applies the smaller of this
   * value and the maxRunTime of the Workspace, and the maxRunTime of the
   * Workspace if this one is absent.
   * In the jobLimits of a Workspace, it is the most that one job may run.
   * If absent in both the Template and the Workspace, the default of the
   * operator applies.
   */
  maxRunTime?: InputMaybe<Scalars['String']['input']>;
  /**
   * The resources of a job, by resource name (e.g., cpu, memory,
   * nvidia.com/gpu).
   * In the job section of a Template, they are the resources of each job
   * started from the Template: a listed resource replaces the value of the
   * Instance for the job, with requests equal to limits; the resources not
   * listed keep the values of the Instance; a quantity of 0 of an extended
   * resource (a name with a "/", e.g., nvidia.com/gpu: 0) means that the job
   * does not ask for it, even if the Instance does.
   * In the jobLimits of a Workspace, they are the most that one job may ask
   * for (this is checked by the operator).
   */
  resources?: InputMaybe<Scalars['JSON']['input']>;
};

/**
 * The limits of each job: the most that one job may run (maxRunTime) and
 * ask for (resources). If set in a window's overrides, it replaces the
 * whole jobLimits of queueLimits.
 */
export type JobLimits = {
  __typename?: 'JobLimits';
  /**
   * The maximum time a job may run, as a positive number of at most four
   * digits followed by a unit among m, h and d (e.g., 30m, 6h, 2d). It is
   * counted from the start of the pod of the job, so its set-up (mounting
   * the disk, downloading the image) is included. A job still running after
   * this time is stopped.
   * In the job section of a Template, it is the time limit of the jobs
   * started from the Template: the operator applies the smaller of this
   * value and the maxRunTime of the Workspace, and the maxRunTime of the
   * Workspace if this one is absent.
   * In the jobLimits of a Workspace, it is the most that one job may run.
   * If absent in both the Template and the Workspace, the default of the
   * operator applies.
   */
  maxRunTime?: Maybe<Scalars['String']['output']>;
  /**
   * The resources of a job, by resource name (e.g., cpu, memory,
   * nvidia.com/gpu).
   * In the job section of a Template, they are the resources of each job
   * started from the Template: a listed resource replaces the value of the
   * Instance for the job, with requests equal to limits; the resources not
   * listed keep the values of the Instance; a quantity of 0 of an extended
   * resource (a name with a "/", e.g., nvidia.com/gpu: 0) means that the job
   * does not ask for it, even if the Instance does.
   * In the jobLimits of a Workspace, they are the most that one job may ask
   * for (this is checked by the operator).
   */
  resources?: Maybe<Scalars['JSON']['output']>;
};

/**
 * The limits of each job: the most that one job may run (maxRunTime) and
 * ask for (resources). If set in a window's overrides, it replaces the
 * whole jobLimits of queueLimits.
 */
export type JobLimitsInput = {
  /**
   * The maximum time a job may run, as a positive number of at most four
   * digits followed by a unit among m, h and d (e.g., 30m, 6h, 2d). It is
   * counted from the start of the pod of the job, so its set-up (mounting
   * the disk, downloading the image) is included. A job still running after
   * this time is stopped.
   * In the job section of a Template, it is the time limit of the jobs
   * started from the Template: the operator applies the smaller of this
   * value and the maxRunTime of the Workspace, and the maxRunTime of the
   * Workspace if this one is absent.
   * In the jobLimits of a Workspace, it is the most that one job may run.
   * If absent in both the Template and the Workspace, the default of the
   * operator applies.
   */
  maxRunTime?: InputMaybe<Scalars['String']['input']>;
  /**
   * The resources of a job, by resource name (e.g., cpu, memory,
   * nvidia.com/gpu).
   * In the job section of a Template, they are the resources of each job
   * started from the Template: a listed resource replaces the value of the
   * Instance for the job, with requests equal to limits; the resources not
   * listed keep the values of the Instance; a quantity of 0 of an extended
   * resource (a name with a "/", e.g., nvidia.com/gpu: 0) means that the job
   * does not ask for it, even if the Instance does.
   * In the jobLimits of a Workspace, they are the most that one job may ask
   * for (this is checked by the operator).
   */
  resources?: InputMaybe<Scalars['JSON']['input']>;
};

/**
 * The batch jobs ("Run job") of the members of this Workspace: their
 * priority and the limits of their queue.
 * If omitted, no job can be run in this Workspace.
 */
export type JobOptions = {
  __typename?: 'JobOptions';
  /**
   * The periods of the week during which some limits of the job queue
   * differ from those in queueLimits (e.g., more GPUs at night).
   * Their days and times are in UTC.
   */
  overrideWindows?: Maybe<Array<Maybe<OverrideWindowsListItem>>>;
  /**
   * The priority of the jobs of the members of this Workspace, from 0 to
   * 10000 (default 100). All the jobs of the Workspace have this priority.
   * When jobs of several Workspaces wait for the same shared resources, the
   * job with the higher value is admitted first. The operator creates one
   * Kueue WorkloadPriorityClass per Workspace, named workspace-<name of the
   * Workspace>, with this value: it orders the jobs in the queues of Kueue,
   * and does not change the priority of their pods. The job windows cannot
   * change it.
   */
  priority?: Maybe<Scalars['Int']['output']>;
  /**
   * The limits of the job queue of this Workspace. Its limits field is
   * required here, with at least one resource.
   */
  queueLimits: QueueLimits;
};

/**
 * The batch jobs ("Run job") of the members of this Workspace: their
 * priority and the limits of their queue.
 * If omitted, no job can be run in this Workspace.
 */
export type JobOptionsInput = {
  /**
   * The periods of the week during which some limits of the job queue
   * differ from those in queueLimits (e.g., more GPUs at night).
   * Their days and times are in UTC.
   */
  overrideWindows?: InputMaybe<Array<InputMaybe<OverrideWindowsListItemInput>>>;
  /**
   * The priority of the jobs of the members of this Workspace, from 0 to
   * 10000 (default 100). All the jobs of the Workspace have this priority.
   * When jobs of several Workspaces wait for the same shared resources, the
   * job with the higher value is admitted first. The operator creates one
   * Kueue WorkloadPriorityClass per Workspace, named workspace-<name of the
   * Workspace>, with this value: it orders the jobs in the queues of Kueue,
   * and does not change the priority of their pods. The job windows cannot
   * change it.
   */
  priority?: InputMaybe<Scalars['Int']['input']>;
  /**
   * The limits of the job queue of this Workspace. Its limits field is
   * required here, with at least one resource.
   */
  queueLimits: QueueLimitsInput;
};

/** The status of Keycloak authentication flow */
export type Keycloak = {
  __typename?: 'Keycloak';
  /**
   * Whether the Tenant has confirmed his/her email address.
   * Only if the Tenant has confirmed his/her email address, his/her
   * resources will be created in the cluster.
   */
  userConfirmed: Scalars['Boolean']['output'];
  /**
   * Whether the Tenant has successfully been created in Keycloak.
   * This is set to true only if the Tenant has been created in Keycloak
   */
  userCreated: UserCreated;
  /**
   * Whether the Tenant has successfully been synchronized with Keycloak.
   * This is set to true only if the Tenant has been successfully synchronized with Keycloak
   * the last time the operator has run.
   */
  userSynchronized: Scalars['Boolean']['output'];
};

/** The status of Keycloak authentication flow */
export type KeycloakInput = {
  /**
   * Whether the Tenant has confirmed his/her email address.
   * Only if the Tenant has confirmed his/her email address, his/her
   * resources will be created in the cluster.
   */
  userConfirmed: Scalars['Boolean']['input'];
  /**
   * Whether the Tenant has successfully been created in Keycloak.
   * This is set to true only if the Tenant has been created in Keycloak
   */
  userCreated: UserCreatedInput;
  /**
   * Whether the Tenant has successfully been synchronized with Keycloak.
   * This is set to true only if the Tenant has been successfully synchronized with Keycloak
   * the last time the operator has run.
   */
  userSynchronized: Scalars['Boolean']['input'];
};

/** The CPU and memory limits assigned to the konnectivity-server. */
export type KonnectivityResources = {
  __typename?: 'KonnectivityResources';
  /** The CPU limit assigned to the component. */
  cpu: Scalars['JSON']['output'];
  /** The memory limit assigned to the component. */
  memory: Scalars['JSON']['output'];
};

/** The CPU and memory limits assigned to the konnectivity-server. */
export type KonnectivityResourcesInput = {
  /** The CPU limit assigned to the component. */
  cpu: Scalars['JSON']['input'];
  /** The memory limit assigned to the component. */
  memory: Scalars['JSON']['input'];
};

export type Label = {
  __typename?: 'Label';
  key: Scalars['String']['output'];
  value: Scalars['String']['output'];
};

export enum Mode {
  Exam = 'Exam',
  Exercise = 'Exercise',
  Standard = 'Standard'
}

export type Mutation = {
  __typename?: 'Mutation';
  /**
   * create an ImageList
   *
   * Equivalent to POST /apis/crownlabs.polito.it/v1alpha1/imagelists
   */
  createCrownlabsPolitoItV1alpha1ImageList?: Maybe<ItPolitoCrownlabsV1alpha1ImageList>;
  /**
   * create a Workspace
   *
   * Equivalent to POST /apis/crownlabs.polito.it/v1alpha1/workspaces
   */
  createCrownlabsPolitoItV1alpha1Workspace?: Maybe<ItPolitoCrownlabsV1alpha1Workspace>;
  /**
   * create a ClusterFlavor
   *
   * Equivalent to POST /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/clusterflavors
   */
  createCrownlabsPolitoItV1alpha2NamespacedClusterFlavor?: Maybe<ItPolitoCrownlabsV1alpha2ClusterFlavor>;
  /**
   * create a CrownJob
   *
   * Equivalent to POST /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/crownjobs
   */
  createCrownlabsPolitoItV1alpha2NamespacedCrownJob?: Maybe<ItPolitoCrownlabsV1alpha2CrownJob>;
  /**
   * create an Instance
   *
   * Equivalent to POST /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/instances
   */
  createCrownlabsPolitoItV1alpha2NamespacedInstance?: Maybe<ItPolitoCrownlabsV1alpha2Instance>;
  /**
   * create an InstanceSnapshot
   *
   * Equivalent to POST /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/instancesnapshots
   */
  createCrownlabsPolitoItV1alpha2NamespacedInstanceSnapshot?: Maybe<ItPolitoCrownlabsV1alpha2InstanceSnapshot>;
  /**
   * create a SharedVolume
   *
   * Equivalent to POST /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/sharedvolumes
   */
  createCrownlabsPolitoItV1alpha2NamespacedSharedVolume?: Maybe<ItPolitoCrownlabsV1alpha2SharedVolume>;
  /**
   * create a Template
   *
   * Equivalent to POST /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/templates
   */
  createCrownlabsPolitoItV1alpha2NamespacedTemplate?: Maybe<ItPolitoCrownlabsV1alpha2Template>;
  /**
   * create a Tenant
   *
   * Equivalent to POST /apis/crownlabs.polito.it/v1alpha2/tenants
   */
  createCrownlabsPolitoItV1alpha2Tenant?: Maybe<ItPolitoCrownlabsV1alpha2Tenant>;
  /**
   * delete collection of ImageList
   *
   * Equivalent to DELETE /apis/crownlabs.polito.it/v1alpha1/imagelists
   */
  deleteCrownlabsPolitoItV1alpha1CollectionImageList?: Maybe<IoK8sApimachineryPkgApisMetaV1Status>;
  /**
   * delete collection of Workspace
   *
   * Equivalent to DELETE /apis/crownlabs.polito.it/v1alpha1/workspaces
   */
  deleteCrownlabsPolitoItV1alpha1CollectionWorkspace?: Maybe<IoK8sApimachineryPkgApisMetaV1Status>;
  /**
   * delete an ImageList
   *
   * Equivalent to DELETE /apis/crownlabs.polito.it/v1alpha1/imagelists/{name}
   */
  deleteCrownlabsPolitoItV1alpha1ImageList?: Maybe<IoK8sApimachineryPkgApisMetaV1Status>;
  /**
   * delete a Workspace
   *
   * Equivalent to DELETE /apis/crownlabs.polito.it/v1alpha1/workspaces/{name}
   */
  deleteCrownlabsPolitoItV1alpha1Workspace?: Maybe<IoK8sApimachineryPkgApisMetaV1Status>;
  /**
   * delete collection of ClusterFlavor
   *
   * Equivalent to DELETE /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/clusterflavors
   */
  deleteCrownlabsPolitoItV1alpha2CollectionNamespacedClusterFlavor?: Maybe<IoK8sApimachineryPkgApisMetaV1Status>;
  /**
   * delete collection of CrownJob
   *
   * Equivalent to DELETE /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/crownjobs
   */
  deleteCrownlabsPolitoItV1alpha2CollectionNamespacedCrownJob?: Maybe<IoK8sApimachineryPkgApisMetaV1Status>;
  /**
   * delete collection of Instance
   *
   * Equivalent to DELETE /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/instances
   */
  deleteCrownlabsPolitoItV1alpha2CollectionNamespacedInstance?: Maybe<IoK8sApimachineryPkgApisMetaV1Status>;
  /**
   * delete collection of InstanceSnapshot
   *
   * Equivalent to DELETE /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/instancesnapshots
   */
  deleteCrownlabsPolitoItV1alpha2CollectionNamespacedInstanceSnapshot?: Maybe<IoK8sApimachineryPkgApisMetaV1Status>;
  /**
   * delete collection of SharedVolume
   *
   * Equivalent to DELETE /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/sharedvolumes
   */
  deleteCrownlabsPolitoItV1alpha2CollectionNamespacedSharedVolume?: Maybe<IoK8sApimachineryPkgApisMetaV1Status>;
  /**
   * delete collection of Template
   *
   * Equivalent to DELETE /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/templates
   */
  deleteCrownlabsPolitoItV1alpha2CollectionNamespacedTemplate?: Maybe<IoK8sApimachineryPkgApisMetaV1Status>;
  /**
   * delete collection of Tenant
   *
   * Equivalent to DELETE /apis/crownlabs.polito.it/v1alpha2/tenants
   */
  deleteCrownlabsPolitoItV1alpha2CollectionTenant?: Maybe<IoK8sApimachineryPkgApisMetaV1Status>;
  /**
   * delete a ClusterFlavor
   *
   * Equivalent to DELETE /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/clusterflavors/{name}
   */
  deleteCrownlabsPolitoItV1alpha2NamespacedClusterFlavor?: Maybe<IoK8sApimachineryPkgApisMetaV1Status>;
  /**
   * delete a CrownJob
   *
   * Equivalent to DELETE /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/crownjobs/{name}
   */
  deleteCrownlabsPolitoItV1alpha2NamespacedCrownJob?: Maybe<IoK8sApimachineryPkgApisMetaV1Status>;
  /**
   * delete an Instance
   *
   * Equivalent to DELETE /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/instances/{name}
   */
  deleteCrownlabsPolitoItV1alpha2NamespacedInstance?: Maybe<IoK8sApimachineryPkgApisMetaV1Status>;
  /**
   * delete an InstanceSnapshot
   *
   * Equivalent to DELETE /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/instancesnapshots/{name}
   */
  deleteCrownlabsPolitoItV1alpha2NamespacedInstanceSnapshot?: Maybe<IoK8sApimachineryPkgApisMetaV1Status>;
  /**
   * delete a SharedVolume
   *
   * Equivalent to DELETE /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/sharedvolumes/{name}
   */
  deleteCrownlabsPolitoItV1alpha2NamespacedSharedVolume?: Maybe<IoK8sApimachineryPkgApisMetaV1Status>;
  /**
   * delete a Template
   *
   * Equivalent to DELETE /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/templates/{name}
   */
  deleteCrownlabsPolitoItV1alpha2NamespacedTemplate?: Maybe<IoK8sApimachineryPkgApisMetaV1Status>;
  /**
   * delete a Tenant
   *
   * Equivalent to DELETE /apis/crownlabs.polito.it/v1alpha2/tenants/{name}
   */
  deleteCrownlabsPolitoItV1alpha2Tenant?: Maybe<IoK8sApimachineryPkgApisMetaV1Status>;
  /**
   * partially update the specified ImageList
   *
   * Equivalent to PATCH /apis/crownlabs.polito.it/v1alpha1/imagelists/{name}
   */
  patchCrownlabsPolitoItV1alpha1ImageList?: Maybe<ItPolitoCrownlabsV1alpha1ImageList>;
  /**
   * partially update the specified ImageList
   *
   * Equivalent to PATCH /apis/crownlabs.polito.it/v1alpha1/imagelists/{name}#application/json-patch+json
   */
  patchCrownlabsPolitoItV1alpha1ImageListJsonPatch?: Maybe<ItPolitoCrownlabsV1alpha1ImageList>;
  /**
   * partially update status of the specified ImageList
   *
   * Equivalent to PATCH /apis/crownlabs.polito.it/v1alpha1/imagelists/{name}/status
   */
  patchCrownlabsPolitoItV1alpha1ImageListStatus?: Maybe<ItPolitoCrownlabsV1alpha1ImageList>;
  /**
   * partially update status of the specified ImageList
   *
   * Equivalent to PATCH /apis/crownlabs.polito.it/v1alpha1/imagelists/{name}/status#application/json-patch+json
   */
  patchCrownlabsPolitoItV1alpha1ImageListStatusJsonPatch?: Maybe<ItPolitoCrownlabsV1alpha1ImageList>;
  /**
   * partially update the specified Workspace
   *
   * Equivalent to PATCH /apis/crownlabs.polito.it/v1alpha1/workspaces/{name}
   */
  patchCrownlabsPolitoItV1alpha1Workspace?: Maybe<ItPolitoCrownlabsV1alpha1Workspace>;
  /**
   * partially update the specified Workspace
   *
   * Equivalent to PATCH /apis/crownlabs.polito.it/v1alpha1/workspaces/{name}#application/json-patch+json
   */
  patchCrownlabsPolitoItV1alpha1WorkspaceJsonPatch?: Maybe<ItPolitoCrownlabsV1alpha1Workspace>;
  /**
   * partially update status of the specified Workspace
   *
   * Equivalent to PATCH /apis/crownlabs.polito.it/v1alpha1/workspaces/{name}/status
   */
  patchCrownlabsPolitoItV1alpha1WorkspaceStatus?: Maybe<ItPolitoCrownlabsV1alpha1Workspace>;
  /**
   * partially update status of the specified Workspace
   *
   * Equivalent to PATCH /apis/crownlabs.polito.it/v1alpha1/workspaces/{name}/status#application/json-patch+json
   */
  patchCrownlabsPolitoItV1alpha1WorkspaceStatusJsonPatch?: Maybe<ItPolitoCrownlabsV1alpha1Workspace>;
  /**
   * partially update the specified ClusterFlavor
   *
   * Equivalent to PATCH /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/clusterflavors/{name}
   */
  patchCrownlabsPolitoItV1alpha2NamespacedClusterFlavor?: Maybe<ItPolitoCrownlabsV1alpha2ClusterFlavor>;
  /**
   * partially update the specified ClusterFlavor
   *
   * Equivalent to PATCH /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/clusterflavors/{name}#application/json-patch+json
   */
  patchCrownlabsPolitoItV1alpha2NamespacedClusterFlavorJsonPatch?: Maybe<ItPolitoCrownlabsV1alpha2ClusterFlavor>;
  /**
   * partially update the specified CrownJob
   *
   * Equivalent to PATCH /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/crownjobs/{name}
   */
  patchCrownlabsPolitoItV1alpha2NamespacedCrownJob?: Maybe<ItPolitoCrownlabsV1alpha2CrownJob>;
  /**
   * partially update the specified CrownJob
   *
   * Equivalent to PATCH /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/crownjobs/{name}#application/json-patch+json
   */
  patchCrownlabsPolitoItV1alpha2NamespacedCrownJobJsonPatch?: Maybe<ItPolitoCrownlabsV1alpha2CrownJob>;
  /**
   * partially update status of the specified CrownJob
   *
   * Equivalent to PATCH /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/crownjobs/{name}/status
   */
  patchCrownlabsPolitoItV1alpha2NamespacedCrownJobStatus?: Maybe<ItPolitoCrownlabsV1alpha2CrownJob>;
  /**
   * partially update status of the specified CrownJob
   *
   * Equivalent to PATCH /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/crownjobs/{name}/status#application/json-patch+json
   */
  patchCrownlabsPolitoItV1alpha2NamespacedCrownJobStatusJsonPatch?: Maybe<ItPolitoCrownlabsV1alpha2CrownJob>;
  /**
   * partially update the specified Instance
   *
   * Equivalent to PATCH /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/instances/{name}
   */
  patchCrownlabsPolitoItV1alpha2NamespacedInstance?: Maybe<ItPolitoCrownlabsV1alpha2Instance>;
  /**
   * partially update the specified Instance
   *
   * Equivalent to PATCH /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/instances/{name}#application/json-patch+json
   */
  patchCrownlabsPolitoItV1alpha2NamespacedInstanceJsonPatch?: Maybe<ItPolitoCrownlabsV1alpha2Instance>;
  /**
   * partially update the specified InstanceSnapshot
   *
   * Equivalent to PATCH /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/instancesnapshots/{name}
   */
  patchCrownlabsPolitoItV1alpha2NamespacedInstanceSnapshot?: Maybe<ItPolitoCrownlabsV1alpha2InstanceSnapshot>;
  /**
   * partially update the specified InstanceSnapshot
   *
   * Equivalent to PATCH /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/instancesnapshots/{name}#application/json-patch+json
   */
  patchCrownlabsPolitoItV1alpha2NamespacedInstanceSnapshotJsonPatch?: Maybe<ItPolitoCrownlabsV1alpha2InstanceSnapshot>;
  /**
   * partially update status of the specified InstanceSnapshot
   *
   * Equivalent to PATCH /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/instancesnapshots/{name}/status
   */
  patchCrownlabsPolitoItV1alpha2NamespacedInstanceSnapshotStatus?: Maybe<ItPolitoCrownlabsV1alpha2InstanceSnapshot>;
  /**
   * partially update status of the specified InstanceSnapshot
   *
   * Equivalent to PATCH /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/instancesnapshots/{name}/status#application/json-patch+json
   */
  patchCrownlabsPolitoItV1alpha2NamespacedInstanceSnapshotStatusJsonPatch?: Maybe<ItPolitoCrownlabsV1alpha2InstanceSnapshot>;
  /**
   * partially update status of the specified Instance
   *
   * Equivalent to PATCH /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/instances/{name}/status
   */
  patchCrownlabsPolitoItV1alpha2NamespacedInstanceStatus?: Maybe<ItPolitoCrownlabsV1alpha2Instance>;
  /**
   * partially update status of the specified Instance
   *
   * Equivalent to PATCH /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/instances/{name}/status#application/json-patch+json
   */
  patchCrownlabsPolitoItV1alpha2NamespacedInstanceStatusJsonPatch?: Maybe<ItPolitoCrownlabsV1alpha2Instance>;
  /**
   * partially update the specified SharedVolume
   *
   * Equivalent to PATCH /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/sharedvolumes/{name}
   */
  patchCrownlabsPolitoItV1alpha2NamespacedSharedVolume?: Maybe<ItPolitoCrownlabsV1alpha2SharedVolume>;
  /**
   * partially update the specified SharedVolume
   *
   * Equivalent to PATCH /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/sharedvolumes/{name}#application/json-patch+json
   */
  patchCrownlabsPolitoItV1alpha2NamespacedSharedVolumeJsonPatch?: Maybe<ItPolitoCrownlabsV1alpha2SharedVolume>;
  /**
   * partially update status of the specified SharedVolume
   *
   * Equivalent to PATCH /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/sharedvolumes/{name}/status
   */
  patchCrownlabsPolitoItV1alpha2NamespacedSharedVolumeStatus?: Maybe<ItPolitoCrownlabsV1alpha2SharedVolume>;
  /**
   * partially update status of the specified SharedVolume
   *
   * Equivalent to PATCH /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/sharedvolumes/{name}/status#application/json-patch+json
   */
  patchCrownlabsPolitoItV1alpha2NamespacedSharedVolumeStatusJsonPatch?: Maybe<ItPolitoCrownlabsV1alpha2SharedVolume>;
  /**
   * partially update the specified Template
   *
   * Equivalent to PATCH /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/templates/{name}
   */
  patchCrownlabsPolitoItV1alpha2NamespacedTemplate?: Maybe<ItPolitoCrownlabsV1alpha2Template>;
  /**
   * partially update the specified Template
   *
   * Equivalent to PATCH /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/templates/{name}#application/json-patch+json
   */
  patchCrownlabsPolitoItV1alpha2NamespacedTemplateJsonPatch?: Maybe<ItPolitoCrownlabsV1alpha2Template>;
  /**
   * partially update status of the specified Template
   *
   * Equivalent to PATCH /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/templates/{name}/status
   */
  patchCrownlabsPolitoItV1alpha2NamespacedTemplateStatus?: Maybe<ItPolitoCrownlabsV1alpha2Template>;
  /**
   * partially update status of the specified Template
   *
   * Equivalent to PATCH /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/templates/{name}/status#application/json-patch+json
   */
  patchCrownlabsPolitoItV1alpha2NamespacedTemplateStatusJsonPatch?: Maybe<ItPolitoCrownlabsV1alpha2Template>;
  /**
   * partially update the specified Tenant
   *
   * Equivalent to PATCH /apis/crownlabs.polito.it/v1alpha2/tenants/{name}
   */
  patchCrownlabsPolitoItV1alpha2Tenant?: Maybe<ItPolitoCrownlabsV1alpha2Tenant>;
  /**
   * partially update the specified Tenant
   *
   * Equivalent to PATCH /apis/crownlabs.polito.it/v1alpha2/tenants/{name}#application/json-patch+json
   */
  patchCrownlabsPolitoItV1alpha2TenantJsonPatch?: Maybe<ItPolitoCrownlabsV1alpha2Tenant>;
  /**
   * partially update status of the specified Tenant
   *
   * Equivalent to PATCH /apis/crownlabs.polito.it/v1alpha2/tenants/{name}/status
   */
  patchCrownlabsPolitoItV1alpha2TenantStatus?: Maybe<ItPolitoCrownlabsV1alpha2Tenant>;
  /**
   * partially update status of the specified Tenant
   *
   * Equivalent to PATCH /apis/crownlabs.polito.it/v1alpha2/tenants/{name}/status#application/json-patch+json
   */
  patchCrownlabsPolitoItV1alpha2TenantStatusJsonPatch?: Maybe<ItPolitoCrownlabsV1alpha2Tenant>;
  /**
   * replace the specified ImageList
   *
   * Equivalent to PUT /apis/crownlabs.polito.it/v1alpha1/imagelists/{name}
   */
  replaceCrownlabsPolitoItV1alpha1ImageList?: Maybe<ItPolitoCrownlabsV1alpha1ImageList>;
  /**
   * replace status of the specified ImageList
   *
   * Equivalent to PUT /apis/crownlabs.polito.it/v1alpha1/imagelists/{name}/status
   */
  replaceCrownlabsPolitoItV1alpha1ImageListStatus?: Maybe<ItPolitoCrownlabsV1alpha1ImageList>;
  /**
   * replace the specified Workspace
   *
   * Equivalent to PUT /apis/crownlabs.polito.it/v1alpha1/workspaces/{name}
   */
  replaceCrownlabsPolitoItV1alpha1Workspace?: Maybe<ItPolitoCrownlabsV1alpha1Workspace>;
  /**
   * replace status of the specified Workspace
   *
   * Equivalent to PUT /apis/crownlabs.polito.it/v1alpha1/workspaces/{name}/status
   */
  replaceCrownlabsPolitoItV1alpha1WorkspaceStatus?: Maybe<ItPolitoCrownlabsV1alpha1Workspace>;
  /**
   * replace the specified ClusterFlavor
   *
   * Equivalent to PUT /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/clusterflavors/{name}
   */
  replaceCrownlabsPolitoItV1alpha2NamespacedClusterFlavor?: Maybe<ItPolitoCrownlabsV1alpha2ClusterFlavor>;
  /**
   * replace the specified CrownJob
   *
   * Equivalent to PUT /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/crownjobs/{name}
   */
  replaceCrownlabsPolitoItV1alpha2NamespacedCrownJob?: Maybe<ItPolitoCrownlabsV1alpha2CrownJob>;
  /**
   * replace status of the specified CrownJob
   *
   * Equivalent to PUT /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/crownjobs/{name}/status
   */
  replaceCrownlabsPolitoItV1alpha2NamespacedCrownJobStatus?: Maybe<ItPolitoCrownlabsV1alpha2CrownJob>;
  /**
   * replace the specified Instance
   *
   * Equivalent to PUT /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/instances/{name}
   */
  replaceCrownlabsPolitoItV1alpha2NamespacedInstance?: Maybe<ItPolitoCrownlabsV1alpha2Instance>;
  /**
   * replace the specified InstanceSnapshot
   *
   * Equivalent to PUT /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/instancesnapshots/{name}
   */
  replaceCrownlabsPolitoItV1alpha2NamespacedInstanceSnapshot?: Maybe<ItPolitoCrownlabsV1alpha2InstanceSnapshot>;
  /**
   * replace status of the specified InstanceSnapshot
   *
   * Equivalent to PUT /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/instancesnapshots/{name}/status
   */
  replaceCrownlabsPolitoItV1alpha2NamespacedInstanceSnapshotStatus?: Maybe<ItPolitoCrownlabsV1alpha2InstanceSnapshot>;
  /**
   * replace status of the specified Instance
   *
   * Equivalent to PUT /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/instances/{name}/status
   */
  replaceCrownlabsPolitoItV1alpha2NamespacedInstanceStatus?: Maybe<ItPolitoCrownlabsV1alpha2Instance>;
  /**
   * replace the specified SharedVolume
   *
   * Equivalent to PUT /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/sharedvolumes/{name}
   */
  replaceCrownlabsPolitoItV1alpha2NamespacedSharedVolume?: Maybe<ItPolitoCrownlabsV1alpha2SharedVolume>;
  /**
   * replace status of the specified SharedVolume
   *
   * Equivalent to PUT /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/sharedvolumes/{name}/status
   */
  replaceCrownlabsPolitoItV1alpha2NamespacedSharedVolumeStatus?: Maybe<ItPolitoCrownlabsV1alpha2SharedVolume>;
  /**
   * replace the specified Template
   *
   * Equivalent to PUT /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/templates/{name}
   */
  replaceCrownlabsPolitoItV1alpha2NamespacedTemplate?: Maybe<ItPolitoCrownlabsV1alpha2Template>;
  /**
   * replace status of the specified Template
   *
   * Equivalent to PUT /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/templates/{name}/status
   */
  replaceCrownlabsPolitoItV1alpha2NamespacedTemplateStatus?: Maybe<ItPolitoCrownlabsV1alpha2Template>;
  /**
   * replace the specified Tenant
   *
   * Equivalent to PUT /apis/crownlabs.polito.it/v1alpha2/tenants/{name}
   */
  replaceCrownlabsPolitoItV1alpha2Tenant?: Maybe<ItPolitoCrownlabsV1alpha2Tenant>;
  /**
   * replace status of the specified Tenant
   *
   * Equivalent to PUT /apis/crownlabs.polito.it/v1alpha2/tenants/{name}/status
   */
  replaceCrownlabsPolitoItV1alpha2TenantStatus?: Maybe<ItPolitoCrownlabsV1alpha2Tenant>;
};


export type MutationCreateCrownlabsPolitoItV1alpha1ImageListArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  itPolitoCrownlabsV1alpha1ImageListInput: ItPolitoCrownlabsV1alpha1ImageListInput;
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationCreateCrownlabsPolitoItV1alpha1WorkspaceArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  itPolitoCrownlabsV1alpha1WorkspaceInput: ItPolitoCrownlabsV1alpha1WorkspaceInput;
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationCreateCrownlabsPolitoItV1alpha2NamespacedClusterFlavorArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  itPolitoCrownlabsV1alpha2ClusterFlavorInput: ItPolitoCrownlabsV1alpha2ClusterFlavorInput;
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationCreateCrownlabsPolitoItV1alpha2NamespacedCrownJobArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  itPolitoCrownlabsV1alpha2CrownJobInput: ItPolitoCrownlabsV1alpha2CrownJobInput;
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationCreateCrownlabsPolitoItV1alpha2NamespacedInstanceArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  itPolitoCrownlabsV1alpha2InstanceInput: ItPolitoCrownlabsV1alpha2InstanceInput;
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationCreateCrownlabsPolitoItV1alpha2NamespacedInstanceSnapshotArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  itPolitoCrownlabsV1alpha2InstanceSnapshotInput: ItPolitoCrownlabsV1alpha2InstanceSnapshotInput;
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationCreateCrownlabsPolitoItV1alpha2NamespacedSharedVolumeArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  itPolitoCrownlabsV1alpha2SharedVolumeInput: ItPolitoCrownlabsV1alpha2SharedVolumeInput;
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationCreateCrownlabsPolitoItV1alpha2NamespacedTemplateArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  itPolitoCrownlabsV1alpha2TemplateInput: ItPolitoCrownlabsV1alpha2TemplateInput;
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationCreateCrownlabsPolitoItV1alpha2TenantArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  itPolitoCrownlabsV1alpha2TenantInput: ItPolitoCrownlabsV1alpha2TenantInput;
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationDeleteCrownlabsPolitoItV1alpha1CollectionImageListArgs = {
  allowWatchBookmarks?: InputMaybe<Scalars['Boolean']['input']>;
  continue?: InputMaybe<Scalars['String']['input']>;
  fieldSelector?: InputMaybe<Scalars['String']['input']>;
  labelSelector?: InputMaybe<Scalars['String']['input']>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
  resourceVersionMatch?: InputMaybe<Scalars['String']['input']>;
  sendInitialEvents?: InputMaybe<Scalars['Boolean']['input']>;
  timeoutSeconds?: InputMaybe<Scalars['Int']['input']>;
  watch?: InputMaybe<Scalars['Boolean']['input']>;
};


export type MutationDeleteCrownlabsPolitoItV1alpha1CollectionWorkspaceArgs = {
  allowWatchBookmarks?: InputMaybe<Scalars['Boolean']['input']>;
  continue?: InputMaybe<Scalars['String']['input']>;
  fieldSelector?: InputMaybe<Scalars['String']['input']>;
  labelSelector?: InputMaybe<Scalars['String']['input']>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
  resourceVersionMatch?: InputMaybe<Scalars['String']['input']>;
  sendInitialEvents?: InputMaybe<Scalars['Boolean']['input']>;
  timeoutSeconds?: InputMaybe<Scalars['Int']['input']>;
  watch?: InputMaybe<Scalars['Boolean']['input']>;
};


export type MutationDeleteCrownlabsPolitoItV1alpha1ImageListArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  gracePeriodSeconds?: InputMaybe<Scalars['Int']['input']>;
  ignoreStoreReadErrorWithClusterBreakingPotential?: InputMaybe<Scalars['Boolean']['input']>;
  ioK8sApimachineryPkgApisMetaV1DeleteOptionsInput?: InputMaybe<IoK8sApimachineryPkgApisMetaV1DeleteOptionsInput>;
  name: Scalars['String']['input'];
  orphanDependents?: InputMaybe<Scalars['Boolean']['input']>;
  pretty?: InputMaybe<Scalars['String']['input']>;
  propagationPolicy?: InputMaybe<Scalars['String']['input']>;
};


export type MutationDeleteCrownlabsPolitoItV1alpha1WorkspaceArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  gracePeriodSeconds?: InputMaybe<Scalars['Int']['input']>;
  ignoreStoreReadErrorWithClusterBreakingPotential?: InputMaybe<Scalars['Boolean']['input']>;
  ioK8sApimachineryPkgApisMetaV1DeleteOptionsInput?: InputMaybe<IoK8sApimachineryPkgApisMetaV1DeleteOptionsInput>;
  name: Scalars['String']['input'];
  orphanDependents?: InputMaybe<Scalars['Boolean']['input']>;
  pretty?: InputMaybe<Scalars['String']['input']>;
  propagationPolicy?: InputMaybe<Scalars['String']['input']>;
};


export type MutationDeleteCrownlabsPolitoItV1alpha2CollectionNamespacedClusterFlavorArgs = {
  allowWatchBookmarks?: InputMaybe<Scalars['Boolean']['input']>;
  continue?: InputMaybe<Scalars['String']['input']>;
  fieldSelector?: InputMaybe<Scalars['String']['input']>;
  labelSelector?: InputMaybe<Scalars['String']['input']>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
  resourceVersionMatch?: InputMaybe<Scalars['String']['input']>;
  sendInitialEvents?: InputMaybe<Scalars['Boolean']['input']>;
  timeoutSeconds?: InputMaybe<Scalars['Int']['input']>;
  watch?: InputMaybe<Scalars['Boolean']['input']>;
};


export type MutationDeleteCrownlabsPolitoItV1alpha2CollectionNamespacedCrownJobArgs = {
  allowWatchBookmarks?: InputMaybe<Scalars['Boolean']['input']>;
  continue?: InputMaybe<Scalars['String']['input']>;
  fieldSelector?: InputMaybe<Scalars['String']['input']>;
  labelSelector?: InputMaybe<Scalars['String']['input']>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
  resourceVersionMatch?: InputMaybe<Scalars['String']['input']>;
  sendInitialEvents?: InputMaybe<Scalars['Boolean']['input']>;
  timeoutSeconds?: InputMaybe<Scalars['Int']['input']>;
  watch?: InputMaybe<Scalars['Boolean']['input']>;
};


export type MutationDeleteCrownlabsPolitoItV1alpha2CollectionNamespacedInstanceArgs = {
  allowWatchBookmarks?: InputMaybe<Scalars['Boolean']['input']>;
  continue?: InputMaybe<Scalars['String']['input']>;
  fieldSelector?: InputMaybe<Scalars['String']['input']>;
  labelSelector?: InputMaybe<Scalars['String']['input']>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
  resourceVersionMatch?: InputMaybe<Scalars['String']['input']>;
  sendInitialEvents?: InputMaybe<Scalars['Boolean']['input']>;
  timeoutSeconds?: InputMaybe<Scalars['Int']['input']>;
  watch?: InputMaybe<Scalars['Boolean']['input']>;
};


export type MutationDeleteCrownlabsPolitoItV1alpha2CollectionNamespacedInstanceSnapshotArgs = {
  allowWatchBookmarks?: InputMaybe<Scalars['Boolean']['input']>;
  continue?: InputMaybe<Scalars['String']['input']>;
  fieldSelector?: InputMaybe<Scalars['String']['input']>;
  labelSelector?: InputMaybe<Scalars['String']['input']>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
  resourceVersionMatch?: InputMaybe<Scalars['String']['input']>;
  sendInitialEvents?: InputMaybe<Scalars['Boolean']['input']>;
  timeoutSeconds?: InputMaybe<Scalars['Int']['input']>;
  watch?: InputMaybe<Scalars['Boolean']['input']>;
};


export type MutationDeleteCrownlabsPolitoItV1alpha2CollectionNamespacedSharedVolumeArgs = {
  allowWatchBookmarks?: InputMaybe<Scalars['Boolean']['input']>;
  continue?: InputMaybe<Scalars['String']['input']>;
  fieldSelector?: InputMaybe<Scalars['String']['input']>;
  labelSelector?: InputMaybe<Scalars['String']['input']>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
  resourceVersionMatch?: InputMaybe<Scalars['String']['input']>;
  sendInitialEvents?: InputMaybe<Scalars['Boolean']['input']>;
  timeoutSeconds?: InputMaybe<Scalars['Int']['input']>;
  watch?: InputMaybe<Scalars['Boolean']['input']>;
};


export type MutationDeleteCrownlabsPolitoItV1alpha2CollectionNamespacedTemplateArgs = {
  allowWatchBookmarks?: InputMaybe<Scalars['Boolean']['input']>;
  continue?: InputMaybe<Scalars['String']['input']>;
  fieldSelector?: InputMaybe<Scalars['String']['input']>;
  labelSelector?: InputMaybe<Scalars['String']['input']>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
  resourceVersionMatch?: InputMaybe<Scalars['String']['input']>;
  sendInitialEvents?: InputMaybe<Scalars['Boolean']['input']>;
  timeoutSeconds?: InputMaybe<Scalars['Int']['input']>;
  watch?: InputMaybe<Scalars['Boolean']['input']>;
};


export type MutationDeleteCrownlabsPolitoItV1alpha2CollectionTenantArgs = {
  allowWatchBookmarks?: InputMaybe<Scalars['Boolean']['input']>;
  continue?: InputMaybe<Scalars['String']['input']>;
  fieldSelector?: InputMaybe<Scalars['String']['input']>;
  labelSelector?: InputMaybe<Scalars['String']['input']>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
  resourceVersionMatch?: InputMaybe<Scalars['String']['input']>;
  sendInitialEvents?: InputMaybe<Scalars['Boolean']['input']>;
  timeoutSeconds?: InputMaybe<Scalars['Int']['input']>;
  watch?: InputMaybe<Scalars['Boolean']['input']>;
};


export type MutationDeleteCrownlabsPolitoItV1alpha2NamespacedClusterFlavorArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  gracePeriodSeconds?: InputMaybe<Scalars['Int']['input']>;
  ignoreStoreReadErrorWithClusterBreakingPotential?: InputMaybe<Scalars['Boolean']['input']>;
  ioK8sApimachineryPkgApisMetaV1DeleteOptionsInput?: InputMaybe<IoK8sApimachineryPkgApisMetaV1DeleteOptionsInput>;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  orphanDependents?: InputMaybe<Scalars['Boolean']['input']>;
  pretty?: InputMaybe<Scalars['String']['input']>;
  propagationPolicy?: InputMaybe<Scalars['String']['input']>;
};


export type MutationDeleteCrownlabsPolitoItV1alpha2NamespacedCrownJobArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  gracePeriodSeconds?: InputMaybe<Scalars['Int']['input']>;
  ignoreStoreReadErrorWithClusterBreakingPotential?: InputMaybe<Scalars['Boolean']['input']>;
  ioK8sApimachineryPkgApisMetaV1DeleteOptionsInput?: InputMaybe<IoK8sApimachineryPkgApisMetaV1DeleteOptionsInput>;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  orphanDependents?: InputMaybe<Scalars['Boolean']['input']>;
  pretty?: InputMaybe<Scalars['String']['input']>;
  propagationPolicy?: InputMaybe<Scalars['String']['input']>;
};


export type MutationDeleteCrownlabsPolitoItV1alpha2NamespacedInstanceArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  gracePeriodSeconds?: InputMaybe<Scalars['Int']['input']>;
  ignoreStoreReadErrorWithClusterBreakingPotential?: InputMaybe<Scalars['Boolean']['input']>;
  ioK8sApimachineryPkgApisMetaV1DeleteOptionsInput?: InputMaybe<IoK8sApimachineryPkgApisMetaV1DeleteOptionsInput>;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  orphanDependents?: InputMaybe<Scalars['Boolean']['input']>;
  pretty?: InputMaybe<Scalars['String']['input']>;
  propagationPolicy?: InputMaybe<Scalars['String']['input']>;
};


export type MutationDeleteCrownlabsPolitoItV1alpha2NamespacedInstanceSnapshotArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  gracePeriodSeconds?: InputMaybe<Scalars['Int']['input']>;
  ignoreStoreReadErrorWithClusterBreakingPotential?: InputMaybe<Scalars['Boolean']['input']>;
  ioK8sApimachineryPkgApisMetaV1DeleteOptionsInput?: InputMaybe<IoK8sApimachineryPkgApisMetaV1DeleteOptionsInput>;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  orphanDependents?: InputMaybe<Scalars['Boolean']['input']>;
  pretty?: InputMaybe<Scalars['String']['input']>;
  propagationPolicy?: InputMaybe<Scalars['String']['input']>;
};


export type MutationDeleteCrownlabsPolitoItV1alpha2NamespacedSharedVolumeArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  gracePeriodSeconds?: InputMaybe<Scalars['Int']['input']>;
  ignoreStoreReadErrorWithClusterBreakingPotential?: InputMaybe<Scalars['Boolean']['input']>;
  ioK8sApimachineryPkgApisMetaV1DeleteOptionsInput?: InputMaybe<IoK8sApimachineryPkgApisMetaV1DeleteOptionsInput>;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  orphanDependents?: InputMaybe<Scalars['Boolean']['input']>;
  pretty?: InputMaybe<Scalars['String']['input']>;
  propagationPolicy?: InputMaybe<Scalars['String']['input']>;
};


export type MutationDeleteCrownlabsPolitoItV1alpha2NamespacedTemplateArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  gracePeriodSeconds?: InputMaybe<Scalars['Int']['input']>;
  ignoreStoreReadErrorWithClusterBreakingPotential?: InputMaybe<Scalars['Boolean']['input']>;
  ioK8sApimachineryPkgApisMetaV1DeleteOptionsInput?: InputMaybe<IoK8sApimachineryPkgApisMetaV1DeleteOptionsInput>;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  orphanDependents?: InputMaybe<Scalars['Boolean']['input']>;
  pretty?: InputMaybe<Scalars['String']['input']>;
  propagationPolicy?: InputMaybe<Scalars['String']['input']>;
};


export type MutationDeleteCrownlabsPolitoItV1alpha2TenantArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  gracePeriodSeconds?: InputMaybe<Scalars['Int']['input']>;
  ignoreStoreReadErrorWithClusterBreakingPotential?: InputMaybe<Scalars['Boolean']['input']>;
  ioK8sApimachineryPkgApisMetaV1DeleteOptionsInput?: InputMaybe<IoK8sApimachineryPkgApisMetaV1DeleteOptionsInput>;
  name: Scalars['String']['input'];
  orphanDependents?: InputMaybe<Scalars['Boolean']['input']>;
  pretty?: InputMaybe<Scalars['String']['input']>;
  propagationPolicy?: InputMaybe<Scalars['String']['input']>;
};


export type MutationPatchCrownlabsPolitoItV1alpha1ImageListArgs = {
  applicationApplyPatchYamlInput: Scalars['String']['input'];
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  force?: InputMaybe<Scalars['Boolean']['input']>;
  name: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationPatchCrownlabsPolitoItV1alpha1ImageListJsonPatchArgs = {
  applicationJsonPatchJsonInput: Scalars['String']['input'];
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  name: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationPatchCrownlabsPolitoItV1alpha1ImageListStatusArgs = {
  applicationApplyPatchYamlInput: Scalars['String']['input'];
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  force?: InputMaybe<Scalars['Boolean']['input']>;
  name: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationPatchCrownlabsPolitoItV1alpha1ImageListStatusJsonPatchArgs = {
  applicationJsonPatchJsonInput: Scalars['String']['input'];
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  name: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationPatchCrownlabsPolitoItV1alpha1WorkspaceArgs = {
  applicationApplyPatchYamlInput: Scalars['String']['input'];
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  force?: InputMaybe<Scalars['Boolean']['input']>;
  name: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationPatchCrownlabsPolitoItV1alpha1WorkspaceJsonPatchArgs = {
  applicationJsonPatchJsonInput: Scalars['String']['input'];
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  name: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationPatchCrownlabsPolitoItV1alpha1WorkspaceStatusArgs = {
  applicationApplyPatchYamlInput: Scalars['String']['input'];
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  force?: InputMaybe<Scalars['Boolean']['input']>;
  name: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationPatchCrownlabsPolitoItV1alpha1WorkspaceStatusJsonPatchArgs = {
  applicationJsonPatchJsonInput: Scalars['String']['input'];
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  name: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationPatchCrownlabsPolitoItV1alpha2NamespacedClusterFlavorArgs = {
  applicationApplyPatchYamlInput: Scalars['String']['input'];
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  force?: InputMaybe<Scalars['Boolean']['input']>;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationPatchCrownlabsPolitoItV1alpha2NamespacedClusterFlavorJsonPatchArgs = {
  applicationJsonPatchJsonInput: Scalars['String']['input'];
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationPatchCrownlabsPolitoItV1alpha2NamespacedCrownJobArgs = {
  applicationApplyPatchYamlInput: Scalars['String']['input'];
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  force?: InputMaybe<Scalars['Boolean']['input']>;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationPatchCrownlabsPolitoItV1alpha2NamespacedCrownJobJsonPatchArgs = {
  applicationJsonPatchJsonInput: Scalars['String']['input'];
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationPatchCrownlabsPolitoItV1alpha2NamespacedCrownJobStatusArgs = {
  applicationApplyPatchYamlInput: Scalars['String']['input'];
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  force?: InputMaybe<Scalars['Boolean']['input']>;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationPatchCrownlabsPolitoItV1alpha2NamespacedCrownJobStatusJsonPatchArgs = {
  applicationJsonPatchJsonInput: Scalars['String']['input'];
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationPatchCrownlabsPolitoItV1alpha2NamespacedInstanceArgs = {
  applicationApplyPatchYamlInput: Scalars['String']['input'];
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  force?: InputMaybe<Scalars['Boolean']['input']>;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationPatchCrownlabsPolitoItV1alpha2NamespacedInstanceJsonPatchArgs = {
  applicationJsonPatchJsonInput: Scalars['String']['input'];
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationPatchCrownlabsPolitoItV1alpha2NamespacedInstanceSnapshotArgs = {
  applicationApplyPatchYamlInput: Scalars['String']['input'];
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  force?: InputMaybe<Scalars['Boolean']['input']>;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationPatchCrownlabsPolitoItV1alpha2NamespacedInstanceSnapshotJsonPatchArgs = {
  applicationJsonPatchJsonInput: Scalars['String']['input'];
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationPatchCrownlabsPolitoItV1alpha2NamespacedInstanceSnapshotStatusArgs = {
  applicationApplyPatchYamlInput: Scalars['String']['input'];
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  force?: InputMaybe<Scalars['Boolean']['input']>;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationPatchCrownlabsPolitoItV1alpha2NamespacedInstanceSnapshotStatusJsonPatchArgs = {
  applicationJsonPatchJsonInput: Scalars['String']['input'];
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationPatchCrownlabsPolitoItV1alpha2NamespacedInstanceStatusArgs = {
  applicationApplyPatchYamlInput: Scalars['String']['input'];
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  force?: InputMaybe<Scalars['Boolean']['input']>;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationPatchCrownlabsPolitoItV1alpha2NamespacedInstanceStatusJsonPatchArgs = {
  applicationJsonPatchJsonInput: Scalars['String']['input'];
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationPatchCrownlabsPolitoItV1alpha2NamespacedSharedVolumeArgs = {
  applicationApplyPatchYamlInput: Scalars['String']['input'];
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  force?: InputMaybe<Scalars['Boolean']['input']>;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationPatchCrownlabsPolitoItV1alpha2NamespacedSharedVolumeJsonPatchArgs = {
  applicationJsonPatchJsonInput: Scalars['String']['input'];
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationPatchCrownlabsPolitoItV1alpha2NamespacedSharedVolumeStatusArgs = {
  applicationApplyPatchYamlInput: Scalars['String']['input'];
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  force?: InputMaybe<Scalars['Boolean']['input']>;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationPatchCrownlabsPolitoItV1alpha2NamespacedSharedVolumeStatusJsonPatchArgs = {
  applicationJsonPatchJsonInput: Scalars['String']['input'];
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationPatchCrownlabsPolitoItV1alpha2NamespacedTemplateArgs = {
  applicationApplyPatchYamlInput: Scalars['String']['input'];
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  force?: InputMaybe<Scalars['Boolean']['input']>;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationPatchCrownlabsPolitoItV1alpha2NamespacedTemplateJsonPatchArgs = {
  applicationJsonPatchJsonInput: Scalars['String']['input'];
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationPatchCrownlabsPolitoItV1alpha2NamespacedTemplateStatusArgs = {
  applicationApplyPatchYamlInput: Scalars['String']['input'];
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  force?: InputMaybe<Scalars['Boolean']['input']>;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationPatchCrownlabsPolitoItV1alpha2NamespacedTemplateStatusJsonPatchArgs = {
  applicationJsonPatchJsonInput: Scalars['String']['input'];
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationPatchCrownlabsPolitoItV1alpha2TenantArgs = {
  applicationApplyPatchYamlInput: Scalars['String']['input'];
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  force?: InputMaybe<Scalars['Boolean']['input']>;
  name: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationPatchCrownlabsPolitoItV1alpha2TenantJsonPatchArgs = {
  applicationJsonPatchJsonInput: Scalars['String']['input'];
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  name: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationPatchCrownlabsPolitoItV1alpha2TenantStatusArgs = {
  applicationApplyPatchYamlInput: Scalars['String']['input'];
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  force?: InputMaybe<Scalars['Boolean']['input']>;
  name: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationPatchCrownlabsPolitoItV1alpha2TenantStatusJsonPatchArgs = {
  applicationJsonPatchJsonInput: Scalars['String']['input'];
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  name: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationReplaceCrownlabsPolitoItV1alpha1ImageListArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  itPolitoCrownlabsV1alpha1ImageListInput: ItPolitoCrownlabsV1alpha1ImageListInput;
  name: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationReplaceCrownlabsPolitoItV1alpha1ImageListStatusArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  itPolitoCrownlabsV1alpha1ImageListInput: ItPolitoCrownlabsV1alpha1ImageListInput;
  name: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationReplaceCrownlabsPolitoItV1alpha1WorkspaceArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  itPolitoCrownlabsV1alpha1WorkspaceInput: ItPolitoCrownlabsV1alpha1WorkspaceInput;
  name: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationReplaceCrownlabsPolitoItV1alpha1WorkspaceStatusArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  itPolitoCrownlabsV1alpha1WorkspaceInput: ItPolitoCrownlabsV1alpha1WorkspaceInput;
  name: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationReplaceCrownlabsPolitoItV1alpha2NamespacedClusterFlavorArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  itPolitoCrownlabsV1alpha2ClusterFlavorInput: ItPolitoCrownlabsV1alpha2ClusterFlavorInput;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationReplaceCrownlabsPolitoItV1alpha2NamespacedCrownJobArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  itPolitoCrownlabsV1alpha2CrownJobInput: ItPolitoCrownlabsV1alpha2CrownJobInput;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationReplaceCrownlabsPolitoItV1alpha2NamespacedCrownJobStatusArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  itPolitoCrownlabsV1alpha2CrownJobInput: ItPolitoCrownlabsV1alpha2CrownJobInput;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationReplaceCrownlabsPolitoItV1alpha2NamespacedInstanceArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  itPolitoCrownlabsV1alpha2InstanceInput: ItPolitoCrownlabsV1alpha2InstanceInput;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationReplaceCrownlabsPolitoItV1alpha2NamespacedInstanceSnapshotArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  itPolitoCrownlabsV1alpha2InstanceSnapshotInput: ItPolitoCrownlabsV1alpha2InstanceSnapshotInput;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationReplaceCrownlabsPolitoItV1alpha2NamespacedInstanceSnapshotStatusArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  itPolitoCrownlabsV1alpha2InstanceSnapshotInput: ItPolitoCrownlabsV1alpha2InstanceSnapshotInput;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationReplaceCrownlabsPolitoItV1alpha2NamespacedInstanceStatusArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  itPolitoCrownlabsV1alpha2InstanceInput: ItPolitoCrownlabsV1alpha2InstanceInput;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationReplaceCrownlabsPolitoItV1alpha2NamespacedSharedVolumeArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  itPolitoCrownlabsV1alpha2SharedVolumeInput: ItPolitoCrownlabsV1alpha2SharedVolumeInput;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationReplaceCrownlabsPolitoItV1alpha2NamespacedSharedVolumeStatusArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  itPolitoCrownlabsV1alpha2SharedVolumeInput: ItPolitoCrownlabsV1alpha2SharedVolumeInput;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationReplaceCrownlabsPolitoItV1alpha2NamespacedTemplateArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  itPolitoCrownlabsV1alpha2TemplateInput: ItPolitoCrownlabsV1alpha2TemplateInput;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationReplaceCrownlabsPolitoItV1alpha2NamespacedTemplateStatusArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  itPolitoCrownlabsV1alpha2TemplateInput: ItPolitoCrownlabsV1alpha2TemplateInput;
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationReplaceCrownlabsPolitoItV1alpha2TenantArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  itPolitoCrownlabsV1alpha2TenantInput: ItPolitoCrownlabsV1alpha2TenantInput;
  name: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};


export type MutationReplaceCrownlabsPolitoItV1alpha2TenantStatusArgs = {
  dryRun?: InputMaybe<Scalars['String']['input']>;
  fieldManager?: InputMaybe<Scalars['String']['input']>;
  fieldValidation?: InputMaybe<Scalars['String']['input']>;
  itPolitoCrownlabsV1alpha2TenantInput: ItPolitoCrownlabsV1alpha2TenantInput;
  name: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
};

/**
 * The namespace containing all CrownLabs related objects of the Workspace.
 * This is the namespace that groups multiple related templates, together
 * with all the accessory resources (e.g. RBACs) created by the tenant
 * operator.
 */
export type Namespace = {
  __typename?: 'Namespace';
  /** Whether the creation succeeded or not. */
  created: Scalars['Boolean']['output'];
  /** The name of the considered resource. */
  name?: Maybe<Scalars['String']['output']>;
};

/**
 * The namespace containing all CrownLabs related objects of the Workspace.
 * This is the namespace that groups multiple related templates, together
 * with all the accessory resources (e.g. RBACs) created by the tenant
 * operator.
 */
export type NamespaceInput = {
  /** Whether the creation succeeded or not. */
  created: Scalars['Boolean']['input'];
  /** The name of the considered resource. */
  name?: InputMaybe<Scalars['String']['input']>;
};

/**
 * JobWindow defines a period of the week during which some limits of the job
 * queue of a Workspace differ from the defaults. On each of its days, a window
 * covers [start, end): start is included and end is excluded. Days and times
 * are in UTC.
 */
export type OverrideWindowsListItem = {
  __typename?: 'OverrideWindowsListItem';
  /**
   * The days of the week on which the window applies (Mon, Tue, Wed, Thu,
   * Fri, Sat, Sun), in UTC.
   */
  days: Array<Maybe<DaysListItem>>;
  /**
   * The time of the day at which the window ends (excluded), as "HH:MM"
   * (24-hour clock, from "00:01" to "24:00"), in UTC. Quote the value in
   * YAML. It must be later than start on the same day: a window cannot
   * cross midnight (UTC), so a night needs two windows (e.g.,
   * "20:00"-"24:00" and "00:00"-"06:00").
   */
  end: Scalars['String']['output'];
  /**
   * The limits in force during the window. Each field set here (limits,
   * requests, jobLimits, perUser) replaces the corresponding default of
   * spec.jobOptions.queueLimits as a whole, without merging the content; the
   * fields omitted here keep the default value.
   */
  overrides: Overrides;
  /**
   * The time of the day at which the window starts (included), as "HH:MM"
   * (24-hour clock, from "00:00" to "23:59"), in UTC. Quote the value in
   * YAML.
   */
  start: Scalars['String']['output'];
};

/**
 * JobWindow defines a period of the week during which some limits of the job
 * queue of a Workspace differ from the defaults. On each of its days, a window
 * covers [start, end): start is included and end is excluded. Days and times
 * are in UTC.
 */
export type OverrideWindowsListItemInput = {
  /**
   * The days of the week on which the window applies (Mon, Tue, Wed, Thu,
   * Fri, Sat, Sun), in UTC.
   */
  days: Array<InputMaybe<DaysListItem>>;
  /**
   * The time of the day at which the window ends (excluded), as "HH:MM"
   * (24-hour clock, from "00:01" to "24:00"), in UTC. Quote the value in
   * YAML. It must be later than start on the same day: a window cannot
   * cross midnight (UTC), so a night needs two windows (e.g.,
   * "20:00"-"24:00" and "00:00"-"06:00").
   */
  end: Scalars['String']['input'];
  /**
   * The limits in force during the window. Each field set here (limits,
   * requests, jobLimits, perUser) replaces the corresponding default of
   * spec.jobOptions.queueLimits as a whole, without merging the content; the
   * fields omitted here keep the default value.
   */
  overrides: OverridesInput;
  /**
   * The time of the day at which the window starts (included), as "HH:MM"
   * (24-hour clock, from "00:00" to "23:59"), in UTC. Quote the value in
   * YAML.
   */
  start: Scalars['String']['input'];
};

/**
 * The limits in force during the window. Each field set here (limits,
 * requests, jobLimits, perUser) replaces the corresponding default of
 * spec.jobOptions.queueLimits as a whole, without merging the content; the
 * fields omitted here keep the default value.
 */
export type Overrides = {
  __typename?: 'Overrides';
  /**
   * The limits of each job: the most that one job may run (maxRunTime) and
   * ask for (resources). If set in a window's overrides, it replaces the
   * whole jobLimits of queueLimits.
   */
  jobLimits?: Maybe<JobLimits>;
  /**
   * The most that all the jobs of the Workspace may use at the same time, by
   * resource name (e.g., cpu, memory, nvidia.com/gpu), like the limits of a
   * container. It is required in spec.jobOptions.queueLimits, with at least
   * one resource; if absent in a window's overrides, the value in
   * queueLimits applies.
   */
  limits?: Maybe<Scalars['JSON']['output']>;
  /**
   * The limits that apply to each member of the Workspace. If set in a
   * window's overrides, it replaces the whole perUser of queueLimits.
   */
  perUser?: Maybe<PerUser>;
  /**
   * The resources reserved for the jobs of the Workspace, by resource name,
   * like the requests of a container. If absent in queueLimits, nothing is
   * reserved, and the jobs only use resources that other Workspaces are not
   * using; if absent in a window's overrides, the value in queueLimits
   * applies.
   * The operator checks that requests do not exceed limits, on the values in
   * force at each moment.
   */
  requests?: Maybe<Scalars['JSON']['output']>;
};

/**
 * The limits in force during the window. Each field set here (limits,
 * requests, jobLimits, perUser) replaces the corresponding default of
 * spec.jobOptions.queueLimits as a whole, without merging the content; the
 * fields omitted here keep the default value.
 */
export type OverridesInput = {
  /**
   * The limits of each job: the most that one job may run (maxRunTime) and
   * ask for (resources). If set in a window's overrides, it replaces the
   * whole jobLimits of queueLimits.
   */
  jobLimits?: InputMaybe<JobLimitsInput>;
  /**
   * The most that all the jobs of the Workspace may use at the same time, by
   * resource name (e.g., cpu, memory, nvidia.com/gpu), like the limits of a
   * container. It is required in spec.jobOptions.queueLimits, with at least
   * one resource; if absent in a window's overrides, the value in
   * queueLimits applies.
   */
  limits?: InputMaybe<Scalars['JSON']['input']>;
  /**
   * The limits that apply to each member of the Workspace. If set in a
   * window's overrides, it replaces the whole perUser of queueLimits.
   */
  perUser?: InputMaybe<PerUserInput>;
  /**
   * The resources reserved for the jobs of the Workspace, by resource name,
   * like the requests of a container. If absent in queueLimits, nothing is
   * reserved, and the jobs only use resources that other Workspaces are not
   * using; if absent in a window's overrides, the value in queueLimits
   * applies.
   * The operator checks that requests do not exceed limits, on the values in
   * force at each moment.
   */
  requests?: InputMaybe<Scalars['JSON']['input']>;
};

/**
 * The limits that apply to each member of the Workspace. If set in a
 * window's overrides, it replaces the whole perUser of queueLimits.
 */
export type PerUser = {
  __typename?: 'PerUser';
  /**
   * The maximum number of jobs (waiting and running) that one member may
   * have at the same time. This limit is not enforced yet: enforcement will
   * be added in a later version of the operator.
   */
  maxActiveJobs?: Maybe<Scalars['Int']['output']>;
  /**
   * The maximum amount of resources that one member may use in total across
   * all of their running jobs, by resource name.
   */
  resources?: Maybe<Scalars['JSON']['output']>;
};

/**
 * The limits that apply to each member of the Workspace. If set in a
 * window's overrides, it replaces the whole perUser of queueLimits.
 */
export type PerUserInput = {
  /**
   * The maximum number of jobs (waiting and running) that one member may
   * have at the same time. This limit is not enforced yet: enforcement will
   * be added in a later version of the operator.
   */
  maxActiveJobs?: InputMaybe<Scalars['Int']['input']>;
  /**
   * The maximum amount of resources that one member may use in total across
   * all of their running jobs, by resource name.
   */
  resources?: InputMaybe<Scalars['JSON']['input']>;
};

/**
 * The namespace containing all CrownLabs related objects of the Tenant.
 * This is the namespace that groups his/her own Instances, together with
 * all the accessory resources (e.g. RBACs, resource quota, network policies,
 * ...) created by the tenant-operator.
 */
export type PersonalNamespace = {
  __typename?: 'PersonalNamespace';
  /** Whether the creation succeeded or not. */
  created: Scalars['Boolean']['output'];
  /** The name of the considered resource. */
  name?: Maybe<Scalars['String']['output']>;
};

/**
 * The namespace containing all CrownLabs related objects of the Tenant.
 * This is the namespace that groups his/her own Instances, together with
 * all the accessory resources (e.g. RBACs, resource quota, network policies,
 * ...) created by the tenant-operator.
 */
export type PersonalNamespaceInput = {
  /** Whether the creation succeeded or not. */
  created: Scalars['Boolean']['input'];
  /** The name of the considered resource. */
  name?: InputMaybe<Scalars['String']['input']>;
};

/** The amount of resources associated with the Tenant's personal workspace. If defined, the personal workspace is enabled. */
export type PersonalWorkspace = {
  __typename?: 'PersonalWorkspace';
  /** The maximum amount of CPU required by this resource set. */
  cpu: Scalars['JSON']['output'];
  /** The maximum amount of disk occupancy required by this resource set. */
  disk?: Maybe<Scalars['JSON']['output']>;
  /** The maximum number of concurrent instances required by this Workspace. */
  instances: Scalars['BigInt']['output'];
  /** The maximum amount of RAM memory required by this resource set. */
  memory: Scalars['JSON']['output'];
  /**
   * Generic map to handle any extended hardware resources (e.g., nvidia.com/gpu, amd.com/gpu)
   * without hardcoding specific vendor keys.
   */
  otherResources?: Maybe<Scalars['JSON']['output']>;
};

/** The amount of resources associated with the Tenant's personal workspace. If defined, the personal workspace is enabled. */
export type PersonalWorkspaceInput = {
  /** The maximum amount of CPU required by this resource set. */
  cpu: Scalars['JSON']['input'];
  /** The maximum amount of disk occupancy required by this resource set. */
  disk?: InputMaybe<Scalars['JSON']['input']>;
  /** The maximum number of concurrent instances required by this Workspace. */
  instances: Scalars['BigInt']['input'];
  /** The maximum amount of RAM memory required by this resource set. */
  memory: Scalars['JSON']['input'];
  /**
   * Generic map to handle any extended hardware resources (e.g., nvidia.com/gpu, amd.com/gpu)
   * without hardcoding specific vendor keys.
   */
  otherResources?: InputMaybe<Scalars['JSON']['input']>;
};

/** PublicServicePort defines the mapping of ports for a service. */
export type Ports2ListItem = {
  __typename?: 'Ports2ListItem';
  /** A friendly name for the port. */
  name: Scalars['String']['output'];
  /** The public port to request. If 0 in spec, a random port from the ephemeral range will be assigned. */
  port: Scalars['Int']['output'];
  /** The port protocol */
  protocol?: Maybe<Protocol>;
  /** The port on the container to target. */
  targetPort: Scalars['Int']['output'];
};

/** PublicServicePort defines the mapping of ports for a service. */
export type Ports2ListItemInput = {
  /** A friendly name for the port. */
  name: Scalars['String']['input'];
  /** The public port to request. If 0 in spec, a random port from the ephemeral range will be assigned. */
  port: Scalars['Int']['input'];
  /** The port protocol */
  protocol?: InputMaybe<Protocol>;
  /** The port on the container to target. */
  targetPort: Scalars['Int']['input'];
};

/** PublicServicePort defines the mapping of ports for a service. */
export type PortsListItem = {
  __typename?: 'PortsListItem';
  /** A friendly name for the port. */
  name: Scalars['String']['output'];
  /** The public port to request. If 0 in spec, a random port from the ephemeral range will be assigned. */
  port: Scalars['Int']['output'];
  /** The port protocol */
  protocol?: Maybe<Protocol>;
  /** The port on the container to target. */
  targetPort: Scalars['Int']['output'];
};

/** PublicServicePort defines the mapping of ports for a service. */
export type PortsListItemInput = {
  /** A friendly name for the port. */
  name: Scalars['String']['input'];
  /** The public port to request. If 0 in spec, a random port from the ephemeral range will be assigned. */
  port: Scalars['Int']['input'];
  /** The port protocol */
  protocol?: InputMaybe<Protocol>;
  /** The port on the container to target. */
  targetPort: Scalars['Int']['input'];
};

export enum Protocol {
  Sctp = 'SCTP',
  Tcp = 'TCP',
  Udp = 'UDP'
}

export type Query = {
  __typename?: 'Query';
  getLabels?: Maybe<Array<Label>>;
  /**
   * read the specified ImageList
   *
   * Equivalent to GET /apis/crownlabs.polito.it/v1alpha1/imagelists/{name}
   */
  itPolitoCrownlabsV1alpha1ImageList?: Maybe<ItPolitoCrownlabsV1alpha1ImageList>;
  /**
   * list objects of kind ImageList
   *
   * Equivalent to GET /apis/crownlabs.polito.it/v1alpha1/imagelists
   */
  itPolitoCrownlabsV1alpha1ImageListList?: Maybe<ItPolitoCrownlabsV1alpha1ImageListList>;
  /**
   * read the specified Workspace
   *
   * Equivalent to GET /apis/crownlabs.polito.it/v1alpha1/workspaces/{name}
   */
  itPolitoCrownlabsV1alpha1Workspace?: Maybe<ItPolitoCrownlabsV1alpha1Workspace>;
  /**
   * list objects of kind Workspace
   *
   * Equivalent to GET /apis/crownlabs.polito.it/v1alpha1/workspaces
   */
  itPolitoCrownlabsV1alpha1WorkspaceList?: Maybe<ItPolitoCrownlabsV1alpha1WorkspaceList>;
  /**
   * read the specified ClusterFlavor
   *
   * Equivalent to GET /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/clusterflavors/{name}
   */
  itPolitoCrownlabsV1alpha2ClusterFlavor?: Maybe<ItPolitoCrownlabsV1alpha2ClusterFlavor>;
  /**
   * list objects of kind ClusterFlavor
   *
   * Equivalent to GET /apis/crownlabs.polito.it/v1alpha2/clusterflavors
   */
  itPolitoCrownlabsV1alpha2ClusterFlavorList?: Maybe<ItPolitoCrownlabsV1alpha2ClusterFlavorList>;
  /**
   * read the specified CrownJob
   *
   * Equivalent to GET /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/crownjobs/{name}
   */
  itPolitoCrownlabsV1alpha2CrownJob?: Maybe<ItPolitoCrownlabsV1alpha2CrownJob>;
  /**
   * list objects of kind CrownJob
   *
   * Equivalent to GET /apis/crownlabs.polito.it/v1alpha2/crownjobs
   */
  itPolitoCrownlabsV1alpha2CrownJobList?: Maybe<ItPolitoCrownlabsV1alpha2CrownJobList>;
  /**
   * read the specified Instance
   *
   * Equivalent to GET /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/instances/{name}
   */
  itPolitoCrownlabsV1alpha2Instance?: Maybe<ItPolitoCrownlabsV1alpha2Instance>;
  /**
   * list objects of kind Instance
   *
   * Equivalent to GET /apis/crownlabs.polito.it/v1alpha2/instances
   */
  itPolitoCrownlabsV1alpha2InstanceList?: Maybe<ItPolitoCrownlabsV1alpha2InstanceList>;
  /**
   * read the specified InstanceSnapshot
   *
   * Equivalent to GET /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/instancesnapshots/{name}
   */
  itPolitoCrownlabsV1alpha2InstanceSnapshot?: Maybe<ItPolitoCrownlabsV1alpha2InstanceSnapshot>;
  /**
   * list objects of kind InstanceSnapshot
   *
   * Equivalent to GET /apis/crownlabs.polito.it/v1alpha2/instancesnapshots
   */
  itPolitoCrownlabsV1alpha2InstanceSnapshotList?: Maybe<ItPolitoCrownlabsV1alpha2InstanceSnapshotList>;
  /**
   * read the specified SharedVolume
   *
   * Equivalent to GET /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/sharedvolumes/{name}
   */
  itPolitoCrownlabsV1alpha2SharedVolume?: Maybe<ItPolitoCrownlabsV1alpha2SharedVolume>;
  /**
   * list objects of kind SharedVolume
   *
   * Equivalent to GET /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/sharedvolumes
   */
  itPolitoCrownlabsV1alpha2SharedVolumeList?: Maybe<ItPolitoCrownlabsV1alpha2SharedVolumeList>;
  /**
   * read the specified Template
   *
   * Equivalent to GET /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/templates/{name}
   */
  itPolitoCrownlabsV1alpha2Template?: Maybe<ItPolitoCrownlabsV1alpha2Template>;
  /**
   * list objects of kind Template
   *
   * Equivalent to GET /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/templates
   */
  itPolitoCrownlabsV1alpha2TemplateList?: Maybe<ItPolitoCrownlabsV1alpha2TemplateList>;
  /**
   * read the specified Tenant
   *
   * Equivalent to GET /apis/crownlabs.polito.it/v1alpha2/tenants/{name}
   */
  itPolitoCrownlabsV1alpha2Tenant?: Maybe<ItPolitoCrownlabsV1alpha2Tenant>;
  /**
   * list objects of kind Tenant
   *
   * Equivalent to GET /apis/crownlabs.polito.it/v1alpha2/tenants
   */
  itPolitoCrownlabsV1alpha2TenantList?: Maybe<ItPolitoCrownlabsV1alpha2TenantList>;
  /**
   * list objects of kind ClusterFlavor
   *
   * Equivalent to GET /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/clusterflavors
   */
  listCrownlabsPolitoItV1alpha2NamespacedClusterFlavor?: Maybe<ItPolitoCrownlabsV1alpha2ClusterFlavorList>;
  /**
   * list objects of kind CrownJob
   *
   * Equivalent to GET /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/crownjobs
   */
  listCrownlabsPolitoItV1alpha2NamespacedCrownJob?: Maybe<ItPolitoCrownlabsV1alpha2CrownJobList>;
  /**
   * list objects of kind Instance
   *
   * Equivalent to GET /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/instances
   */
  listCrownlabsPolitoItV1alpha2NamespacedInstance?: Maybe<ItPolitoCrownlabsV1alpha2InstanceList>;
  /**
   * list objects of kind InstanceSnapshot
   *
   * Equivalent to GET /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/instancesnapshots
   */
  listCrownlabsPolitoItV1alpha2NamespacedInstanceSnapshot?: Maybe<ItPolitoCrownlabsV1alpha2InstanceSnapshotList>;
  /**
   * list objects of kind SharedVolume
   *
   * Equivalent to GET /apis/crownlabs.polito.it/v1alpha2/sharedvolumes
   */
  listCrownlabsPolitoItV1alpha2SharedVolumeForAllNamespaces?: Maybe<ItPolitoCrownlabsV1alpha2SharedVolumeList>;
  /**
   * list objects of kind Template
   *
   * Equivalent to GET /apis/crownlabs.polito.it/v1alpha2/templates
   */
  listCrownlabsPolitoItV1alpha2TemplateForAllNamespaces?: Maybe<ItPolitoCrownlabsV1alpha2TemplateList>;
  /**
   * read status of the specified ImageList
   *
   * Equivalent to GET /apis/crownlabs.polito.it/v1alpha1/imagelists/{name}/status
   */
  readCrownlabsPolitoItV1alpha1ImageListStatus?: Maybe<ItPolitoCrownlabsV1alpha1ImageList>;
  /**
   * read status of the specified Workspace
   *
   * Equivalent to GET /apis/crownlabs.polito.it/v1alpha1/workspaces/{name}/status
   */
  readCrownlabsPolitoItV1alpha1WorkspaceStatus?: Maybe<ItPolitoCrownlabsV1alpha1Workspace>;
  /**
   * read status of the specified CrownJob
   *
   * Equivalent to GET /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/crownjobs/{name}/status
   */
  readCrownlabsPolitoItV1alpha2NamespacedCrownJobStatus?: Maybe<ItPolitoCrownlabsV1alpha2CrownJob>;
  /**
   * read status of the specified InstanceSnapshot
   *
   * Equivalent to GET /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/instancesnapshots/{name}/status
   */
  readCrownlabsPolitoItV1alpha2NamespacedInstanceSnapshotStatus?: Maybe<ItPolitoCrownlabsV1alpha2InstanceSnapshot>;
  /**
   * read status of the specified Instance
   *
   * Equivalent to GET /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/instances/{name}/status
   */
  readCrownlabsPolitoItV1alpha2NamespacedInstanceStatus?: Maybe<ItPolitoCrownlabsV1alpha2Instance>;
  /**
   * read status of the specified SharedVolume
   *
   * Equivalent to GET /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/sharedvolumes/{name}/status
   */
  readCrownlabsPolitoItV1alpha2NamespacedSharedVolumeStatus?: Maybe<ItPolitoCrownlabsV1alpha2SharedVolume>;
  /**
   * read status of the specified Template
   *
   * Equivalent to GET /apis/crownlabs.polito.it/v1alpha2/namespaces/{namespace}/templates/{name}/status
   */
  readCrownlabsPolitoItV1alpha2NamespacedTemplateStatus?: Maybe<ItPolitoCrownlabsV1alpha2Template>;
  /**
   * read status of the specified Tenant
   *
   * Equivalent to GET /apis/crownlabs.polito.it/v1alpha2/tenants/{name}/status
   */
  readCrownlabsPolitoItV1alpha2TenantStatus?: Maybe<ItPolitoCrownlabsV1alpha2Tenant>;
};


export type QueryItPolitoCrownlabsV1alpha1ImageListArgs = {
  name: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
};


export type QueryItPolitoCrownlabsV1alpha1ImageListListArgs = {
  allowWatchBookmarks?: InputMaybe<Scalars['Boolean']['input']>;
  continue?: InputMaybe<Scalars['String']['input']>;
  fieldSelector?: InputMaybe<Scalars['String']['input']>;
  labelSelector?: InputMaybe<Scalars['String']['input']>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
  resourceVersionMatch?: InputMaybe<Scalars['String']['input']>;
  sendInitialEvents?: InputMaybe<Scalars['Boolean']['input']>;
  timeoutSeconds?: InputMaybe<Scalars['Int']['input']>;
  watch?: InputMaybe<Scalars['Boolean']['input']>;
};


export type QueryItPolitoCrownlabsV1alpha1WorkspaceArgs = {
  name: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
};


export type QueryItPolitoCrownlabsV1alpha1WorkspaceListArgs = {
  allowWatchBookmarks?: InputMaybe<Scalars['Boolean']['input']>;
  continue?: InputMaybe<Scalars['String']['input']>;
  fieldSelector?: InputMaybe<Scalars['String']['input']>;
  labelSelector?: InputMaybe<Scalars['String']['input']>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
  resourceVersionMatch?: InputMaybe<Scalars['String']['input']>;
  sendInitialEvents?: InputMaybe<Scalars['Boolean']['input']>;
  timeoutSeconds?: InputMaybe<Scalars['Int']['input']>;
  watch?: InputMaybe<Scalars['Boolean']['input']>;
};


export type QueryItPolitoCrownlabsV1alpha2ClusterFlavorArgs = {
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
};


export type QueryItPolitoCrownlabsV1alpha2ClusterFlavorListArgs = {
  allowWatchBookmarks?: InputMaybe<Scalars['Boolean']['input']>;
  continue?: InputMaybe<Scalars['String']['input']>;
  fieldSelector?: InputMaybe<Scalars['String']['input']>;
  labelSelector?: InputMaybe<Scalars['String']['input']>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
  resourceVersionMatch?: InputMaybe<Scalars['String']['input']>;
  sendInitialEvents?: InputMaybe<Scalars['Boolean']['input']>;
  timeoutSeconds?: InputMaybe<Scalars['Int']['input']>;
  watch?: InputMaybe<Scalars['Boolean']['input']>;
};


export type QueryItPolitoCrownlabsV1alpha2CrownJobArgs = {
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
};


export type QueryItPolitoCrownlabsV1alpha2CrownJobListArgs = {
  allowWatchBookmarks?: InputMaybe<Scalars['Boolean']['input']>;
  continue?: InputMaybe<Scalars['String']['input']>;
  fieldSelector?: InputMaybe<Scalars['String']['input']>;
  labelSelector?: InputMaybe<Scalars['String']['input']>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
  resourceVersionMatch?: InputMaybe<Scalars['String']['input']>;
  sendInitialEvents?: InputMaybe<Scalars['Boolean']['input']>;
  timeoutSeconds?: InputMaybe<Scalars['Int']['input']>;
  watch?: InputMaybe<Scalars['Boolean']['input']>;
};


export type QueryItPolitoCrownlabsV1alpha2InstanceArgs = {
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
};


export type QueryItPolitoCrownlabsV1alpha2InstanceListArgs = {
  allowWatchBookmarks?: InputMaybe<Scalars['Boolean']['input']>;
  continue?: InputMaybe<Scalars['String']['input']>;
  fieldSelector?: InputMaybe<Scalars['String']['input']>;
  labelSelector?: InputMaybe<Scalars['String']['input']>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
  resourceVersionMatch?: InputMaybe<Scalars['String']['input']>;
  sendInitialEvents?: InputMaybe<Scalars['Boolean']['input']>;
  timeoutSeconds?: InputMaybe<Scalars['Int']['input']>;
  watch?: InputMaybe<Scalars['Boolean']['input']>;
};


export type QueryItPolitoCrownlabsV1alpha2InstanceSnapshotArgs = {
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
};


export type QueryItPolitoCrownlabsV1alpha2InstanceSnapshotListArgs = {
  allowWatchBookmarks?: InputMaybe<Scalars['Boolean']['input']>;
  continue?: InputMaybe<Scalars['String']['input']>;
  fieldSelector?: InputMaybe<Scalars['String']['input']>;
  labelSelector?: InputMaybe<Scalars['String']['input']>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
  resourceVersionMatch?: InputMaybe<Scalars['String']['input']>;
  sendInitialEvents?: InputMaybe<Scalars['Boolean']['input']>;
  timeoutSeconds?: InputMaybe<Scalars['Int']['input']>;
  watch?: InputMaybe<Scalars['Boolean']['input']>;
};


export type QueryItPolitoCrownlabsV1alpha2SharedVolumeArgs = {
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
};


export type QueryItPolitoCrownlabsV1alpha2SharedVolumeListArgs = {
  allowWatchBookmarks?: InputMaybe<Scalars['Boolean']['input']>;
  continue?: InputMaybe<Scalars['String']['input']>;
  fieldSelector?: InputMaybe<Scalars['String']['input']>;
  labelSelector?: InputMaybe<Scalars['String']['input']>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
  resourceVersionMatch?: InputMaybe<Scalars['String']['input']>;
  sendInitialEvents?: InputMaybe<Scalars['Boolean']['input']>;
  timeoutSeconds?: InputMaybe<Scalars['Int']['input']>;
  watch?: InputMaybe<Scalars['Boolean']['input']>;
};


export type QueryItPolitoCrownlabsV1alpha2TemplateArgs = {
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
};


export type QueryItPolitoCrownlabsV1alpha2TemplateListArgs = {
  allowWatchBookmarks?: InputMaybe<Scalars['Boolean']['input']>;
  continue?: InputMaybe<Scalars['String']['input']>;
  fieldSelector?: InputMaybe<Scalars['String']['input']>;
  labelSelector?: InputMaybe<Scalars['String']['input']>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
  resourceVersionMatch?: InputMaybe<Scalars['String']['input']>;
  sendInitialEvents?: InputMaybe<Scalars['Boolean']['input']>;
  timeoutSeconds?: InputMaybe<Scalars['Int']['input']>;
  watch?: InputMaybe<Scalars['Boolean']['input']>;
};


export type QueryItPolitoCrownlabsV1alpha2TenantArgs = {
  name: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
};


export type QueryItPolitoCrownlabsV1alpha2TenantListArgs = {
  allowWatchBookmarks?: InputMaybe<Scalars['Boolean']['input']>;
  continue?: InputMaybe<Scalars['String']['input']>;
  fieldSelector?: InputMaybe<Scalars['String']['input']>;
  labelSelector?: InputMaybe<Scalars['String']['input']>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
  resourceVersionMatch?: InputMaybe<Scalars['String']['input']>;
  sendInitialEvents?: InputMaybe<Scalars['Boolean']['input']>;
  timeoutSeconds?: InputMaybe<Scalars['Int']['input']>;
  watch?: InputMaybe<Scalars['Boolean']['input']>;
};


export type QueryListCrownlabsPolitoItV1alpha2NamespacedClusterFlavorArgs = {
  allowWatchBookmarks?: InputMaybe<Scalars['Boolean']['input']>;
  continue?: InputMaybe<Scalars['String']['input']>;
  fieldSelector?: InputMaybe<Scalars['String']['input']>;
  labelSelector?: InputMaybe<Scalars['String']['input']>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
  resourceVersionMatch?: InputMaybe<Scalars['String']['input']>;
  sendInitialEvents?: InputMaybe<Scalars['Boolean']['input']>;
  timeoutSeconds?: InputMaybe<Scalars['Int']['input']>;
  watch?: InputMaybe<Scalars['Boolean']['input']>;
};


export type QueryListCrownlabsPolitoItV1alpha2NamespacedCrownJobArgs = {
  allowWatchBookmarks?: InputMaybe<Scalars['Boolean']['input']>;
  continue?: InputMaybe<Scalars['String']['input']>;
  fieldSelector?: InputMaybe<Scalars['String']['input']>;
  labelSelector?: InputMaybe<Scalars['String']['input']>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
  resourceVersionMatch?: InputMaybe<Scalars['String']['input']>;
  sendInitialEvents?: InputMaybe<Scalars['Boolean']['input']>;
  timeoutSeconds?: InputMaybe<Scalars['Int']['input']>;
  watch?: InputMaybe<Scalars['Boolean']['input']>;
};


export type QueryListCrownlabsPolitoItV1alpha2NamespacedInstanceArgs = {
  allowWatchBookmarks?: InputMaybe<Scalars['Boolean']['input']>;
  continue?: InputMaybe<Scalars['String']['input']>;
  fieldSelector?: InputMaybe<Scalars['String']['input']>;
  labelSelector?: InputMaybe<Scalars['String']['input']>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
  resourceVersionMatch?: InputMaybe<Scalars['String']['input']>;
  sendInitialEvents?: InputMaybe<Scalars['Boolean']['input']>;
  timeoutSeconds?: InputMaybe<Scalars['Int']['input']>;
  watch?: InputMaybe<Scalars['Boolean']['input']>;
};


export type QueryListCrownlabsPolitoItV1alpha2NamespacedInstanceSnapshotArgs = {
  allowWatchBookmarks?: InputMaybe<Scalars['Boolean']['input']>;
  continue?: InputMaybe<Scalars['String']['input']>;
  fieldSelector?: InputMaybe<Scalars['String']['input']>;
  labelSelector?: InputMaybe<Scalars['String']['input']>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
  resourceVersionMatch?: InputMaybe<Scalars['String']['input']>;
  sendInitialEvents?: InputMaybe<Scalars['Boolean']['input']>;
  timeoutSeconds?: InputMaybe<Scalars['Int']['input']>;
  watch?: InputMaybe<Scalars['Boolean']['input']>;
};


export type QueryListCrownlabsPolitoItV1alpha2SharedVolumeForAllNamespacesArgs = {
  allowWatchBookmarks?: InputMaybe<Scalars['Boolean']['input']>;
  continue?: InputMaybe<Scalars['String']['input']>;
  fieldSelector?: InputMaybe<Scalars['String']['input']>;
  labelSelector?: InputMaybe<Scalars['String']['input']>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
  resourceVersionMatch?: InputMaybe<Scalars['String']['input']>;
  sendInitialEvents?: InputMaybe<Scalars['Boolean']['input']>;
  timeoutSeconds?: InputMaybe<Scalars['Int']['input']>;
  watch?: InputMaybe<Scalars['Boolean']['input']>;
};


export type QueryListCrownlabsPolitoItV1alpha2TemplateForAllNamespacesArgs = {
  allowWatchBookmarks?: InputMaybe<Scalars['Boolean']['input']>;
  continue?: InputMaybe<Scalars['String']['input']>;
  fieldSelector?: InputMaybe<Scalars['String']['input']>;
  labelSelector?: InputMaybe<Scalars['String']['input']>;
  limit?: InputMaybe<Scalars['Int']['input']>;
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
  resourceVersionMatch?: InputMaybe<Scalars['String']['input']>;
  sendInitialEvents?: InputMaybe<Scalars['Boolean']['input']>;
  timeoutSeconds?: InputMaybe<Scalars['Int']['input']>;
  watch?: InputMaybe<Scalars['Boolean']['input']>;
};


export type QueryReadCrownlabsPolitoItV1alpha1ImageListStatusArgs = {
  name: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
};


export type QueryReadCrownlabsPolitoItV1alpha1WorkspaceStatusArgs = {
  name: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
};


export type QueryReadCrownlabsPolitoItV1alpha2NamespacedCrownJobStatusArgs = {
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
};


export type QueryReadCrownlabsPolitoItV1alpha2NamespacedInstanceSnapshotStatusArgs = {
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
};


export type QueryReadCrownlabsPolitoItV1alpha2NamespacedInstanceStatusArgs = {
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
};


export type QueryReadCrownlabsPolitoItV1alpha2NamespacedSharedVolumeStatusArgs = {
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
};


export type QueryReadCrownlabsPolitoItV1alpha2NamespacedTemplateStatusArgs = {
  name: Scalars['String']['input'];
  namespace: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
};


export type QueryReadCrownlabsPolitoItV1alpha2TenantStatusArgs = {
  name: Scalars['String']['input'];
  pretty?: InputMaybe<Scalars['String']['input']>;
  resourceVersion?: InputMaybe<Scalars['String']['input']>;
};

/**
 * The limits of the job queue of this Workspace. Its limits field is
 * required here, with at least one resource.
 */
export type QueueLimits = {
  __typename?: 'QueueLimits';
  /**
   * The limits of each job: the most that one job may run (maxRunTime) and
   * ask for (resources). If set in a window's overrides, it replaces the
   * whole jobLimits of queueLimits.
   */
  jobLimits?: Maybe<JobLimits>;
  /**
   * The most that all the jobs of the Workspace may use at the same time, by
   * resource name (e.g., cpu, memory, nvidia.com/gpu), like the limits of a
   * container. It is required in spec.jobOptions.queueLimits, with at least
   * one resource; if absent in a window's overrides, the value in
   * queueLimits applies.
   */
  limits?: Maybe<Scalars['JSON']['output']>;
  /**
   * The limits that apply to each member of the Workspace. If set in a
   * window's overrides, it replaces the whole perUser of queueLimits.
   */
  perUser?: Maybe<PerUser>;
  /**
   * The resources reserved for the jobs of the Workspace, by resource name,
   * like the requests of a container. If absent in queueLimits, nothing is
   * reserved, and the jobs only use resources that other Workspaces are not
   * using; if absent in a window's overrides, the value in queueLimits
   * applies.
   * The operator checks that requests do not exceed limits, on the values in
   * force at each moment.
   */
  requests?: Maybe<Scalars['JSON']['output']>;
};

/**
 * The limits of the job queue of this Workspace. Its limits field is
 * required here, with at least one resource.
 */
export type QueueLimitsInput = {
  /**
   * The limits of each job: the most that one job may run (maxRunTime) and
   * ask for (resources). If set in a window's overrides, it replaces the
   * whole jobLimits of queueLimits.
   */
  jobLimits?: InputMaybe<JobLimitsInput>;
  /**
   * The most that all the jobs of the Workspace may use at the same time, by
   * resource name (e.g., cpu, memory, nvidia.com/gpu), like the limits of a
   * container. It is required in spec.jobOptions.queueLimits, with at least
   * one resource; if absent in a window's overrides, the value in
   * queueLimits applies.
   */
  limits?: InputMaybe<Scalars['JSON']['input']>;
  /**
   * The limits that apply to each member of the Workspace. If set in a
   * window's overrides, it replaces the whole perUser of queueLimits.
   */
  perUser?: InputMaybe<PerUserInput>;
  /**
   * The resources reserved for the jobs of the Workspace, by resource name,
   * like the requests of a container. If absent in queueLimits, nothing is
   * reserved, and the jobs only use resources that other Workspaces are not
   * using; if absent in a window's overrides, the value in queueLimits
   * applies.
   * The operator checks that requests do not exceed limits, on the values in
   * force at each moment.
   */
  requests?: InputMaybe<Scalars['JSON']['input']>;
};

/**
 * The amount of computational resources associated with the environment.
 * For Cluster environments, these resources are assigned to each worker node.
 */
export type Resources = {
  __typename?: 'Resources';
  /** The maximum amount of CPU required by this resource set. */
  cpu: Scalars['BigInt']['output'];
  /** The maximum amount of disk occupancy required by this resource set. */
  disk?: Maybe<Scalars['JSON']['output']>;
  /** The maximum amount of RAM memory required by this resource set. */
  memory: Scalars['JSON']['output'];
  /**
   * Generic map to handle any extended hardware resources (e.g., nvidia.com/gpu, amd.com/gpu)
   * without hardcoding specific vendor keys.
   */
  otherResources?: Maybe<Scalars['JSON']['output']>;
  /**
   * The percentage of reserved CPU cores, ranging between 1 and 100, with
   * respect to the 'CPU' value. Essentially, this corresponds to the 'requests'
   * specified for the actual pod representing the environment.
   */
  reservedCPUPercentage: Scalars['Int']['output'];
};

/**
 * The amount of computational resources associated with the environment.
 * For Cluster environments, these resources are assigned to each worker node.
 */
export type ResourcesInput = {
  /** The maximum amount of CPU required by this resource set. */
  cpu: Scalars['BigInt']['input'];
  /** The maximum amount of disk occupancy required by this resource set. */
  disk?: InputMaybe<Scalars['JSON']['input']>;
  /** The maximum amount of RAM memory required by this resource set. */
  memory: Scalars['JSON']['input'];
  /**
   * Generic map to handle any extended hardware resources (e.g., nvidia.com/gpu, amd.com/gpu)
   * without hardcoding specific vendor keys.
   */
  otherResources?: InputMaybe<Scalars['JSON']['input']>;
  /**
   * The percentage of reserved CPU cores, ranging between 1 and 100, with
   * respect to the 'CPU' value. Essentially, this corresponds to the 'requests'
   * specified for the actual pod representing the environment.
   */
  reservedCPUPercentage: Scalars['Int']['input'];
};

export enum Role {
  Candidate = 'candidate',
  Manager = 'manager',
  User = 'user'
}

/**
 * The namespace that can be freely used by the Tenant to play with Kubernetes.
 * This namespace is created only if the .spec.CreateSandbox flag is true.
 */
export type SandboxNamespace = {
  __typename?: 'SandboxNamespace';
  /** Whether the creation succeeded or not. */
  created: Scalars['Boolean']['output'];
  /** The name of the considered resource. */
  name?: Maybe<Scalars['String']['output']>;
};

/**
 * The namespace that can be freely used by the Tenant to play with Kubernetes.
 * This namespace is created only if the .spec.CreateSandbox flag is true.
 */
export type SandboxNamespaceInput = {
  /** Whether the creation succeeded or not. */
  created: Scalars['Boolean']['input'];
  /** The name of the considered resource. */
  name?: InputMaybe<Scalars['String']['input']>;
};

/** The CPU and memory limits assigned to the kube-scheduler. */
export type SchedulerResources = {
  __typename?: 'SchedulerResources';
  /** The CPU limit assigned to the component. */
  cpu: Scalars['JSON']['output'];
  /** The memory limit assigned to the component. */
  memory: Scalars['JSON']['output'];
};

/** The CPU and memory limits assigned to the kube-scheduler. */
export type SchedulerResourcesInput = {
  /** The CPU limit assigned to the component. */
  cpu: Scalars['JSON']['input'];
  /** The memory limit assigned to the component. */
  memory: Scalars['JSON']['input'];
};

export enum Scope {
  Exam = 'Exam',
  Exercise = 'Exercise',
  Standard = 'Standard'
}

/** The reference of the Shared Volume this Mount Info is related to. */
export type SharedVolume = {
  __typename?: 'SharedVolume';
  /** The name of the resource to be referenced. */
  name: Scalars['String']['output'];
  /**
   * The namespace containing the resource to be referenced. It should be left
   * empty in case of cluster-wide resources.
   */
  namespace?: Maybe<Scalars['String']['output']>;
};

/** The reference of the Shared Volume this Mount Info is related to. */
export type SharedVolumeInput = {
  /** The name of the resource to be referenced. */
  name: Scalars['String']['input'];
  /**
   * The namespace containing the resource to be referenced. It should be left
   * empty in case of cluster-wide resources.
   */
  namespace?: InputMaybe<Scalars['String']['input']>;
};

/** SharedVolumeMountInfo contains mount information for a Shared Volume. */
export type SharedVolumeMountsListItem = {
  __typename?: 'SharedVolumeMountsListItem';
  /** The path the Shared Volume will be mounted in. */
  mountPath: Scalars['String']['output'];
  /** Whether this Shared Volume should be mounted with R/W or R/O permission. */
  readOnly: Scalars['Boolean']['output'];
  /** The reference of the Shared Volume this Mount Info is related to. */
  sharedVolume: SharedVolume;
};

/** SharedVolumeMountInfo contains mount information for a Shared Volume. */
export type SharedVolumeMountsListItemInput = {
  /** The path the Shared Volume will be mounted in. */
  mountPath: Scalars['String']['input'];
  /** Whether this Shared Volume should be mounted with R/W or R/O permission. */
  readOnly: Scalars['Boolean']['input'];
  /** The reference of the Shared Volume this Mount Info is related to. */
  sharedVolume: SharedVolumeInput;
};

/** SharedVolumeSpec is the specification of the desired state of the Shared Volume. */
export type SharedVolumeSpec = {
  __typename?: 'SharedVolumeSpec';
  /** The human-readable name of the Shared Volume. */
  prettyName: Scalars['String']['output'];
  /** The size of the volume. */
  size: Scalars['JSON']['output'];
};

/** SharedVolumeSpec is the specification of the desired state of the Shared Volume. */
export type SharedVolumeSpecInput = {
  /** The human-readable name of the Shared Volume. */
  prettyName: Scalars['String']['input'];
  /** The size of the volume. */
  size: Scalars['JSON']['input'];
};

/** SharedVolumeStatus reflects the most recently observed status of the Shared Volume. */
export type SharedVolumeStatus = {
  __typename?: 'SharedVolumeStatus';
  /** The NFS path. */
  exportPath?: Maybe<Scalars['String']['output']>;
  /** The current phase of the lifecycle of the Shared Volume. */
  phase?: Maybe<SharedVolumeStatusPhase>;
  /** The NFS server address. */
  serverAddress?: Maybe<Scalars['String']['output']>;
};

/** SharedVolumeStatus reflects the most recently observed status of the Shared Volume. */
export type SharedVolumeStatusInput = {
  /** The NFS path. */
  exportPath?: InputMaybe<Scalars['String']['input']>;
  /** The current phase of the lifecycle of the Shared Volume. */
  phase?: InputMaybe<SharedVolumeStatusPhase>;
  /** The NFS server address. */
  serverAddress?: InputMaybe<Scalars['String']['input']>;
};

export enum SharedVolumeStatusPhase {
  Deleting = 'Deleting',
  Error = 'Error',
  Pending = 'Pending',
  Provisioning = 'Provisioning',
  Ready = 'Ready',
  ResourceQuotaExceeded = 'ResourceQuotaExceeded',
  Empty = '_EMPTY_'
}

export enum Status3 {
  False = 'False',
  True = 'True',
  Unknown = 'Unknown'
}

export type Subscription = {
  __typename?: 'Subscription';
  itPolitoCrownlabsV1alpha1ImageListUpdate?: Maybe<ItPolitoCrownlabsV1alpha1ImageListUpdate>;
  itPolitoCrownlabsV1alpha1WorkspaceUpdate?: Maybe<ItPolitoCrownlabsV1alpha1WorkspaceUpdate>;
  itPolitoCrownlabsV1alpha2CrownJobLabelsUpdate?: Maybe<ItPolitoCrownlabsV1alpha2CrownJobUpdate>;
  itPolitoCrownlabsV1alpha2CrownJobUpdate?: Maybe<ItPolitoCrownlabsV1alpha2CrownJobUpdate>;
  itPolitoCrownlabsV1alpha2InstanceLabelsUpdate?: Maybe<ItPolitoCrownlabsV1alpha2InstanceUpdate>;
  itPolitoCrownlabsV1alpha2InstanceSnapshotUpdate?: Maybe<ItPolitoCrownlabsV1alpha2InstanceSnapshotUpdate>;
  itPolitoCrownlabsV1alpha2InstanceUpdate?: Maybe<ItPolitoCrownlabsV1alpha2InstanceUpdate>;
  itPolitoCrownlabsV1alpha2SharedVolumeLabelsUpdate?: Maybe<ItPolitoCrownlabsV1alpha2SharedVolumeUpdate>;
  itPolitoCrownlabsV1alpha2SharedVolumeUpdate?: Maybe<ItPolitoCrownlabsV1alpha2SharedVolumeUpdate>;
  itPolitoCrownlabsV1alpha2TemplateLabelsUpdate?: Maybe<ItPolitoCrownlabsV1alpha2TemplateUpdate>;
  itPolitoCrownlabsV1alpha2TemplateUpdate?: Maybe<ItPolitoCrownlabsV1alpha2TemplateUpdate>;
  itPolitoCrownlabsV1alpha2TenantUpdate?: Maybe<ItPolitoCrownlabsV1alpha2TenantUpdate>;
};


export type SubscriptionItPolitoCrownlabsV1alpha1ImageListUpdateArgs = {
  name?: InputMaybe<Scalars['String']['input']>;
  namespace: Scalars['String']['input'];
};


export type SubscriptionItPolitoCrownlabsV1alpha1WorkspaceUpdateArgs = {
  name?: InputMaybe<Scalars['String']['input']>;
  namespace: Scalars['String']['input'];
};


export type SubscriptionItPolitoCrownlabsV1alpha2CrownJobLabelsUpdateArgs = {
  labelSelector?: InputMaybe<Scalars['String']['input']>;
};


export type SubscriptionItPolitoCrownlabsV1alpha2CrownJobUpdateArgs = {
  name?: InputMaybe<Scalars['String']['input']>;
  namespace: Scalars['String']['input'];
};


export type SubscriptionItPolitoCrownlabsV1alpha2InstanceLabelsUpdateArgs = {
  labelSelector?: InputMaybe<Scalars['String']['input']>;
};


export type SubscriptionItPolitoCrownlabsV1alpha2InstanceSnapshotUpdateArgs = {
  name?: InputMaybe<Scalars['String']['input']>;
  namespace: Scalars['String']['input'];
};


export type SubscriptionItPolitoCrownlabsV1alpha2InstanceUpdateArgs = {
  name?: InputMaybe<Scalars['String']['input']>;
  namespace: Scalars['String']['input'];
};


export type SubscriptionItPolitoCrownlabsV1alpha2SharedVolumeLabelsUpdateArgs = {
  labelSelector?: InputMaybe<Scalars['String']['input']>;
};


export type SubscriptionItPolitoCrownlabsV1alpha2SharedVolumeUpdateArgs = {
  name?: InputMaybe<Scalars['String']['input']>;
  namespace: Scalars['String']['input'];
};


export type SubscriptionItPolitoCrownlabsV1alpha2TemplateLabelsUpdateArgs = {
  labelSelector?: InputMaybe<Scalars['String']['input']>;
};


export type SubscriptionItPolitoCrownlabsV1alpha2TemplateUpdateArgs = {
  name?: InputMaybe<Scalars['String']['input']>;
  namespace: Scalars['String']['input'];
};


export type SubscriptionItPolitoCrownlabsV1alpha2TenantUpdateArgs = {
  name: Scalars['String']['input'];
  namespace?: InputMaybe<Scalars['String']['input']>;
};

/** The reference to the Template to be instantiated. */
export type TemplateCrownlabsPolitoItTemplateRef = {
  __typename?: 'TemplateCrownlabsPolitoItTemplateRef';
  /** The name of the resource to be referenced. */
  name: Scalars['String']['output'];
  /**
   * The namespace containing the resource to be referenced. It should be left
   * empty in case of cluster-wide resources.
   */
  namespace?: Maybe<Scalars['String']['output']>;
  templateWrapper?: Maybe<TemplateWrapper>;
};

/** The reference to the Template to be instantiated. */
export type TemplateCrownlabsPolitoItTemplateRefInput = {
  /** The name of the resource to be referenced. */
  name: Scalars['String']['input'];
  /**
   * The namespace containing the resource to be referenced. It should be left
   * empty in case of cluster-wide resources.
   */
  namespace?: InputMaybe<Scalars['String']['input']>;
};

/** TemplateSpec is the specification of the desired state of the Template. */
export type TemplateSpec = {
  __typename?: 'TemplateSpec';
  /** Whether the Template has the authorization to be Public Exposed or not, using a LoadBalancer service. */
  allowPublicExposure?: Maybe<Scalars['Boolean']['output']>;
  /** Automatic actions to enforce termination policies. */
  cleanup: Cleanup;
  /**
   * The maximum lifetime of an Instance referencing the current Template.
   * Once this period is expired, the Instance may be automatically deleted
   * or stopped to save resources. If set to "never", the instance will not be
   * automatically terminated.
   */
  deleteAfter?: Maybe<Scalars['String']['output']>;
  /** A textual description of the Template. */
  description: Scalars['String']['output'];
  /**
   * The maximum period of time a persistent instance can remain powered off
   * after being stopped for inactivity, before being completely deleted.
   */
  destroyAfterInactivity?: Maybe<Scalars['String']['output']>;
  /**
   * The list of environments (i.e. VMs or containers) that compose the Template.
   * Each environment must have a unique name within the Template.
   */
  environmentList: Array<Maybe<EnvironmentListListItem>>;
  /**
   * The maximum period of inactivity after which an Instance referencing
   * the current Template will be automatically stopped or deleted to
   * save resources.
   */
  inactivityTimeout?: Maybe<Scalars['String']['output']>;
  /**
   * How batch jobs are started from the Instances of this Template.
   * If omitted, no job can be started from this Template.
   */
  job?: Maybe<Job>;
  /**
   * Labels that are used for the selection of the node.
   * They are given by means of a pointer to check the presence of the field.
   * In case it is present, the labels that are chosen are the ones present on the instance
   */
  nodeSelector?: Maybe<Scalars['JSON']['output']>;
  /** The human-readable name of the Template. */
  prettyName: Scalars['String']['output'];
  /** The scope associated with the environments belonging to the template (Standard, Exam, Exercise) */
  scope?: Maybe<Scope>;
  /** The reference to the Workspace this Template belongs to. */
  workspaceCrownlabsPolitoItWorkspaceRef?: Maybe<WorkspaceCrownlabsPolitoItWorkspaceRef>;
};

/** TemplateSpec is the specification of the desired state of the Template. */
export type TemplateSpecInput = {
  /** Whether the Template has the authorization to be Public Exposed or not, using a LoadBalancer service. */
  allowPublicExposure?: InputMaybe<Scalars['Boolean']['input']>;
  /** Automatic actions to enforce termination policies. */
  cleanup: CleanupInput;
  /**
   * The maximum lifetime of an Instance referencing the current Template.
   * Once this period is expired, the Instance may be automatically deleted
   * or stopped to save resources. If set to "never", the instance will not be
   * automatically terminated.
   */
  deleteAfter?: InputMaybe<Scalars['String']['input']>;
  /** A textual description of the Template. */
  description: Scalars['String']['input'];
  /**
   * The maximum period of time a persistent instance can remain powered off
   * after being stopped for inactivity, before being completely deleted.
   */
  destroyAfterInactivity?: InputMaybe<Scalars['String']['input']>;
  /**
   * The list of environments (i.e. VMs or containers) that compose the Template.
   * Each environment must have a unique name within the Template.
   */
  environmentList: Array<InputMaybe<EnvironmentListListItemInput>>;
  /**
   * The maximum period of inactivity after which an Instance referencing
   * the current Template will be automatically stopped or deleted to
   * save resources.
   */
  inactivityTimeout?: InputMaybe<Scalars['String']['input']>;
  /**
   * How batch jobs are started from the Instances of this Template.
   * If omitted, no job can be started from this Template.
   */
  job?: InputMaybe<JobInput>;
  /**
   * Labels that are used for the selection of the node.
   * They are given by means of a pointer to check the presence of the field.
   * In case it is present, the labels that are chosen are the ones present on the instance
   */
  nodeSelector?: InputMaybe<Scalars['JSON']['input']>;
  /** The human-readable name of the Template. */
  prettyName: Scalars['String']['input'];
  /** The scope associated with the environments belonging to the template (Standard, Exam, Exercise) */
  scope?: InputMaybe<Scope>;
  /** The reference to the Workspace this Template belongs to. */
  workspaceCrownlabsPolitoItWorkspaceRef?: InputMaybe<WorkspaceCrownlabsPolitoItWorkspaceRefInput>;
};

export type TemplateWrapper = {
  __typename?: 'TemplateWrapper';
  itPolitoCrownlabsV1alpha2Template?: Maybe<ItPolitoCrownlabsV1alpha2Template>;
};

/** The reference to the Tenant which owns the Instance object. */
export type TenantCrownlabsPolitoItTenantRef = {
  __typename?: 'TenantCrownlabsPolitoItTenantRef';
  /** The name of the resource to be referenced. */
  name: Scalars['String']['output'];
  /**
   * The namespace containing the resource to be referenced. It should be left
   * empty in case of cluster-wide resources.
   */
  namespace?: Maybe<Scalars['String']['output']>;
  tenantV1alpha2Wrapper?: Maybe<TenantV1alpha2Wrapper>;
};

/** The reference to the Tenant which owns the Instance object. */
export type TenantCrownlabsPolitoItTenantRefInput = {
  /** The name of the resource to be referenced. */
  name: Scalars['String']['input'];
  /**
   * The namespace containing the resource to be referenced. It should be left
   * empty in case of cluster-wide resources.
   */
  namespace?: InputMaybe<Scalars['String']['input']>;
};

/** TenantSpec is the specification of the desired state of the Tenant. */
export type TenantSpec = {
  __typename?: 'TenantSpec';
  /** Whether a personal workspace should be created for the tenant */
  createPersonalWorkspace?: Maybe<Scalars['Boolean']['output']>;
  /**
   * Whether a sandbox namespace should be created to allow the Tenant play
   * with Kubernetes.
   */
  createSandbox?: Maybe<Scalars['Boolean']['output']>;
  /**
   * The email associated with the Tenant, which will be used to log-in
   * into the system.
   */
  email: Scalars['String']['output'];
  /** The first name of the Tenant. */
  firstName: Scalars['String']['output'];
  /** The last login timestamp. */
  lastLogin?: Maybe<Scalars['String']['output']>;
  /** The last name of the Tenant. */
  lastName: Scalars['String']['output'];
  /** The amount of resources associated with the Tenant's personal workspace. If defined, the personal workspace is enabled. */
  personalWorkspace?: Maybe<PersonalWorkspace>;
  /**
   * The list of the SSH public keys associated with the Tenant. These will be
   * used to enable to access the remote environments through the SSH protocol.
   */
  publicKeys?: Maybe<Array<Maybe<Scalars['String']['output']>>>;
  /** The amount of resources associated with this Tenant, if defined it overrides the one computed from the workspaces the tenant is enrolled in. */
  quota?: Maybe<TenantSpecQuota>;
  /**
   * The list of the Workspaces the Tenant is subscribed to, along with his/her
   * role in each of them.
   */
  workspaces?: Maybe<Array<Maybe<WorkspacesListItem>>>;
};

/** TenantSpec is the specification of the desired state of the Tenant. */
export type TenantSpecInput = {
  /** Whether a personal workspace should be created for the tenant */
  createPersonalWorkspace?: InputMaybe<Scalars['Boolean']['input']>;
  /**
   * Whether a sandbox namespace should be created to allow the Tenant play
   * with Kubernetes.
   */
  createSandbox?: InputMaybe<Scalars['Boolean']['input']>;
  /**
   * The email associated with the Tenant, which will be used to log-in
   * into the system.
   */
  email: Scalars['String']['input'];
  /** The first name of the Tenant. */
  firstName: Scalars['String']['input'];
  /** The last login timestamp. */
  lastLogin?: InputMaybe<Scalars['String']['input']>;
  /** The last name of the Tenant. */
  lastName: Scalars['String']['input'];
  /** The amount of resources associated with the Tenant's personal workspace. If defined, the personal workspace is enabled. */
  personalWorkspace?: InputMaybe<PersonalWorkspaceInput>;
  /**
   * The list of the SSH public keys associated with the Tenant. These will be
   * used to enable to access the remote environments through the SSH protocol.
   */
  publicKeys?: InputMaybe<Array<InputMaybe<Scalars['String']['input']>>>;
  /** The amount of resources associated with this Tenant, if defined it overrides the one computed from the workspaces the tenant is enrolled in. */
  quota?: InputMaybe<TenantSpecQuotaInput>;
  /**
   * The list of the Workspaces the Tenant is subscribed to, along with his/her
   * role in each of them.
   */
  workspaces?: InputMaybe<Array<InputMaybe<WorkspacesListItemInput>>>;
};

/** The amount of resources associated with this Tenant, if defined it overrides the one computed from the workspaces the tenant is enrolled in. */
export type TenantSpecQuota = {
  __typename?: 'TenantSpecQuota';
  /** The maximum amount of CPU which can be used by this Tenant. */
  cpu: Scalars['JSON']['output'];
  /** The maximum number of concurrent instances which can be created by this Tenant. */
  instances: Scalars['Int']['output'];
  /** The maximum amount of RAM memory which can be used by this Tenant. */
  memory: Scalars['JSON']['output'];
};

/** The amount of resources associated with this Tenant, if defined it overrides the one computed from the workspaces the tenant is enrolled in. */
export type TenantSpecQuotaInput = {
  /** The maximum amount of CPU which can be used by this Tenant. */
  cpu: Scalars['JSON']['input'];
  /** The maximum number of concurrent instances which can be created by this Tenant. */
  instances: Scalars['Int']['input'];
  /** The maximum amount of RAM memory which can be used by this Tenant. */
  memory: Scalars['JSON']['input'];
};

/** TenantStatus reflects the most recently observed status of the Tenant. */
export type TenantStatus = {
  __typename?: 'TenantStatus';
  /**
   * The list of Workspaces that are throwing errors during subscription.
   * This mainly happens if .spec.Workspaces contains references to Workspaces
   * which do not exist.
   */
  failingWorkspaces?: Maybe<Array<Maybe<Scalars['String']['output']>>>;
  /** The status of Keycloak authentication flow */
  keycloak: Keycloak;
  /**
   * The namespace containing all CrownLabs related objects of the Tenant.
   * This is the namespace that groups his/her own Instances, together with
   * all the accessory resources (e.g. RBACs, resource quota, network policies,
   * ...) created by the tenant-operator.
   */
  personalNamespace: PersonalNamespace;
  /** Whether a personal workspace has been created for the tenant. */
  personalWorkspaceCreated: Scalars['Boolean']['output'];
  /** The amount of resources associated with this Tenant, either inherited from the Workspaces in which he/she is enrolled, or manually overridden. */
  quota?: Maybe<TenantStatusQuota>;
  /**
   * Whether all subscriptions and resource creations succeeded or an error
   * occurred. In case of errors, the other status fields provide additional
   * information about which problem occurred.
   * Will be set to true even when personal workspace is intentionally deleted.
   */
  ready: Scalars['Boolean']['output'];
  /**
   * The namespace that can be freely used by the Tenant to play with Kubernetes.
   * This namespace is created only if the .spec.CreateSandbox flag is true.
   */
  sandboxNamespace: SandboxNamespace;
  /**
   * The list of the subscriptions to external services (e.g. Keycloak,
   * ...), indicating for each one whether it succeeded or an error
   * occurred.
   */
  subscriptions?: Maybe<Scalars['JSON']['output']>;
};

/** TenantStatus reflects the most recently observed status of the Tenant. */
export type TenantStatusInput = {
  /**
   * The list of Workspaces that are throwing errors during subscription.
   * This mainly happens if .spec.Workspaces contains references to Workspaces
   * which do not exist.
   */
  failingWorkspaces?: InputMaybe<Array<InputMaybe<Scalars['String']['input']>>>;
  /** The status of Keycloak authentication flow */
  keycloak: KeycloakInput;
  /**
   * The namespace containing all CrownLabs related objects of the Tenant.
   * This is the namespace that groups his/her own Instances, together with
   * all the accessory resources (e.g. RBACs, resource quota, network policies,
   * ...) created by the tenant-operator.
   */
  personalNamespace: PersonalNamespaceInput;
  /** Whether a personal workspace has been created for the tenant. */
  personalWorkspaceCreated: Scalars['Boolean']['input'];
  /** The amount of resources associated with this Tenant, either inherited from the Workspaces in which he/she is enrolled, or manually overridden. */
  quota?: InputMaybe<TenantStatusQuotaInput>;
  /**
   * Whether all subscriptions and resource creations succeeded or an error
   * occurred. In case of errors, the other status fields provide additional
   * information about which problem occurred.
   * Will be set to true even when personal workspace is intentionally deleted.
   */
  ready: Scalars['Boolean']['input'];
  /**
   * The namespace that can be freely used by the Tenant to play with Kubernetes.
   * This namespace is created only if the .spec.CreateSandbox flag is true.
   */
  sandboxNamespace: SandboxNamespaceInput;
  /**
   * The list of the subscriptions to external services (e.g. Keycloak,
   * ...), indicating for each one whether it succeeded or an error
   * occurred.
   */
  subscriptions?: InputMaybe<Scalars['JSON']['input']>;
};

/** The amount of resources associated with this Tenant, either inherited from the Workspaces in which he/she is enrolled, or manually overridden. */
export type TenantStatusQuota = {
  __typename?: 'TenantStatusQuota';
  /** The maximum amount of CPU which can be used by this Tenant. */
  cpu: Scalars['JSON']['output'];
  /** The maximum number of concurrent instances which can be created by this Tenant. */
  instances: Scalars['Int']['output'];
  /** The maximum amount of RAM memory which can be used by this Tenant. */
  memory: Scalars['JSON']['output'];
};

/** The amount of resources associated with this Tenant, either inherited from the Workspaces in which he/she is enrolled, or manually overridden. */
export type TenantStatusQuotaInput = {
  /** The maximum amount of CPU which can be used by this Tenant. */
  cpu: Scalars['JSON']['input'];
  /** The maximum number of concurrent instances which can be created by this Tenant. */
  instances: Scalars['Int']['input'];
  /** The maximum amount of RAM memory which can be used by this Tenant. */
  memory: Scalars['JSON']['input'];
};

export type TenantV1alpha2Wrapper = {
  __typename?: 'TenantV1alpha2Wrapper';
  itPolitoCrownlabsV1alpha2Tenant?: Maybe<ItPolitoCrownlabsV1alpha2Tenant>;
};

export enum UpdateType {
  Added = 'ADDED',
  Deleted = 'DELETED',
  Modified = 'MODIFIED'
}

/**
 * Whether the Tenant has successfully been created in Keycloak.
 * This is set to true only if the Tenant has been created in Keycloak
 */
export type UserCreated = {
  __typename?: 'UserCreated';
  /** Whether the creation succeeded or not. */
  created: Scalars['Boolean']['output'];
  /** The name of the considered resource. */
  name?: Maybe<Scalars['String']['output']>;
};

/**
 * Whether the Tenant has successfully been created in Keycloak.
 * This is set to true only if the Tenant has been created in Keycloak
 */
export type UserCreatedInput = {
  /** Whether the creation succeeded or not. */
  created: Scalars['Boolean']['input'];
  /** The name of the considered resource. */
  name?: InputMaybe<Scalars['String']['input']>;
};

/** ImageVersionDetails describes metadata for one image version. */
export type VersionDetailsListItem = {
  __typename?: 'VersionDetailsListItem';
  /** The corresponding entry in versions, or an empty string for an unversioned artifact. */
  version: Scalars['String']['output'];
  /**
   * The snapshot volume capacity as a Kubernetes quantity, for example "10Gi".
   * Omitted when unknown; this is not the compressed image size in a registry.
   */
  volumeSize?: Maybe<Scalars['String']['output']>;
};

/** ImageVersionDetails describes metadata for one image version. */
export type VersionDetailsListItemInput = {
  /** The corresponding entry in versions, or an empty string for an unversioned artifact. */
  version: Scalars['String']['input'];
  /**
   * The snapshot volume capacity as a Kubernetes quantity, for example "10Gi".
   * Omitted when unknown; this is not the compressed image size in a registry.
   */
  volumeSize?: InputMaybe<Scalars['String']['input']>;
};

/** The specification of the worker nodes of the cluster. */
export type Workers = {
  __typename?: 'Workers';
  /** WorkerImage is the OCI container disk image used for worker nodes. */
  workerImage: Scalars['String']['output'];
};

/** The specification of the worker nodes of the cluster. */
export type WorkersInput = {
  /** WorkerImage is the OCI container disk image used for worker nodes. */
  workerImage: Scalars['String']['input'];
};

/** The reference to the Workspace this Template belongs to. */
export type WorkspaceCrownlabsPolitoItWorkspaceRef = {
  __typename?: 'WorkspaceCrownlabsPolitoItWorkspaceRef';
  /** The name of the resource to be referenced. */
  name: Scalars['String']['output'];
  /**
   * The namespace containing the resource to be referenced. It should be left
   * empty in case of cluster-wide resources.
   */
  namespace?: Maybe<Scalars['String']['output']>;
};

/** The reference to the Workspace this Template belongs to. */
export type WorkspaceCrownlabsPolitoItWorkspaceRefInput = {
  /** The name of the resource to be referenced. */
  name: Scalars['String']['input'];
  /**
   * The namespace containing the resource to be referenced. It should be left
   * empty in case of cluster-wide resources.
   */
  namespace?: InputMaybe<Scalars['String']['input']>;
};

/** WorkspaceSpec is the specification of the desired state of the Workspace. */
export type WorkspaceSpec = {
  __typename?: 'WorkspaceSpec';
  /** AutoEnroll capability definition. If omitted, no autoenroll features will be added. */
  autoEnroll?: Maybe<AutoEnroll>;
  /**
   * The batch jobs ("Run job") of the members of this Workspace: their
   * priority and the limits of their queue.
   * If omitted, no job can be run in this Workspace.
   */
  jobOptions?: Maybe<JobOptions>;
  /** The human-readable name of the Workspace. */
  prettyName: Scalars['String']['output'];
  /** The amount of resources associated with this workspace, and inherited by enrolled tenants. */
  quota: WorkspaceSpecQuota;
};

/** WorkspaceSpec is the specification of the desired state of the Workspace. */
export type WorkspaceSpecInput = {
  /** AutoEnroll capability definition. If omitted, no autoenroll features will be added. */
  autoEnroll?: InputMaybe<AutoEnroll>;
  /**
   * The batch jobs ("Run job") of the members of this Workspace: their
   * priority and the limits of their queue.
   * If omitted, no job can be run in this Workspace.
   */
  jobOptions?: InputMaybe<JobOptionsInput>;
  /** The human-readable name of the Workspace. */
  prettyName: Scalars['String']['input'];
  /** The amount of resources associated with this workspace, and inherited by enrolled tenants. */
  quota: WorkspaceSpecQuotaInput;
};

/** The amount of resources associated with this workspace, and inherited by enrolled tenants. */
export type WorkspaceSpecQuota = {
  __typename?: 'WorkspaceSpecQuota';
  /** The maximum amount of CPU required by this resource set. */
  cpu: Scalars['BigInt']['output'];
  /** The maximum amount of disk occupancy required by this resource set. */
  disk?: Maybe<Scalars['JSON']['output']>;
  /** The maximum number of concurrent instances required by this Workspace. */
  instances: Scalars['BigInt']['output'];
  /** The maximum amount of RAM memory required by this resource set. */
  memory: Scalars['JSON']['output'];
  /**
   * Generic map to handle any extended hardware resources (e.g., nvidia.com/gpu, amd.com/gpu)
   * without hardcoding specific vendor keys.
   */
  otherResources?: Maybe<Scalars['JSON']['output']>;
};

/** The amount of resources associated with this workspace, and inherited by enrolled tenants. */
export type WorkspaceSpecQuotaInput = {
  /** The maximum amount of CPU required by this resource set. */
  cpu: Scalars['BigInt']['input'];
  /** The maximum amount of disk occupancy required by this resource set. */
  disk?: InputMaybe<Scalars['JSON']['input']>;
  /** The maximum number of concurrent instances required by this Workspace. */
  instances: Scalars['BigInt']['input'];
  /** The maximum amount of RAM memory required by this resource set. */
  memory: Scalars['JSON']['input'];
  /**
   * Generic map to handle any extended hardware resources (e.g., nvidia.com/gpu, amd.com/gpu)
   * without hardcoding specific vendor keys.
   */
  otherResources?: InputMaybe<Scalars['JSON']['input']>;
};

/** WorkspaceStatus reflects the most recently observed status of the Workspace. */
export type WorkspaceStatus = {
  __typename?: 'WorkspaceStatus';
  /**
   * The latest available observations of the state of the Workspace.
   * The operator sets the condition of type QueueReady, about the job queue
   * of the Workspace: True if the job queue exists and its requests fit in
   * the job capacity; False, with a reason and a message, if it could not
   * be created or grown (e.g., the requests of all the queues would exceed
   * the job capacity). In that case the Workspace itself is still created.
   */
  conditions?: Maybe<Array<Maybe<ConditionsListItem>>>;
  /**
   * The namespace containing all CrownLabs related objects of the Workspace.
   * This is the namespace that groups multiple related templates, together
   * with all the accessory resources (e.g. RBACs) created by the tenant
   * operator.
   */
  namespace?: Maybe<Namespace>;
  /**
   * Whether all subscriptions and resource creations succeeded or an error
   * occurred. In case of errors, the other status fields provide additional
   * information about which problem occurred.
   */
  ready?: Maybe<Scalars['Boolean']['output']>;
  /**
   * The list of the subscriptions to external services (e.g. Keycloak,
   * ...), indicating for each one whether it succeeded or an error
   * occurred.
   */
  subscription?: Maybe<Scalars['JSON']['output']>;
};

/** WorkspaceStatus reflects the most recently observed status of the Workspace. */
export type WorkspaceStatusInput = {
  /**
   * The latest available observations of the state of the Workspace.
   * The operator sets the condition of type QueueReady, about the job queue
   * of the Workspace: True if the job queue exists and its requests fit in
   * the job capacity; False, with a reason and a message, if it could not
   * be created or grown (e.g., the requests of all the queues would exceed
   * the job capacity). In that case the Workspace itself is still created.
   */
  conditions?: InputMaybe<Array<InputMaybe<ConditionsListItemInput>>>;
  /**
   * The namespace containing all CrownLabs related objects of the Workspace.
   * This is the namespace that groups multiple related templates, together
   * with all the accessory resources (e.g. RBACs) created by the tenant
   * operator.
   */
  namespace?: InputMaybe<NamespaceInput>;
  /**
   * Whether all subscriptions and resource creations succeeded or an error
   * occurred. In case of errors, the other status fields provide additional
   * information about which problem occurred.
   */
  ready?: InputMaybe<Scalars['Boolean']['input']>;
  /**
   * The list of the subscriptions to external services (e.g. Keycloak,
   * ...), indicating for each one whether it succeeded or an error
   * occurred.
   */
  subscription?: InputMaybe<Scalars['JSON']['input']>;
};

export type WorkspaceWrapperTenantV1alpha2 = {
  __typename?: 'WorkspaceWrapperTenantV1alpha2';
  itPolitoCrownlabsV1alpha1Workspace?: Maybe<ItPolitoCrownlabsV1alpha1Workspace>;
};

/**
 * TenantWorkspaceEntry contains the information regarding one of the Workspaces
 * the Tenant is subscribed to, including his/her role.
 */
export type WorkspacesListItem = {
  __typename?: 'WorkspacesListItem';
  /**
   * The name of the Kueue WorkloadPriorityClass assigned to the jobs of the
   * Tenant in this Workspace. If empty, the priorityClass set in the
   * jobPolicy of the Workspace applies.
   */
  jobPriorityClass?: Maybe<Scalars['String']['output']>;
  /** The Workspace the Tenant is subscribed to. */
  name: Scalars['String']['output'];
  /** The role of the Tenant in the context of the Workspace. */
  role: Role;
  workspaceWrapperTenantV1alpha2?: Maybe<WorkspaceWrapperTenantV1alpha2>;
};

/**
 * TenantWorkspaceEntry contains the information regarding one of the Workspaces
 * the Tenant is subscribed to, including his/her role.
 */
export type WorkspacesListItemInput = {
  /**
   * The name of the Kueue WorkloadPriorityClass assigned to the jobs of the
   * Tenant in this Workspace. If empty, the priorityClass set in the
   * jobPolicy of the Workspace applies.
   */
  jobPriorityClass?: InputMaybe<Scalars['String']['input']>;
  /** The Workspace the Tenant is subscribed to. */
  name: Scalars['String']['input'];
  /** The role of the Tenant in the context of the Workspace. */
  role: Role;
};

export type WorkspaceImageFieldsFragment = { __typename?: 'ItPolitoCrownlabsV1alpha2InstanceSnapshot', metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null, namespace?: string | null, uid?: string | null, creationTimestamp?: string | null, generation?: any | null, labels?: any | null } | null, spec?: { __typename?: 'InstanceSnapshotSpec', environment: string, imageName?: string | null, description?: string | null, instanceRef: { __typename?: 'InstanceSnapshotSpecInstanceRef', name: string, namespace?: string | null } } | null, status?: { __typename?: 'InstanceSnapshotStatus', phase: InstanceSnapshotStatusPhase, artifact?: { __typename?: 'Artifact', volumeSize: any, dataVolumeRef: { __typename?: 'DataVolumeRef', name: string, namespace?: string | null } } | null, conditions?: Array<{ __typename?: 'Conditions2ListItem', type: string, status: Status3, reason: string, message: string, observedGeneration?: any | null, lastTransitionTime: string } | null> | null } | null };

export type ApplyInstanceMutationVariables = Exact<{
  instanceId: Scalars['String']['input'];
  tenantNamespace: Scalars['String']['input'];
  patchJson: Scalars['String']['input'];
  manager: Scalars['String']['input'];
}>;


export type ApplyInstanceMutation = { __typename?: 'Mutation', applyInstance?: { __typename?: 'ItPolitoCrownlabsV1alpha2Instance', spec?: { __typename?: 'InstanceSpec', running?: boolean | null, prettyName?: string | null, publicExposure?: { __typename?: 'InstanceSpecPublicExposure', ports: Array<{ __typename?: 'PortsListItem', name: string, port: number, protocol?: Protocol | null, targetPort: number } | null> } | null } | null } | null };

export type ApplySharedVolumeMutationVariables = Exact<{
  workspaceNamespace: Scalars['String']['input'];
  name: Scalars['String']['input'];
  patchJson: Scalars['String']['input'];
  manager: Scalars['String']['input'];
}>;


export type ApplySharedVolumeMutation = { __typename?: 'Mutation', applySharedVolume?: { __typename?: 'ItPolitoCrownlabsV1alpha2SharedVolume', spec?: { __typename?: 'SharedVolumeSpec', prettyName: string, size: any } | null, metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null, namespace?: string | null } | null, status?: { __typename?: 'SharedVolumeStatus', phase?: SharedVolumeStatusPhase | null } | null } | null };

export type ApplyTemplateMutationVariables = Exact<{
  templateId: Scalars['String']['input'];
  workspaceNamespace: Scalars['String']['input'];
  patchJson: Scalars['String']['input'];
  manager: Scalars['String']['input'];
}>;


export type ApplyTemplateMutation = { __typename?: 'Mutation', applyTemplate?: { __typename?: 'ItPolitoCrownlabsV1alpha2Template', spec?: { __typename?: 'TemplateSpec', description: string, name: string, environmentList: Array<{ __typename?: 'EnvironmentListListItem', name: string, guiEnabled?: boolean | null, persistent?: boolean | null, image: string, environmentType: EnvironmentType, rewriteURL?: boolean | null, resources: { __typename?: 'Resources', cpu: any, disk?: any | null, memory: any, reservedCPUPercentage: number, otherResources?: any | null }, sharedVolumeMounts?: Array<{ __typename?: 'SharedVolumeMountsListItem', mountPath: string, readOnly: boolean, sharedVolume: { __typename?: 'SharedVolume', namespace?: string | null, name: string } } | null> | null } | null> } | null, metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', id?: string | null } | null } | null };

export type ApplyTemplateJsonPatchMutationVariables = Exact<{
  templateId: Scalars['String']['input'];
  workspaceNamespace: Scalars['String']['input'];
  patchJson: Scalars['String']['input'];
  manager: Scalars['String']['input'];
}>;


export type ApplyTemplateJsonPatchMutation = { __typename?: 'Mutation', applyTemplate?: { __typename?: 'ItPolitoCrownlabsV1alpha2Template', spec?: { __typename?: 'TemplateSpec', prettyName: string, description: string, job?: { __typename?: 'Job', environmentName: string, editable?: boolean | null, args?: Array<string | null> | null, maxRunTime?: string | null, resources?: any | null } | null, environmentList: Array<{ __typename?: 'EnvironmentListListItem', name: string, guiEnabled?: boolean | null, persistent?: boolean | null, image: string, disableControls?: boolean | null, rewriteURL?: boolean | null, storageClassName?: string | null, mountMyDriveVolume: boolean, environmentType: EnvironmentType, containerStartupOptions?: { __typename?: 'ContainerStartupOptions', sourceArchiveURL?: string | null, contentPath?: string | null, startupArgs?: Array<string | null> | null, enforceWorkdir?: boolean | null } | null, resources: { __typename?: 'Resources', cpu: any, disk?: any | null, memory: any, reservedCPUPercentage: number, otherResources?: any | null }, sharedVolumeMounts?: Array<{ __typename?: 'SharedVolumeMountsListItem', mountPath: string, readOnly: boolean, sharedVolume: { __typename?: 'SharedVolume', namespace?: string | null, name: string } } | null> | null } | null> } | null, metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null } | null } | null };

export type ApplyTenantMutationVariables = Exact<{
  tenantId: Scalars['String']['input'];
  patchJson: Scalars['String']['input'];
  manager: Scalars['String']['input'];
}>;


export type ApplyTenantMutation = { __typename?: 'Mutation', applyTenant?: { __typename?: 'ItPolitoCrownlabsV1alpha2Tenant', metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null } | null, spec?: { __typename?: 'TenantSpec', firstName: string, lastName: string, email: string, lastLogin?: string | null, workspaces?: Array<{ __typename?: 'WorkspacesListItem', role: Role, name: string } | null> | null } | null } | null };

export type ApplyTenantJsonPatchJsonMutationVariables = Exact<{
  tenantId: Scalars['String']['input'];
  patchJson: Scalars['String']['input'];
  manager: Scalars['String']['input'];
}>;


export type ApplyTenantJsonPatchJsonMutation = { __typename?: 'Mutation', applyTenant?: { __typename?: 'ItPolitoCrownlabsV1alpha2Tenant', metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null } | null, spec?: { __typename?: 'TenantSpec', firstName: string, lastName: string, email: string, lastLogin?: string | null, workspaces?: Array<{ __typename?: 'WorkspacesListItem', role: Role, name: string } | null> | null } | null } | null };

export type ApplyWorkspaceMutationVariables = Exact<{
  name: Scalars['String']['input'];
  patchJson: Scalars['String']['input'];
  manager: Scalars['String']['input'];
}>;


export type ApplyWorkspaceMutation = { __typename?: 'Mutation', applyWorkspace?: { __typename?: 'ItPolitoCrownlabsV1alpha1Workspace', metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null, namespace?: string | null } | null, spec?: { __typename?: 'WorkspaceSpec', prettyName: string, autoEnroll?: AutoEnroll | null, quota: { __typename?: 'WorkspaceSpecQuota', cpu: any, memory: any, instances: any, disk?: any | null, otherResources?: any | null } } | null } | null };

export type CopyTemplateMutationVariables = Exact<{
  workspaceNamespace: Scalars['String']['input'];
  template: ItPolitoCrownlabsV1alpha2TemplateInput;
}>;


export type CopyTemplateMutation = { __typename?: 'Mutation', copiedTemplate?: { __typename?: 'ItPolitoCrownlabsV1alpha2Template', metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null, namespace?: string | null } | null } | null };

export type CreateCrownJobMutationVariables = Exact<{
  tenantNamespace: Scalars['String']['input'];
  instance: Scalars['String']['input'];
  prettyName?: InputMaybe<Scalars['String']['input']>;
  args?: InputMaybe<Array<InputMaybe<Scalars['String']['input']>> | InputMaybe<Scalars['String']['input']>>;
  maxRunTime?: InputMaybe<Scalars['String']['input']>;
  generateName?: InputMaybe<Scalars['String']['input']>;
}>;


export type CreateCrownJobMutation = { __typename?: 'Mutation', createdCrownJob?: { __typename?: 'ItPolitoCrownlabsV1alpha2CrownJob', metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null, namespace?: string | null, creationTimestamp?: string | null } | null, spec: { __typename?: 'CrownJobSpec', instance: string, prettyName?: string | null, args?: Array<string | null> | null, maxRunTime?: string | null } } | null };

export type CreateInstanceMutationVariables = Exact<{
  tenantNamespace: Scalars['String']['input'];
  templateId: Scalars['String']['input'];
  workspaceNamespace: Scalars['String']['input'];
  tenantId: Scalars['String']['input'];
  generateName?: InputMaybe<Scalars['String']['input']>;
  nodeSelector?: InputMaybe<Scalars['JSON']['input']>;
}>;


export type CreateInstanceMutation = { __typename?: 'Mutation', createdInstance?: { __typename?: 'ItPolitoCrownlabsV1alpha2Instance', metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null, namespace?: string | null, creationTimestamp?: string | null, labels?: any | null } | null, status?: { __typename?: 'InstanceStatus', phase?: InstanceStatusPhase | null, url?: string | null, nodeName?: string | null, nodeSelector?: any | null, environments?: Array<{ __typename?: 'EnvironmentsListItem', name: string, phase?: EnvironmentsListItemPhase | null, ip?: string | null, initialReadyTime?: string | null } | null> | null } | null, spec?: { __typename?: 'InstanceSpec', running?: boolean | null, prettyName?: string | null, nodeSelector?: any | null, templateCrownlabsPolitoItTemplateRef: { __typename?: 'TemplateCrownlabsPolitoItTemplateRef', name: string, namespace?: string | null, templateWrapper?: { __typename?: 'TemplateWrapper', itPolitoCrownlabsV1alpha2Template?: { __typename?: 'ItPolitoCrownlabsV1alpha2Template', spec?: { __typename?: 'TemplateSpec', prettyName: string, description: string, job?: { __typename?: 'Job', environmentName: string, editable?: boolean | null, args?: Array<string | null> | null, maxRunTime?: string | null, resources?: any | null } | null, environmentList: Array<{ __typename?: 'EnvironmentListListItem', name: string, guiEnabled?: boolean | null, persistent?: boolean | null, environmentType: EnvironmentType } | null> } | null } | null } | null } } | null } | null };

export type CreateSharedVolumeMutationVariables = Exact<{
  workspaceNamespace: Scalars['String']['input'];
  prettyName: Scalars['String']['input'];
  size: Scalars['JSON']['input'];
  generateName?: InputMaybe<Scalars['String']['input']>;
}>;


export type CreateSharedVolumeMutation = { __typename?: 'Mutation', createdSharedVolume?: { __typename?: 'ItPolitoCrownlabsV1alpha2SharedVolume', metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null, namespace?: string | null } | null, spec?: { __typename?: 'SharedVolumeSpec', prettyName: string, size: any } | null, status?: { __typename?: 'SharedVolumeStatus', phase?: SharedVolumeStatusPhase | null } | null } | null };

export type CreateTemplateMutationVariables = Exact<{
  workspaceId: Scalars['String']['input'];
  workspaceNamespace: Scalars['String']['input'];
  templateName: Scalars['String']['input'];
  environmentList: Array<EnvironmentListListItemInput> | EnvironmentListListItemInput;
  templateId?: InputMaybe<Scalars['String']['input']>;
  cleanupDeleteAfterCreation: Scalars['String']['input'];
  descriptionTemplate: Scalars['String']['input'];
  cleanupStopAfterInactivity: Scalars['String']['input'];
  cleanupDeleteAfterInactivity: Scalars['String']['input'];
  allowPublicExposure?: InputMaybe<Scalars['Boolean']['input']>;
  nodeSelector?: InputMaybe<Scalars['JSON']['input']>;
  job?: InputMaybe<JobInput>;
}>;


export type CreateTemplateMutation = { __typename?: 'Mutation', createdTemplate?: { __typename?: 'ItPolitoCrownlabsV1alpha2Template', spec?: { __typename?: 'TemplateSpec', prettyName: string, description: string, allowPublicExposure?: boolean | null, nodeSelector?: any | null, cleanup: { __typename?: 'Cleanup', deleteAfterCreation: string, stopAfterInactivity: string, deleteAfterInactivity: string }, job?: { __typename?: 'Job', environmentName: string, editable?: boolean | null, args?: Array<string | null> | null, maxRunTime?: string | null, resources?: any | null } | null, environmentList: Array<{ __typename?: 'EnvironmentListListItem', name: string, guiEnabled?: boolean | null, persistent?: boolean | null, resources: { __typename?: 'Resources', cpu: any, disk?: any | null, memory: any, otherResources?: any | null, reservedCPUPercentage: number } } | null> } | null, metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null, namespace?: string | null } | null } | null };

export type CreateWorkspaceMutationVariables = Exact<{
  name: Scalars['String']['input'];
  prettyName: Scalars['String']['input'];
  autoEnroll?: InputMaybe<AutoEnroll>;
  cpu: Scalars['BigInt']['input'];
  memory: Scalars['JSON']['input'];
  disk?: InputMaybe<Scalars['JSON']['input']>;
  otherResources?: InputMaybe<Scalars['JSON']['input']>;
  labels: Scalars['JSON']['input'];
  instances: Scalars['BigInt']['input'];
}>;


export type CreateWorkspaceMutation = { __typename?: 'Mutation', createdWorkspace?: { __typename?: 'ItPolitoCrownlabsV1alpha1Workspace', spec?: { __typename?: 'WorkspaceSpec', prettyName: string, autoEnroll?: AutoEnroll | null, quota: { __typename?: 'WorkspaceSpecQuota', cpu: any, memory: any, instances: any, disk?: any | null, otherResources?: any | null } } | null, metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null, namespace?: string | null } | null } | null };

export type CreateWorkspaceImageMutationVariables = Exact<{
  destinationNamespace: Scalars['String']['input'];
  sourceInstanceName: Scalars['String']['input'];
  sourceInstanceNamespace: Scalars['String']['input'];
  environmentName: Scalars['String']['input'];
  imageName: Scalars['String']['input'];
  resourceName: Scalars['String']['input'];
  snapshotLabels: Scalars['JSON']['input'];
  description?: InputMaybe<Scalars['String']['input']>;
}>;


export type CreateWorkspaceImageMutation = { __typename?: 'Mutation', createdImage?: { __typename?: 'ItPolitoCrownlabsV1alpha2InstanceSnapshot', metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null, namespace?: string | null, uid?: string | null, creationTimestamp?: string | null, generation?: any | null, labels?: any | null } | null, spec?: { __typename?: 'InstanceSnapshotSpec', environment: string, imageName?: string | null, description?: string | null, instanceRef: { __typename?: 'InstanceSnapshotSpecInstanceRef', name: string, namespace?: string | null } } | null, status?: { __typename?: 'InstanceSnapshotStatus', phase: InstanceSnapshotStatusPhase, artifact?: { __typename?: 'Artifact', volumeSize: any } | null, conditions?: Array<{ __typename?: 'Conditions2ListItem', type: string, status: Status3, reason: string, message: string, observedGeneration?: any | null, lastTransitionTime: string } | null> | null } | null } | null };

export type DeleteCrownJobMutationVariables = Exact<{
  tenantNamespace: Scalars['String']['input'];
  name: Scalars['String']['input'];
}>;


export type DeleteCrownJobMutation = { __typename?: 'Mutation', deletedCrownJob?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1Status', kind?: string | null } | null };

export type DeleteInstanceMutationVariables = Exact<{
  tenantNamespace: Scalars['String']['input'];
  instanceId: Scalars['String']['input'];
}>;


export type DeleteInstanceMutation = { __typename?: 'Mutation', deletedInstance?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1Status', kind?: string | null } | null };

export type DeleteLabelSelectorInstancesMutationVariables = Exact<{
  tenantNamespace: Scalars['String']['input'];
  labels?: InputMaybe<Scalars['String']['input']>;
}>;


export type DeleteLabelSelectorInstancesMutation = { __typename?: 'Mutation', deleteLabelSelectorInstances?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1Status', kind?: string | null } | null };

export type DeleteSharedVolumeMutationVariables = Exact<{
  workspaceNamespace: Scalars['String']['input'];
  name: Scalars['String']['input'];
}>;


export type DeleteSharedVolumeMutation = { __typename?: 'Mutation', deleteCrownlabsPolitoItV1alpha2NamespacedSharedVolume?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1Status', kind?: string | null } | null };

export type DeleteTemplateMutationVariables = Exact<{
  workspaceNamespace: Scalars['String']['input'];
  templateId: Scalars['String']['input'];
}>;


export type DeleteTemplateMutation = { __typename?: 'Mutation', deletedTemplate?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1Status', kind?: string | null } | null };

export type DeleteTenantMutationVariables = Exact<{
  name: Scalars['String']['input'];
}>;


export type DeleteTenantMutation = { __typename?: 'Mutation', deleteCrownlabsPolitoItV1alpha2Tenant?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1Status', kind?: string | null } | null };

export type DeleteWorkspaceMutationVariables = Exact<{
  name: Scalars['String']['input'];
}>;


export type DeleteWorkspaceMutation = { __typename?: 'Mutation', deletedWorkspace?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1Status', kind?: string | null } | null };

export type DeleteWorkspaceImageMutationVariables = Exact<{
  workspaceNamespace: Scalars['String']['input'];
  imageName: Scalars['String']['input'];
}>;


export type DeleteWorkspaceImageMutation = { __typename?: 'Mutation', deletedImage?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1Status', kind?: string | null } | null };

export type AllTemplatesQueryVariables = Exact<{ [key: string]: never; }>;


export type AllTemplatesQuery = { __typename?: 'Query', allTemplates?: { __typename?: 'ItPolitoCrownlabsV1alpha2TemplateList', items: Array<{ __typename?: 'ItPolitoCrownlabsV1alpha2Template', metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null, namespace?: string | null } | null } | null> } | null };

export type CrownJobsQueryVariables = Exact<{
  tenantNamespace: Scalars['String']['input'];
}>;


export type CrownJobsQuery = { __typename?: 'Query', crownJobList?: { __typename?: 'ItPolitoCrownlabsV1alpha2CrownJobList', crownJobs: Array<{ __typename?: 'ItPolitoCrownlabsV1alpha2CrownJob', metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null, namespace?: string | null, creationTimestamp?: string | null, deletionTimestamp?: string | null } | null, spec: { __typename?: 'CrownJobSpec', instance: string, prettyName?: string | null, args?: Array<string | null> | null, maxRunTime?: string | null }, status?: { __typename?: 'CrownJobStatus', phase?: CrownJobStatusPhase | null, reason?: string | null, message?: string | null, queuePosition?: number | null, deadline?: string | null, runFolder?: string | null } | null } | null> } | null };

export type ImageListQueryVariables = Exact<{
  name: Scalars['String']['input'];
}>;


export type ImageListQuery = { __typename?: 'Query', imageList?: { __typename?: 'ItPolitoCrownlabsV1alpha1ImageList', metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null } | null, spec?: { __typename?: 'ImageListSpec', projectBaseName?: string | null, registryName: string, images: Array<{ __typename?: 'ImagesListItem', name: string, versions: Array<string | null>, versionDetails?: Array<{ __typename?: 'VersionDetailsListItem', version: string, volumeSize?: string | null } | null> | null } | null> } | null } | null };

export type OwnedInstancesQueryVariables = Exact<{
  tenantNamespace: Scalars['String']['input'];
}>;


export type OwnedInstancesQuery = { __typename?: 'Query', instanceList?: { __typename?: 'ItPolitoCrownlabsV1alpha2InstanceList', instances: Array<{ __typename?: 'ItPolitoCrownlabsV1alpha2Instance', metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null, namespace?: string | null, creationTimestamp?: string | null, labels?: any | null, annotations?: any | null } | null, status?: { __typename?: 'InstanceStatus', phase?: InstanceStatusPhase | null, url?: string | null, nodeName?: string | null, nodeSelector?: any | null, publicExposure?: { __typename?: 'InstanceStatusPublicExposure', externalIP?: string | null, phase?: InstanceStatusPublicExposurePhase | null, ports?: Array<{ __typename?: 'Ports2ListItem', name: string, port: number, protocol?: Protocol | null, targetPort: number } | null> | null } | null, environments?: Array<{ __typename?: 'EnvironmentsListItem', name: string, phase?: EnvironmentsListItemPhase | null, ip?: string | null, initialReadyTime?: string | null } | null> | null } | null, spec?: { __typename?: 'InstanceSpec', running?: boolean | null, prettyName?: string | null, publicExposure?: { __typename?: 'InstanceSpecPublicExposure', ports: Array<{ __typename?: 'PortsListItem', name: string, port: number, targetPort: number, protocol?: Protocol | null } | null> } | null, tenantCrownlabsPolitoItTenantRef: { __typename?: 'TenantCrownlabsPolitoItTenantRef', name: string }, templateCrownlabsPolitoItTemplateRef: { __typename?: 'TemplateCrownlabsPolitoItTemplateRef', name: string, namespace?: string | null, templateWrapper?: { __typename?: 'TemplateWrapper', itPolitoCrownlabsV1alpha2Template?: { __typename?: 'ItPolitoCrownlabsV1alpha2Template', spec?: { __typename?: 'TemplateSpec', prettyName: string, description: string, allowPublicExposure?: boolean | null, job?: { __typename?: 'Job', environmentName: string, editable?: boolean | null, args?: Array<string | null> | null, maxRunTime?: string | null, resources?: any | null } | null, cleanup: { __typename?: 'Cleanup', deleteAfterCreation: string, stopAfterInactivity: string, deleteAfterInactivity: string }, environmentList: Array<{ __typename?: 'EnvironmentListListItem', name: string, guiEnabled?: boolean | null, persistent?: boolean | null, environmentType: EnvironmentType, resources: { __typename?: 'Resources', cpu: any, memory: any, disk?: any | null, otherResources?: any | null } } | null> } | null } | null } | null } } | null } | null> } | null };

export type InstancesLabelSelectorQueryVariables = Exact<{
  labels?: InputMaybe<Scalars['String']['input']>;
}>;


export type InstancesLabelSelectorQuery = { __typename?: 'Query', instanceList?: { __typename?: 'ItPolitoCrownlabsV1alpha2InstanceList', instances: Array<{ __typename?: 'ItPolitoCrownlabsV1alpha2Instance', metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null, namespace?: string | null, creationTimestamp?: string | null, annotations?: any | null } | null, status?: { __typename?: 'InstanceStatus', phase?: InstanceStatusPhase | null, url?: string | null, nodeName?: string | null, nodeSelector?: any | null, publicExposure?: { __typename?: 'InstanceStatusPublicExposure', externalIP?: string | null, phase?: InstanceStatusPublicExposurePhase | null, ports?: Array<{ __typename?: 'Ports2ListItem', name: string, port: number, protocol?: Protocol | null, targetPort: number } | null> | null } | null, environments?: Array<{ __typename?: 'EnvironmentsListItem', name: string, phase?: EnvironmentsListItemPhase | null, ip?: string | null } | null> | null } | null, spec?: { __typename?: 'InstanceSpec', running?: boolean | null, prettyName?: string | null, publicExposure?: { __typename?: 'InstanceSpecPublicExposure', ports: Array<{ __typename?: 'PortsListItem', name: string, port: number, targetPort: number, protocol?: Protocol | null } | null> } | null, tenantCrownlabsPolitoItTenantRef: { __typename?: 'TenantCrownlabsPolitoItTenantRef', name: string, tenantV1alpha2Wrapper?: { __typename?: 'TenantV1alpha2Wrapper', itPolitoCrownlabsV1alpha2Tenant?: { __typename?: 'ItPolitoCrownlabsV1alpha2Tenant', spec?: { __typename?: 'TenantSpec', firstName: string, lastName: string } | null } | null } | null }, templateCrownlabsPolitoItTemplateRef: { __typename?: 'TemplateCrownlabsPolitoItTemplateRef', name: string, namespace?: string | null, templateWrapper?: { __typename?: 'TemplateWrapper', itPolitoCrownlabsV1alpha2Template?: { __typename?: 'ItPolitoCrownlabsV1alpha2Template', spec?: { __typename?: 'TemplateSpec', prettyName: string, description: string, allowPublicExposure?: boolean | null, job?: { __typename?: 'Job', environmentName: string, editable?: boolean | null, args?: Array<string | null> | null, maxRunTime?: string | null, resources?: any | null } | null, cleanup: { __typename?: 'Cleanup', deleteAfterCreation: string, stopAfterInactivity: string, deleteAfterInactivity: string }, environmentList: Array<{ __typename?: 'EnvironmentListListItem', name: string, guiEnabled?: boolean | null, persistent?: boolean | null, environmentType: EnvironmentType } | null> } | null } | null } | null } } | null } | null> } | null };

export type NodesLabelsQueryVariables = Exact<{ [key: string]: never; }>;


export type NodesLabelsQuery = { __typename?: 'Query', labels?: Array<{ __typename?: 'Label', key: string, value: string }> | null };

export type WorkspaceSharedVolumesQueryVariables = Exact<{
  workspaceNamespace: Scalars['String']['input'];
}>;


export type WorkspaceSharedVolumesQuery = { __typename?: 'Query', sharedvolumeList?: { __typename?: 'ItPolitoCrownlabsV1alpha2SharedVolumeList', sharedvolumes: Array<{ __typename?: 'ItPolitoCrownlabsV1alpha2SharedVolume', spec?: { __typename?: 'SharedVolumeSpec', prettyName: string, size: any } | null, status?: { __typename?: 'SharedVolumeStatus', phase?: SharedVolumeStatusPhase | null } | null, metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null, namespace?: string | null } | null } | null> } | null };

export type WorkspaceTemplatesQueryVariables = Exact<{
  workspaceNamespace: Scalars['String']['input'];
}>;


export type WorkspaceTemplatesQuery = { __typename?: 'Query', templateList?: { __typename?: 'ItPolitoCrownlabsV1alpha2TemplateList', templates: Array<{ __typename?: 'ItPolitoCrownlabsV1alpha2Template', spec?: { __typename?: 'TemplateSpec', prettyName: string, description: string, allowPublicExposure?: boolean | null, nodeSelector?: any | null, job?: { __typename?: 'Job', environmentName: string, editable?: boolean | null, args?: Array<string | null> | null, maxRunTime?: string | null, resources?: any | null } | null, cleanup: { __typename?: 'Cleanup', deleteAfterCreation: string, stopAfterInactivity: string, deleteAfterInactivity: string }, environmentList: Array<{ __typename?: 'EnvironmentListListItem', name: string, environmentType: EnvironmentType, mountMyDriveVolume: boolean, image: string, guiEnabled?: boolean | null, disableControls?: boolean | null, rewriteURL?: boolean | null, persistent?: boolean | null, containerStartupOptions?: { __typename?: 'ContainerStartupOptions', sourceArchiveURL?: string | null, contentPath?: string | null, startupArgs?: Array<string | null> | null, enforceWorkdir?: boolean | null } | null, resources: { __typename?: 'Resources', cpu: any, disk?: any | null, memory: any, reservedCPUPercentage: number, otherResources?: any | null }, sharedVolumeMounts?: Array<{ __typename?: 'SharedVolumeMountsListItem', mountPath: string, readOnly: boolean, sharedVolume: { __typename?: 'SharedVolume', name: string, namespace?: string | null } } | null> | null } | null>, workspaceCrownlabsPolitoItWorkspaceRef?: { __typename?: 'WorkspaceCrownlabsPolitoItWorkspaceRef', name: string } | null } | null, metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null, namespace?: string | null } | null } | null> } | null };

export type TenantQueryVariables = Exact<{
  tenantId: Scalars['String']['input'];
}>;


export type TenantQuery = { __typename?: 'Query', tenant?: { __typename?: 'ItPolitoCrownlabsV1alpha2Tenant', spec?: { __typename?: 'TenantSpec', email: string, firstName: string, lastName: string, lastLogin?: string | null, publicKeys?: Array<string | null> | null, personalWorkspace?: { __typename?: 'PersonalWorkspace', cpu: any, instances: any, memory: any, disk?: any | null, otherResources?: any | null } | null, workspaces?: Array<{ __typename?: 'WorkspacesListItem', role: Role, name: string, workspaceWrapperTenantV1alpha2?: { __typename?: 'WorkspaceWrapperTenantV1alpha2', itPolitoCrownlabsV1alpha1Workspace?: { __typename?: 'ItPolitoCrownlabsV1alpha1Workspace', spec?: { __typename?: 'WorkspaceSpec', prettyName: string, quota: { __typename?: 'WorkspaceSpecQuota', cpu: any, instances: any, memory: any, disk?: any | null, otherResources?: any | null } } | null, status?: { __typename?: 'WorkspaceStatus', namespace?: { __typename?: 'Namespace', name?: string | null } | null, conditions?: Array<{ __typename?: 'ConditionsListItem', type: string, status: Status3, reason: string, message: string } | null> | null } | null } | null } | null } | null> | null } | null, metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null, creationTimestamp?: string | null, labels?: any | null } | null, status?: { __typename?: 'TenantStatus', personalNamespace: { __typename?: 'PersonalNamespace', name?: string | null, created: boolean } } | null } | null };

export type TenantsQueryVariables = Exact<{
  labels?: InputMaybe<Scalars['String']['input']>;
  retrieveWorkspaces?: InputMaybe<Scalars['Boolean']['input']>;
}>;


export type TenantsQuery = { __typename?: 'Query', tenants?: { __typename?: 'ItPolitoCrownlabsV1alpha2TenantList', items: Array<{ __typename?: 'ItPolitoCrownlabsV1alpha2Tenant', metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null, creationTimestamp?: string | null, labels?: any | null } | null, spec?: { __typename?: 'TenantSpec', firstName: string, lastName: string, email: string, lastLogin?: string | null, personalWorkspace?: { __typename?: 'PersonalWorkspace', cpu: any, memory: any, instances: any, disk?: any | null, otherResources?: any | null } | null, workspaces?: Array<{ __typename?: 'WorkspacesListItem', role: Role, name: string } | null> | null } | null } | null> } | null };

export type WorkspaceQueryVariables = Exact<{
  name: Scalars['String']['input'];
}>;


export type WorkspaceQuery = { __typename?: 'Query', workspace?: { __typename?: 'ItPolitoCrownlabsV1alpha1Workspace', metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null, namespace?: string | null, labels?: any | null } | null, spec?: { __typename?: 'WorkspaceSpec', prettyName: string, autoEnroll?: AutoEnroll | null } | null, status?: { __typename?: 'WorkspaceStatus', namespace?: { __typename?: 'Namespace', name?: string | null, created: boolean } | null } | null } | null };

export type WorkspaceImagesQueryVariables = Exact<{
  workspaceNamespace: Scalars['String']['input'];
}>;


export type WorkspaceImagesQuery = { __typename?: 'Query', imageList?: { __typename?: 'ItPolitoCrownlabsV1alpha2InstanceSnapshotList', images: Array<{ __typename?: 'ItPolitoCrownlabsV1alpha2InstanceSnapshot', metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null, namespace?: string | null, uid?: string | null, creationTimestamp?: string | null, generation?: any | null, labels?: any | null } | null, spec?: { __typename?: 'InstanceSnapshotSpec', environment: string, imageName?: string | null, description?: string | null, instanceRef: { __typename?: 'InstanceSnapshotSpecInstanceRef', name: string, namespace?: string | null } } | null, status?: { __typename?: 'InstanceSnapshotStatus', phase: InstanceSnapshotStatusPhase, artifact?: { __typename?: 'Artifact', volumeSize: any, dataVolumeRef: { __typename?: 'DataVolumeRef', name: string, namespace?: string | null } } | null, conditions?: Array<{ __typename?: 'Conditions2ListItem', type: string, status: Status3, reason: string, message: string, observedGeneration?: any | null, lastTransitionTime: string } | null> | null } | null } | null> } | null };

export type WorkspaceJobOptionsQueryVariables = Exact<{
  name: Scalars['String']['input'];
}>;


export type WorkspaceJobOptionsQuery = { __typename?: 'Query', workspace?: { __typename?: 'ItPolitoCrownlabsV1alpha1Workspace', metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null } | null, spec?: { __typename?: 'WorkspaceSpec', jobOptions?: { __typename?: 'JobOptions', queueLimits: { __typename?: 'QueueLimits', jobLimits?: { __typename?: 'JobLimits', maxRunTime?: string | null, resources?: any | null } | null } } | null } | null } | null };

export type WorkspaceQuotasQueryVariables = Exact<{
  names?: InputMaybe<Array<Scalars['String']['input']> | Scalars['String']['input']>;
}>;


export type WorkspaceQuotasQuery = { __typename?: 'Query', workspaces?: { __typename?: 'ItPolitoCrownlabsV1alpha1WorkspaceList', items: Array<{ __typename?: 'ItPolitoCrownlabsV1alpha1Workspace', metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null } | null, spec?: { __typename?: 'WorkspaceSpec', prettyName: string, quota: { __typename?: 'WorkspaceSpecQuota', cpu: any, memory: any, instances: any, disk?: any | null, otherResources?: any | null } } | null } | null> } | null };

export type WorkspaceTemplatesForCopyQueryVariables = Exact<{
  workspaceNamespace: Scalars['String']['input'];
}>;


export type WorkspaceTemplatesForCopyQuery = { __typename?: 'Query', templateList?: { __typename?: 'ItPolitoCrownlabsV1alpha2TemplateList', templates: Array<{ __typename?: 'ItPolitoCrownlabsV1alpha2Template', metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null, namespace?: string | null } | null, spec?: { __typename?: 'TemplateSpec', prettyName: string, description: string, allowPublicExposure?: boolean | null, nodeSelector?: any | null, job?: { __typename?: 'Job', environmentName: string, editable?: boolean | null, args?: Array<string | null> | null, maxRunTime?: string | null, resources?: any | null } | null, cleanup: { __typename?: 'Cleanup', deleteAfterCreation: string, stopAfterInactivity: string, deleteAfterInactivity: string }, environmentList: Array<{ __typename?: 'EnvironmentListListItem', name: string, image: string, environmentType: EnvironmentType, guiEnabled?: boolean | null, disableControls?: boolean | null, persistent?: boolean | null, rewriteURL?: boolean | null, storageClassName?: string | null, mountMyDriveVolume: boolean, containerStartupOptions?: { __typename?: 'ContainerStartupOptions', sourceArchiveURL?: string | null, contentPath?: string | null, startupArgs?: Array<string | null> | null, enforceWorkdir?: boolean | null } | null, resources: { __typename?: 'Resources', cpu: any, memory: any, disk?: any | null, otherResources?: any | null, reservedCPUPercentage: number }, sharedVolumeMounts?: Array<{ __typename?: 'SharedVolumeMountsListItem', mountPath: string, readOnly: boolean, sharedVolume: { __typename?: 'SharedVolume', name: string, namespace?: string | null } } | null> | null } | null> } | null } | null> } | null };

export type WorkspacesQueryVariables = Exact<{
  labels?: InputMaybe<Scalars['String']['input']>;
}>;


export type WorkspacesQuery = { __typename?: 'Query', workspaces?: { __typename?: 'ItPolitoCrownlabsV1alpha1WorkspaceList', items: Array<{ __typename?: 'ItPolitoCrownlabsV1alpha1Workspace', metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null, deletionTimestamp?: string | null } | null, spec?: { __typename?: 'WorkspaceSpec', prettyName: string, autoEnroll?: AutoEnroll | null, quota: { __typename?: 'WorkspaceSpecQuota', cpu: any, memory: any, instances: any, disk?: any | null, otherResources?: any | null } } | null } | null> } | null };

export type UpdatedCrownJobsSubscriptionVariables = Exact<{
  tenantNamespace: Scalars['String']['input'];
}>;


export type UpdatedCrownJobsSubscription = { __typename?: 'Subscription', updatedCrownJob?: { __typename?: 'ItPolitoCrownlabsV1alpha2CrownJobUpdate', updateType?: UpdateType | null, crownJob?: { __typename?: 'ItPolitoCrownlabsV1alpha2CrownJob', metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null, namespace?: string | null, creationTimestamp?: string | null, deletionTimestamp?: string | null } | null, spec: { __typename?: 'CrownJobSpec', instance: string, prettyName?: string | null, args?: Array<string | null> | null, maxRunTime?: string | null }, status?: { __typename?: 'CrownJobStatus', phase?: CrownJobStatusPhase | null, reason?: string | null, message?: string | null, queuePosition?: number | null, deadline?: string | null, runFolder?: string | null } | null } | null } | null };

export type UpdatedOwnedInstancesSubscriptionVariables = Exact<{
  tenantNamespace: Scalars['String']['input'];
  instanceId?: InputMaybe<Scalars['String']['input']>;
}>;


export type UpdatedOwnedInstancesSubscription = { __typename?: 'Subscription', updateInstance?: { __typename?: 'ItPolitoCrownlabsV1alpha2InstanceUpdate', updateType?: UpdateType | null, instance?: { __typename?: 'ItPolitoCrownlabsV1alpha2Instance', metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null, namespace?: string | null, creationTimestamp?: string | null, labels?: any | null, annotations?: any | null } | null, status?: { __typename?: 'InstanceStatus', phase?: InstanceStatusPhase | null, url?: string | null, nodeName?: string | null, nodeSelector?: any | null, publicExposure?: { __typename?: 'InstanceStatusPublicExposure', externalIP?: string | null, phase?: InstanceStatusPublicExposurePhase | null, ports?: Array<{ __typename?: 'Ports2ListItem', name: string, port: number, protocol?: Protocol | null, targetPort: number } | null> | null } | null, environments?: Array<{ __typename?: 'EnvironmentsListItem', name: string, phase?: EnvironmentsListItemPhase | null, ip?: string | null, initialReadyTime?: string | null } | null> | null } | null, spec?: { __typename?: 'InstanceSpec', running?: boolean | null, prettyName?: string | null, publicExposure?: { __typename?: 'InstanceSpecPublicExposure', ports: Array<{ __typename?: 'PortsListItem', name: string, port: number, protocol?: Protocol | null, targetPort: number } | null> } | null, tenantCrownlabsPolitoItTenantRef: { __typename?: 'TenantCrownlabsPolitoItTenantRef', name: string }, templateCrownlabsPolitoItTemplateRef: { __typename?: 'TemplateCrownlabsPolitoItTemplateRef', name: string, namespace?: string | null, templateWrapper?: { __typename?: 'TemplateWrapper', itPolitoCrownlabsV1alpha2Template?: { __typename?: 'ItPolitoCrownlabsV1alpha2Template', spec?: { __typename?: 'TemplateSpec', prettyName: string, description: string, allowPublicExposure?: boolean | null, job?: { __typename?: 'Job', environmentName: string, editable?: boolean | null, args?: Array<string | null> | null, maxRunTime?: string | null, resources?: any | null } | null, cleanup: { __typename?: 'Cleanup', deleteAfterCreation: string, stopAfterInactivity: string, deleteAfterInactivity: string }, environmentList: Array<{ __typename?: 'EnvironmentListListItem', name: string, guiEnabled?: boolean | null, persistent?: boolean | null, environmentType: EnvironmentType, resources: { __typename?: 'Resources', cpu: any, memory: any, disk?: any | null, otherResources?: any | null } } | null> } | null } | null } | null } } | null } | null } | null };

export type UpdatedInstancesLabelSelectorSubscriptionVariables = Exact<{
  labels?: InputMaybe<Scalars['String']['input']>;
}>;


export type UpdatedInstancesLabelSelectorSubscription = { __typename?: 'Subscription', updateInstanceLabelSelector?: { __typename?: 'ItPolitoCrownlabsV1alpha2InstanceUpdate', updateType?: UpdateType | null, instance?: { __typename?: 'ItPolitoCrownlabsV1alpha2Instance', metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null, namespace?: string | null, creationTimestamp?: string | null, annotations?: any | null } | null, status?: { __typename?: 'InstanceStatus', phase?: InstanceStatusPhase | null, url?: string | null, nodeName?: string | null, nodeSelector?: any | null, publicExposure?: { __typename?: 'InstanceStatusPublicExposure', externalIP?: string | null, phase?: InstanceStatusPublicExposurePhase | null, ports?: Array<{ __typename?: 'Ports2ListItem', name: string, port: number, protocol?: Protocol | null, targetPort: number } | null> | null } | null, environments?: Array<{ __typename?: 'EnvironmentsListItem', name: string, phase?: EnvironmentsListItemPhase | null, ip?: string | null, initialReadyTime?: string | null } | null> | null } | null, spec?: { __typename?: 'InstanceSpec', running?: boolean | null, prettyName?: string | null, publicExposure?: { __typename?: 'InstanceSpecPublicExposure', ports: Array<{ __typename?: 'PortsListItem', name: string, port: number, protocol?: Protocol | null, targetPort: number } | null> } | null, tenantCrownlabsPolitoItTenantRef: { __typename?: 'TenantCrownlabsPolitoItTenantRef', name: string, tenantV1alpha2Wrapper?: { __typename?: 'TenantV1alpha2Wrapper', itPolitoCrownlabsV1alpha2Tenant?: { __typename?: 'ItPolitoCrownlabsV1alpha2Tenant', spec?: { __typename?: 'TenantSpec', firstName: string, lastName: string } | null } | null } | null }, templateCrownlabsPolitoItTemplateRef: { __typename?: 'TemplateCrownlabsPolitoItTemplateRef', name: string, namespace?: string | null, templateWrapper?: { __typename?: 'TemplateWrapper', itPolitoCrownlabsV1alpha2Template?: { __typename?: 'ItPolitoCrownlabsV1alpha2Template', spec?: { __typename?: 'TemplateSpec', prettyName: string, description: string, allowPublicExposure?: boolean | null, job?: { __typename?: 'Job', environmentName: string, editable?: boolean | null, args?: Array<string | null> | null, maxRunTime?: string | null, resources?: any | null } | null, cleanup: { __typename?: 'Cleanup', deleteAfterCreation: string, stopAfterInactivity: string, deleteAfterInactivity: string }, environmentList: Array<{ __typename?: 'EnvironmentListListItem', name: string, guiEnabled?: boolean | null, persistent?: boolean | null, environmentType: EnvironmentType } | null> } | null } | null } | null } } | null } | null } | null };

export type UpdatedWorkspaceSharedVolumesSubscriptionVariables = Exact<{
  workspaceNamespace: Scalars['String']['input'];
}>;


export type UpdatedWorkspaceSharedVolumesSubscription = { __typename?: 'Subscription', updatedSharedVolume?: { __typename?: 'ItPolitoCrownlabsV1alpha2SharedVolumeUpdate', updateType?: UpdateType | null, sharedVolume?: { __typename?: 'ItPolitoCrownlabsV1alpha2SharedVolume', metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null, namespace?: string | null } | null, spec?: { __typename?: 'SharedVolumeSpec', prettyName: string, size: any } | null, status?: { __typename?: 'SharedVolumeStatus', phase?: SharedVolumeStatusPhase | null } | null } | null } | null };

export type UpdatedWorkspaceTemplatesSubscriptionVariables = Exact<{
  workspaceNamespace: Scalars['String']['input'];
  templateId?: InputMaybe<Scalars['String']['input']>;
}>;


export type UpdatedWorkspaceTemplatesSubscription = { __typename?: 'Subscription', updatedTemplate?: { __typename?: 'ItPolitoCrownlabsV1alpha2TemplateUpdate', updateType?: UpdateType | null, template?: { __typename?: 'ItPolitoCrownlabsV1alpha2Template', spec?: { __typename?: 'TemplateSpec', prettyName: string, description: string, allowPublicExposure?: boolean | null, job?: { __typename?: 'Job', environmentName: string, editable?: boolean | null, args?: Array<string | null> | null, maxRunTime?: string | null, resources?: any | null } | null, environmentList: Array<{ __typename?: 'EnvironmentListListItem', name: string, guiEnabled?: boolean | null, persistent?: boolean | null, resources: { __typename?: 'Resources', cpu: any, disk?: any | null, memory: any, reservedCPUPercentage: number, otherResources?: any | null } } | null>, workspaceCrownlabsPolitoItWorkspaceRef?: { __typename?: 'WorkspaceCrownlabsPolitoItWorkspaceRef', name: string } | null } | null, metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null, namespace?: string | null } | null } | null } | null };

export type UpdatedTenantSubscriptionVariables = Exact<{
  tenantId: Scalars['String']['input'];
}>;


export type UpdatedTenantSubscription = { __typename?: 'Subscription', updatedTenant?: { __typename?: 'ItPolitoCrownlabsV1alpha2TenantUpdate', updateType?: UpdateType | null, tenant?: { __typename?: 'ItPolitoCrownlabsV1alpha2Tenant', spec?: { __typename?: 'TenantSpec', email: string, firstName: string, lastName: string, lastLogin?: string | null, publicKeys?: Array<string | null> | null, personalWorkspace?: { __typename?: 'PersonalWorkspace', cpu: any, instances: any, memory: any, disk?: any | null, otherResources?: any | null } | null, workspaces?: Array<{ __typename?: 'WorkspacesListItem', role: Role, name: string, workspaceWrapperTenantV1alpha2?: { __typename?: 'WorkspaceWrapperTenantV1alpha2', itPolitoCrownlabsV1alpha1Workspace?: { __typename?: 'ItPolitoCrownlabsV1alpha1Workspace', spec?: { __typename?: 'WorkspaceSpec', prettyName: string, quota: { __typename?: 'WorkspaceSpecQuota', cpu: any, instances: any, memory: any, disk?: any | null, otherResources?: any | null } } | null, status?: { __typename?: 'WorkspaceStatus', namespace?: { __typename?: 'Namespace', name?: string | null } | null, conditions?: Array<{ __typename?: 'ConditionsListItem', type: string, status: Status3, reason: string, message: string } | null> | null } | null } | null } | null } | null> | null } | null, metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null, creationTimestamp?: string | null, labels?: any | null } | null, status?: { __typename?: 'TenantStatus', personalNamespace: { __typename?: 'PersonalNamespace', name?: string | null, created: boolean } } | null } | null } | null };

export type UpdatedWorkspaceImagesSubscriptionVariables = Exact<{
  workspaceNamespace: Scalars['String']['input'];
}>;


export type UpdatedWorkspaceImagesSubscription = { __typename?: 'Subscription', updatedImage?: { __typename?: 'ItPolitoCrownlabsV1alpha2InstanceSnapshotUpdate', updateType?: UpdateType | null, image?: { __typename?: 'ItPolitoCrownlabsV1alpha2InstanceSnapshot', metadata?: { __typename?: 'IoK8sApimachineryPkgApisMetaV1ObjectMeta', name?: string | null, namespace?: string | null, uid?: string | null, creationTimestamp?: string | null, generation?: any | null, labels?: any | null } | null, spec?: { __typename?: 'InstanceSnapshotSpec', environment: string, imageName?: string | null, description?: string | null, instanceRef: { __typename?: 'InstanceSnapshotSpecInstanceRef', name: string, namespace?: string | null } } | null, status?: { __typename?: 'InstanceSnapshotStatus', phase: InstanceSnapshotStatusPhase, artifact?: { __typename?: 'Artifact', volumeSize: any, dataVolumeRef: { __typename?: 'DataVolumeRef', name: string, namespace?: string | null } } | null, conditions?: Array<{ __typename?: 'Conditions2ListItem', type: string, status: Status3, reason: string, message: string, observedGeneration?: any | null, lastTransitionTime: string } | null> | null } | null } | null } | null };

export const WorkspaceImageFieldsFragmentDoc = gql`
    fragment WorkspaceImageFields on ItPolitoCrownlabsV1alpha2InstanceSnapshot {
  metadata {
    name
    namespace
    uid
    creationTimestamp
    generation
    labels
  }
  spec {
    instanceRef {
      name
      namespace
    }
    environment
    imageName
    description
  }
  status {
    phase
    artifact {
      dataVolumeRef {
        name
        namespace
      }
      volumeSize
    }
    conditions {
      type
      status
      reason
      message
      observedGeneration
      lastTransitionTime
    }
  }
}
    `;
export const ApplyInstanceDocument = gql`
    mutation applyInstance($instanceId: String!, $tenantNamespace: String!, $patchJson: String!, $manager: String!) {
  applyInstance: patchCrownlabsPolitoItV1alpha2NamespacedInstance(
    name: $instanceId
    namespace: $tenantNamespace
    force: true
    fieldManager: $manager
    applicationApplyPatchYamlInput: $patchJson
  ) {
    spec {
      running
      prettyName
      publicExposure {
        ports {
          name
          port
          protocol
          targetPort
        }
      }
    }
  }
}
    `;
export type ApplyInstanceMutationFn = Apollo.MutationFunction<ApplyInstanceMutation, ApplyInstanceMutationVariables>;

/**
 * __useApplyInstanceMutation__
 *
 * To run a mutation, you first call `useApplyInstanceMutation` within a React component and pass it any options that fit your needs.
 * When your component renders, `useApplyInstanceMutation` returns a tuple that includes:
 * - A mutate function that you can call at any time to execute the mutation
 * - An object with fields that represent the current status of the mutation's execution
 *
 * @param baseOptions options that will be passed into the mutation, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options-2;
 *
 * @example
 * const [applyInstanceMutation, { data, loading, error }] = useApplyInstanceMutation({
 *   variables: {
 *      instanceId: // value for 'instanceId'
 *      tenantNamespace: // value for 'tenantNamespace'
 *      patchJson: // value for 'patchJson'
 *      manager: // value for 'manager'
 *   },
 * });
 */
export function useApplyInstanceMutation(baseOptions?: Apollo.MutationHookOptions<ApplyInstanceMutation, ApplyInstanceMutationVariables>) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useMutation<ApplyInstanceMutation, ApplyInstanceMutationVariables>(ApplyInstanceDocument, options);
      }
export type ApplyInstanceMutationHookResult = ReturnType<typeof useApplyInstanceMutation>;
export type ApplyInstanceMutationResult = Apollo.MutationResult<ApplyInstanceMutation>;
export type ApplyInstanceMutationOptions = Apollo.BaseMutationOptions<ApplyInstanceMutation, ApplyInstanceMutationVariables>;
export const ApplySharedVolumeDocument = gql`
    mutation applySharedVolume($workspaceNamespace: String!, $name: String!, $patchJson: String!, $manager: String!) {
  applySharedVolume: patchCrownlabsPolitoItV1alpha2NamespacedSharedVolume(
    namespace: $workspaceNamespace
    name: $name
    force: true
    fieldManager: $manager
    applicationApplyPatchYamlInput: $patchJson
  ) {
    spec {
      prettyName
      size
    }
    metadata {
      name
      namespace
    }
    status {
      phase
    }
  }
}
    `;
export type ApplySharedVolumeMutationFn = Apollo.MutationFunction<ApplySharedVolumeMutation, ApplySharedVolumeMutationVariables>;

/**
 * __useApplySharedVolumeMutation__
 *
 * To run a mutation, you first call `useApplySharedVolumeMutation` within a React component and pass it any options that fit your needs.
 * When your component renders, `useApplySharedVolumeMutation` returns a tuple that includes:
 * - A mutate function that you can call at any time to execute the mutation
 * - An object with fields that represent the current status of the mutation's execution
 *
 * @param baseOptions options that will be passed into the mutation, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options-2;
 *
 * @example
 * const [applySharedVolumeMutation, { data, loading, error }] = useApplySharedVolumeMutation({
 *   variables: {
 *      workspaceNamespace: // value for 'workspaceNamespace'
 *      name: // value for 'name'
 *      patchJson: // value for 'patchJson'
 *      manager: // value for 'manager'
 *   },
 * });
 */
export function useApplySharedVolumeMutation(baseOptions?: Apollo.MutationHookOptions<ApplySharedVolumeMutation, ApplySharedVolumeMutationVariables>) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useMutation<ApplySharedVolumeMutation, ApplySharedVolumeMutationVariables>(ApplySharedVolumeDocument, options);
      }
export type ApplySharedVolumeMutationHookResult = ReturnType<typeof useApplySharedVolumeMutation>;
export type ApplySharedVolumeMutationResult = Apollo.MutationResult<ApplySharedVolumeMutation>;
export type ApplySharedVolumeMutationOptions = Apollo.BaseMutationOptions<ApplySharedVolumeMutation, ApplySharedVolumeMutationVariables>;
export const ApplyTemplateDocument = gql`
    mutation applyTemplate($templateId: String!, $workspaceNamespace: String!, $patchJson: String!, $manager: String!) {
  applyTemplate: patchCrownlabsPolitoItV1alpha2NamespacedTemplate(
    name: $templateId
    namespace: $workspaceNamespace
    force: true
    fieldManager: $manager
    applicationApplyPatchYamlInput: $patchJson
  ) {
    spec {
      name: prettyName
      description
      environmentList {
        name
        guiEnabled
        persistent
        image
        environmentType
        rewriteURL
        resources {
          cpu
          disk
          memory
          reservedCPUPercentage
          otherResources
        }
        sharedVolumeMounts {
          sharedVolume {
            namespace
            name
          }
          mountPath
          readOnly
        }
      }
    }
    metadata {
      id: name
    }
  }
}
    `;
export type ApplyTemplateMutationFn = Apollo.MutationFunction<ApplyTemplateMutation, ApplyTemplateMutationVariables>;

/**
 * __useApplyTemplateMutation__
 *
 * To run a mutation, you first call `useApplyTemplateMutation` within a React component and pass it any options that fit your needs.
 * When your component renders, `useApplyTemplateMutation` returns a tuple that includes:
 * - A mutate function that you can call at any time to execute the mutation
 * - An object with fields that represent the current status of the mutation's execution
 *
 * @param baseOptions options that will be passed into the mutation, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options-2;
 *
 * @example
 * const [applyTemplateMutation, { data, loading, error }] = useApplyTemplateMutation({
 *   variables: {
 *      templateId: // value for 'templateId'
 *      workspaceNamespace: // value for 'workspaceNamespace'
 *      patchJson: // value for 'patchJson'
 *      manager: // value for 'manager'
 *   },
 * });
 */
export function useApplyTemplateMutation(baseOptions?: Apollo.MutationHookOptions<ApplyTemplateMutation, ApplyTemplateMutationVariables>) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useMutation<ApplyTemplateMutation, ApplyTemplateMutationVariables>(ApplyTemplateDocument, options);
      }
export type ApplyTemplateMutationHookResult = ReturnType<typeof useApplyTemplateMutation>;
export type ApplyTemplateMutationResult = Apollo.MutationResult<ApplyTemplateMutation>;
export type ApplyTemplateMutationOptions = Apollo.BaseMutationOptions<ApplyTemplateMutation, ApplyTemplateMutationVariables>;
export const ApplyTemplateJsonPatchDocument = gql`
    mutation applyTemplateJsonPatch($templateId: String!, $workspaceNamespace: String!, $patchJson: String!, $manager: String!) {
  applyTemplate: patchCrownlabsPolitoItV1alpha2NamespacedTemplateJsonPatch(
    name: $templateId
    namespace: $workspaceNamespace
    fieldManager: $manager
    applicationJsonPatchJsonInput: $patchJson
  ) {
    spec {
      prettyName
      description
      job {
        environmentName
        editable
        args
        maxRunTime
        resources
      }
      environmentList {
        name
        guiEnabled
        persistent
        image
        disableControls
        rewriteURL
        storageClassName
        mountMyDriveVolume
        containerStartupOptions {
          sourceArchiveURL
          contentPath
          startupArgs
          enforceWorkdir
        }
        environmentType
        resources {
          cpu
          disk
          memory
          reservedCPUPercentage
          otherResources
        }
        sharedVolumeMounts {
          sharedVolume {
            namespace
            name
          }
          mountPath
          readOnly
        }
      }
    }
    metadata {
      name
    }
  }
}
    `;
export type ApplyTemplateJsonPatchMutationFn = Apollo.MutationFunction<ApplyTemplateJsonPatchMutation, ApplyTemplateJsonPatchMutationVariables>;

/**
 * __useApplyTemplateJsonPatchMutation__
 *
 * To run a mutation, you first call `useApplyTemplateJsonPatchMutation` within a React component and pass it any options that fit your needs.
 * When your component renders, `useApplyTemplateJsonPatchMutation` returns a tuple that includes:
 * - A mutate function that you can call at any time to execute the mutation
 * - An object with fields that represent the current status of the mutation's execution
 *
 * @param baseOptions options that will be passed into the mutation, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options-2;
 *
 * @example
 * const [applyTemplateJsonPatchMutation, { data, loading, error }] = useApplyTemplateJsonPatchMutation({
 *   variables: {
 *      templateId: // value for 'templateId'
 *      workspaceNamespace: // value for 'workspaceNamespace'
 *      patchJson: // value for 'patchJson'
 *      manager: // value for 'manager'
 *   },
 * });
 */
export function useApplyTemplateJsonPatchMutation(baseOptions?: Apollo.MutationHookOptions<ApplyTemplateJsonPatchMutation, ApplyTemplateJsonPatchMutationVariables>) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useMutation<ApplyTemplateJsonPatchMutation, ApplyTemplateJsonPatchMutationVariables>(ApplyTemplateJsonPatchDocument, options);
      }
export type ApplyTemplateJsonPatchMutationHookResult = ReturnType<typeof useApplyTemplateJsonPatchMutation>;
export type ApplyTemplateJsonPatchMutationResult = Apollo.MutationResult<ApplyTemplateJsonPatchMutation>;
export type ApplyTemplateJsonPatchMutationOptions = Apollo.BaseMutationOptions<ApplyTemplateJsonPatchMutation, ApplyTemplateJsonPatchMutationVariables>;
export const ApplyTenantDocument = gql`
    mutation applyTenant($tenantId: String!, $patchJson: String!, $manager: String!) {
  applyTenant: patchCrownlabsPolitoItV1alpha2Tenant(
    name: $tenantId
    force: true
    fieldManager: $manager
    applicationApplyPatchYamlInput: $patchJson
  ) {
    metadata {
      name
    }
    spec {
      firstName
      lastName
      email
      lastLogin
      workspaces {
        role
        name
      }
    }
  }
}
    `;
export type ApplyTenantMutationFn = Apollo.MutationFunction<ApplyTenantMutation, ApplyTenantMutationVariables>;

/**
 * __useApplyTenantMutation__
 *
 * To run a mutation, you first call `useApplyTenantMutation` within a React component and pass it any options that fit your needs.
 * When your component renders, `useApplyTenantMutation` returns a tuple that includes:
 * - A mutate function that you can call at any time to execute the mutation
 * - An object with fields that represent the current status of the mutation's execution
 *
 * @param baseOptions options that will be passed into the mutation, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options-2;
 *
 * @example
 * const [applyTenantMutation, { data, loading, error }] = useApplyTenantMutation({
 *   variables: {
 *      tenantId: // value for 'tenantId'
 *      patchJson: // value for 'patchJson'
 *      manager: // value for 'manager'
 *   },
 * });
 */
export function useApplyTenantMutation(baseOptions?: Apollo.MutationHookOptions<ApplyTenantMutation, ApplyTenantMutationVariables>) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useMutation<ApplyTenantMutation, ApplyTenantMutationVariables>(ApplyTenantDocument, options);
      }
export type ApplyTenantMutationHookResult = ReturnType<typeof useApplyTenantMutation>;
export type ApplyTenantMutationResult = Apollo.MutationResult<ApplyTenantMutation>;
export type ApplyTenantMutationOptions = Apollo.BaseMutationOptions<ApplyTenantMutation, ApplyTenantMutationVariables>;
export const ApplyTenantJsonPatchJsonDocument = gql`
    mutation applyTenantJsonPatchJson($tenantId: String!, $patchJson: String!, $manager: String!) {
  applyTenant: patchCrownlabsPolitoItV1alpha2TenantJsonPatch(
    name: $tenantId
    fieldManager: $manager
    applicationJsonPatchJsonInput: $patchJson
  ) {
    metadata {
      name
    }
    spec {
      firstName
      lastName
      email
      lastLogin
      workspaces {
        role
        name
      }
    }
  }
}
    `;
export type ApplyTenantJsonPatchJsonMutationFn = Apollo.MutationFunction<ApplyTenantJsonPatchJsonMutation, ApplyTenantJsonPatchJsonMutationVariables>;

/**
 * __useApplyTenantJsonPatchJsonMutation__
 *
 * To run a mutation, you first call `useApplyTenantJsonPatchJsonMutation` within a React component and pass it any options that fit your needs.
 * When your component renders, `useApplyTenantJsonPatchJsonMutation` returns a tuple that includes:
 * - A mutate function that you can call at any time to execute the mutation
 * - An object with fields that represent the current status of the mutation's execution
 *
 * @param baseOptions options that will be passed into the mutation, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options-2;
 *
 * @example
 * const [applyTenantJsonPatchJsonMutation, { data, loading, error }] = useApplyTenantJsonPatchJsonMutation({
 *   variables: {
 *      tenantId: // value for 'tenantId'
 *      patchJson: // value for 'patchJson'
 *      manager: // value for 'manager'
 *   },
 * });
 */
export function useApplyTenantJsonPatchJsonMutation(baseOptions?: Apollo.MutationHookOptions<ApplyTenantJsonPatchJsonMutation, ApplyTenantJsonPatchJsonMutationVariables>) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useMutation<ApplyTenantJsonPatchJsonMutation, ApplyTenantJsonPatchJsonMutationVariables>(ApplyTenantJsonPatchJsonDocument, options);
      }
export type ApplyTenantJsonPatchJsonMutationHookResult = ReturnType<typeof useApplyTenantJsonPatchJsonMutation>;
export type ApplyTenantJsonPatchJsonMutationResult = Apollo.MutationResult<ApplyTenantJsonPatchJsonMutation>;
export type ApplyTenantJsonPatchJsonMutationOptions = Apollo.BaseMutationOptions<ApplyTenantJsonPatchJsonMutation, ApplyTenantJsonPatchJsonMutationVariables>;
export const ApplyWorkspaceDocument = gql`
    mutation applyWorkspace($name: String!, $patchJson: String!, $manager: String!) {
  applyWorkspace: patchCrownlabsPolitoItV1alpha1WorkspaceJsonPatch(
    name: $name
    fieldManager: $manager
    applicationJsonPatchJsonInput: $patchJson
  ) {
    metadata {
      name
      namespace
    }
    spec {
      prettyName
      autoEnroll
      quota {
        cpu
        memory
        instances
        disk
        otherResources
      }
    }
  }
}
    `;
export type ApplyWorkspaceMutationFn = Apollo.MutationFunction<ApplyWorkspaceMutation, ApplyWorkspaceMutationVariables>;

/**
 * __useApplyWorkspaceMutation__
 *
 * To run a mutation, you first call `useApplyWorkspaceMutation` within a React component and pass it any options that fit your needs.
 * When your component renders, `useApplyWorkspaceMutation` returns a tuple that includes:
 * - A mutate function that you can call at any time to execute the mutation
 * - An object with fields that represent the current status of the mutation's execution
 *
 * @param baseOptions options that will be passed into the mutation, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options-2;
 *
 * @example
 * const [applyWorkspaceMutation, { data, loading, error }] = useApplyWorkspaceMutation({
 *   variables: {
 *      name: // value for 'name'
 *      patchJson: // value for 'patchJson'
 *      manager: // value for 'manager'
 *   },
 * });
 */
export function useApplyWorkspaceMutation(baseOptions?: Apollo.MutationHookOptions<ApplyWorkspaceMutation, ApplyWorkspaceMutationVariables>) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useMutation<ApplyWorkspaceMutation, ApplyWorkspaceMutationVariables>(ApplyWorkspaceDocument, options);
      }
export type ApplyWorkspaceMutationHookResult = ReturnType<typeof useApplyWorkspaceMutation>;
export type ApplyWorkspaceMutationResult = Apollo.MutationResult<ApplyWorkspaceMutation>;
export type ApplyWorkspaceMutationOptions = Apollo.BaseMutationOptions<ApplyWorkspaceMutation, ApplyWorkspaceMutationVariables>;
export const CopyTemplateDocument = gql`
    mutation copyTemplate($workspaceNamespace: String!, $template: ItPolitoCrownlabsV1alpha2TemplateInput!) {
  copiedTemplate: createCrownlabsPolitoItV1alpha2NamespacedTemplate(
    namespace: $workspaceNamespace
    itPolitoCrownlabsV1alpha2TemplateInput: $template
  ) {
    metadata {
      name
      namespace
    }
  }
}
    `;
export type CopyTemplateMutationFn = Apollo.MutationFunction<CopyTemplateMutation, CopyTemplateMutationVariables>;

/**
 * __useCopyTemplateMutation__
 *
 * To run a mutation, you first call `useCopyTemplateMutation` within a React component and pass it any options that fit your needs.
 * When your component renders, `useCopyTemplateMutation` returns a tuple that includes:
 * - A mutate function that you can call at any time to execute the mutation
 * - An object with fields that represent the current status of the mutation's execution
 *
 * @param baseOptions options that will be passed into the mutation, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options-2;
 *
 * @example
 * const [copyTemplateMutation, { data, loading, error }] = useCopyTemplateMutation({
 *   variables: {
 *      workspaceNamespace: // value for 'workspaceNamespace'
 *      template: // value for 'template'
 *   },
 * });
 */
export function useCopyTemplateMutation(baseOptions?: Apollo.MutationHookOptions<CopyTemplateMutation, CopyTemplateMutationVariables>) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useMutation<CopyTemplateMutation, CopyTemplateMutationVariables>(CopyTemplateDocument, options);
      }
export type CopyTemplateMutationHookResult = ReturnType<typeof useCopyTemplateMutation>;
export type CopyTemplateMutationResult = Apollo.MutationResult<CopyTemplateMutation>;
export type CopyTemplateMutationOptions = Apollo.BaseMutationOptions<CopyTemplateMutation, CopyTemplateMutationVariables>;
export const CreateCrownJobDocument = gql`
    mutation createCrownJob($tenantNamespace: String!, $instance: String!, $prettyName: String, $args: [String], $maxRunTime: String, $generateName: String = "job-") {
  createdCrownJob: createCrownlabsPolitoItV1alpha2NamespacedCrownJob(
    namespace: $tenantNamespace
    itPolitoCrownlabsV1alpha2CrownJobInput: {kind: "CrownJob", apiVersion: "crownlabs.polito.it/v1alpha2", metadata: {generateName: $generateName, namespace: $tenantNamespace}, spec: {instance: $instance, prettyName: $prettyName, args: $args, maxRunTime: $maxRunTime}}
  ) {
    metadata {
      name
      namespace
      creationTimestamp
    }
    spec {
      instance
      prettyName
      args
      maxRunTime
    }
  }
}
    `;
export type CreateCrownJobMutationFn = Apollo.MutationFunction<CreateCrownJobMutation, CreateCrownJobMutationVariables>;

/**
 * __useCreateCrownJobMutation__
 *
 * To run a mutation, you first call `useCreateCrownJobMutation` within a React component and pass it any options that fit your needs.
 * When your component renders, `useCreateCrownJobMutation` returns a tuple that includes:
 * - A mutate function that you can call at any time to execute the mutation
 * - An object with fields that represent the current status of the mutation's execution
 *
 * @param baseOptions options that will be passed into the mutation, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options-2;
 *
 * @example
 * const [createCrownJobMutation, { data, loading, error }] = useCreateCrownJobMutation({
 *   variables: {
 *      tenantNamespace: // value for 'tenantNamespace'
 *      instance: // value for 'instance'
 *      prettyName: // value for 'prettyName'
 *      args: // value for 'args'
 *      maxRunTime: // value for 'maxRunTime'
 *      generateName: // value for 'generateName'
 *   },
 * });
 */
export function useCreateCrownJobMutation(baseOptions?: Apollo.MutationHookOptions<CreateCrownJobMutation, CreateCrownJobMutationVariables>) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useMutation<CreateCrownJobMutation, CreateCrownJobMutationVariables>(CreateCrownJobDocument, options);
      }
export type CreateCrownJobMutationHookResult = ReturnType<typeof useCreateCrownJobMutation>;
export type CreateCrownJobMutationResult = Apollo.MutationResult<CreateCrownJobMutation>;
export type CreateCrownJobMutationOptions = Apollo.BaseMutationOptions<CreateCrownJobMutation, CreateCrownJobMutationVariables>;
export const CreateInstanceDocument = gql`
    mutation createInstance($tenantNamespace: String!, $templateId: String!, $workspaceNamespace: String!, $tenantId: String!, $generateName: String = "instance-", $nodeSelector: JSON) {
  createdInstance: createCrownlabsPolitoItV1alpha2NamespacedInstance(
    namespace: $tenantNamespace
    itPolitoCrownlabsV1alpha2InstanceInput: {kind: "Instance", apiVersion: "crownlabs.polito.it/v1alpha2", metadata: {generateName: $generateName}, spec: {templateCrownlabsPolitoItTemplateRef: {name: $templateId, namespace: $workspaceNamespace}, tenantCrownlabsPolitoItTenantRef: {name: $tenantId, namespace: $tenantNamespace}, nodeSelector: $nodeSelector}}
  ) {
    metadata {
      name
      namespace
      creationTimestamp
      labels
    }
    status {
      phase
      url
      nodeName
      nodeSelector
      environments {
        name
        phase
        ip
        initialReadyTime
      }
    }
    spec {
      running
      prettyName
      nodeSelector
      templateCrownlabsPolitoItTemplateRef {
        name
        namespace
        templateWrapper {
          itPolitoCrownlabsV1alpha2Template {
            spec {
              prettyName
              description
              job {
                environmentName
                editable
                args
                maxRunTime
                resources
              }
              environmentList {
                name
                guiEnabled
                persistent
                environmentType
              }
            }
          }
        }
      }
    }
  }
}
    `;
export type CreateInstanceMutationFn = Apollo.MutationFunction<CreateInstanceMutation, CreateInstanceMutationVariables>;

/**
 * __useCreateInstanceMutation__
 *
 * To run a mutation, you first call `useCreateInstanceMutation` within a React component and pass it any options that fit your needs.
 * When your component renders, `useCreateInstanceMutation` returns a tuple that includes:
 * - A mutate function that you can call at any time to execute the mutation
 * - An object with fields that represent the current status of the mutation's execution
 *
 * @param baseOptions options that will be passed into the mutation, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options-2;
 *
 * @example
 * const [createInstanceMutation, { data, loading, error }] = useCreateInstanceMutation({
 *   variables: {
 *      tenantNamespace: // value for 'tenantNamespace'
 *      templateId: // value for 'templateId'
 *      workspaceNamespace: // value for 'workspaceNamespace'
 *      tenantId: // value for 'tenantId'
 *      generateName: // value for 'generateName'
 *      nodeSelector: // value for 'nodeSelector'
 *   },
 * });
 */
export function useCreateInstanceMutation(baseOptions?: Apollo.MutationHookOptions<CreateInstanceMutation, CreateInstanceMutationVariables>) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useMutation<CreateInstanceMutation, CreateInstanceMutationVariables>(CreateInstanceDocument, options);
      }
export type CreateInstanceMutationHookResult = ReturnType<typeof useCreateInstanceMutation>;
export type CreateInstanceMutationResult = Apollo.MutationResult<CreateInstanceMutation>;
export type CreateInstanceMutationOptions = Apollo.BaseMutationOptions<CreateInstanceMutation, CreateInstanceMutationVariables>;
export const CreateSharedVolumeDocument = gql`
    mutation createSharedVolume($workspaceNamespace: String!, $prettyName: String!, $size: JSON!, $generateName: String = "shvol-") {
  createdSharedVolume: createCrownlabsPolitoItV1alpha2NamespacedSharedVolume(
    namespace: $workspaceNamespace
    itPolitoCrownlabsV1alpha2SharedVolumeInput: {kind: "SharedVolume", apiVersion: "crownlabs.polito.it/v1alpha2", spec: {prettyName: $prettyName, size: $size}, metadata: {generateName: $generateName, namespace: $workspaceNamespace}}
  ) {
    metadata {
      name
      namespace
    }
    spec {
      prettyName
      size
    }
    status {
      phase
    }
  }
}
    `;
export type CreateSharedVolumeMutationFn = Apollo.MutationFunction<CreateSharedVolumeMutation, CreateSharedVolumeMutationVariables>;

/**
 * __useCreateSharedVolumeMutation__
 *
 * To run a mutation, you first call `useCreateSharedVolumeMutation` within a React component and pass it any options that fit your needs.
 * When your component renders, `useCreateSharedVolumeMutation` returns a tuple that includes:
 * - A mutate function that you can call at any time to execute the mutation
 * - An object with fields that represent the current status of the mutation's execution
 *
 * @param baseOptions options that will be passed into the mutation, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options-2;
 *
 * @example
 * const [createSharedVolumeMutation, { data, loading, error }] = useCreateSharedVolumeMutation({
 *   variables: {
 *      workspaceNamespace: // value for 'workspaceNamespace'
 *      prettyName: // value for 'prettyName'
 *      size: // value for 'size'
 *      generateName: // value for 'generateName'
 *   },
 * });
 */
export function useCreateSharedVolumeMutation(baseOptions?: Apollo.MutationHookOptions<CreateSharedVolumeMutation, CreateSharedVolumeMutationVariables>) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useMutation<CreateSharedVolumeMutation, CreateSharedVolumeMutationVariables>(CreateSharedVolumeDocument, options);
      }
export type CreateSharedVolumeMutationHookResult = ReturnType<typeof useCreateSharedVolumeMutation>;
export type CreateSharedVolumeMutationResult = Apollo.MutationResult<CreateSharedVolumeMutation>;
export type CreateSharedVolumeMutationOptions = Apollo.BaseMutationOptions<CreateSharedVolumeMutation, CreateSharedVolumeMutationVariables>;
export const CreateTemplateDocument = gql`
    mutation createTemplate($workspaceId: String!, $workspaceNamespace: String!, $templateName: String!, $environmentList: [EnvironmentListListItemInput!]!, $templateId: String = "template-", $cleanupDeleteAfterCreation: String!, $descriptionTemplate: String!, $cleanupStopAfterInactivity: String!, $cleanupDeleteAfterInactivity: String!, $allowPublicExposure: Boolean, $nodeSelector: JSON, $job: JobInput) {
  createdTemplate: createCrownlabsPolitoItV1alpha2NamespacedTemplate(
    namespace: $workspaceNamespace
    itPolitoCrownlabsV1alpha2TemplateInput: {kind: "Template", apiVersion: "crownlabs.polito.it/v1alpha2", spec: {prettyName: $templateName, description: $descriptionTemplate, cleanup: {deleteAfterCreation: $cleanupDeleteAfterCreation, stopAfterInactivity: $cleanupStopAfterInactivity, deleteAfterInactivity: $cleanupDeleteAfterInactivity}, environmentList: $environmentList, allowPublicExposure: $allowPublicExposure, nodeSelector: $nodeSelector, job: $job, workspaceCrownlabsPolitoItWorkspaceRef: {name: $workspaceId}}, metadata: {generateName: $templateId, namespace: $workspaceNamespace}}
  ) {
    spec {
      prettyName
      description
      cleanup {
        deleteAfterCreation
        stopAfterInactivity
        deleteAfterInactivity
      }
      allowPublicExposure
      nodeSelector
      job {
        environmentName
        editable
        args
        maxRunTime
        resources
      }
      environmentList {
        name
        guiEnabled
        persistent
        resources {
          cpu
          disk
          memory
          otherResources
          reservedCPUPercentage
        }
      }
    }
    metadata {
      name
      namespace
    }
  }
}
    `;
export type CreateTemplateMutationFn = Apollo.MutationFunction<CreateTemplateMutation, CreateTemplateMutationVariables>;

/**
 * __useCreateTemplateMutation__
 *
 * To run a mutation, you first call `useCreateTemplateMutation` within a React component and pass it any options that fit your needs.
 * When your component renders, `useCreateTemplateMutation` returns a tuple that includes:
 * - A mutate function that you can call at any time to execute the mutation
 * - An object with fields that represent the current status of the mutation's execution
 *
 * @param baseOptions options that will be passed into the mutation, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options-2;
 *
 * @example
 * const [createTemplateMutation, { data, loading, error }] = useCreateTemplateMutation({
 *   variables: {
 *      workspaceId: // value for 'workspaceId'
 *      workspaceNamespace: // value for 'workspaceNamespace'
 *      templateName: // value for 'templateName'
 *      environmentList: // value for 'environmentList'
 *      templateId: // value for 'templateId'
 *      cleanupDeleteAfterCreation: // value for 'cleanupDeleteAfterCreation'
 *      descriptionTemplate: // value for 'descriptionTemplate'
 *      cleanupStopAfterInactivity: // value for 'cleanupStopAfterInactivity'
 *      cleanupDeleteAfterInactivity: // value for 'cleanupDeleteAfterInactivity'
 *      allowPublicExposure: // value for 'allowPublicExposure'
 *      nodeSelector: // value for 'nodeSelector'
 *      job: // value for 'job'
 *   },
 * });
 */
export function useCreateTemplateMutation(baseOptions?: Apollo.MutationHookOptions<CreateTemplateMutation, CreateTemplateMutationVariables>) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useMutation<CreateTemplateMutation, CreateTemplateMutationVariables>(CreateTemplateDocument, options);
      }
export type CreateTemplateMutationHookResult = ReturnType<typeof useCreateTemplateMutation>;
export type CreateTemplateMutationResult = Apollo.MutationResult<CreateTemplateMutation>;
export type CreateTemplateMutationOptions = Apollo.BaseMutationOptions<CreateTemplateMutation, CreateTemplateMutationVariables>;
export const CreateWorkspaceDocument = gql`
    mutation createWorkspace($name: String!, $prettyName: String!, $autoEnroll: AutoEnroll, $cpu: BigInt!, $memory: JSON!, $disk: JSON, $otherResources: JSON, $labels: JSON!, $instances: BigInt!) {
  createdWorkspace: createCrownlabsPolitoItV1alpha1Workspace(
    itPolitoCrownlabsV1alpha1WorkspaceInput: {kind: "Workspace", apiVersion: "crownlabs.polito.it/v1alpha1", spec: {prettyName: $prettyName, autoEnroll: $autoEnroll, quota: {cpu: $cpu, memory: $memory, disk: $disk, otherResources: $otherResources, instances: $instances}}, metadata: {name: $name, labels: $labels}}
  ) {
    spec {
      prettyName
      autoEnroll
      quota {
        cpu
        memory
        instances
        disk
        otherResources
      }
    }
    metadata {
      name
      namespace
    }
  }
}
    `;
export type CreateWorkspaceMutationFn = Apollo.MutationFunction<CreateWorkspaceMutation, CreateWorkspaceMutationVariables>;

/**
 * __useCreateWorkspaceMutation__
 *
 * To run a mutation, you first call `useCreateWorkspaceMutation` within a React component and pass it any options that fit your needs.
 * When your component renders, `useCreateWorkspaceMutation` returns a tuple that includes:
 * - A mutate function that you can call at any time to execute the mutation
 * - An object with fields that represent the current status of the mutation's execution
 *
 * @param baseOptions options that will be passed into the mutation, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options-2;
 *
 * @example
 * const [createWorkspaceMutation, { data, loading, error }] = useCreateWorkspaceMutation({
 *   variables: {
 *      name: // value for 'name'
 *      prettyName: // value for 'prettyName'
 *      autoEnroll: // value for 'autoEnroll'
 *      cpu: // value for 'cpu'
 *      memory: // value for 'memory'
 *      disk: // value for 'disk'
 *      otherResources: // value for 'otherResources'
 *      labels: // value for 'labels'
 *      instances: // value for 'instances'
 *   },
 * });
 */
export function useCreateWorkspaceMutation(baseOptions?: Apollo.MutationHookOptions<CreateWorkspaceMutation, CreateWorkspaceMutationVariables>) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useMutation<CreateWorkspaceMutation, CreateWorkspaceMutationVariables>(CreateWorkspaceDocument, options);
      }
export type CreateWorkspaceMutationHookResult = ReturnType<typeof useCreateWorkspaceMutation>;
export type CreateWorkspaceMutationResult = Apollo.MutationResult<CreateWorkspaceMutation>;
export type CreateWorkspaceMutationOptions = Apollo.BaseMutationOptions<CreateWorkspaceMutation, CreateWorkspaceMutationVariables>;
export const CreateWorkspaceImageDocument = gql`
    mutation createWorkspaceImage($destinationNamespace: String!, $sourceInstanceName: String!, $sourceInstanceNamespace: String!, $environmentName: String!, $imageName: String!, $resourceName: String!, $snapshotLabels: JSON!, $description: String = "") {
  createdImage: createCrownlabsPolitoItV1alpha2NamespacedInstanceSnapshot(
    namespace: $destinationNamespace
    itPolitoCrownlabsV1alpha2InstanceSnapshotInput: {apiVersion: "crownlabs.polito.it/v1alpha2", kind: "InstanceSnapshot", metadata: {name: $resourceName, namespace: $destinationNamespace, labels: $snapshotLabels}, spec: {instanceRef: {name: $sourceInstanceName, namespace: $sourceInstanceNamespace}, environment: $environmentName, imageName: $imageName, description: $description}}
  ) {
    metadata {
      name
      namespace
      uid
      creationTimestamp
      generation
      labels
    }
    spec {
      instanceRef {
        name
        namespace
      }
      environment
      imageName
      description
    }
    status {
      phase
      artifact {
        volumeSize
      }
      conditions {
        type
        status
        reason
        message
        observedGeneration
        lastTransitionTime
      }
    }
  }
}
    `;
export type CreateWorkspaceImageMutationFn = Apollo.MutationFunction<CreateWorkspaceImageMutation, CreateWorkspaceImageMutationVariables>;

/**
 * __useCreateWorkspaceImageMutation__
 *
 * To run a mutation, you first call `useCreateWorkspaceImageMutation` within a React component and pass it any options that fit your needs.
 * When your component renders, `useCreateWorkspaceImageMutation` returns a tuple that includes:
 * - A mutate function that you can call at any time to execute the mutation
 * - An object with fields that represent the current status of the mutation's execution
 *
 * @param baseOptions options that will be passed into the mutation, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options-2;
 *
 * @example
 * const [createWorkspaceImageMutation, { data, loading, error }] = useCreateWorkspaceImageMutation({
 *   variables: {
 *      destinationNamespace: // value for 'destinationNamespace'
 *      sourceInstanceName: // value for 'sourceInstanceName'
 *      sourceInstanceNamespace: // value for 'sourceInstanceNamespace'
 *      environmentName: // value for 'environmentName'
 *      imageName: // value for 'imageName'
 *      resourceName: // value for 'resourceName'
 *      snapshotLabels: // value for 'snapshotLabels'
 *      description: // value for 'description'
 *   },
 * });
 */
export function useCreateWorkspaceImageMutation(baseOptions?: Apollo.MutationHookOptions<CreateWorkspaceImageMutation, CreateWorkspaceImageMutationVariables>) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useMutation<CreateWorkspaceImageMutation, CreateWorkspaceImageMutationVariables>(CreateWorkspaceImageDocument, options);
      }
export type CreateWorkspaceImageMutationHookResult = ReturnType<typeof useCreateWorkspaceImageMutation>;
export type CreateWorkspaceImageMutationResult = Apollo.MutationResult<CreateWorkspaceImageMutation>;
export type CreateWorkspaceImageMutationOptions = Apollo.BaseMutationOptions<CreateWorkspaceImageMutation, CreateWorkspaceImageMutationVariables>;
export const DeleteCrownJobDocument = gql`
    mutation deleteCrownJob($tenantNamespace: String!, $name: String!) {
  deletedCrownJob: deleteCrownlabsPolitoItV1alpha2NamespacedCrownJob(
    namespace: $tenantNamespace
    name: $name
  ) {
    kind
  }
}
    `;
export type DeleteCrownJobMutationFn = Apollo.MutationFunction<DeleteCrownJobMutation, DeleteCrownJobMutationVariables>;

/**
 * __useDeleteCrownJobMutation__
 *
 * To run a mutation, you first call `useDeleteCrownJobMutation` within a React component and pass it any options that fit your needs.
 * When your component renders, `useDeleteCrownJobMutation` returns a tuple that includes:
 * - A mutate function that you can call at any time to execute the mutation
 * - An object with fields that represent the current status of the mutation's execution
 *
 * @param baseOptions options that will be passed into the mutation, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options-2;
 *
 * @example
 * const [deleteCrownJobMutation, { data, loading, error }] = useDeleteCrownJobMutation({
 *   variables: {
 *      tenantNamespace: // value for 'tenantNamespace'
 *      name: // value for 'name'
 *   },
 * });
 */
export function useDeleteCrownJobMutation(baseOptions?: Apollo.MutationHookOptions<DeleteCrownJobMutation, DeleteCrownJobMutationVariables>) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useMutation<DeleteCrownJobMutation, DeleteCrownJobMutationVariables>(DeleteCrownJobDocument, options);
      }
export type DeleteCrownJobMutationHookResult = ReturnType<typeof useDeleteCrownJobMutation>;
export type DeleteCrownJobMutationResult = Apollo.MutationResult<DeleteCrownJobMutation>;
export type DeleteCrownJobMutationOptions = Apollo.BaseMutationOptions<DeleteCrownJobMutation, DeleteCrownJobMutationVariables>;
export const DeleteInstanceDocument = gql`
    mutation deleteInstance($tenantNamespace: String!, $instanceId: String!) {
  deletedInstance: deleteCrownlabsPolitoItV1alpha2NamespacedInstance(
    namespace: $tenantNamespace
    name: $instanceId
  ) {
    kind
  }
}
    `;
export type DeleteInstanceMutationFn = Apollo.MutationFunction<DeleteInstanceMutation, DeleteInstanceMutationVariables>;

/**
 * __useDeleteInstanceMutation__
 *
 * To run a mutation, you first call `useDeleteInstanceMutation` within a React component and pass it any options that fit your needs.
 * When your component renders, `useDeleteInstanceMutation` returns a tuple that includes:
 * - A mutate function that you can call at any time to execute the mutation
 * - An object with fields that represent the current status of the mutation's execution
 *
 * @param baseOptions options that will be passed into the mutation, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options-2;
 *
 * @example
 * const [deleteInstanceMutation, { data, loading, error }] = useDeleteInstanceMutation({
 *   variables: {
 *      tenantNamespace: // value for 'tenantNamespace'
 *      instanceId: // value for 'instanceId'
 *   },
 * });
 */
export function useDeleteInstanceMutation(baseOptions?: Apollo.MutationHookOptions<DeleteInstanceMutation, DeleteInstanceMutationVariables>) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useMutation<DeleteInstanceMutation, DeleteInstanceMutationVariables>(DeleteInstanceDocument, options);
      }
export type DeleteInstanceMutationHookResult = ReturnType<typeof useDeleteInstanceMutation>;
export type DeleteInstanceMutationResult = Apollo.MutationResult<DeleteInstanceMutation>;
export type DeleteInstanceMutationOptions = Apollo.BaseMutationOptions<DeleteInstanceMutation, DeleteInstanceMutationVariables>;
export const DeleteLabelSelectorInstancesDocument = gql`
    mutation deleteLabelSelectorInstances($tenantNamespace: String!, $labels: String) {
  deleteLabelSelectorInstances: deleteCrownlabsPolitoItV1alpha2CollectionNamespacedInstance(
    namespace: $tenantNamespace
    labelSelector: $labels
  ) {
    kind
  }
}
    `;
export type DeleteLabelSelectorInstancesMutationFn = Apollo.MutationFunction<DeleteLabelSelectorInstancesMutation, DeleteLabelSelectorInstancesMutationVariables>;

/**
 * __useDeleteLabelSelectorInstancesMutation__
 *
 * To run a mutation, you first call `useDeleteLabelSelectorInstancesMutation` within a React component and pass it any options that fit your needs.
 * When your component renders, `useDeleteLabelSelectorInstancesMutation` returns a tuple that includes:
 * - A mutate function that you can call at any time to execute the mutation
 * - An object with fields that represent the current status of the mutation's execution
 *
 * @param baseOptions options that will be passed into the mutation, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options-2;
 *
 * @example
 * const [deleteLabelSelectorInstancesMutation, { data, loading, error }] = useDeleteLabelSelectorInstancesMutation({
 *   variables: {
 *      tenantNamespace: // value for 'tenantNamespace'
 *      labels: // value for 'labels'
 *   },
 * });
 */
export function useDeleteLabelSelectorInstancesMutation(baseOptions?: Apollo.MutationHookOptions<DeleteLabelSelectorInstancesMutation, DeleteLabelSelectorInstancesMutationVariables>) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useMutation<DeleteLabelSelectorInstancesMutation, DeleteLabelSelectorInstancesMutationVariables>(DeleteLabelSelectorInstancesDocument, options);
      }
export type DeleteLabelSelectorInstancesMutationHookResult = ReturnType<typeof useDeleteLabelSelectorInstancesMutation>;
export type DeleteLabelSelectorInstancesMutationResult = Apollo.MutationResult<DeleteLabelSelectorInstancesMutation>;
export type DeleteLabelSelectorInstancesMutationOptions = Apollo.BaseMutationOptions<DeleteLabelSelectorInstancesMutation, DeleteLabelSelectorInstancesMutationVariables>;
export const DeleteSharedVolumeDocument = gql`
    mutation deleteSharedVolume($workspaceNamespace: String!, $name: String!) {
  deleteCrownlabsPolitoItV1alpha2NamespacedSharedVolume(
    name: $name
    namespace: $workspaceNamespace
  ) {
    kind
  }
}
    `;
export type DeleteSharedVolumeMutationFn = Apollo.MutationFunction<DeleteSharedVolumeMutation, DeleteSharedVolumeMutationVariables>;

/**
 * __useDeleteSharedVolumeMutation__
 *
 * To run a mutation, you first call `useDeleteSharedVolumeMutation` within a React component and pass it any options that fit your needs.
 * When your component renders, `useDeleteSharedVolumeMutation` returns a tuple that includes:
 * - A mutate function that you can call at any time to execute the mutation
 * - An object with fields that represent the current status of the mutation's execution
 *
 * @param baseOptions options that will be passed into the mutation, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options-2;
 *
 * @example
 * const [deleteSharedVolumeMutation, { data, loading, error }] = useDeleteSharedVolumeMutation({
 *   variables: {
 *      workspaceNamespace: // value for 'workspaceNamespace'
 *      name: // value for 'name'
 *   },
 * });
 */
export function useDeleteSharedVolumeMutation(baseOptions?: Apollo.MutationHookOptions<DeleteSharedVolumeMutation, DeleteSharedVolumeMutationVariables>) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useMutation<DeleteSharedVolumeMutation, DeleteSharedVolumeMutationVariables>(DeleteSharedVolumeDocument, options);
      }
export type DeleteSharedVolumeMutationHookResult = ReturnType<typeof useDeleteSharedVolumeMutation>;
export type DeleteSharedVolumeMutationResult = Apollo.MutationResult<DeleteSharedVolumeMutation>;
export type DeleteSharedVolumeMutationOptions = Apollo.BaseMutationOptions<DeleteSharedVolumeMutation, DeleteSharedVolumeMutationVariables>;
export const DeleteTemplateDocument = gql`
    mutation deleteTemplate($workspaceNamespace: String!, $templateId: String!) {
  deletedTemplate: deleteCrownlabsPolitoItV1alpha2NamespacedTemplate(
    namespace: $workspaceNamespace
    name: $templateId
  ) {
    kind
  }
}
    `;
export type DeleteTemplateMutationFn = Apollo.MutationFunction<DeleteTemplateMutation, DeleteTemplateMutationVariables>;

/**
 * __useDeleteTemplateMutation__
 *
 * To run a mutation, you first call `useDeleteTemplateMutation` within a React component and pass it any options that fit your needs.
 * When your component renders, `useDeleteTemplateMutation` returns a tuple that includes:
 * - A mutate function that you can call at any time to execute the mutation
 * - An object with fields that represent the current status of the mutation's execution
 *
 * @param baseOptions options that will be passed into the mutation, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options-2;
 *
 * @example
 * const [deleteTemplateMutation, { data, loading, error }] = useDeleteTemplateMutation({
 *   variables: {
 *      workspaceNamespace: // value for 'workspaceNamespace'
 *      templateId: // value for 'templateId'
 *   },
 * });
 */
export function useDeleteTemplateMutation(baseOptions?: Apollo.MutationHookOptions<DeleteTemplateMutation, DeleteTemplateMutationVariables>) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useMutation<DeleteTemplateMutation, DeleteTemplateMutationVariables>(DeleteTemplateDocument, options);
      }
export type DeleteTemplateMutationHookResult = ReturnType<typeof useDeleteTemplateMutation>;
export type DeleteTemplateMutationResult = Apollo.MutationResult<DeleteTemplateMutation>;
export type DeleteTemplateMutationOptions = Apollo.BaseMutationOptions<DeleteTemplateMutation, DeleteTemplateMutationVariables>;
export const DeleteTenantDocument = gql`
    mutation deleteTenant($name: String!) {
  deleteCrownlabsPolitoItV1alpha2Tenant(name: $name) {
    kind
  }
}
    `;
export type DeleteTenantMutationFn = Apollo.MutationFunction<DeleteTenantMutation, DeleteTenantMutationVariables>;

/**
 * __useDeleteTenantMutation__
 *
 * To run a mutation, you first call `useDeleteTenantMutation` within a React component and pass it any options that fit your needs.
 * When your component renders, `useDeleteTenantMutation` returns a tuple that includes:
 * - A mutate function that you can call at any time to execute the mutation
 * - An object with fields that represent the current status of the mutation's execution
 *
 * @param baseOptions options that will be passed into the mutation, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options-2;
 *
 * @example
 * const [deleteTenantMutation, { data, loading, error }] = useDeleteTenantMutation({
 *   variables: {
 *      name: // value for 'name'
 *   },
 * });
 */
export function useDeleteTenantMutation(baseOptions?: Apollo.MutationHookOptions<DeleteTenantMutation, DeleteTenantMutationVariables>) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useMutation<DeleteTenantMutation, DeleteTenantMutationVariables>(DeleteTenantDocument, options);
      }
export type DeleteTenantMutationHookResult = ReturnType<typeof useDeleteTenantMutation>;
export type DeleteTenantMutationResult = Apollo.MutationResult<DeleteTenantMutation>;
export type DeleteTenantMutationOptions = Apollo.BaseMutationOptions<DeleteTenantMutation, DeleteTenantMutationVariables>;
export const DeleteWorkspaceDocument = gql`
    mutation deleteWorkspace($name: String!) {
  deletedWorkspace: deleteCrownlabsPolitoItV1alpha1Workspace(name: $name) {
    kind
  }
}
    `;
export type DeleteWorkspaceMutationFn = Apollo.MutationFunction<DeleteWorkspaceMutation, DeleteWorkspaceMutationVariables>;

/**
 * __useDeleteWorkspaceMutation__
 *
 * To run a mutation, you first call `useDeleteWorkspaceMutation` within a React component and pass it any options that fit your needs.
 * When your component renders, `useDeleteWorkspaceMutation` returns a tuple that includes:
 * - A mutate function that you can call at any time to execute the mutation
 * - An object with fields that represent the current status of the mutation's execution
 *
 * @param baseOptions options that will be passed into the mutation, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options-2;
 *
 * @example
 * const [deleteWorkspaceMutation, { data, loading, error }] = useDeleteWorkspaceMutation({
 *   variables: {
 *      name: // value for 'name'
 *   },
 * });
 */
export function useDeleteWorkspaceMutation(baseOptions?: Apollo.MutationHookOptions<DeleteWorkspaceMutation, DeleteWorkspaceMutationVariables>) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useMutation<DeleteWorkspaceMutation, DeleteWorkspaceMutationVariables>(DeleteWorkspaceDocument, options);
      }
export type DeleteWorkspaceMutationHookResult = ReturnType<typeof useDeleteWorkspaceMutation>;
export type DeleteWorkspaceMutationResult = Apollo.MutationResult<DeleteWorkspaceMutation>;
export type DeleteWorkspaceMutationOptions = Apollo.BaseMutationOptions<DeleteWorkspaceMutation, DeleteWorkspaceMutationVariables>;
export const DeleteWorkspaceImageDocument = gql`
    mutation deleteWorkspaceImage($workspaceNamespace: String!, $imageName: String!) {
  deletedImage: deleteCrownlabsPolitoItV1alpha2NamespacedInstanceSnapshot(
    namespace: $workspaceNamespace
    name: $imageName
  ) {
    kind
  }
}
    `;
export type DeleteWorkspaceImageMutationFn = Apollo.MutationFunction<DeleteWorkspaceImageMutation, DeleteWorkspaceImageMutationVariables>;

/**
 * __useDeleteWorkspaceImageMutation__
 *
 * To run a mutation, you first call `useDeleteWorkspaceImageMutation` within a React component and pass it any options that fit your needs.
 * When your component renders, `useDeleteWorkspaceImageMutation` returns a tuple that includes:
 * - A mutate function that you can call at any time to execute the mutation
 * - An object with fields that represent the current status of the mutation's execution
 *
 * @param baseOptions options that will be passed into the mutation, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options-2;
 *
 * @example
 * const [deleteWorkspaceImageMutation, { data, loading, error }] = useDeleteWorkspaceImageMutation({
 *   variables: {
 *      workspaceNamespace: // value for 'workspaceNamespace'
 *      imageName: // value for 'imageName'
 *   },
 * });
 */
export function useDeleteWorkspaceImageMutation(baseOptions?: Apollo.MutationHookOptions<DeleteWorkspaceImageMutation, DeleteWorkspaceImageMutationVariables>) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useMutation<DeleteWorkspaceImageMutation, DeleteWorkspaceImageMutationVariables>(DeleteWorkspaceImageDocument, options);
      }
export type DeleteWorkspaceImageMutationHookResult = ReturnType<typeof useDeleteWorkspaceImageMutation>;
export type DeleteWorkspaceImageMutationResult = Apollo.MutationResult<DeleteWorkspaceImageMutation>;
export type DeleteWorkspaceImageMutationOptions = Apollo.BaseMutationOptions<DeleteWorkspaceImageMutation, DeleteWorkspaceImageMutationVariables>;
export const AllTemplatesDocument = gql`
    query allTemplates {
  allTemplates: listCrownlabsPolitoItV1alpha2TemplateForAllNamespaces {
    items {
      metadata {
        name
        namespace
      }
    }
  }
}
    `;

/**
 * __useAllTemplatesQuery__
 *
 * To run a query within a React component, call `useAllTemplatesQuery` and pass it any options that fit your needs.
 * When your component renders, `useAllTemplatesQuery` returns an object from Apollo Client that contains loading, error, and data properties
 * you can use to render your UI.
 *
 * @param baseOptions options that will be passed into the query, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options;
 *
 * @example
 * const { data, loading, error } = useAllTemplatesQuery({
 *   variables: {
 *   },
 * });
 */
export function useAllTemplatesQuery(baseOptions?: Apollo.QueryHookOptions<AllTemplatesQuery, AllTemplatesQueryVariables>) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useQuery<AllTemplatesQuery, AllTemplatesQueryVariables>(AllTemplatesDocument, options);
      }
export function useAllTemplatesLazyQuery(baseOptions?: Apollo.LazyQueryHookOptions<AllTemplatesQuery, AllTemplatesQueryVariables>) {
          const options = {...defaultOptions, ...baseOptions}
          return Apollo.useLazyQuery<AllTemplatesQuery, AllTemplatesQueryVariables>(AllTemplatesDocument, options);
        }
// @ts-ignore
export function useAllTemplatesSuspenseQuery(baseOptions?: Apollo.SuspenseQueryHookOptions<AllTemplatesQuery, AllTemplatesQueryVariables>): Apollo.UseSuspenseQueryResult<AllTemplatesQuery, AllTemplatesQueryVariables>;
export function useAllTemplatesSuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<AllTemplatesQuery, AllTemplatesQueryVariables>): Apollo.UseSuspenseQueryResult<AllTemplatesQuery | undefined, AllTemplatesQueryVariables>;
export function useAllTemplatesSuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<AllTemplatesQuery, AllTemplatesQueryVariables>) {
          const options = baseOptions === Apollo.skipToken ? baseOptions : {...defaultOptions, ...baseOptions}
          return Apollo.useSuspenseQuery<AllTemplatesQuery, AllTemplatesQueryVariables>(AllTemplatesDocument, options);
        }
export type AllTemplatesQueryHookResult = ReturnType<typeof useAllTemplatesQuery>;
export type AllTemplatesLazyQueryHookResult = ReturnType<typeof useAllTemplatesLazyQuery>;
export type AllTemplatesSuspenseQueryHookResult = ReturnType<typeof useAllTemplatesSuspenseQuery>;
export type AllTemplatesQueryResult = Apollo.QueryResult<AllTemplatesQuery, AllTemplatesQueryVariables>;
export const CrownJobsDocument = gql`
    query crownJobs($tenantNamespace: String!) {
  crownJobList: listCrownlabsPolitoItV1alpha2NamespacedCrownJob(
    namespace: $tenantNamespace
  ) {
    crownJobs: items {
      metadata {
        name
        namespace
        creationTimestamp
        deletionTimestamp
      }
      spec {
        instance
        prettyName
        args
        maxRunTime
      }
      status {
        phase
        reason
        message
        queuePosition
        deadline
        runFolder
      }
    }
  }
}
    `;

/**
 * __useCrownJobsQuery__
 *
 * To run a query within a React component, call `useCrownJobsQuery` and pass it any options that fit your needs.
 * When your component renders, `useCrownJobsQuery` returns an object from Apollo Client that contains loading, error, and data properties
 * you can use to render your UI.
 *
 * @param baseOptions options that will be passed into the query, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options;
 *
 * @example
 * const { data, loading, error } = useCrownJobsQuery({
 *   variables: {
 *      tenantNamespace: // value for 'tenantNamespace'
 *   },
 * });
 */
export function useCrownJobsQuery(baseOptions: Apollo.QueryHookOptions<CrownJobsQuery, CrownJobsQueryVariables> & ({ variables: CrownJobsQueryVariables; skip?: boolean; } | { skip: boolean; }) ) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useQuery<CrownJobsQuery, CrownJobsQueryVariables>(CrownJobsDocument, options);
      }
export function useCrownJobsLazyQuery(baseOptions?: Apollo.LazyQueryHookOptions<CrownJobsQuery, CrownJobsQueryVariables>) {
          const options = {...defaultOptions, ...baseOptions}
          return Apollo.useLazyQuery<CrownJobsQuery, CrownJobsQueryVariables>(CrownJobsDocument, options);
        }
// @ts-ignore
export function useCrownJobsSuspenseQuery(baseOptions?: Apollo.SuspenseQueryHookOptions<CrownJobsQuery, CrownJobsQueryVariables>): Apollo.UseSuspenseQueryResult<CrownJobsQuery, CrownJobsQueryVariables>;
export function useCrownJobsSuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<CrownJobsQuery, CrownJobsQueryVariables>): Apollo.UseSuspenseQueryResult<CrownJobsQuery | undefined, CrownJobsQueryVariables>;
export function useCrownJobsSuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<CrownJobsQuery, CrownJobsQueryVariables>) {
          const options = baseOptions === Apollo.skipToken ? baseOptions : {...defaultOptions, ...baseOptions}
          return Apollo.useSuspenseQuery<CrownJobsQuery, CrownJobsQueryVariables>(CrownJobsDocument, options);
        }
export type CrownJobsQueryHookResult = ReturnType<typeof useCrownJobsQuery>;
export type CrownJobsLazyQueryHookResult = ReturnType<typeof useCrownJobsLazyQuery>;
export type CrownJobsSuspenseQueryHookResult = ReturnType<typeof useCrownJobsSuspenseQuery>;
export type CrownJobsQueryResult = Apollo.QueryResult<CrownJobsQuery, CrownJobsQueryVariables>;
export const ImageListDocument = gql`
    query imageList($name: String!) {
  imageList: itPolitoCrownlabsV1alpha1ImageList(name: $name) {
    metadata {
      name
    }
    spec {
      projectBaseName
      registryName
      images {
        name
        versions
        versionDetails {
          version
          volumeSize
        }
      }
    }
  }
}
    `;

/**
 * __useImageListQuery__
 *
 * To run a query within a React component, call `useImageListQuery` and pass it any options that fit your needs.
 * When your component renders, `useImageListQuery` returns an object from Apollo Client that contains loading, error, and data properties
 * you can use to render your UI.
 *
 * @param baseOptions options that will be passed into the query, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options;
 *
 * @example
 * const { data, loading, error } = useImageListQuery({
 *   variables: {
 *      name: // value for 'name'
 *   },
 * });
 */
export function useImageListQuery(baseOptions: Apollo.QueryHookOptions<ImageListQuery, ImageListQueryVariables> & ({ variables: ImageListQueryVariables; skip?: boolean; } | { skip: boolean; }) ) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useQuery<ImageListQuery, ImageListQueryVariables>(ImageListDocument, options);
      }
export function useImageListLazyQuery(baseOptions?: Apollo.LazyQueryHookOptions<ImageListQuery, ImageListQueryVariables>) {
          const options = {...defaultOptions, ...baseOptions}
          return Apollo.useLazyQuery<ImageListQuery, ImageListQueryVariables>(ImageListDocument, options);
        }
// @ts-ignore
export function useImageListSuspenseQuery(baseOptions?: Apollo.SuspenseQueryHookOptions<ImageListQuery, ImageListQueryVariables>): Apollo.UseSuspenseQueryResult<ImageListQuery, ImageListQueryVariables>;
export function useImageListSuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<ImageListQuery, ImageListQueryVariables>): Apollo.UseSuspenseQueryResult<ImageListQuery | undefined, ImageListQueryVariables>;
export function useImageListSuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<ImageListQuery, ImageListQueryVariables>) {
          const options = baseOptions === Apollo.skipToken ? baseOptions : {...defaultOptions, ...baseOptions}
          return Apollo.useSuspenseQuery<ImageListQuery, ImageListQueryVariables>(ImageListDocument, options);
        }
export type ImageListQueryHookResult = ReturnType<typeof useImageListQuery>;
export type ImageListLazyQueryHookResult = ReturnType<typeof useImageListLazyQuery>;
export type ImageListSuspenseQueryHookResult = ReturnType<typeof useImageListSuspenseQuery>;
export type ImageListQueryResult = Apollo.QueryResult<ImageListQuery, ImageListQueryVariables>;
export const OwnedInstancesDocument = gql`
    query ownedInstances($tenantNamespace: String!) {
  instanceList: listCrownlabsPolitoItV1alpha2NamespacedInstance(
    namespace: $tenantNamespace
  ) {
    instances: items {
      metadata {
        name
        namespace
        creationTimestamp
        labels
        annotations
      }
      status {
        phase
        url
        nodeName
        nodeSelector
        publicExposure {
          externalIP
          phase
          ports {
            name
            port
            protocol
            targetPort
          }
        }
        environments {
          name
          phase
          ip
          initialReadyTime
        }
      }
      spec {
        running
        prettyName
        publicExposure {
          ports {
            name
            port
            targetPort
            protocol
          }
        }
        tenantCrownlabsPolitoItTenantRef {
          name
        }
        templateCrownlabsPolitoItTemplateRef {
          name
          namespace
          templateWrapper {
            itPolitoCrownlabsV1alpha2Template {
              spec {
                prettyName
                description
                allowPublicExposure
                job {
                  environmentName
                  editable
                  args
                  maxRunTime
                  resources
                }
                cleanup {
                  deleteAfterCreation
                  stopAfterInactivity
                  deleteAfterInactivity
                }
                environmentList {
                  name
                  guiEnabled
                  persistent
                  environmentType
                  resources {
                    cpu
                    memory
                    disk
                    otherResources
                  }
                }
              }
            }
          }
        }
      }
    }
  }
}
    `;

/**
 * __useOwnedInstancesQuery__
 *
 * To run a query within a React component, call `useOwnedInstancesQuery` and pass it any options that fit your needs.
 * When your component renders, `useOwnedInstancesQuery` returns an object from Apollo Client that contains loading, error, and data properties
 * you can use to render your UI.
 *
 * @param baseOptions options that will be passed into the query, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options;
 *
 * @example
 * const { data, loading, error } = useOwnedInstancesQuery({
 *   variables: {
 *      tenantNamespace: // value for 'tenantNamespace'
 *   },
 * });
 */
export function useOwnedInstancesQuery(baseOptions: Apollo.QueryHookOptions<OwnedInstancesQuery, OwnedInstancesQueryVariables> & ({ variables: OwnedInstancesQueryVariables; skip?: boolean; } | { skip: boolean; }) ) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useQuery<OwnedInstancesQuery, OwnedInstancesQueryVariables>(OwnedInstancesDocument, options);
      }
export function useOwnedInstancesLazyQuery(baseOptions?: Apollo.LazyQueryHookOptions<OwnedInstancesQuery, OwnedInstancesQueryVariables>) {
          const options = {...defaultOptions, ...baseOptions}
          return Apollo.useLazyQuery<OwnedInstancesQuery, OwnedInstancesQueryVariables>(OwnedInstancesDocument, options);
        }
// @ts-ignore
export function useOwnedInstancesSuspenseQuery(baseOptions?: Apollo.SuspenseQueryHookOptions<OwnedInstancesQuery, OwnedInstancesQueryVariables>): Apollo.UseSuspenseQueryResult<OwnedInstancesQuery, OwnedInstancesQueryVariables>;
export function useOwnedInstancesSuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<OwnedInstancesQuery, OwnedInstancesQueryVariables>): Apollo.UseSuspenseQueryResult<OwnedInstancesQuery | undefined, OwnedInstancesQueryVariables>;
export function useOwnedInstancesSuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<OwnedInstancesQuery, OwnedInstancesQueryVariables>) {
          const options = baseOptions === Apollo.skipToken ? baseOptions : {...defaultOptions, ...baseOptions}
          return Apollo.useSuspenseQuery<OwnedInstancesQuery, OwnedInstancesQueryVariables>(OwnedInstancesDocument, options);
        }
export type OwnedInstancesQueryHookResult = ReturnType<typeof useOwnedInstancesQuery>;
export type OwnedInstancesLazyQueryHookResult = ReturnType<typeof useOwnedInstancesLazyQuery>;
export type OwnedInstancesSuspenseQueryHookResult = ReturnType<typeof useOwnedInstancesSuspenseQuery>;
export type OwnedInstancesQueryResult = Apollo.QueryResult<OwnedInstancesQuery, OwnedInstancesQueryVariables>;
export const InstancesLabelSelectorDocument = gql`
    query instancesLabelSelector($labels: String) {
  instanceList: itPolitoCrownlabsV1alpha2InstanceList(labelSelector: $labels) {
    instances: items {
      metadata {
        name
        namespace
        creationTimestamp
        annotations
      }
      status {
        phase
        url
        nodeName
        nodeSelector
        publicExposure {
          externalIP
          phase
          ports {
            name
            port
            protocol
            targetPort
          }
        }
        environments {
          name
          phase
          ip
        }
      }
      spec {
        running
        prettyName
        publicExposure {
          ports {
            name
            port
            targetPort
            protocol
          }
        }
        tenantCrownlabsPolitoItTenantRef {
          name
          tenantV1alpha2Wrapper {
            itPolitoCrownlabsV1alpha2Tenant {
              spec {
                firstName
                lastName
              }
            }
          }
        }
        templateCrownlabsPolitoItTemplateRef {
          name
          namespace
          templateWrapper {
            itPolitoCrownlabsV1alpha2Template {
              spec {
                prettyName
                description
                allowPublicExposure
                job {
                  environmentName
                  editable
                  args
                  maxRunTime
                  resources
                }
                cleanup {
                  deleteAfterCreation
                  stopAfterInactivity
                  deleteAfterInactivity
                }
                environmentList {
                  name
                  guiEnabled
                  persistent
                  environmentType
                }
              }
            }
          }
        }
      }
    }
  }
}
    `;

/**
 * __useInstancesLabelSelectorQuery__
 *
 * To run a query within a React component, call `useInstancesLabelSelectorQuery` and pass it any options that fit your needs.
 * When your component renders, `useInstancesLabelSelectorQuery` returns an object from Apollo Client that contains loading, error, and data properties
 * you can use to render your UI.
 *
 * @param baseOptions options that will be passed into the query, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options;
 *
 * @example
 * const { data, loading, error } = useInstancesLabelSelectorQuery({
 *   variables: {
 *      labels: // value for 'labels'
 *   },
 * });
 */
export function useInstancesLabelSelectorQuery(baseOptions?: Apollo.QueryHookOptions<InstancesLabelSelectorQuery, InstancesLabelSelectorQueryVariables>) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useQuery<InstancesLabelSelectorQuery, InstancesLabelSelectorQueryVariables>(InstancesLabelSelectorDocument, options);
      }
export function useInstancesLabelSelectorLazyQuery(baseOptions?: Apollo.LazyQueryHookOptions<InstancesLabelSelectorQuery, InstancesLabelSelectorQueryVariables>) {
          const options = {...defaultOptions, ...baseOptions}
          return Apollo.useLazyQuery<InstancesLabelSelectorQuery, InstancesLabelSelectorQueryVariables>(InstancesLabelSelectorDocument, options);
        }
// @ts-ignore
export function useInstancesLabelSelectorSuspenseQuery(baseOptions?: Apollo.SuspenseQueryHookOptions<InstancesLabelSelectorQuery, InstancesLabelSelectorQueryVariables>): Apollo.UseSuspenseQueryResult<InstancesLabelSelectorQuery, InstancesLabelSelectorQueryVariables>;
export function useInstancesLabelSelectorSuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<InstancesLabelSelectorQuery, InstancesLabelSelectorQueryVariables>): Apollo.UseSuspenseQueryResult<InstancesLabelSelectorQuery | undefined, InstancesLabelSelectorQueryVariables>;
export function useInstancesLabelSelectorSuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<InstancesLabelSelectorQuery, InstancesLabelSelectorQueryVariables>) {
          const options = baseOptions === Apollo.skipToken ? baseOptions : {...defaultOptions, ...baseOptions}
          return Apollo.useSuspenseQuery<InstancesLabelSelectorQuery, InstancesLabelSelectorQueryVariables>(InstancesLabelSelectorDocument, options);
        }
export type InstancesLabelSelectorQueryHookResult = ReturnType<typeof useInstancesLabelSelectorQuery>;
export type InstancesLabelSelectorLazyQueryHookResult = ReturnType<typeof useInstancesLabelSelectorLazyQuery>;
export type InstancesLabelSelectorSuspenseQueryHookResult = ReturnType<typeof useInstancesLabelSelectorSuspenseQuery>;
export type InstancesLabelSelectorQueryResult = Apollo.QueryResult<InstancesLabelSelectorQuery, InstancesLabelSelectorQueryVariables>;
export const NodesLabelsDocument = gql`
    query nodesLabels {
  labels: getLabels {
    key
    value
  }
}
    `;

/**
 * __useNodesLabelsQuery__
 *
 * To run a query within a React component, call `useNodesLabelsQuery` and pass it any options that fit your needs.
 * When your component renders, `useNodesLabelsQuery` returns an object from Apollo Client that contains loading, error, and data properties
 * you can use to render your UI.
 *
 * @param baseOptions options that will be passed into the query, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options;
 *
 * @example
 * const { data, loading, error } = useNodesLabelsQuery({
 *   variables: {
 *   },
 * });
 */
export function useNodesLabelsQuery(baseOptions?: Apollo.QueryHookOptions<NodesLabelsQuery, NodesLabelsQueryVariables>) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useQuery<NodesLabelsQuery, NodesLabelsQueryVariables>(NodesLabelsDocument, options);
      }
export function useNodesLabelsLazyQuery(baseOptions?: Apollo.LazyQueryHookOptions<NodesLabelsQuery, NodesLabelsQueryVariables>) {
          const options = {...defaultOptions, ...baseOptions}
          return Apollo.useLazyQuery<NodesLabelsQuery, NodesLabelsQueryVariables>(NodesLabelsDocument, options);
        }
// @ts-ignore
export function useNodesLabelsSuspenseQuery(baseOptions?: Apollo.SuspenseQueryHookOptions<NodesLabelsQuery, NodesLabelsQueryVariables>): Apollo.UseSuspenseQueryResult<NodesLabelsQuery, NodesLabelsQueryVariables>;
export function useNodesLabelsSuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<NodesLabelsQuery, NodesLabelsQueryVariables>): Apollo.UseSuspenseQueryResult<NodesLabelsQuery | undefined, NodesLabelsQueryVariables>;
export function useNodesLabelsSuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<NodesLabelsQuery, NodesLabelsQueryVariables>) {
          const options = baseOptions === Apollo.skipToken ? baseOptions : {...defaultOptions, ...baseOptions}
          return Apollo.useSuspenseQuery<NodesLabelsQuery, NodesLabelsQueryVariables>(NodesLabelsDocument, options);
        }
export type NodesLabelsQueryHookResult = ReturnType<typeof useNodesLabelsQuery>;
export type NodesLabelsLazyQueryHookResult = ReturnType<typeof useNodesLabelsLazyQuery>;
export type NodesLabelsSuspenseQueryHookResult = ReturnType<typeof useNodesLabelsSuspenseQuery>;
export type NodesLabelsQueryResult = Apollo.QueryResult<NodesLabelsQuery, NodesLabelsQueryVariables>;
export const WorkspaceSharedVolumesDocument = gql`
    query workspaceSharedVolumes($workspaceNamespace: String!) {
  sharedvolumeList: itPolitoCrownlabsV1alpha2SharedVolumeList(
    namespace: $workspaceNamespace
  ) {
    sharedvolumes: items {
      spec {
        prettyName
        size
      }
      status {
        phase
      }
      metadata {
        name
        namespace
      }
    }
  }
}
    `;

/**
 * __useWorkspaceSharedVolumesQuery__
 *
 * To run a query within a React component, call `useWorkspaceSharedVolumesQuery` and pass it any options that fit your needs.
 * When your component renders, `useWorkspaceSharedVolumesQuery` returns an object from Apollo Client that contains loading, error, and data properties
 * you can use to render your UI.
 *
 * @param baseOptions options that will be passed into the query, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options;
 *
 * @example
 * const { data, loading, error } = useWorkspaceSharedVolumesQuery({
 *   variables: {
 *      workspaceNamespace: // value for 'workspaceNamespace'
 *   },
 * });
 */
export function useWorkspaceSharedVolumesQuery(baseOptions: Apollo.QueryHookOptions<WorkspaceSharedVolumesQuery, WorkspaceSharedVolumesQueryVariables> & ({ variables: WorkspaceSharedVolumesQueryVariables; skip?: boolean; } | { skip: boolean; }) ) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useQuery<WorkspaceSharedVolumesQuery, WorkspaceSharedVolumesQueryVariables>(WorkspaceSharedVolumesDocument, options);
      }
export function useWorkspaceSharedVolumesLazyQuery(baseOptions?: Apollo.LazyQueryHookOptions<WorkspaceSharedVolumesQuery, WorkspaceSharedVolumesQueryVariables>) {
          const options = {...defaultOptions, ...baseOptions}
          return Apollo.useLazyQuery<WorkspaceSharedVolumesQuery, WorkspaceSharedVolumesQueryVariables>(WorkspaceSharedVolumesDocument, options);
        }
// @ts-ignore
export function useWorkspaceSharedVolumesSuspenseQuery(baseOptions?: Apollo.SuspenseQueryHookOptions<WorkspaceSharedVolumesQuery, WorkspaceSharedVolumesQueryVariables>): Apollo.UseSuspenseQueryResult<WorkspaceSharedVolumesQuery, WorkspaceSharedVolumesQueryVariables>;
export function useWorkspaceSharedVolumesSuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<WorkspaceSharedVolumesQuery, WorkspaceSharedVolumesQueryVariables>): Apollo.UseSuspenseQueryResult<WorkspaceSharedVolumesQuery | undefined, WorkspaceSharedVolumesQueryVariables>;
export function useWorkspaceSharedVolumesSuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<WorkspaceSharedVolumesQuery, WorkspaceSharedVolumesQueryVariables>) {
          const options = baseOptions === Apollo.skipToken ? baseOptions : {...defaultOptions, ...baseOptions}
          return Apollo.useSuspenseQuery<WorkspaceSharedVolumesQuery, WorkspaceSharedVolumesQueryVariables>(WorkspaceSharedVolumesDocument, options);
        }
export type WorkspaceSharedVolumesQueryHookResult = ReturnType<typeof useWorkspaceSharedVolumesQuery>;
export type WorkspaceSharedVolumesLazyQueryHookResult = ReturnType<typeof useWorkspaceSharedVolumesLazyQuery>;
export type WorkspaceSharedVolumesSuspenseQueryHookResult = ReturnType<typeof useWorkspaceSharedVolumesSuspenseQuery>;
export type WorkspaceSharedVolumesQueryResult = Apollo.QueryResult<WorkspaceSharedVolumesQuery, WorkspaceSharedVolumesQueryVariables>;
export const WorkspaceTemplatesDocument = gql`
    query workspaceTemplates($workspaceNamespace: String!) {
  templateList: itPolitoCrownlabsV1alpha2TemplateList(
    namespace: $workspaceNamespace
  ) {
    templates: items {
      spec {
        prettyName
        description
        allowPublicExposure
        job {
          environmentName
          editable
          args
          maxRunTime
          resources
        }
        cleanup {
          deleteAfterCreation
          stopAfterInactivity
          deleteAfterInactivity
        }
        nodeSelector
        environmentList {
          name
          environmentType
          mountMyDriveVolume
          image
          guiEnabled
          disableControls
          rewriteURL
          persistent
          containerStartupOptions {
            sourceArchiveURL
            contentPath
            startupArgs
            enforceWorkdir
          }
          mountMyDriveVolume
          resources {
            cpu
            disk
            memory
            reservedCPUPercentage
            otherResources
          }
          sharedVolumeMounts {
            sharedVolume {
              name
              namespace
            }
            mountPath
            readOnly
          }
        }
        workspaceCrownlabsPolitoItWorkspaceRef {
          name
        }
      }
      metadata {
        name
        namespace
      }
    }
  }
}
    `;

/**
 * __useWorkspaceTemplatesQuery__
 *
 * To run a query within a React component, call `useWorkspaceTemplatesQuery` and pass it any options that fit your needs.
 * When your component renders, `useWorkspaceTemplatesQuery` returns an object from Apollo Client that contains loading, error, and data properties
 * you can use to render your UI.
 *
 * @param baseOptions options that will be passed into the query, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options;
 *
 * @example
 * const { data, loading, error } = useWorkspaceTemplatesQuery({
 *   variables: {
 *      workspaceNamespace: // value for 'workspaceNamespace'
 *   },
 * });
 */
export function useWorkspaceTemplatesQuery(baseOptions: Apollo.QueryHookOptions<WorkspaceTemplatesQuery, WorkspaceTemplatesQueryVariables> & ({ variables: WorkspaceTemplatesQueryVariables; skip?: boolean; } | { skip: boolean; }) ) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useQuery<WorkspaceTemplatesQuery, WorkspaceTemplatesQueryVariables>(WorkspaceTemplatesDocument, options);
      }
export function useWorkspaceTemplatesLazyQuery(baseOptions?: Apollo.LazyQueryHookOptions<WorkspaceTemplatesQuery, WorkspaceTemplatesQueryVariables>) {
          const options = {...defaultOptions, ...baseOptions}
          return Apollo.useLazyQuery<WorkspaceTemplatesQuery, WorkspaceTemplatesQueryVariables>(WorkspaceTemplatesDocument, options);
        }
// @ts-ignore
export function useWorkspaceTemplatesSuspenseQuery(baseOptions?: Apollo.SuspenseQueryHookOptions<WorkspaceTemplatesQuery, WorkspaceTemplatesQueryVariables>): Apollo.UseSuspenseQueryResult<WorkspaceTemplatesQuery, WorkspaceTemplatesQueryVariables>;
export function useWorkspaceTemplatesSuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<WorkspaceTemplatesQuery, WorkspaceTemplatesQueryVariables>): Apollo.UseSuspenseQueryResult<WorkspaceTemplatesQuery | undefined, WorkspaceTemplatesQueryVariables>;
export function useWorkspaceTemplatesSuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<WorkspaceTemplatesQuery, WorkspaceTemplatesQueryVariables>) {
          const options = baseOptions === Apollo.skipToken ? baseOptions : {...defaultOptions, ...baseOptions}
          return Apollo.useSuspenseQuery<WorkspaceTemplatesQuery, WorkspaceTemplatesQueryVariables>(WorkspaceTemplatesDocument, options);
        }
export type WorkspaceTemplatesQueryHookResult = ReturnType<typeof useWorkspaceTemplatesQuery>;
export type WorkspaceTemplatesLazyQueryHookResult = ReturnType<typeof useWorkspaceTemplatesLazyQuery>;
export type WorkspaceTemplatesSuspenseQueryHookResult = ReturnType<typeof useWorkspaceTemplatesSuspenseQuery>;
export type WorkspaceTemplatesQueryResult = Apollo.QueryResult<WorkspaceTemplatesQuery, WorkspaceTemplatesQueryVariables>;
export const TenantDocument = gql`
    query tenant($tenantId: String!) {
  tenant: itPolitoCrownlabsV1alpha2Tenant(name: $tenantId) {
    spec {
      email
      firstName
      lastName
      lastLogin
      personalWorkspace {
        cpu
        instances
        memory
        disk
        otherResources
      }
      workspaces {
        role
        name
        workspaceWrapperTenantV1alpha2 {
          itPolitoCrownlabsV1alpha1Workspace {
            spec {
              prettyName
              quota {
                cpu
                instances
                memory
                disk
                otherResources
              }
            }
            status {
              namespace {
                name
              }
              conditions {
                type
                status
                reason
                message
              }
            }
          }
        }
      }
      publicKeys
    }
    metadata {
      name
      creationTimestamp
      labels
    }
    status {
      personalNamespace {
        name
        created
      }
    }
  }
}
    `;

/**
 * __useTenantQuery__
 *
 * To run a query within a React component, call `useTenantQuery` and pass it any options that fit your needs.
 * When your component renders, `useTenantQuery` returns an object from Apollo Client that contains loading, error, and data properties
 * you can use to render your UI.
 *
 * @param baseOptions options that will be passed into the query, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options;
 *
 * @example
 * const { data, loading, error } = useTenantQuery({
 *   variables: {
 *      tenantId: // value for 'tenantId'
 *   },
 * });
 */
export function useTenantQuery(baseOptions: Apollo.QueryHookOptions<TenantQuery, TenantQueryVariables> & ({ variables: TenantQueryVariables; skip?: boolean; } | { skip: boolean; }) ) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useQuery<TenantQuery, TenantQueryVariables>(TenantDocument, options);
      }
export function useTenantLazyQuery(baseOptions?: Apollo.LazyQueryHookOptions<TenantQuery, TenantQueryVariables>) {
          const options = {...defaultOptions, ...baseOptions}
          return Apollo.useLazyQuery<TenantQuery, TenantQueryVariables>(TenantDocument, options);
        }
// @ts-ignore
export function useTenantSuspenseQuery(baseOptions?: Apollo.SuspenseQueryHookOptions<TenantQuery, TenantQueryVariables>): Apollo.UseSuspenseQueryResult<TenantQuery, TenantQueryVariables>;
export function useTenantSuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<TenantQuery, TenantQueryVariables>): Apollo.UseSuspenseQueryResult<TenantQuery | undefined, TenantQueryVariables>;
export function useTenantSuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<TenantQuery, TenantQueryVariables>) {
          const options = baseOptions === Apollo.skipToken ? baseOptions : {...defaultOptions, ...baseOptions}
          return Apollo.useSuspenseQuery<TenantQuery, TenantQueryVariables>(TenantDocument, options);
        }
export type TenantQueryHookResult = ReturnType<typeof useTenantQuery>;
export type TenantLazyQueryHookResult = ReturnType<typeof useTenantLazyQuery>;
export type TenantSuspenseQueryHookResult = ReturnType<typeof useTenantSuspenseQuery>;
export type TenantQueryResult = Apollo.QueryResult<TenantQuery, TenantQueryVariables>;
export const TenantsDocument = gql`
    query tenants($labels: String, $retrieveWorkspaces: Boolean = false) {
  tenants: itPolitoCrownlabsV1alpha2TenantList(labelSelector: $labels) {
    items {
      metadata {
        name
        creationTimestamp
        labels
      }
      spec {
        firstName
        lastName
        email
        lastLogin
        personalWorkspace {
          cpu
          memory
          instances
          disk
          otherResources
        }
        workspaces @include(if: $retrieveWorkspaces) {
          role
          name
        }
      }
    }
  }
}
    `;

/**
 * __useTenantsQuery__
 *
 * To run a query within a React component, call `useTenantsQuery` and pass it any options that fit your needs.
 * When your component renders, `useTenantsQuery` returns an object from Apollo Client that contains loading, error, and data properties
 * you can use to render your UI.
 *
 * @param baseOptions options that will be passed into the query, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options;
 *
 * @example
 * const { data, loading, error } = useTenantsQuery({
 *   variables: {
 *      labels: // value for 'labels'
 *      retrieveWorkspaces: // value for 'retrieveWorkspaces'
 *   },
 * });
 */
export function useTenantsQuery(baseOptions?: Apollo.QueryHookOptions<TenantsQuery, TenantsQueryVariables>) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useQuery<TenantsQuery, TenantsQueryVariables>(TenantsDocument, options);
      }
export function useTenantsLazyQuery(baseOptions?: Apollo.LazyQueryHookOptions<TenantsQuery, TenantsQueryVariables>) {
          const options = {...defaultOptions, ...baseOptions}
          return Apollo.useLazyQuery<TenantsQuery, TenantsQueryVariables>(TenantsDocument, options);
        }
// @ts-ignore
export function useTenantsSuspenseQuery(baseOptions?: Apollo.SuspenseQueryHookOptions<TenantsQuery, TenantsQueryVariables>): Apollo.UseSuspenseQueryResult<TenantsQuery, TenantsQueryVariables>;
export function useTenantsSuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<TenantsQuery, TenantsQueryVariables>): Apollo.UseSuspenseQueryResult<TenantsQuery | undefined, TenantsQueryVariables>;
export function useTenantsSuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<TenantsQuery, TenantsQueryVariables>) {
          const options = baseOptions === Apollo.skipToken ? baseOptions : {...defaultOptions, ...baseOptions}
          return Apollo.useSuspenseQuery<TenantsQuery, TenantsQueryVariables>(TenantsDocument, options);
        }
export type TenantsQueryHookResult = ReturnType<typeof useTenantsQuery>;
export type TenantsLazyQueryHookResult = ReturnType<typeof useTenantsLazyQuery>;
export type TenantsSuspenseQueryHookResult = ReturnType<typeof useTenantsSuspenseQuery>;
export type TenantsQueryResult = Apollo.QueryResult<TenantsQuery, TenantsQueryVariables>;
export const WorkspaceDocument = gql`
    query workspace($name: String!) {
  workspace: itPolitoCrownlabsV1alpha1Workspace(name: $name) {
    metadata {
      name
      namespace
      labels
    }
    spec {
      prettyName
      autoEnroll
    }
    status {
      namespace {
        name
        created
      }
    }
  }
}
    `;

/**
 * __useWorkspaceQuery__
 *
 * To run a query within a React component, call `useWorkspaceQuery` and pass it any options that fit your needs.
 * When your component renders, `useWorkspaceQuery` returns an object from Apollo Client that contains loading, error, and data properties
 * you can use to render your UI.
 *
 * @param baseOptions options that will be passed into the query, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options;
 *
 * @example
 * const { data, loading, error } = useWorkspaceQuery({
 *   variables: {
 *      name: // value for 'name'
 *   },
 * });
 */
export function useWorkspaceQuery(baseOptions: Apollo.QueryHookOptions<WorkspaceQuery, WorkspaceQueryVariables> & ({ variables: WorkspaceQueryVariables; skip?: boolean; } | { skip: boolean; }) ) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useQuery<WorkspaceQuery, WorkspaceQueryVariables>(WorkspaceDocument, options);
      }
export function useWorkspaceLazyQuery(baseOptions?: Apollo.LazyQueryHookOptions<WorkspaceQuery, WorkspaceQueryVariables>) {
          const options = {...defaultOptions, ...baseOptions}
          return Apollo.useLazyQuery<WorkspaceQuery, WorkspaceQueryVariables>(WorkspaceDocument, options);
        }
// @ts-ignore
export function useWorkspaceSuspenseQuery(baseOptions?: Apollo.SuspenseQueryHookOptions<WorkspaceQuery, WorkspaceQueryVariables>): Apollo.UseSuspenseQueryResult<WorkspaceQuery, WorkspaceQueryVariables>;
export function useWorkspaceSuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<WorkspaceQuery, WorkspaceQueryVariables>): Apollo.UseSuspenseQueryResult<WorkspaceQuery | undefined, WorkspaceQueryVariables>;
export function useWorkspaceSuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<WorkspaceQuery, WorkspaceQueryVariables>) {
          const options = baseOptions === Apollo.skipToken ? baseOptions : {...defaultOptions, ...baseOptions}
          return Apollo.useSuspenseQuery<WorkspaceQuery, WorkspaceQueryVariables>(WorkspaceDocument, options);
        }
export type WorkspaceQueryHookResult = ReturnType<typeof useWorkspaceQuery>;
export type WorkspaceLazyQueryHookResult = ReturnType<typeof useWorkspaceLazyQuery>;
export type WorkspaceSuspenseQueryHookResult = ReturnType<typeof useWorkspaceSuspenseQuery>;
export type WorkspaceQueryResult = Apollo.QueryResult<WorkspaceQuery, WorkspaceQueryVariables>;
export const WorkspaceImagesDocument = gql`
    query workspaceImages($workspaceNamespace: String!) {
  imageList: listCrownlabsPolitoItV1alpha2NamespacedInstanceSnapshot(
    namespace: $workspaceNamespace
  ) {
    images: items {
      ...WorkspaceImageFields
    }
  }
}
    ${WorkspaceImageFieldsFragmentDoc}`;

/**
 * __useWorkspaceImagesQuery__
 *
 * To run a query within a React component, call `useWorkspaceImagesQuery` and pass it any options that fit your needs.
 * When your component renders, `useWorkspaceImagesQuery` returns an object from Apollo Client that contains loading, error, and data properties
 * you can use to render your UI.
 *
 * @param baseOptions options that will be passed into the query, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options;
 *
 * @example
 * const { data, loading, error } = useWorkspaceImagesQuery({
 *   variables: {
 *      workspaceNamespace: // value for 'workspaceNamespace'
 *   },
 * });
 */
export function useWorkspaceImagesQuery(baseOptions: Apollo.QueryHookOptions<WorkspaceImagesQuery, WorkspaceImagesQueryVariables> & ({ variables: WorkspaceImagesQueryVariables; skip?: boolean; } | { skip: boolean; }) ) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useQuery<WorkspaceImagesQuery, WorkspaceImagesQueryVariables>(WorkspaceImagesDocument, options);
      }
export function useWorkspaceImagesLazyQuery(baseOptions?: Apollo.LazyQueryHookOptions<WorkspaceImagesQuery, WorkspaceImagesQueryVariables>) {
          const options = {...defaultOptions, ...baseOptions}
          return Apollo.useLazyQuery<WorkspaceImagesQuery, WorkspaceImagesQueryVariables>(WorkspaceImagesDocument, options);
        }
// @ts-ignore
export function useWorkspaceImagesSuspenseQuery(baseOptions?: Apollo.SuspenseQueryHookOptions<WorkspaceImagesQuery, WorkspaceImagesQueryVariables>): Apollo.UseSuspenseQueryResult<WorkspaceImagesQuery, WorkspaceImagesQueryVariables>;
export function useWorkspaceImagesSuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<WorkspaceImagesQuery, WorkspaceImagesQueryVariables>): Apollo.UseSuspenseQueryResult<WorkspaceImagesQuery | undefined, WorkspaceImagesQueryVariables>;
export function useWorkspaceImagesSuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<WorkspaceImagesQuery, WorkspaceImagesQueryVariables>) {
          const options = baseOptions === Apollo.skipToken ? baseOptions : {...defaultOptions, ...baseOptions}
          return Apollo.useSuspenseQuery<WorkspaceImagesQuery, WorkspaceImagesQueryVariables>(WorkspaceImagesDocument, options);
        }
export type WorkspaceImagesQueryHookResult = ReturnType<typeof useWorkspaceImagesQuery>;
export type WorkspaceImagesLazyQueryHookResult = ReturnType<typeof useWorkspaceImagesLazyQuery>;
export type WorkspaceImagesSuspenseQueryHookResult = ReturnType<typeof useWorkspaceImagesSuspenseQuery>;
export type WorkspaceImagesQueryResult = Apollo.QueryResult<WorkspaceImagesQuery, WorkspaceImagesQueryVariables>;
export const WorkspaceJobOptionsDocument = gql`
    query workspaceJobOptions($name: String!) {
  workspace: itPolitoCrownlabsV1alpha1Workspace(name: $name) {
    metadata {
      name
    }
    spec {
      jobOptions {
        queueLimits {
          jobLimits {
            maxRunTime
            resources
          }
        }
      }
    }
  }
}
    `;

/**
 * __useWorkspaceJobOptionsQuery__
 *
 * To run a query within a React component, call `useWorkspaceJobOptionsQuery` and pass it any options that fit your needs.
 * When your component renders, `useWorkspaceJobOptionsQuery` returns an object from Apollo Client that contains loading, error, and data properties
 * you can use to render your UI.
 *
 * @param baseOptions options that will be passed into the query, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options;
 *
 * @example
 * const { data, loading, error } = useWorkspaceJobOptionsQuery({
 *   variables: {
 *      name: // value for 'name'
 *   },
 * });
 */
export function useWorkspaceJobOptionsQuery(baseOptions: Apollo.QueryHookOptions<WorkspaceJobOptionsQuery, WorkspaceJobOptionsQueryVariables> & ({ variables: WorkspaceJobOptionsQueryVariables; skip?: boolean; } | { skip: boolean; }) ) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useQuery<WorkspaceJobOptionsQuery, WorkspaceJobOptionsQueryVariables>(WorkspaceJobOptionsDocument, options);
      }
export function useWorkspaceJobOptionsLazyQuery(baseOptions?: Apollo.LazyQueryHookOptions<WorkspaceJobOptionsQuery, WorkspaceJobOptionsQueryVariables>) {
          const options = {...defaultOptions, ...baseOptions}
          return Apollo.useLazyQuery<WorkspaceJobOptionsQuery, WorkspaceJobOptionsQueryVariables>(WorkspaceJobOptionsDocument, options);
        }
// @ts-ignore
export function useWorkspaceJobOptionsSuspenseQuery(baseOptions?: Apollo.SuspenseQueryHookOptions<WorkspaceJobOptionsQuery, WorkspaceJobOptionsQueryVariables>): Apollo.UseSuspenseQueryResult<WorkspaceJobOptionsQuery, WorkspaceJobOptionsQueryVariables>;
export function useWorkspaceJobOptionsSuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<WorkspaceJobOptionsQuery, WorkspaceJobOptionsQueryVariables>): Apollo.UseSuspenseQueryResult<WorkspaceJobOptionsQuery | undefined, WorkspaceJobOptionsQueryVariables>;
export function useWorkspaceJobOptionsSuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<WorkspaceJobOptionsQuery, WorkspaceJobOptionsQueryVariables>) {
          const options = baseOptions === Apollo.skipToken ? baseOptions : {...defaultOptions, ...baseOptions}
          return Apollo.useSuspenseQuery<WorkspaceJobOptionsQuery, WorkspaceJobOptionsQueryVariables>(WorkspaceJobOptionsDocument, options);
        }
export type WorkspaceJobOptionsQueryHookResult = ReturnType<typeof useWorkspaceJobOptionsQuery>;
export type WorkspaceJobOptionsLazyQueryHookResult = ReturnType<typeof useWorkspaceJobOptionsLazyQuery>;
export type WorkspaceJobOptionsSuspenseQueryHookResult = ReturnType<typeof useWorkspaceJobOptionsSuspenseQuery>;
export type WorkspaceJobOptionsQueryResult = Apollo.QueryResult<WorkspaceJobOptionsQuery, WorkspaceJobOptionsQueryVariables>;
export const WorkspaceQuotasDocument = gql`
    query workspaceQuotas($names: [String!]) {
  workspaces: itPolitoCrownlabsV1alpha1WorkspaceList {
    items {
      metadata {
        name
      }
      spec {
        prettyName
        quota {
          cpu
          memory
          instances
          disk
          otherResources
        }
      }
    }
  }
}
    `;

/**
 * __useWorkspaceQuotasQuery__
 *
 * To run a query within a React component, call `useWorkspaceQuotasQuery` and pass it any options that fit your needs.
 * When your component renders, `useWorkspaceQuotasQuery` returns an object from Apollo Client that contains loading, error, and data properties
 * you can use to render your UI.
 *
 * @param baseOptions options that will be passed into the query, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options;
 *
 * @example
 * const { data, loading, error } = useWorkspaceQuotasQuery({
 *   variables: {
 *      names: // value for 'names'
 *   },
 * });
 */
export function useWorkspaceQuotasQuery(baseOptions?: Apollo.QueryHookOptions<WorkspaceQuotasQuery, WorkspaceQuotasQueryVariables>) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useQuery<WorkspaceQuotasQuery, WorkspaceQuotasQueryVariables>(WorkspaceQuotasDocument, options);
      }
export function useWorkspaceQuotasLazyQuery(baseOptions?: Apollo.LazyQueryHookOptions<WorkspaceQuotasQuery, WorkspaceQuotasQueryVariables>) {
          const options = {...defaultOptions, ...baseOptions}
          return Apollo.useLazyQuery<WorkspaceQuotasQuery, WorkspaceQuotasQueryVariables>(WorkspaceQuotasDocument, options);
        }
// @ts-ignore
export function useWorkspaceQuotasSuspenseQuery(baseOptions?: Apollo.SuspenseQueryHookOptions<WorkspaceQuotasQuery, WorkspaceQuotasQueryVariables>): Apollo.UseSuspenseQueryResult<WorkspaceQuotasQuery, WorkspaceQuotasQueryVariables>;
export function useWorkspaceQuotasSuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<WorkspaceQuotasQuery, WorkspaceQuotasQueryVariables>): Apollo.UseSuspenseQueryResult<WorkspaceQuotasQuery | undefined, WorkspaceQuotasQueryVariables>;
export function useWorkspaceQuotasSuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<WorkspaceQuotasQuery, WorkspaceQuotasQueryVariables>) {
          const options = baseOptions === Apollo.skipToken ? baseOptions : {...defaultOptions, ...baseOptions}
          return Apollo.useSuspenseQuery<WorkspaceQuotasQuery, WorkspaceQuotasQueryVariables>(WorkspaceQuotasDocument, options);
        }
export type WorkspaceQuotasQueryHookResult = ReturnType<typeof useWorkspaceQuotasQuery>;
export type WorkspaceQuotasLazyQueryHookResult = ReturnType<typeof useWorkspaceQuotasLazyQuery>;
export type WorkspaceQuotasSuspenseQueryHookResult = ReturnType<typeof useWorkspaceQuotasSuspenseQuery>;
export type WorkspaceQuotasQueryResult = Apollo.QueryResult<WorkspaceQuotasQuery, WorkspaceQuotasQueryVariables>;
export const WorkspaceTemplatesForCopyDocument = gql`
    query workspaceTemplatesForCopy($workspaceNamespace: String!) {
  templateList: itPolitoCrownlabsV1alpha2TemplateList(
    namespace: $workspaceNamespace
  ) {
    templates: items {
      metadata {
        name
        namespace
      }
      spec {
        prettyName
        description
        allowPublicExposure
        job {
          environmentName
          editable
          args
          maxRunTime
          resources
        }
        nodeSelector
        cleanup {
          deleteAfterCreation
          stopAfterInactivity
          deleteAfterInactivity
        }
        environmentList {
          name
          image
          environmentType
          guiEnabled
          disableControls
          persistent
          rewriteURL
          storageClassName
          mountMyDriveVolume
          containerStartupOptions {
            sourceArchiveURL
            contentPath
            startupArgs
            enforceWorkdir
          }
          resources {
            cpu
            memory
            disk
            otherResources
            reservedCPUPercentage
          }
          sharedVolumeMounts {
            sharedVolume {
              name
              namespace
            }
            mountPath
            readOnly
          }
        }
      }
    }
  }
}
    `;

/**
 * __useWorkspaceTemplatesForCopyQuery__
 *
 * To run a query within a React component, call `useWorkspaceTemplatesForCopyQuery` and pass it any options that fit your needs.
 * When your component renders, `useWorkspaceTemplatesForCopyQuery` returns an object from Apollo Client that contains loading, error, and data properties
 * you can use to render your UI.
 *
 * @param baseOptions options that will be passed into the query, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options;
 *
 * @example
 * const { data, loading, error } = useWorkspaceTemplatesForCopyQuery({
 *   variables: {
 *      workspaceNamespace: // value for 'workspaceNamespace'
 *   },
 * });
 */
export function useWorkspaceTemplatesForCopyQuery(baseOptions: Apollo.QueryHookOptions<WorkspaceTemplatesForCopyQuery, WorkspaceTemplatesForCopyQueryVariables> & ({ variables: WorkspaceTemplatesForCopyQueryVariables; skip?: boolean; } | { skip: boolean; }) ) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useQuery<WorkspaceTemplatesForCopyQuery, WorkspaceTemplatesForCopyQueryVariables>(WorkspaceTemplatesForCopyDocument, options);
      }
export function useWorkspaceTemplatesForCopyLazyQuery(baseOptions?: Apollo.LazyQueryHookOptions<WorkspaceTemplatesForCopyQuery, WorkspaceTemplatesForCopyQueryVariables>) {
          const options = {...defaultOptions, ...baseOptions}
          return Apollo.useLazyQuery<WorkspaceTemplatesForCopyQuery, WorkspaceTemplatesForCopyQueryVariables>(WorkspaceTemplatesForCopyDocument, options);
        }
// @ts-ignore
export function useWorkspaceTemplatesForCopySuspenseQuery(baseOptions?: Apollo.SuspenseQueryHookOptions<WorkspaceTemplatesForCopyQuery, WorkspaceTemplatesForCopyQueryVariables>): Apollo.UseSuspenseQueryResult<WorkspaceTemplatesForCopyQuery, WorkspaceTemplatesForCopyQueryVariables>;
export function useWorkspaceTemplatesForCopySuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<WorkspaceTemplatesForCopyQuery, WorkspaceTemplatesForCopyQueryVariables>): Apollo.UseSuspenseQueryResult<WorkspaceTemplatesForCopyQuery | undefined, WorkspaceTemplatesForCopyQueryVariables>;
export function useWorkspaceTemplatesForCopySuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<WorkspaceTemplatesForCopyQuery, WorkspaceTemplatesForCopyQueryVariables>) {
          const options = baseOptions === Apollo.skipToken ? baseOptions : {...defaultOptions, ...baseOptions}
          return Apollo.useSuspenseQuery<WorkspaceTemplatesForCopyQuery, WorkspaceTemplatesForCopyQueryVariables>(WorkspaceTemplatesForCopyDocument, options);
        }
export type WorkspaceTemplatesForCopyQueryHookResult = ReturnType<typeof useWorkspaceTemplatesForCopyQuery>;
export type WorkspaceTemplatesForCopyLazyQueryHookResult = ReturnType<typeof useWorkspaceTemplatesForCopyLazyQuery>;
export type WorkspaceTemplatesForCopySuspenseQueryHookResult = ReturnType<typeof useWorkspaceTemplatesForCopySuspenseQuery>;
export type WorkspaceTemplatesForCopyQueryResult = Apollo.QueryResult<WorkspaceTemplatesForCopyQuery, WorkspaceTemplatesForCopyQueryVariables>;
export const WorkspacesDocument = gql`
    query workspaces($labels: String) {
  workspaces: itPolitoCrownlabsV1alpha1WorkspaceList(labelSelector: $labels) {
    items {
      metadata {
        name
        deletionTimestamp
      }
      spec {
        prettyName
        autoEnroll
        quota {
          cpu
          memory
          instances
          disk
          otherResources
        }
      }
    }
  }
}
    `;

/**
 * __useWorkspacesQuery__
 *
 * To run a query within a React component, call `useWorkspacesQuery` and pass it any options that fit your needs.
 * When your component renders, `useWorkspacesQuery` returns an object from Apollo Client that contains loading, error, and data properties
 * you can use to render your UI.
 *
 * @param baseOptions options that will be passed into the query, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options;
 *
 * @example
 * const { data, loading, error } = useWorkspacesQuery({
 *   variables: {
 *      labels: // value for 'labels'
 *   },
 * });
 */
export function useWorkspacesQuery(baseOptions?: Apollo.QueryHookOptions<WorkspacesQuery, WorkspacesQueryVariables>) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useQuery<WorkspacesQuery, WorkspacesQueryVariables>(WorkspacesDocument, options);
      }
export function useWorkspacesLazyQuery(baseOptions?: Apollo.LazyQueryHookOptions<WorkspacesQuery, WorkspacesQueryVariables>) {
          const options = {...defaultOptions, ...baseOptions}
          return Apollo.useLazyQuery<WorkspacesQuery, WorkspacesQueryVariables>(WorkspacesDocument, options);
        }
// @ts-ignore
export function useWorkspacesSuspenseQuery(baseOptions?: Apollo.SuspenseQueryHookOptions<WorkspacesQuery, WorkspacesQueryVariables>): Apollo.UseSuspenseQueryResult<WorkspacesQuery, WorkspacesQueryVariables>;
export function useWorkspacesSuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<WorkspacesQuery, WorkspacesQueryVariables>): Apollo.UseSuspenseQueryResult<WorkspacesQuery | undefined, WorkspacesQueryVariables>;
export function useWorkspacesSuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<WorkspacesQuery, WorkspacesQueryVariables>) {
          const options = baseOptions === Apollo.skipToken ? baseOptions : {...defaultOptions, ...baseOptions}
          return Apollo.useSuspenseQuery<WorkspacesQuery, WorkspacesQueryVariables>(WorkspacesDocument, options);
        }
export type WorkspacesQueryHookResult = ReturnType<typeof useWorkspacesQuery>;
export type WorkspacesLazyQueryHookResult = ReturnType<typeof useWorkspacesLazyQuery>;
export type WorkspacesSuspenseQueryHookResult = ReturnType<typeof useWorkspacesSuspenseQuery>;
export type WorkspacesQueryResult = Apollo.QueryResult<WorkspacesQuery, WorkspacesQueryVariables>;
export const UpdatedCrownJobsDocument = gql`
    subscription updatedCrownJobs($tenantNamespace: String!) {
  updatedCrownJob: itPolitoCrownlabsV1alpha2CrownJobUpdate(
    namespace: $tenantNamespace
  ) {
    updateType
    crownJob: payload {
      metadata {
        name
        namespace
        creationTimestamp
        deletionTimestamp
      }
      spec {
        instance
        prettyName
        args
        maxRunTime
      }
      status {
        phase
        reason
        message
        queuePosition
        deadline
        runFolder
      }
    }
  }
}
    `;

/**
 * __useUpdatedCrownJobsSubscription__
 *
 * To run a query within a React component, call `useUpdatedCrownJobsSubscription` and pass it any options that fit your needs.
 * When your component renders, `useUpdatedCrownJobsSubscription` returns an object from Apollo Client that contains loading, error, and data properties
 * you can use to render your UI.
 *
 * @param baseOptions options that will be passed into the subscription, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options;
 *
 * @example
 * const { data, loading, error } = useUpdatedCrownJobsSubscription({
 *   variables: {
 *      tenantNamespace: // value for 'tenantNamespace'
 *   },
 * });
 */
export function useUpdatedCrownJobsSubscription(baseOptions: Apollo.SubscriptionHookOptions<UpdatedCrownJobsSubscription, UpdatedCrownJobsSubscriptionVariables> & ({ variables: UpdatedCrownJobsSubscriptionVariables; skip?: boolean; } | { skip: boolean; }) ) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useSubscription<UpdatedCrownJobsSubscription, UpdatedCrownJobsSubscriptionVariables>(UpdatedCrownJobsDocument, options);
      }
export type UpdatedCrownJobsSubscriptionHookResult = ReturnType<typeof useUpdatedCrownJobsSubscription>;
export type UpdatedCrownJobsSubscriptionResult = Apollo.SubscriptionResult<UpdatedCrownJobsSubscription>;
export const UpdatedOwnedInstancesDocument = gql`
    subscription updatedOwnedInstances($tenantNamespace: String!, $instanceId: String) {
  updateInstance: itPolitoCrownlabsV1alpha2InstanceUpdate(
    namespace: $tenantNamespace
    name: $instanceId
  ) {
    updateType
    instance: payload {
      metadata {
        name
        namespace
        creationTimestamp
        labels
        annotations
      }
      status {
        phase
        url
        nodeName
        nodeSelector
        publicExposure {
          externalIP
          phase
          ports {
            name
            port
            protocol
            targetPort
          }
        }
        environments {
          name
          phase
          ip
          initialReadyTime
        }
      }
      spec {
        running
        prettyName
        publicExposure {
          ports {
            name
            port
            protocol
            targetPort
          }
        }
        tenantCrownlabsPolitoItTenantRef {
          name
        }
        templateCrownlabsPolitoItTemplateRef {
          name
          namespace
          templateWrapper {
            itPolitoCrownlabsV1alpha2Template {
              spec {
                prettyName
                description
                allowPublicExposure
                job {
                  environmentName
                  editable
                  args
                  maxRunTime
                  resources
                }
                cleanup {
                  deleteAfterCreation
                  stopAfterInactivity
                  deleteAfterInactivity
                }
                environmentList {
                  name
                  guiEnabled
                  persistent
                  environmentType
                  resources {
                    cpu
                    memory
                    disk
                    otherResources
                  }
                }
              }
            }
          }
        }
      }
    }
  }
}
    `;

/**
 * __useUpdatedOwnedInstancesSubscription__
 *
 * To run a query within a React component, call `useUpdatedOwnedInstancesSubscription` and pass it any options that fit your needs.
 * When your component renders, `useUpdatedOwnedInstancesSubscription` returns an object from Apollo Client that contains loading, error, and data properties
 * you can use to render your UI.
 *
 * @param baseOptions options that will be passed into the subscription, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options;
 *
 * @example
 * const { data, loading, error } = useUpdatedOwnedInstancesSubscription({
 *   variables: {
 *      tenantNamespace: // value for 'tenantNamespace'
 *      instanceId: // value for 'instanceId'
 *   },
 * });
 */
export function useUpdatedOwnedInstancesSubscription(baseOptions: Apollo.SubscriptionHookOptions<UpdatedOwnedInstancesSubscription, UpdatedOwnedInstancesSubscriptionVariables> & ({ variables: UpdatedOwnedInstancesSubscriptionVariables; skip?: boolean; } | { skip: boolean; }) ) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useSubscription<UpdatedOwnedInstancesSubscription, UpdatedOwnedInstancesSubscriptionVariables>(UpdatedOwnedInstancesDocument, options);
      }
export type UpdatedOwnedInstancesSubscriptionHookResult = ReturnType<typeof useUpdatedOwnedInstancesSubscription>;
export type UpdatedOwnedInstancesSubscriptionResult = Apollo.SubscriptionResult<UpdatedOwnedInstancesSubscription>;
export const UpdatedInstancesLabelSelectorDocument = gql`
    subscription updatedInstancesLabelSelector($labels: String) {
  updateInstanceLabelSelector: itPolitoCrownlabsV1alpha2InstanceLabelsUpdate(
    labelSelector: $labels
  ) {
    updateType
    instance: payload {
      metadata {
        name
        namespace
        creationTimestamp
        annotations
      }
      status {
        phase
        url
        nodeName
        nodeSelector
        publicExposure {
          externalIP
          phase
          ports {
            name
            port
            protocol
            targetPort
          }
        }
        environments {
          name
          phase
          ip
          initialReadyTime
        }
      }
      spec {
        running
        prettyName
        publicExposure {
          ports {
            name
            port
            protocol
            targetPort
          }
        }
        tenantCrownlabsPolitoItTenantRef {
          name
          tenantV1alpha2Wrapper {
            itPolitoCrownlabsV1alpha2Tenant {
              spec {
                firstName
                lastName
              }
            }
          }
        }
        templateCrownlabsPolitoItTemplateRef {
          name
          namespace
          templateWrapper {
            itPolitoCrownlabsV1alpha2Template {
              spec {
                prettyName
                description
                allowPublicExposure
                job {
                  environmentName
                  editable
                  args
                  maxRunTime
                  resources
                }
                cleanup {
                  deleteAfterCreation
                  stopAfterInactivity
                  deleteAfterInactivity
                }
                environmentList {
                  name
                  guiEnabled
                  persistent
                  environmentType
                }
              }
            }
          }
        }
      }
    }
  }
}
    `;

/**
 * __useUpdatedInstancesLabelSelectorSubscription__
 *
 * To run a query within a React component, call `useUpdatedInstancesLabelSelectorSubscription` and pass it any options that fit your needs.
 * When your component renders, `useUpdatedInstancesLabelSelectorSubscription` returns an object from Apollo Client that contains loading, error, and data properties
 * you can use to render your UI.
 *
 * @param baseOptions options that will be passed into the subscription, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options;
 *
 * @example
 * const { data, loading, error } = useUpdatedInstancesLabelSelectorSubscription({
 *   variables: {
 *      labels: // value for 'labels'
 *   },
 * });
 */
export function useUpdatedInstancesLabelSelectorSubscription(baseOptions?: Apollo.SubscriptionHookOptions<UpdatedInstancesLabelSelectorSubscription, UpdatedInstancesLabelSelectorSubscriptionVariables>) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useSubscription<UpdatedInstancesLabelSelectorSubscription, UpdatedInstancesLabelSelectorSubscriptionVariables>(UpdatedInstancesLabelSelectorDocument, options);
      }
export type UpdatedInstancesLabelSelectorSubscriptionHookResult = ReturnType<typeof useUpdatedInstancesLabelSelectorSubscription>;
export type UpdatedInstancesLabelSelectorSubscriptionResult = Apollo.SubscriptionResult<UpdatedInstancesLabelSelectorSubscription>;
export const UpdatedWorkspaceSharedVolumesDocument = gql`
    subscription updatedWorkspaceSharedVolumes($workspaceNamespace: String!) {
  updatedSharedVolume: itPolitoCrownlabsV1alpha2SharedVolumeUpdate(
    namespace: $workspaceNamespace
  ) {
    updateType
    sharedVolume: payload {
      metadata {
        name
        namespace
      }
      spec {
        prettyName
        size
      }
      status {
        phase
      }
    }
  }
}
    `;

/**
 * __useUpdatedWorkspaceSharedVolumesSubscription__
 *
 * To run a query within a React component, call `useUpdatedWorkspaceSharedVolumesSubscription` and pass it any options that fit your needs.
 * When your component renders, `useUpdatedWorkspaceSharedVolumesSubscription` returns an object from Apollo Client that contains loading, error, and data properties
 * you can use to render your UI.
 *
 * @param baseOptions options that will be passed into the subscription, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options;
 *
 * @example
 * const { data, loading, error } = useUpdatedWorkspaceSharedVolumesSubscription({
 *   variables: {
 *      workspaceNamespace: // value for 'workspaceNamespace'
 *   },
 * });
 */
export function useUpdatedWorkspaceSharedVolumesSubscription(baseOptions: Apollo.SubscriptionHookOptions<UpdatedWorkspaceSharedVolumesSubscription, UpdatedWorkspaceSharedVolumesSubscriptionVariables> & ({ variables: UpdatedWorkspaceSharedVolumesSubscriptionVariables; skip?: boolean; } | { skip: boolean; }) ) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useSubscription<UpdatedWorkspaceSharedVolumesSubscription, UpdatedWorkspaceSharedVolumesSubscriptionVariables>(UpdatedWorkspaceSharedVolumesDocument, options);
      }
export type UpdatedWorkspaceSharedVolumesSubscriptionHookResult = ReturnType<typeof useUpdatedWorkspaceSharedVolumesSubscription>;
export type UpdatedWorkspaceSharedVolumesSubscriptionResult = Apollo.SubscriptionResult<UpdatedWorkspaceSharedVolumesSubscription>;
export const UpdatedWorkspaceTemplatesDocument = gql`
    subscription updatedWorkspaceTemplates($workspaceNamespace: String!, $templateId: String) {
  updatedTemplate: itPolitoCrownlabsV1alpha2TemplateUpdate(
    namespace: $workspaceNamespace
    name: $templateId
  ) {
    updateType
    template: payload {
      spec {
        prettyName
        description
        allowPublicExposure
        job {
          environmentName
          editable
          args
          maxRunTime
          resources
        }
        environmentList {
          name
          guiEnabled
          persistent
          resources {
            cpu
            disk
            memory
            reservedCPUPercentage
            otherResources
          }
        }
        workspaceCrownlabsPolitoItWorkspaceRef {
          name
        }
      }
      metadata {
        name
        namespace
      }
    }
  }
}
    `;

/**
 * __useUpdatedWorkspaceTemplatesSubscription__
 *
 * To run a query within a React component, call `useUpdatedWorkspaceTemplatesSubscription` and pass it any options that fit your needs.
 * When your component renders, `useUpdatedWorkspaceTemplatesSubscription` returns an object from Apollo Client that contains loading, error, and data properties
 * you can use to render your UI.
 *
 * @param baseOptions options that will be passed into the subscription, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options;
 *
 * @example
 * const { data, loading, error } = useUpdatedWorkspaceTemplatesSubscription({
 *   variables: {
 *      workspaceNamespace: // value for 'workspaceNamespace'
 *      templateId: // value for 'templateId'
 *   },
 * });
 */
export function useUpdatedWorkspaceTemplatesSubscription(baseOptions: Apollo.SubscriptionHookOptions<UpdatedWorkspaceTemplatesSubscription, UpdatedWorkspaceTemplatesSubscriptionVariables> & ({ variables: UpdatedWorkspaceTemplatesSubscriptionVariables; skip?: boolean; } | { skip: boolean; }) ) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useSubscription<UpdatedWorkspaceTemplatesSubscription, UpdatedWorkspaceTemplatesSubscriptionVariables>(UpdatedWorkspaceTemplatesDocument, options);
      }
export type UpdatedWorkspaceTemplatesSubscriptionHookResult = ReturnType<typeof useUpdatedWorkspaceTemplatesSubscription>;
export type UpdatedWorkspaceTemplatesSubscriptionResult = Apollo.SubscriptionResult<UpdatedWorkspaceTemplatesSubscription>;
export const UpdatedTenantDocument = gql`
    subscription updatedTenant($tenantId: String!) {
  updatedTenant: itPolitoCrownlabsV1alpha2TenantUpdate(name: $tenantId) {
    updateType
    tenant: payload {
      spec {
        email
        firstName
        lastName
        lastLogin
        personalWorkspace {
          cpu
          instances
          memory
          disk
          otherResources
        }
        workspaces {
          role
          name
          workspaceWrapperTenantV1alpha2 {
            itPolitoCrownlabsV1alpha1Workspace {
              spec {
                prettyName
                quota {
                  cpu
                  instances
                  memory
                  disk
                  otherResources
                }
              }
              status {
                namespace {
                  name
                }
                conditions {
                  type
                  status
                  reason
                  message
                }
              }
            }
          }
        }
        publicKeys
      }
      metadata {
        name
        creationTimestamp
        labels
      }
      status {
        personalNamespace {
          name
          created
        }
      }
    }
  }
}
    `;

/**
 * __useUpdatedTenantSubscription__
 *
 * To run a query within a React component, call `useUpdatedTenantSubscription` and pass it any options that fit your needs.
 * When your component renders, `useUpdatedTenantSubscription` returns an object from Apollo Client that contains loading, error, and data properties
 * you can use to render your UI.
 *
 * @param baseOptions options that will be passed into the subscription, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options;
 *
 * @example
 * const { data, loading, error } = useUpdatedTenantSubscription({
 *   variables: {
 *      tenantId: // value for 'tenantId'
 *   },
 * });
 */
export function useUpdatedTenantSubscription(baseOptions: Apollo.SubscriptionHookOptions<UpdatedTenantSubscription, UpdatedTenantSubscriptionVariables> & ({ variables: UpdatedTenantSubscriptionVariables; skip?: boolean; } | { skip: boolean; }) ) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useSubscription<UpdatedTenantSubscription, UpdatedTenantSubscriptionVariables>(UpdatedTenantDocument, options);
      }
export type UpdatedTenantSubscriptionHookResult = ReturnType<typeof useUpdatedTenantSubscription>;
export type UpdatedTenantSubscriptionResult = Apollo.SubscriptionResult<UpdatedTenantSubscription>;
export const UpdatedWorkspaceImagesDocument = gql`
    subscription updatedWorkspaceImages($workspaceNamespace: String!) {
  updatedImage: itPolitoCrownlabsV1alpha2InstanceSnapshotUpdate(
    namespace: $workspaceNamespace
  ) {
    updateType
    image: payload {
      ...WorkspaceImageFields
    }
  }
}
    ${WorkspaceImageFieldsFragmentDoc}`;

/**
 * __useUpdatedWorkspaceImagesSubscription__
 *
 * To run a query within a React component, call `useUpdatedWorkspaceImagesSubscription` and pass it any options that fit your needs.
 * When your component renders, `useUpdatedWorkspaceImagesSubscription` returns an object from Apollo Client that contains loading, error, and data properties
 * you can use to render your UI.
 *
 * @param baseOptions options that will be passed into the subscription, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options;
 *
 * @example
 * const { data, loading, error } = useUpdatedWorkspaceImagesSubscription({
 *   variables: {
 *      workspaceNamespace: // value for 'workspaceNamespace'
 *   },
 * });
 */
export function useUpdatedWorkspaceImagesSubscription(baseOptions: Apollo.SubscriptionHookOptions<UpdatedWorkspaceImagesSubscription, UpdatedWorkspaceImagesSubscriptionVariables> & ({ variables: UpdatedWorkspaceImagesSubscriptionVariables; skip?: boolean; } | { skip: boolean; }) ) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useSubscription<UpdatedWorkspaceImagesSubscription, UpdatedWorkspaceImagesSubscriptionVariables>(UpdatedWorkspaceImagesDocument, options);
      }
export type UpdatedWorkspaceImagesSubscriptionHookResult = ReturnType<typeof useUpdatedWorkspaceImagesSubscription>;
export type UpdatedWorkspaceImagesSubscriptionResult = Apollo.SubscriptionResult<UpdatedWorkspaceImagesSubscription>;