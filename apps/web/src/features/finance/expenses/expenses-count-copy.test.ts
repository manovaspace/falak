import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import { messages } from "../../../lib/i18n";

const expensesPage = [
  fs.readFileSync(path.resolve(__dirname, "./ExpensesPage.tsx"), "utf-8"),
  fs.readFileSync(
    path.resolve(__dirname, "../../../lib/expense-list-copy.ts"),
    "utf-8",
  ),
].join("\n");

describe("expenses count copy", () => {
  it("shows no expense count under the title", () => {
    assert.ok(
      !expensesPage.includes("expenseCountText"),
      "ExpensesPage must not render a expense total under the title",
    );
    assert.ok(
      !expensesPage.includes("resultMeta"),
      "ExpensesPage must not pass resultMeta to the entity browser",
    );
  });

  it("does not leak the server hint next to the count", () => {
    assert.ok(
      !expensesPage.includes("در سرور"),
      "The Persian server hint must not appear on the expenses page",
    );
    assert.ok(
      !expensesPage.toLowerCase().includes("on the server"),
      "The English server hint must not appear on the expenses page",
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
