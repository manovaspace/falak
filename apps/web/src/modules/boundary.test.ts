import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

/**
 * A module folder under `src/modules/<name>/` is a bounded area. Its files may
 * reach shared code (`lib/`, `components/`, `modules/registry.ts`, the manifest
 * types) but never another module's folder, so each module can move or split
 * without a web of imports following it.
 */
const MODULES_ROOT = path.resolve(__dirname);

// Every module specifier: `from "x"`, `import("x")`, `import "x"`, `require("x")`.
const SPECIFIER =
  /(?:from\s*|import\s*\(\s*|import\s+|require\(\s*)["']([^"']+)["']/g;

function moduleFolderOf(file: string): string | null {
  const relative = path.relative(MODULES_ROOT, file);
  if (relative.startsWith("..")) return null;
  const parts = relative.split(path.sep);
  return parts.length > 1 ? (parts[0] ?? null) : null;
}

/** Specifiers in `source` that reach into a different module folder. */
function boundaryViolations(file: string, source: string): string[] {
  const own = moduleFolderOf(file);
  if (own === null) return [];
  const offenders: string[] = [];
  for (const match of source.matchAll(SPECIFIER)) {
    const specifier = match[1] ?? "";
    let target: string | null = null;
    if (specifier.startsWith(".")) {
      target = moduleFolderOf(path.resolve(path.dirname(file), specifier));
    } else if (specifier.startsWith("@/modules/")) {
      target = moduleFolderOf(
        path.join(MODULES_ROOT, specifier.slice("@/modules/".length)),
      );
    }
    if (target !== null && target !== own) offenders.push(specifier);
  }
  return offenders;
}

function walk(directory: string): string[] {
  return fs.readdirSync(directory, { withFileTypes: true }).flatMap((entry) => {
    const resolved = path.join(directory, entry.name);
    if (entry.isDirectory()) return walk(resolved);
    return /\.(ts|tsx)$/.test(entry.name) ? [resolved] : [];
  });
}

describe("module boundary", () => {
  it("detects a module importing another module folder", () => {
    const file = path.join(MODULES_ROOT, "inventory", "page.tsx");
    assert.deepEqual(
      boundaryViolations(file, 'import { x } from "../finance/manifest";'),
      ["../finance/manifest"],
    );
    assert.deepEqual(
      boundaryViolations(
        file,
        'const y = import("@/modules/people/manifest");',
      ),
      ["@/modules/people/manifest"],
    );
  });

  it("allows shared code, the registry and the manifest types", () => {
    const file = path.join(MODULES_ROOT, "inventory", "manifest.ts");
    assert.deepEqual(
      boundaryViolations(
        file,
        [
          'import type { ModuleManifest } from "../types";',
          'import { MODULE_REGISTRY } from "../registry";',
          'import { pathWithin } from "../../lib/access";',
          'import Icon from "../../components/Icon";',
        ].join("\n"),
      ),
      [],
    );
  });

  it("allows a module to import its own folder", () => {
    const file = path.join(MODULES_ROOT, "org", "manifest.ts");
    assert.deepEqual(boundaryViolations(file, 'import x from "./other";'), []);
  });

  it("keeps every file under src/modules free of cross-module imports", () => {
    const offenders = walk(MODULES_ROOT).flatMap((file) =>
      boundaryViolations(file, fs.readFileSync(file, "utf8")).map(
        (specifier) => `${path.relative(MODULES_ROOT, file)} -> ${specifier}`,
      ),
    );
    assert.deepEqual(offenders, [], offenders.join("\n"));
  });
});
