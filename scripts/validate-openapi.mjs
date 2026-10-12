import { readFileSync } from "node:fs";

const input = process.argv[2] ?? "apps/api/openapi/openapi.json";
const document = JSON.parse(readFileSync(input, "utf8"));
const errors = [];
const methods = new Set([
  "get",
  "put",
  "post",
  "delete",
  "options",
  "head",
  "patch",
  "trace",
]);

function atPointer(pointer) {
  if (!pointer.startsWith("#/")) {
    throw new Error(`external or malformed reference: ${pointer}`);
  }
  return pointer
    .slice(2)
    .split("/")
    .map((segment) => segment.replaceAll("~1", "/").replaceAll("~0", "~"))
    .reduce((value, segment) => {
      if (value === null || typeof value !== "object" || !(segment in value)) {
        throw new Error(`unresolved reference: ${pointer}`);
      }
      return value[segment];
    }, document);
}

function dereference(value) {
  if (value && typeof value === "object" && typeof value.$ref === "string") {
    return atPointer(value.$ref);
  }
  return value;
}

function visit(value, location = "document") {
  if (!value || typeof value !== "object") return;
  if (typeof value.$ref === "string") {
    try {
      atPointer(value.$ref);
    } catch (error) {
      errors.push(`${location}: ${error.message}`);
    }
  }
  for (const [key, child] of Object.entries(value)) {
    visit(child, `${location}.${key}`);
  }
}

if (document.openapi !== "3.1.0") {
  errors.push(`expected OpenAPI 3.1.0, got ${document.openapi ?? "missing"}`);
}
if (!document.paths || typeof document.paths !== "object") {
  errors.push("paths must be an object");
}

visit(document);

const operationIds = new Set();
let operationCount = 0;
for (const [path, pathItem] of Object.entries(document.paths ?? {})) {
  const placeholders = [...path.matchAll(/\{([^}]+)\}/g)].map(
    (match) => match[1],
  );
  const pathParameters = Array.isArray(pathItem.parameters)
    ? pathItem.parameters
    : [];

  for (const [method, operation] of Object.entries(pathItem)) {
    if (!methods.has(method)) continue;
    operationCount += 1;

    if (typeof operation.operationId !== "string" || !operation.operationId) {
      errors.push(`${method.toUpperCase()} ${path}: operationId is required`);
    } else if (operationIds.has(operation.operationId)) {
      errors.push(`duplicate operationId: ${operation.operationId}`);
    } else {
      operationIds.add(operation.operationId);
    }

    const responses = operation.responses;
    if (!responses || typeof responses !== "object") {
      errors.push(`${method.toUpperCase()} ${path}: responses are required`);
      continue;
    }
    if (
      !Object.keys(responses).some(
        (status) => status === "default" || /^2\d\d$/.test(status),
      )
    ) {
      errors.push(
        `${method.toUpperCase()} ${path}: a success or default response is required`,
      );
    }
    for (const [status, response] of Object.entries(responses)) {
      if (/^[45]\d\d$/.test(status)) {
        if (response?.$ref !== "#/components/responses/ApiError") {
          errors.push(
            `${method.toUpperCase()} ${path} ${status}: must reference ApiError`,
          );
        }
        if (typeof response.description !== "string" || !response.description) {
          errors.push(
            `${method.toUpperCase()} ${path} ${status}: status description is required`,
          );
        }
      }
    }

    const parameters = [
      ...pathParameters,
      ...(Array.isArray(operation.parameters) ? operation.parameters : []),
    ];
    for (const name of placeholders) {
      const found = parameters.some((parameter) => {
        try {
          const resolved = dereference(parameter);
          return (
            resolved.name === name &&
            resolved.in === "path" &&
            resolved.required === true
          );
        } catch {
          return false;
        }
      });
      if (!found) {
        errors.push(
          `${method.toUpperCase()} ${path}: path parameter ${name} must be declared and required`,
        );
      }
    }
  }
}

if (operationCount === 0) errors.push("at least one operation is required");
if (errors.length > 0) {
  console.error(
    `OpenAPI semantic validation failed (${errors.length} issues):`,
  );
  for (const error of errors) console.error(`- ${error}`);
  process.exitCode = 1;
} else {
  console.log(
    `OpenAPI semantics valid: ${operationCount} operations, ${operationIds.size} unique operationIds, local references resolved, path parameters and error responses checked.`,
  );
}
