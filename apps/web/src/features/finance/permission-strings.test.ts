import assert from "node:assert/strict";
import { readdirSync, readFileSync } from "node:fs";
import { join, relative } from "node:path";
import { describe, it } from "node:test";

// Finance screens decide through the capability manifest (`useCan()` or
// `can(...)`), never through the session's permission strings.
const FINANCE_DIR = __dirname;
const OLD_CHECK =
  /\busePermissions\s*\(|\bpermissions\s*\.\s*(has|includes)\s*\(|\bhasPermission\s*\(/;

function sourceFiles(dir: string): string[] {
  return readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
    const path = join(dir, entry.name);
    if (entry.isDirectory()) return sourceFiles(path);
    if (!/\.tsx?$/.test(entry.name) || /\.test\./.test(entry.name)) return [];
    return [path];
  });
}

describe("finance screens use the capability manifest", () => {
  it("has no file under features/finance that checks a permission string", () => {
    const offenders = sourceFiles(FINANCE_DIR)
      .filter((file) => OLD_CHECK.test(readFileSync(file, "utf8")))
      .map((file) => relative(FINANCE_DIR, file));
    assert.deepEqual(offenders, []);
  });

  it("finds finance source files to scan", () => {
    assert.ok(sourceFiles(FINANCE_DIR).length > 20);
  });
});
