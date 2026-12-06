import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import { queryRoots } from "./query-keys";

const srcDir = path.resolve(__dirname, "..");

function sourceFiles(dir: string): string[] {
  return fs.readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) return sourceFiles(full);
    if (!/\.tsx?$/.test(entry.name) || /\.test\.tsx?$/.test(entry.name)) {
      return [];
    }
    return [full];
  });
}

describe("query key roots", () => {
  it("gives every data area a distinct root", () => {
    const roots = Object.values(queryRoots).map(([root]) => root);
    assert.equal(new Set(roots).size, roots.length);
  });

  it("builds every key from a root, never from a string literal", () => {
    const offenders = ["lib", "features", "components", "shared"]
      .flatMap((dir) => sourceFiles(path.join(srcDir, dir)))
      .filter((file) => !file.endsWith(`${path.sep}query-keys.ts`))
      .filter((file) => {
        const source = fs.readFileSync(file, "utf8");
        return (
          /queryKey:\s*\[\s*["']/.test(source) ||
          /(?:Keys|_KEY)\s*=\s*\{[^}]*?:\s*\[\s*["']/s.test(source) ||
          /_KEY\s*=\s*\[\s*["']/.test(source) ||
          /=>\s*\(?\s*\[\s*["'][\w-]+["']\s*,/.test(source)
        );
      })
      .map((file) => path.relative(srcDir, file));
    assert.deepEqual(offenders, []);
  });
});
