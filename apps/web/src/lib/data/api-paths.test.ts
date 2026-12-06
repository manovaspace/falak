import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

const dataDir = path.resolve(__dirname);
const sharedDir = path.resolve(__dirname, "../../shared");
const apiFile = path.join(sharedDir, "api.ts");

/** Data modules and the shared client modules that moved out of lib/data. */
function dataSourceFiles(): { name: string; dir: string }[] {
  const listing = (dir: string) =>
    fs
      .readdirSync(dir)
      .filter((name) => name.endsWith(".ts") && !name.endsWith(".test.ts"))
      .map((name) => ({ name, dir }));
  return [...listing(dataDir), ...listing(sharedDir)].sort((x, y) =>
    x.name.localeCompare(y.name),
  );
}

describe("data modules go through the generated client", () => {
  it("finds data modules to check", () => {
    assert.ok(dataSourceFiles().length > 0);
  });

  it("api.ts no longer has a hand-built request helper", () => {
    const source = fs.readFileSync(apiFile, "utf8");
    assert.ok(
      !source.includes("requestJson"),
      "api.ts must not contain requestJson",
    );
  });

  for (const { name, dir } of dataSourceFiles()) {
    it(`${name} does not hand-build /api/v1/ paths`, () => {
      const source = fs.readFileSync(path.join(dir, name), "utf8");
      assert.ok(
        !source.includes("/api/v1/"),
        `${name} must call opsApi, not a hand-built /api/v1/ path`,
      );
    });
  }
});
