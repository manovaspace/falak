import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

const dataDir = path.resolve(__dirname);
const apiFile = path.resolve(__dirname, "../api.ts");

function dataSourceFiles(): string[] {
  return fs
    .readdirSync(dataDir)
    .filter((name) => name.endsWith(".ts") && !name.endsWith(".test.ts"))
    .sort();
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

  for (const name of dataSourceFiles()) {
    it(`${name} does not hand-build /api/v1/ paths`, () => {
      const source = fs.readFileSync(path.join(dataDir, name), "utf8");
      assert.ok(
        !source.includes("/api/v1/"),
        `${name} must call opsApi, not a hand-built /api/v1/ path`,
      );
    });
  }
});
