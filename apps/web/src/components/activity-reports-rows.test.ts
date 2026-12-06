import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

function read(relPath: string): string {
  const fullPath = path.resolve(__dirname, relPath);
  return fs.readFileSync(fullPath, "utf8");
}

describe("activity and reports row migration", () => {
  it("uses Row and RowList in ActivityPage", () => {
    const page = read("../features/inventory/ActivityPage.tsx");
    assert.ok(
      page.includes("<RowList"),
      "ActivityPage must render mobile items in RowList",
    );
    const row = read("../features/inventory/activity/ActivityRow.tsx");
    assert.ok(row.includes("<Row"), "ActivityCard must render a Row");
  });

  it("uses Row and RowList in TransactionPage", () => {
    const page = read("../features/inventory/TransactionPage.tsx");
    assert.ok(
      page.includes("<RowList"),
      "TransactionPage must render transaction lines in RowList",
    );
    assert.ok(
      page.includes("<Row"),
      "TransactionPage must render each line in a Row",
    );
  });

  it("uses Row and RowList in ExpensePaymentsTimeline", () => {
    const timeline = read(
      "../features/finance/expenses/ExpensePaymentsTimeline.tsx",
    );
    assert.ok(
      timeline.includes("<RowList"),
      "ExpensePaymentsTimeline must render payments in RowList",
    );
    assert.ok(
      timeline.includes("<Row"),
      "ExpensePaymentsTimeline must render each payment in a Row",
    );
    assert.ok(
      !timeline.includes(
        'className="m-0 list-none divide-y divide-border rounded-xl border border-border p-0"',
      ),
      "ExpensePaymentsTimeline must not use legacy divide-y ol",
    );
  });
});
