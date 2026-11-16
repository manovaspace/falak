import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

function read(relPath: string) {
  return fs.readFileSync(path.resolve(__dirname, relPath), "utf-8");
}

describe("Receipts Row migration to RowList and Row", () => {
  it("ReceiptDirectory renders receipts within RowList variant flush", () => {
    const source = read("./ReceiptDirectory.tsx");
    assert.ok(
      source.includes("RowList"),
      "ReceiptDirectory must import and use RowList",
    );
    assert.ok(
      source.includes('variant="flush"'),
      "ReceiptDirectory must render RowList with variant flush",
    );
  });

  it("ReceiptRow uses Row component from @manovaspace/ui without custom card borders", () => {
    const source = read("./ReceiptRow.tsx");
    assert.ok(
      source.includes("Row") && source.includes("@manovaspace/ui"),
      "ReceiptRow must import Row from @manovaspace/ui",
    );
    assert.ok(
      !source.includes("border-b border-border px-4 py-3"),
      "ReceiptRow must not use legacy desktop border-b border-border",
    );
    assert.ok(
      !source.includes("border-b border-border p-3.5"),
      "ReceiptRow must not use legacy mobile border-b border-border",
    );
  });

  it("ReceiptRow is one press target: onPress on Row, no chevron, leading, trailing or icon button", () => {
    const source = read("./ReceiptRow.tsx");
    assert.ok(
      source.includes("onPress={() => onOpen(receipt)}"),
      "the whole card must be the Row press target",
    );
    for (const removed of [
      "chevron",
      "leading=",
      "trailing=",
      "IconButton",
      "onQuickPayment",
      "canRecord",
      "quickPaymentLabel",
      "stopPropagation",
    ]) {
      assert.equal(
        source.includes(removed),
        false,
        `ReceiptRow must not contain ${removed}`,
      );
    }
  });

  it("ReceiptRow puts the title on its own clamped line", () => {
    const source = read("./ReceiptRow.tsx");
    assert.ok(
      source.includes("line-clamp-2") && source.includes("break-words"),
      "the title must clamp to two lines and break long words",
    );
  });

  it("ReceiptRow shows the status and the total, and the remaining amount only when partial", () => {
    const source = read("./ReceiptRow.tsx");
    assert.ok(
      source.includes("receiptDetailStatus(receipt)") &&
        source.includes("RECEIPT_DETAIL_STATUS_CLASSES"),
      "ReceiptRow must reuse the detail status badge",
    );
    assert.ok(
      source.includes("receipt.paid > 0 && receipt.remaining > 0"),
      "ReceiptRow must show the remaining amount only when partly paid, overdue or not",
    );
    assert.ok(
      source.includes("receipt.amount") && source.includes("receipt.title"),
      "ReceiptRow must show the title and total",
    );
  });

  it("ReceiptDirectory no longer renders the column header for removed fields", () => {
    const directory = read("./ReceiptDirectory.tsx");
    assert.equal(directory.includes("ReceiptListHeader"), false);
  });

  it("ReceiptRow preserves denormalized historic category names", () => {
    const source = read("./ReceiptRow.tsx");
    assert.ok(
      source.includes("historicName"),
      "ReceiptRow must resolve historic category name",
    );
    assert.ok(
      source.includes("receipt.categoryNameFA") &&
        source.includes("receipt.categoryNameEN"),
      "ReceiptRow must fall back to receipt.categoryNameFA and receipt.categoryNameEN",
    );
  });
});
