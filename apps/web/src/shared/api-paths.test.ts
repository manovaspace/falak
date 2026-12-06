import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

const srcDir = path.resolve(__dirname, "..");
const apiFile = path.join(srcDir, "shared", "api.ts");

/** Plain .ts modules (tests excluded) directly inside a directory, if it exists. */
function listing(dir: string): string[] {
  if (!fs.existsSync(dir)) return [];
  return fs
    .readdirSync(dir)
    .filter((name) => name.endsWith(".ts") && !name.endsWith(".test.ts"))
    .map((name) => path.join(dir, name));
}

/** Data modules: lib/data, shared, and every feature's api/ and model/. */
function dataSourceFiles(): string[] {
  const featuresDir = path.join(srcDir, "features");
  const featureDirs = fs
    .readdirSync(featuresDir, { withFileTypes: true })
    .filter((entry) => entry.isDirectory())
    .flatMap((entry) => [
      path.join(featuresDir, entry.name, "api"),
      path.join(featuresDir, entry.name, "model"),
    ]);
  return [
    path.join(srcDir, "lib", "data"),
    path.join(srcDir, "shared"),
    ...featureDirs,
  ]
    .flatMap(listing)
    .map((file) => path.relative(srcDir, file))
    .sort();
}

describe("data modules go through the generated client", () => {
  it("finds data modules to check", () => {
    assert.ok(dataSourceFiles().some((file) => file.startsWith("features/")));
  });

  it("api.ts no longer has a hand-built request helper", () => {
    const source = fs.readFileSync(apiFile, "utf8");
    assert.ok(
      !source.includes("requestJson"),
      "api.ts must not contain requestJson",
    );
  });

  for (const file of dataSourceFiles()) {
    it(`${file} does not hand-build /api/v1/ paths`, () => {
      const source = fs.readFileSync(path.join(srcDir, file), "utf8");
      assert.ok(
        !source.includes("/api/v1/"),
        `${file} must call opsApi, not a hand-built /api/v1/ path`,
      );
    });
  }
});
