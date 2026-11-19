const { createGraphQLSchema } = require('openapi-to-graphql');
const { stitchSchemas } = require('@graphql-tools/stitch');
const {
  RenameRootFields,
  RenameRootTypes,
  RenameTypes,
} = require('@graphql-tools/wrap');
const {
  getNamedType,
  isEnumType,
  isInputObjectType,
  isObjectType,
} = require('graphql');
const { decorateBaseSchema } = require('./decorateBaseSchema');
const { wrappers } = require('./wrappers');

const basicHeaders = {
  'Content-Type': 'application/json',
};

async function oasToGraphQlSchema(oas, baseUrl, token, operationIdFieldNames) {
  const schema = await createGraphQLSchema(oas, {
    baseUrl,
    viewer: false,
    headers: token ? {
      Authorization: `Bearer ${token}`,
      ...basicHeaders,
    } : basicHeaders,
    tokenJSONpath: '$.token',
    simpleEnumValues: true,
    operationIdFieldNames,
  });
  return schema;
}

exports.createSchema = async (oas, kubeApiUrl, token) => {
  let baseSchema = (await oasToGraphQlSchema(oas, kubeApiUrl, token)).schema;

  wrappers.forEach(
    ({
      type, fieldWrapper, nameWrapper, queryFieldsRequired,
    }) => {
      baseSchema = decorateBaseSchema(
        type,
        fieldWrapper,
        baseSchema,
        nameWrapper,
        queryFieldsRequired,
      );
    },
  );

  return baseSchema;
};

exports.oasToGraphQlSchema = oasToGraphQlSchema;

function getResourceTypeName(typeName) {
  const nameWithoutInputSuffix = typeName.replace(/Input$/, '');
  const match = nameWithoutInputSuffix.match(/^.*V\d+(?:(?:alpha|beta)\d+)?(.+)$/);
  return match?.[1];
}

function renameTypesFromOwner(schema) {
  const rootTypes = new Set([
    schema.getQueryType(),
    schema.getMutationType(),
    schema.getSubscriptionType(),
  ].filter(Boolean));
  const typeGroups = new Map();
  const parentsByType = new Map();
  const types = Object.values(schema.getTypeMap());

  types.forEach((type) => {
    if (
      type.name.startsWith('_')
      || rootTypes.has(type)
      || (!isObjectType(type) && !isInputObjectType(type) && !isEnumType(type))
    ) return;

    const typeName = type.name.replace(/Input$/, '');
    const baseName = typeName.replace(/\d+$/, '');
    const category = isEnumType(type)
      ? 'enum'
      : isInputObjectType(type) ? 'input' : 'output';
    const groupKey = `${category}:${baseName}`;
    const group = typeGroups.get(groupKey) || [];
    group.push(type);
    typeGroups.set(groupKey, group);

    if (!isObjectType(type) && !isInputObjectType(type)) return;

    Object.values(type.getFields()).forEach((field) => {
      const fieldType = getNamedType(field.type);
      if (!isObjectType(fieldType) && !isInputObjectType(fieldType) && !isEnumType(fieldType)) return;

      const parents = parentsByType.get(fieldType.name) || new Set();
      parents.add(type);
      parentsByType.set(fieldType.name, parents);
    });
  });

  const ambiguousTypes = new Set();
  typeGroups.forEach((group) => {
    if (group.length > 1) group.forEach(type => ambiguousTypes.add(type.name));
  });

  const renames = new Map();
  const getOwnerName = (type) => {
    const resourceTypeName = getResourceTypeName(type.name);
    if (resourceTypeName) return resourceTypeName;

    const renamedType = renames.get(type.name);
    if (renamedType) return renamedType.replace(/Input$/, '');

    if (ambiguousTypes.has(type.name)) return undefined;
    return type.name.replace(/Input$/, '');
  };

  for (let iteration = 0; iteration < typeGroups.size; iteration += 1) {
    let renamedGroup = false;

    typeGroups.forEach((group) => {
      if (group.length < 2 || group.every(type => renames.has(type.name))) return;

      const names = group.map((type) => {
        const parents = parentsByType.get(type.name);
        if (!parents?.size) return undefined;

        const candidates = new Set();
        parents.forEach((parent) => {
          const ownerName = getOwnerName(parent);
          if (!ownerName) return;

          const typeName = type.name.replace(/Input$/, '');
          const baseName = typeName.replace(/\d+$/, '');
          const inputSuffix = isInputObjectType(type) ? 'Input' : '';
          candidates.add(`${ownerName}${baseName}${inputSuffix}`);
        });

        return candidates.size === 1 ? [...candidates][0] : undefined;
      });

      if (names.some(name => !name)) return;

      group.forEach((type, index) => {
        renames.set(type.name, names[index]);
      });
      renamedGroup = true;
    });

    if (!renamedGroup) break;
  }

  typeGroups.forEach((group) => {
    if (group.length < 2) return;
    group.forEach((type) => {
      if (!renames.has(type.name)) {
        console.log(`WARN: Cannot determine a unique owning type for GraphQL type "${type.name}", keeping its generated name`);
      } else {
        console.log(`INFO: Renamed GraphQL type "${type.name}" to "${renames.get(type.name)}"`);
      }
    });
  });

  const finalNames = new Map();
  types.forEach((type) => {
    if (type.name.startsWith('_')) return;

    const newName = renames.get(type.name) ?? type.name;
    const existingName = finalNames.get(newName);
    if (existingName && existingName !== type.name) {
      throw new Error(
        `Cannot rename GraphQL types "${existingName}" and "${type.name}" to "${newName}"`,
      );
    }
    finalNames.set(newName, type.name);
  });

  return new RenameTypes(name => renames.get(name) ?? name);
}

/**
 * stitch schemas by merging them, possibly prefixing root fields
 * schemas is an object like { schema, prefix?, renameTypesFromOwner? }
 *
 * @param {GraphQLSchema[]} schemas
 * @returns
 */
module.exports.joinSchemas = (schemas) => {
  const subschemas = schemas.map(({
    schema, prefix, renameTypesFromOwner: shouldRenameTypes,
  }) => {
    const transforms = [];

    if (shouldRenameTypes) {
      transforms.push(renameTypesFromOwner(schema));
    }
    if (prefix) {
      transforms.push(
        new RenameRootFields((operation, name, _field) => `${prefix}_${name}`),
        new RenameRootTypes((name) => `${prefix}_${name}`),
      );
    }

    return { schema, transforms };
  });

  const schema = stitchSchemas({ subschemas });
  return schema;
};
