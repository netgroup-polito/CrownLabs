// This file contains the default configuration of qlkube for CrownLabs.
// If needed, it can be overwritten by using the `configuration` value
// under `qlkube` in the Helm chart.

// AmbiguousTypes represents the list of regexp that must be prefixed
// before using them in the GraphQL schema since there are many of them.
// This is done to prevent QLKube from appending some number to disambiguate.
const ambiguousTypes = [
  /^Spec\d*(Input)?/,
  /^Status\d*(Input)?/,
  /^InstanceRef\d*(Input)?/,
  /^Phase\d*/,
  /^PublicExposure\d*(Input)?/,
  /^Quota\d*(Input)?/,
];

// ExposedAPIs represents the list of Kubernetes APIs which are
// exposed through graphql.
const apiGroups = {
  paths: ['crownlabs.polito.it'],
};

// NodeLabelsRegexes represents the list of node labels that are
// used and read through graphql.
const nodeLabelsRegexes = [
  /crownlabs\.polito\.it.+/,
];

// Subscriptions represents the list of Kubernetes resources that
// graphql can subscribe to. Must be a subset of ExposedAPIs.
// `subscriptionsRemote` represents the minimal set of resources a normal
// user (e.g student) can subscribe to.
const subscriptionsRemote = [
  {
    api: 'apis',
    group: 'crownlabs.polito.it',
    version: 'v1alpha2',
    resource: 'instances',
    type: 'itPolitoCrownlabsV1alpha2Instance',
    listMapping: 'itPolitoCrownlabsV1alpha2InstanceList',
  },
  {
    api: 'apis',
    group: 'crownlabs.polito.it',
    version: 'v1alpha2',
    resource: 'instancesnapshots',
    type: 'itPolitoCrownlabsV1alpha2InstanceSnapshot',
  },
  {
    api: 'apis',
    group: 'crownlabs.polito.it',
    version: 'v1alpha2',
    resource: 'templates',
    type: 'itPolitoCrownlabsV1alpha2Template',
    listMapping: 'itPolitoCrownlabsV1alpha2TemplateList',
  },
  {
    api: 'apis',
    group: 'crownlabs.polito.it',
    version: 'v1alpha2',
    resource: 'crownjobs',
    type: 'itPolitoCrownlabsV1alpha2CrownJob',
    listMapping: 'itPolitoCrownlabsV1alpha2CrownJobList',
  },
];

// `subscriptionsFull` represents the full set of resources that
// a cluster admin can subscribe to. It's used in the real config.
const subscriptionsFull = [
  ...subscriptionsRemote,
  {
    api: 'apis',
    group: 'crownlabs.polito.it',
    version: 'v1alpha2',
    resource: 'tenants',
    type: 'itPolitoCrownlabsV1alpha2Tenant',
  },
  {
    api: 'apis',
    group: 'crownlabs.polito.it',
    version: 'v1alpha1',
    resource: 'workspaces',
    type: 'itPolitoCrownlabsV1alpha1Workspace',
  },
  {
    api: 'apis',
    group: 'crownlabs.polito.it',
    version: 'v1alpha2',
    resource: 'sharedvolumes',
    type: 'itPolitoCrownlabsV1alpha2SharedVolume',
    listMapping: 'itPolitoCrownlabsV1alpha2SharedVolumeList',
  },
  {
    api: 'apis',
    group: 'crownlabs.polito.it',
    version: 'v1alpha1',
    resource: 'imagelists',
    type: 'itPolitoCrownlabsV1alpha1ImageList',
  },
];

// Wrappers represents the list of types that are wrapper (reference)
// of another type.
const wrappersRemote = [
  {
    type: 'itPolitoCrownlabsV1alpha2Template',
    fieldWrapper: 'TemplateCrownlabsPolitoItTemplateRef',
    nameWrapper: 'templateWrapper',
    queryFieldsRequired: ['name', 'namespace'],
    parents: ['itPolitoCrownlabsV1alpha2Instance'],
  },
];

const wrappersFull = [
  ...wrappersRemote,
  {
    type: 'itPolitoCrownlabsV1alpha2Tenant',
    fieldWrapper: 'TenantCrownlabsPolitoItTenantRef',
    nameWrapper: 'tenantV1alpha2Wrapper',
    queryFieldsRequired: ['name'],
    parents: ['itPolitoCrownlabsV1alpha2Instance'],
  },
  {
    type: 'itPolitoCrownlabsV1alpha1Workspace',
    fieldWrapper: 'WorkspacesListItem',
    nameWrapper: 'workspaceWrapperTenantV1alpha2',
    queryFieldsRequired: ['name'],
    parents: ['itPolitoCrownlabsV1alpha2Tenant'],
  },
];

module.exports = {
  ambiguousTypes,
  apiGroups,
  nodeLabelsRegexes,
  subscriptions: process.env.USE_FULL_CLUSTER === 'true' ? subscriptionsFull : subscriptionsRemote,
  wrappers: process.env.USE_FULL_CLUSTER === 'true' ? wrappersFull : wrappersRemote,
};
