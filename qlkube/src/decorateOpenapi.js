const { isDeepStrictEqual } = require('util');
const { apiGroups } = require('./config');

const k8s = 'io.k8s.apimachinery';

const force = {
  uniqueItems: true,
  type: 'boolean',
  description:
    'Force is going to "force" Apply requests. It means user will re-acquire conflicting fields owned by other people. Force flag must be unset for non-apply patch requests.',
  name: 'force',
  in: 'query',
};

const additionalAccepts = { 'application/json-patch+json': 'jsonPatch' };

/**
 * Recursively add x-graphql-enum-mapping property
 * to the enum ones which values contain empty string
 *
 * @param {Object} obj
 */
function setGQLEnumNodes(obj) {
  const GQL_EXT_ENUM_MAPPING = 'x-graphql-enum-mapping';
  if (!obj.properties) return;
  Object.keys(obj.properties).forEach((prop) => {
    const p = obj.properties[prop];
    if (p?.type === 'string' && p.enum) {
      if (!p[GQL_EXT_ENUM_MAPPING]) {
        p[GQL_EXT_ENUM_MAPPING] = {};
      }
      p.enum.forEach((v) => {
        if (!p[GQL_EXT_ENUM_MAPPING][v]) {
          if (v === '') {
            p[GQL_EXT_ENUM_MAPPING][''] = '_EMPTY_';
          }
        }
      });
    } else if (p?.type === 'object') {
      setGQLEnumNodes(p);
    } else if (p?.type === 'array') {
      setGQLEnumNodes(p.items);
    }
  });
}

/**
 * Filters the OpenApi made from k8s API.
 * Starting from a list of paths,
 * for each path into oas checks if at least one of our paths matches with it,
 * so that paths that are never matched are removed.
 * @param {*} oas
 * @returns
 */

function decorateOpenapi(oas) {
  let result = true;
  let keys = Object.keys(oas.paths);
  let removeKeys = keys.filter((key) => {
    result = true;
    const { paths } = apiGroups;
    paths.forEach((path) => {
      result = result && !key.includes(path);
    });
    return result;
  });
  removeKeys.forEach((rk) => {
    // eslint-disable-next-line no-param-reassign
    delete oas.paths[rk];
  });

  keys = Object.keys(oas.definitions);
  removeKeys = keys.filter((key) => {
    result = true;
    const definitions = apiGroups.paths.map((definition) => definition.split('.').reverse().join('.'));
    definitions.push(k8s);
    definitions.forEach((definition) => {
      result = result && !key.includes(definition);
    });
    return result;
  });
  removeKeys.forEach((rk) => {
    // eslint-disable-next-line no-param-reassign
    delete oas.definitions[rk];
  });

  // Process PATCH operations with multiple consumes
  const pathsToAdd = {};

  for (const path of Object.keys(oas.paths)) {
    const { patch, parameters } = oas.paths[path];
    if (patch && Array.isArray(patch.consumes) && patch.consumes.length > 1) {
      const originalConsumes = [...patch.consumes];
      const baseOperationId = patch.operationId;

      // Keep the standard PATCH operation with the old consume type
      patch.consumes = ['application/apply-patch+yaml'];

      // Create clones for additional consume types
      originalConsumes.forEach((consumeType) => {
        if (additionalAccepts[consumeType]) {
          const clone = JSON.parse(JSON.stringify(patch));

          clone.operationId = `${baseOperationId}_${additionalAccepts[consumeType]}`;
          clone.consumes = [consumeType];
          clone.summary = `${patch.summary || 'Patch'} (${consumeType})`;

          // Remove force parameter for non-apply patches (merge-patch, etc.)
          clone.parameters = clone.parameters.filter((p) => !p.$ref || p.$ref.search('force') === -1);

          // Store clone to add later (avoid modifying paths while iterating)
          const clonePath = `${path}#${consumeType}`;
          pathsToAdd[clonePath] = { patch: clone };
          // Deep-clone path-level parameters to avoid shared references
          if (parameters) {
            pathsToAdd[clonePath].parameters = JSON.parse(JSON.stringify(parameters));
          }
        }
      });
    } else if (patch) {
      // Handle single consume or existing logic
      patch.consumes = patch.consumes || ['application/apply-patch+yaml'];
      if (!patch.parameters.find((p) => p.name === 'force')) patch.parameters.push({ ...force });
    }
  }

  // Add cloned operations to the paths
  Object.assign(oas.paths, pathsToAdd);

  Object.values(oas.definitions).forEach((resource) => {
    setGQLEnumNodes(resource);

    // CRDs inline the same metav1.Condition under different list descriptions.
    // Share identical items so the status enum has a single GraphQL owner.
    const conditions = resource.properties?.status?.properties?.conditions;
    if (!conditions?.items?.properties?.status?.enum) return;
    if (!oas.definitions.ConditionsListItem) oas.definitions.ConditionsListItem = conditions.items;
    if (isDeepStrictEqual(conditions.items, oas.definitions.ConditionsListItem)) {
      conditions.items = { $ref: '#/definitions/ConditionsListItem' };
    }
  });

  return oas;
}

module.exports = { decorateOpenapi };
