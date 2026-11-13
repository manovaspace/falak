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
});
