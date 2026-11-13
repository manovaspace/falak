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
    const page = read("ActivityPage.tsx");
    assert.ok(
      page.includes("<RowList"),
      "ActivityPage must render mobile items in RowList",
    );
    assert.ok(page.includes("<Row"), "ActivityCard must render a Row");
  });

  it("uses Row and RowList in TransactionPage", () => {
    const page = read("TransactionPage.tsx");
    assert.ok(
      page.includes("<RowList"),
      "TransactionPage must render transaction lines in RowList",
    );
    assert.ok(
      page.includes("<Row"),
      "TransactionPage must render each line in a Row",
    );
  });

  it("uses Row and RowList in ReceiptPaymentsTimeline", () => {
    const timeline = read("ReceiptPaymentsTimeline.tsx");
    assert.ok(
      timeline.includes("<RowList"),
      "ReceiptPaymentsTimeline must render payments in RowList",
    );
    assert.ok(
      timeline.includes("<Row"),
      "ReceiptPaymentsTimeline must render each payment in a Row",
    );
    assert.ok(
      !timeline.includes(
        'className="m-0 list-none divide-y divide-border rounded-xl border border-border p-0"',
      ),
      "ReceiptPaymentsTimeline must not use legacy divide-y ol",
    );
  });
});
