import assert from 'node:assert/strict';
import { before, after, test } from 'node:test';
import { fileURLToPath } from 'node:url';
import { createServer } from 'vite';

let server;
let api;
let cluster;
let formUtils;
let mapping;
let quotas;
let documents;

before(async () => {
  globalThis.window = new Proxy(
    {
      VITE_APP_CROWNLABS_IMAGELIST_CLUSTER_FLAVORS: 'local-clusterflavors',
      VITE_APP_CUSTOM_RESOURCES: '{"nvidia.com/gpu":"NVIDIA GPU"}',
    },
    {
      get: (target, key) => target[key] ?? 'test',
    },
  );
  server = await createServer({
    root: fileURLToPath(new URL('../', import.meta.url)),
    configFile: false,
    envFile: false,
    cacheDir: 'node_modules/.vite-cluster-tests',
    ssr: { noExternal: ['@apollo/client'] },
    server: { middlewareMode: true, hmr: false, watch: null },
  });
  api = await server.ssrLoadModule('/src/generated-types.tsx');
  cluster = await server.ssrLoadModule('/src/utils/cluster.ts');
  formUtils = await server.ssrLoadModule(
    '/src/components/workspaces/ModalCreateTemplate/utils.ts',
  );
  mapping = await server.ssrLoadModule('/src/utilsLogic.tsx');
  quotas = await server.ssrLoadModule('/src/utils/quota.ts');
  documents = await server.ssrLoadModule(
    '/src/graphql-components/subscription/index.ts',
  );
});

after(async () => {
  await server?.close();
  delete globalThis.window;
});

const environment = (workersCount = 3) => ({
  name: 'wl-cluster',
  environmentType: api.EnvironmentType.Cluster,
  cluster: { workersCount },
  image: 'crownlabs-clusterflavors/k8s-1-30-basic',
  guiEnabled: false,
  persistent: false,
  resources: { cpu: 2, memory: '2Gi', reservedCPUPercentage: 50 },
});

const template = envs => ({
  metadata: { name: 'cluster-template', namespace: 'workspace-test' },
  spec: {
    prettyName: 'Cluster template',
    environmentList: envs,
    workspaceCrownlabsPolitoItWorkspaceRef: { name: 'test' },
  },
});

const instance = envs => ({
  metadata: { name: 'cluster-instance', namespace: 'tenant-test' },
  spec: {
    running: true,
    templateCrownlabsPolitoItTemplateRef: {
      name: 'cluster-template',
      namespace: 'workspace-test',
      templateWrapper: { itPolitoCrownlabsV1alpha2Template: template(envs) },
    },
  },
  status: {
    phase: api.InstanceStatusPhase.Ready,
    environments: envs.map(env => ({
      name: env.name,
      phase: api.InstanceStatusPhase.Ready,
    })),
  },
});

test('cluster catalogs retain exact, untagged names and distinguish missing from empty', () => {
  const catalog = images => ({
    name: 'local-clusterflavors',
    registryName: 'central-flavors',
    images,
  });
  assert.deepEqual(
    formUtils.getClusterFlavorNames(
      catalog([
        { name: 'flavors/z-flavor', versions: [] },
        { name: 'flavors/a-flavor', versions: [] },
        { name: 'flavors/a-flavor', versions: [] },
      ]),
    ),
    ['flavors/a-flavor', 'flavors/z-flavor'],
  );
  assert.deepEqual(formUtils.getClusterFlavorNames(catalog([])), []);
  assert.equal(formUtils.getClusterFlavorNames(undefined), undefined);
});

test('worker count accepts boundaries and rejects missing, fractional, and out-of-range values', () => {
  for (const count of [1, 3, 10]) {
    assert.equal(cluster.getEnvironmentWorkerCount(environment(count)), count);
  }
  for (const count of [0, 11, 1.5, null, undefined, NaN]) {
    assert.throws(
      () =>
        cluster.getEnvironmentWorkerCount({
          ...environment(),
          cluster: { workersCount: count },
        }),
      /integer worker count/,
    );
  }
  assert.throws(
    () =>
      cluster.getEnvironmentWorkerCount({
        environmentType: api.EnvironmentType.Cluster,
      }),
    /integer worker count/,
  );
  assert.equal(
    cluster.getEnvironmentWorkerCount({
      environmentType: api.EnvironmentType.VirtualMachine,
    }),
    1,
  );
});

test('cluster form normalization preserves the flavor and count and clears unsupported VM options', () => {
  const normalized = formUtils.normalizeClusterEnvironment({
    ...environment(),
    cpu: 2,
    ram: 2,
    gui: true,
    persistent: true,
    disk: 20,
    reservedCpu: 50,
    registry: '',
    rewriteUrl: true,
    sharedVolumeMounts: [{ sharedVolume: 'test/shared', mountPath: '/shared' }],
    otherResources: { nvidiaComGpu: 1 },
  });
  assert.equal(normalized.image, 'crownlabs-clusterflavors/k8s-1-30-basic');
  assert.deepEqual(normalized.cluster, { workersCount: 3 });
  assert.equal(normalized.gui, false);
  assert.equal(normalized.persistent, false);
  assert.equal(normalized.mountMyDriveVolume, false);
  assert.equal(normalized.disk, 0);
  assert.deepEqual(normalized.sharedVolumeMounts, []);
  assert.deepEqual(normalized.otherResources, {});
  const vm = formUtils.normalizeClusterEnvironment({
    ...normalized,
    environmentType: api.EnvironmentType.VirtualMachine,
  });
  assert.equal(Object.hasOwn(vm, 'cluster'), false);
});

test('templates and instances account for every worker without changing VM accounting', () => {
  for (const workers of [1, 3, 10]) {
    const envs = [environment(workers)];
    const guiTemplate = mapping.makeGuiTemplate({
      original: template(envs),
      alias: { id: 'cluster-template', name: 'Cluster template' },
    });
    const guiInstance = mapping.makeGuiInstance(instance(envs));
    assert.equal(guiTemplate.resources.cpu, workers * 2);
    assert.equal(guiInstance.resources.cpu, workers * 2);
    assert.equal(guiInstance.resources.memory, workers * 2);
    assert.deepEqual(guiTemplate.environmentList[0].cluster, {
      workersCount: workers,
    });
    assert.deepEqual(guiInstance.environments[0].cluster, {
      workersCount: workers,
    });
    assert.equal(guiTemplate.environmentList[0].resources.cpu, 2);
  }
  const vm = {
    name: 'vm-env',
    environmentType: api.EnvironmentType.VirtualMachine,
    resources: { cpu: 1, memory: '4Gi', disk: '10Gi' },
    persistent: true,
    guiEnabled: true,
  };
  const guiInstance = mapping.makeGuiInstance(instance([environment(), vm]));
  assert.equal(guiInstance.persistent, true);
  assert.deepEqual(guiInstance.resources, {
    cpu: 7,
    memory: 10,
    disk: 10,
    otherResources: {},
  });
  const consumed = quotas.calculateWorkspaceConsumedQuota([guiInstance]);
  assert.equal(consumed.test.instances, 1);
  assert.equal(consumed.test.cpu, 7);
  assert.equal(consumed.test.memory, 10);
  const available = quotas.calculateAvailableQuota(
    { test: { instances: 1, cpu: 7, memory: 10, disk: 10 } },
    consumed,
  );
  assert.equal(available.test.instances, 0);
  assert.equal(available.test.cpu, 0);
  assert.equal(available.test.memory, 0);
});

test('non-persistent clusters can stop and start through the existing instance mutation', async () => {
  const guiInstance = mapping.makeGuiInstance(instance([environment()]));
  assert.equal(guiInstance.persistent, false);
  assert.equal(cluster.canControlInstancePower(guiInstance), true);

  const specs = [];
  const applyInstance = async ({ variables }) => {
    specs.push(JSON.parse(variables.patchJson).spec);
    return { data: {} };
  };
  await mapping.setInstanceRunning(false, guiInstance, applyInstance);
  await mapping.setInstanceRunning(true, guiInstance, applyInstance);
  assert.deepEqual(specs, [{ running: false }, { running: true }]);
});

test('a secondary cluster enables power controls and keeps a mixed instance stopping until all environments are off', () => {
  const vm = {
    name: 'vm-env',
    environmentType: api.EnvironmentType.VirtualMachine,
    persistent: false,
  };
  const mixed = instance([vm, environment()]);
  mixed.status.phase = api.InstanceStatusPhase.Stopping;
  mixed.status.environments[0].phase = api.InstanceStatusPhase.Off;
  mixed.status.environments[1].phase = api.InstanceStatusPhase.Stopping;
  const guiInstance = mapping.makeGuiInstance(mixed);
  assert.equal(cluster.canControlInstancePower(guiInstance), true);
  assert.equal(guiInstance.status, api.InstanceStatusPhase.Stopping);
  assert.equal(
    cluster.canControlInstancePower(mapping.makeGuiInstance(instance([vm]))),
    false,
  );
  assert.equal(
    cluster.canControlInstancePower(
      mapping.makeGuiInstance(instance([{ ...vm, persistent: true }])),
    ),
    true,
  );
});

test('cluster presence, connection eligibility, and environment-driven flags behave consistently', () => {
  const vm = { environmentType: api.EnvironmentType.VirtualMachine };
  const envs = [vm, environment()];
  assert.equal(cluster.hasClusterEnvironment(envs), true);
  assert.equal(cluster.hasClusterEnvironment([vm]), false);
  assert.equal(cluster.supportsEnvironmentSSH(environment()), false);
  assert.equal(cluster.supportsEnvironmentSSH(vm), true);
  assert.equal(
    cluster.supportsEnvironmentSSH({
      environmentType: api.EnvironmentType.Container,
    }),
    false,
  );
  assert.equal(
    cluster.supportsEnvironmentSSH({
      environmentType: api.EnvironmentType.Standalone,
    }),
    false,
  );
  assert.equal(
    cluster.canConnectEnvironment({
      ...environment(),
      phase: api.InstanceStatusPhase.Ready,
      guiEnabled: false,
    }),
    false,
  );
  assert.equal(
    cluster.canConnectEnvironment({
      ...environment(),
      phase: api.InstanceStatusPhase.Ready,
      guiEnabled: true,
    }),
    true,
  );
  assert.equal(
    cluster.canConnectEnvironment({
      ...vm,
      phase: api.InstanceStatusPhase.Ready,
      guiEnabled: false,
    }),
    true,
  );
  assert.equal(
    cluster.getSafeEnvironmentWorkerCount({
      environmentType: api.EnvironmentType.Cluster,
    }),
    1,
  );
  const guiInstance = mapping.makeGuiInstance(
    instance([
      {
        ...environment(),
        guiEnabled: true,
        persistent: true,
      },
    ]),
  );
  assert.equal(guiInstance.gui, true);
  assert.equal(guiInstance.persistent, true);
  assert.equal(guiInstance.allowPublicExposure, false);
});

test('launch quota checks require all worker resources at the exact threshold', () => {
  const guiTemplate = mapping.makeGuiTemplate({
    original: template([environment(3)]),
    alias: { id: 'cluster-template', name: 'Cluster template' },
  });
  const available = { instances: 1, cpu: 6, memory: 6, disk: 0 };
  assert.equal(quotas.canCreateInstance(guiTemplate, available), true);
  assert.equal(
    quotas.canCreateInstance(guiTemplate, { ...available, cpu: 5 }),
    false,
  );
  assert.equal(
    quotas.canCreateInstance(guiTemplate, { ...available, memory: 5 }),
    false,
  );
  assert.equal(
    quotas.canCreateInstance(guiTemplate, { ...available, instances: 0 }),
    false,
  );
});

test('cluster templates check extended resources across mixed environments without changing legacy quota checks', () => {
  const vm = {
    ...environment(),
    name: 'vm',
    environmentType: api.EnvironmentType.VirtualMachine,
    cluster: undefined,
  };
  const gpuVm = {
    ...vm,
    name: 'gpu-vm',
    resources: { ...vm.resources, otherResources: { nvidiaComGpu: 1 } },
  };
  const available = { instances: 1, cpu: 10, memory: 10, disk: 0 };
  const makeTemplate = envs =>
    mapping.makeGuiTemplate({
      original: template(envs),
      alias: { id: 'template', name: 'Template' },
    });

  assert.equal(
    quotas.canCreateInstance(makeTemplate([vm, gpuVm]), available),
    true,
  );
  const mixed = makeTemplate([environment(), gpuVm]);
  assert.equal(quotas.canCreateInstance(mixed, available), false);
  assert.equal(
    quotas.canCreateInstance(mixed, {
      ...available,
      otherResources: { 'nvidia.com/gpu': 1 },
    }),
    true,
  );
});

test('live subscription documents include the shared cluster environment fragment', () => {
  for (const document of [
    documents.updatedWorkspaceTemplates,
    documents.updatedOwnedInstances,
    documents.updatedInstancesLabelSelector,
    api.CreateTemplateDocument,
    api.CreateInstanceDocument,
    api.ApplyTemplateJsonPatchDocument,
  ]) {
    const fragment = document.definitions.find(
      definition =>
        definition.kind === 'FragmentDefinition' &&
        definition.name.value === 'TemplateEnvironmentFields',
    );
    assert.ok(fragment);
    const clusterField = fragment.selectionSet.selections.find(
      selection =>
        selection.kind === 'Field' && selection.name.value === 'cluster',
    );
    assert.equal(
      clusterField.selectionSet.selections[0].name.value,
      'workersCount',
    );
    for (const name of ['image', 'environmentType', 'resources']) {
      assert.ok(
        fragment.selectionSet.selections.some(
          selection =>
            selection.kind === 'Field' && selection.name.value === name,
        ),
      );
    }
  }
});
