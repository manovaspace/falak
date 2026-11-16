import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import { messages } from "../lib/i18n";

const receiptsPage = [
  fs.readFileSync(path.resolve(__dirname, "./ReceiptsPage.tsx"), "utf-8"),
  fs.readFileSync(
    path.resolve(__dirname, "../lib/receipt-list-copy.ts"),
    "utf-8",
  ),
].join("\n");

describe("receipts count copy", () => {
  it("shows no receipt count under the title", () => {
    assert.ok(
      !receiptsPage.includes("receiptCountText"),
      "ReceiptsPage must not render a receipt total under the title",
    );
    assert.ok(
      !receiptsPage.includes("resultMeta"),
      "ReceiptsPage must not pass resultMeta to the entity browser",
    );
  });

  it("does not leak the server hint next to the count", () => {
    assert.ok(
      !receiptsPage.includes("در سرور"),
      "The Persian server hint must not appear on the receipts page",
    );
    assert.ok(
      !receiptsPage.toLowerCase().includes("on the server"),
      "The English server hint must not appear on the receipts page",
    );
  });

  it("leaves no message key that only holds the removed hint", () => {
    for (const value of Object.values(messages.fa)) {
      assert.notEqual(value, "در سرور");
    }
    for (const value of Object.values(messages.en)) {
      assert.notEqual(value, "on the server");
    }
  });
});
