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

  it("ReceiptRow keeps the document tile and the 44px quick-pay target", () => {
    const source = read("./ReceiptRow.tsx");
    assert.ok(
      source.includes('Icon name="receipt"'),
      "ReceiptRow must use document-icon tile in leading slot",
    );
    assert.ok(
      source.includes("size-11 shrink-0 rounded-xl"),
      "ReceiptRow must preserve 44px quick-pay touch target",
    );
    assert.ok(
      source.includes("trailing={") && source.includes("<IconButton"),
      "ReceiptRow quick-pay must sit in the Row trailing slot, outside the action",
    );
    assert.equal(
      source.includes("stopPropagation"),
      false,
      "ReceiptRow quick-pay is a sibling of the row action and needs no stopPropagation",
    );
  });

  it("ReceiptRow shows only title, total and paid", () => {
    const source = read("./ReceiptRow.tsx");
    for (const removed of [
      "CalendarIcon",
      "formatReceiptDate",
      "ReceiptPaymentProgress",
      "RECEIPT_ROW_STATUS_CLASSES",
      "Badge",
      "progressPercent",
      "displayName",
      "receipt.notes",
      "uploader",
    ]) {
      assert.equal(
        source.includes(removed),
        false,
        `ReceiptRow must not render ${removed}`,
      );
    }
    assert.ok(
      source.includes("receiptPaid") && source.includes("receipt.paid"),
      "ReceiptRow must show the paid amount",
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
