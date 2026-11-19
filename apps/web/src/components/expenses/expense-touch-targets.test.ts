import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

function read(relPath: string): string {
  const fullPath = path.resolve(__dirname, relPath);
  return fs.readFileSync(fullPath, "utf8");
}

describe("expense touch targets and restore action", () => {
  it("makes the revision restore button the primary action", () => {
    const view = read("ExpenseRevisionView.tsx");
    const restoreIndex = view.indexOf('{t("expenseRevisionRestore")}');
    assert.ok(restoreIndex > 0, "restore button label must be rendered");
    const buttonStart = view.lastIndexOf("<Button", restoreIndex);
    const buttonSource = view.slice(buttonStart, restoreIndex);
    assert.ok(
      !buttonSource.includes('variant="outline"'),
      "restore button must not use the outline variant",
    );
    assert.ok(
      buttonSource.includes('variant="default"'),
      "restore button must use the default (primary) variant",
    );
  });

  it("does not combine h-7 or h-8 with min-h-11 in the payments timeline", () => {
    const source = read("../ExpensePaymentsTimeline.tsx");
    assert.ok(
      !source.includes("h-7 min-h-11"),
      "payments timeline must not pair h-7 with min-h-11",
    );
    const stringLiterals = source.match(/"[^"\n]*"/g) ?? [];
    for (const literal of stringLiterals) {
      const tokens = literal.split(/\s+/);
      assert.ok(
        !(tokens.includes("h-7") && tokens.includes("min-h-11")),
        `class string must not combine h-7 with min-h-11: ${literal}`,
      );
    }
  });
});
