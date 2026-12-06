import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

function read(relPath: string) {
  return fs.readFileSync(path.resolve(__dirname, relPath), "utf-8");
}

describe("PlanPage", () => {
  it("reads the plan through the usePlanStatus data hook", () => {
    const source = read("./PlanPage.tsx");
    assert.ok(source.includes("usePlanStatus"), "must use usePlanStatus");
  });

  it("does not call the generated SDK except for types", () => {
    const source = read("./PlanPage.tsx");
    assert.equal(
      /from "@falak\/core\/api\/generated";/.test(
        source.replace(/import type [^;]+;/g, ""),
      ),
      false,
      "must not call the generated SDK directly: its global client sends no token",
    );
  });
});
