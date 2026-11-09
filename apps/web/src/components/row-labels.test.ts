import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

const read = (relative: string) =>
  fs.readFileSync(path.resolve(__dirname, relative), "utf8");

describe("list rows name themselves from their visible text", () => {
  it("does not label item and location rows with a summary that differs from the row", () => {
    for (const file of [
      "./inventory/ItemList.tsx",
      "./inventory/LocationList.tsx",
    ]) {
      assert.equal(
        read(file).includes("aria-label={`"),
        false,
        `${file} must not set a label that differs from its visible text`,
      );
    }
  });

  it("does not label receipt rows with a summary that differs from the row", () => {
    const row = read("./receipts/ReceiptRow.tsx");
    assert.equal(row.includes("aria-label={label}"), false);
  });
});

describe("receipt list markup", () => {
  it("keeps the loading rows inside a table body", () => {
    const directory = read("./receipts/ReceiptDirectory.tsx");
    const table = directory.indexOf("<table");
    const body = directory.indexOf("<tbody>");
    const rows = directory.indexOf("<TableRowsSkeleton");
    assert.ok(
      table >= 0 && body > table && rows > body,
      "rows must sit in <table><tbody>",
    );
  });
});
