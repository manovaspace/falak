import { spawnSync } from "node:child_process";
import { mkdtempSync, readdirSync, readFileSync, rmSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const tempRoot = mkdtempSync(path.join(root, ".api-codegen-check-"));
const outputPath = path.join(tempRoot, "generated");
const contractPath = path.join(root, "apps/api/openapi/openapi.yaml");

function generatedFiles(directory) {
  const result = new Map();
  for (const entry of readdirSync(directory, { withFileTypes: true })) {
    const entryPath = path.join(directory, entry.name);
    if (entry.isDirectory()) {
      for (const [file, content] of generatedFiles(entryPath)) {
        result.set(path.join(entry.name, file), content);
      }
    } else if (entry.isFile() && entry.name.endsWith(".ts")) {
      result.set(entry.name, readFileSync(entryPath, "utf8"));
    }
  }
  return result;
}

try {
  const generation = spawnSync(
    "bun",
    [
      "run",
      "api:codegen",
      "--input",
      contractPath,
      "--output",
      outputPath,
      "--plugins",
      "@hey-api/typescript",
      "@hey-api/client-fetch",
      "@hey-api/sdk",
    ],
    { cwd: root, encoding: "utf8" },
  );
  if (generation.status !== 0) {
    process.stderr.write(generation.stdout ?? "");
    process.stderr.write(generation.stderr ?? "");
    process.exitCode = generation.status ?? 1;
  } else {
    const expected = generatedFiles(outputPath);
    const actual = generatedFiles(
      path.join(root, "packages/core/src/api/generated"),
    );
    const differences = [];
    for (const file of [
      ...new Set([...expected.keys(), ...actual.keys()]),
    ].sort()) {
      if (!expected.has(file))
        differences.push(`unexpected generated file: ${file}`);
      else if (!actual.has(file))
        differences.push(`missing generated file: ${file}`);
      else if (expected.get(file) !== actual.get(file))
        differences.push(`generated file drift: ${file}`);
    }
    if (differences.length) {
      process.stderr.write(`${differences.join("\n")}\n`);
      process.exitCode = 1;
    } else {
      process.stdout.write(
        `Generated API is current (${expected.size} TypeScript files).\n`,
      );
    }
  }
} finally {
  rmSync(tempRoot, { recursive: true, force: true });
}
