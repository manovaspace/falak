import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

function read(relPath: string): string {
  const fullPath = path.resolve(__dirname, relPath);
  return fs.readFileSync(fullPath, "utf8");
}

describe("skeletons row migration", () => {
  it("uses RowList and Row in MobileRowsSkeleton and ActivityRowSkeleton", () => {
    const skeletons = read("loading/Skeletons.tsx");
    assert.ok(
      skeletons.includes("<RowList"),
      "Skeletons must use RowList for list skeletons",
    );
    assert.ok(
      skeletons.includes("<Row"),
      "Skeletons must use Row for row placeholders",
    );
    assert.ok(
      !skeletons.includes('className="divide-y divide-border"'),
      "MobileRowsSkeleton must not use legacy divide-y divide-border div",
    );
  });
});
