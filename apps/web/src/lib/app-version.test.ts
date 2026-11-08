import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

// apps/web/src/lib -> repo root
const repoRoot = path.resolve(__dirname, "../../../..");

function readJson(relativePath: string): Record<string, unknown> {
  return JSON.parse(
    fs.readFileSync(path.join(repoRoot, relativePath), "utf-8"),
  ) as Record<string, unknown>;
}

describe("app version single source", () => {
  it("keeps root, web package and release-please manifest versions in sync", () => {
    const rootVersion = readJson("package.json").version;
    const webVersion = readJson("apps/web/package.json").version;
    const manifest = readJson(".release-please-manifest.json");

    assert.equal(webVersion, rootVersion);
    assert.equal(manifest["."], rootVersion);
  });

  it("tells release-please to bump apps/web/package.json", () => {
    const config = readJson("release-please-config.json") as {
      packages: Record<
        string,
        { "extra-files"?: Array<{ path: string; jsonpath?: string }> }
      >;
    };
    const extraFiles = config.packages["."]?.["extra-files"] ?? [];

    assert.ok(
      extraFiles.some(
        (file) =>
          file.path === "apps/web/package.json" &&
          file.jsonpath === "$.version",
      ),
      "release-please-config.json packages['.'] must list apps/web/package.json in extra-files",
    );
  });

  it("does not hard-code packageVersion anywhere in the web app", () => {
    const srcRoot = path.join(repoRoot, "apps/web/src");
    const skipDirs = new Set(["node_modules", ".next"]);
    const offenders: string[] = [];
    const needle = ["packageVersion", '="'].join("");

    const walk = (dir: string) => {
      for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
        if (entry.isDirectory()) {
          if (!skipDirs.has(entry.name)) walk(path.join(dir, entry.name));
          continue;
        }
        if (!entry.name.endsWith(".tsx")) continue;
        const file = path.join(dir, entry.name);
        if (fs.readFileSync(file, "utf-8").includes(needle)) {
          offenders.push(path.relative(repoRoot, file));
        }
      }
    };
    walk(srcRoot);

    assert.deepEqual(
      offenders,
      [],
      `Hard-coded packageVersion found in: ${offenders.join(", ")}`,
    );
  });
});
