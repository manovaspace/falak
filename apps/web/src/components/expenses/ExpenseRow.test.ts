import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

function read(relPath: string) {
  return fs.readFileSync(path.resolve(__dirname, relPath), "utf-8");
}

describe("Expenses card layout", () => {
  it("ExpenseDirectory renders expenses in a card grid", () => {
    const source = read("./ExpenseDirectory.tsx");
    assert.ok(source.includes("grid"), "ExpenseDirectory must use a grid");
    assert.ok(
      !source.includes("RowList"),
      "ExpenseDirectory must not use RowList",
    );
  });

  it("ExpenseRow is a card with ring, date, price and quick-pay", () => {
    const source = read("./ExpenseRow.tsx");
    assert.ok(source.includes("rounded-2xl border bg-card"), "card surface");
    assert.ok(source.includes("ExpenseProgressRing"), "progress ring");
    assert.ok(source.includes("CalendarIcon"), "date with CalendarIcon");
    assert.ok(source.includes("expense.amount"), "price on the card");
    assert.ok(
      source.includes("size-11 shrink-0 rounded-xl"),
      "44px quick-pay touch target",
    );
    assert.ok(
      source.includes("event.stopPropagation()"),
      "quick-pay stops propagation",
    );
    assert.ok(
      source.includes("e.target !== e.currentTarget"),
      "card key handler ignores keys from the nested button",
    );
  });
});
