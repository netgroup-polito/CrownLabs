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
const { ambiguousTypes, wrappers } = require('./config');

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
  const parentsByType = new Map();
  const types = Object.values(schema.getTypeMap());
  const isAmbiguous = name => ambiguousTypes.some((pattern) => {
    pattern.lastIndex = 0;
    return pattern.test(name);
  });

  types.forEach((type) => {
    if (!isObjectType(type) && !isInputObjectType(type)) return;

    Object.values(type.getFields()).forEach((field) => {
      const fieldType = getNamedType(field.type);
      if (
        !isObjectType(fieldType)
        && !isInputObjectType(fieldType)
        && !isEnumType(fieldType)
      ) return;

      const parents = parentsByType.get(fieldType.name) || new Set();
      if (!rootTypes.has(type)) parents.add(type);
      parentsByType.set(fieldType.name, parents);
    });
  });

  const resolvePrefix = (type, visited = new Set()) => {
    if (visited.has(type.name)) return undefined;
    visited.add(type.name);

    const resourceTypeName = getResourceTypeName(type.name);
    if (resourceTypeName) return resourceTypeName;
    if (!isAmbiguous(type.name)) {
      return type.name.replace(/Input$/, '').replace(/\d+$/, '');
    }

    const parents = parentsByType.get(type.name);
    if (!parents?.size) return undefined;

    const prefixes = new Set(
      [...parents]
        .map(parent => resolvePrefix(parent, new Set(visited)))
        .filter(Boolean),
    );
    if (prefixes.size !== 1) return undefined;

    const typeName = type.name.replace(/Input$/, '').replace(/\d+$/, '');
    return `${[...prefixes][0]}${typeName}`;
  };

  const renames = new Map();
  types.forEach((type) => {
    if (
      type.name.startsWith('_')
      || (!isObjectType(type) && !isInputObjectType(type) && !isEnumType(type))
      || !isAmbiguous(type.name)
    ) return;

    const parents = parentsByType.get(type.name);
    const prefixes = new Set(
      [...(parents || [])]
        .map(parent => resolvePrefix(parent))
        .filter(Boolean),
    );
    if (prefixes.size !== 1) {
      console.log(
        `WARN: Cannot determine a unique owning type for GraphQL type "${type.name}", keeping its generated name`,
      );
      return;
    }

    const typeName = type.name.replace(/Input$/, '');
    const baseName = typeName.replace(/\d+$/, '');
    const inputSuffix = isInputObjectType(type) ? 'Input' : '';
    renames.set(type.name, `${[...prefixes][0]}${baseName}${inputSuffix}`);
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

  console.log("----- AAAAA ------");
  finalNames.forEach((val, key) => {
    if (key == val) return;
    console.log(`Renamed ${val} to ${key}.`);
  })
  console.log("------------------");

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
