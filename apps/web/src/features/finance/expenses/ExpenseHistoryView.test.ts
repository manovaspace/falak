import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

function read(relPath: string): string {
  const fullPath = path.resolve(__dirname, relPath);
  return fs.readFileSync(fullPath, "utf8");
}

describe("expense history rows", () => {
  const source = read("ExpenseHistoryView.tsx");

  it("renders history entries as RowList and Row", () => {
    assert.ok(
      source.includes("<RowList"),
      "ExpenseHistoryView must wrap history entries in RowList",
    );
    assert.ok(
      source.includes("<Row"),
      "ExpenseHistoryView must render each history entry as Row",
    );
  });

  it("does not render raw button cards in the history list", () => {
    assert.ok(
      !source.includes("<button"),
      "ExpenseHistoryView must not use raw <button> cards; use Row onPress",
    );
  });
});
