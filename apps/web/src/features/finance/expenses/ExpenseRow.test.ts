import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

function read(relPath: string) {
  return fs.readFileSync(path.resolve(__dirname, relPath), "utf-8");
}

describe("Expenses Row migration to RowList and Row", () => {
  it("ExpenseDirectory renders expenses within RowList variant flush", () => {
    const source = read("./ExpenseDirectory.tsx");
    assert.ok(
      source.includes("RowList"),
      "ExpenseDirectory must import and use RowList",
    );
    assert.ok(
      source.includes('variant="flush"'),
      "ExpenseDirectory must render RowList with variant flush",
    );
  });

  it("ExpenseRow uses Row component from @manovaspace/ui without custom card borders", () => {
    const source = read("./ExpenseRow.tsx");
    assert.ok(
      source.includes("Row") && source.includes("@manovaspace/ui"),
      "ExpenseRow must import Row from @manovaspace/ui",
    );
    assert.ok(
      !source.includes("border-b border-border px-4 py-3"),
      "ExpenseRow must not use legacy desktop border-b border-border",
    );
    assert.ok(
      !source.includes("border-b border-border p-3.5"),
      "ExpenseRow must not use legacy mobile border-b border-border",
    );
  });

  it("ExpenseRow is one press target: onPress on Row, no chevron, leading, trailing or icon button", () => {
    const source = read("./ExpenseRow.tsx");
    assert.ok(
      source.includes("onPress={() => onOpen(expense)}"),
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
        `ExpenseRow must not contain ${removed}`,
      );
    }
  });

  it("ExpenseRow puts the title on its own clamped line", () => {
    const source = read("./ExpenseRow.tsx");
    assert.ok(
      source.includes("line-clamp-2") && source.includes("break-words"),
      "the title must clamp to two lines and break long words",
    );
  });

  it("ExpenseRow shows the status and the total, and the remaining amount only when partial", () => {
    const source = read("./ExpenseRow.tsx");
    assert.ok(
      source.includes("expenseDetailStatus(expense)") &&
        source.includes("EXPENSE_DETAIL_STATUS_CLASSES"),
      "ExpenseRow must reuse the detail status badge",
    );
    assert.ok(
      source.includes("expense.paid > 0 && expense.remaining > 0"),
      "ExpenseRow must show the remaining amount only when partly paid, overdue or not",
    );
    assert.ok(
      source.includes("expense.amount") && source.includes("expense.title"),
      "ExpenseRow must show the title and total",
    );
  });

  it("ExpenseDirectory no longer renders the column header for removed fields", () => {
    const directory = read("./ExpenseDirectory.tsx");
    assert.equal(directory.includes("ExpenseListHeader"), false);
  });

  it("ExpenseRow preserves denormalized historic category names", () => {
    const source = read("./ExpenseRow.tsx");
    assert.ok(
      source.includes("historicName"),
      "ExpenseRow must resolve historic category name",
    );
    assert.ok(
      source.includes("expense.categoryNameFA") &&
        source.includes("expense.categoryNameEN"),
      "ExpenseRow must fall back to expense.categoryNameFA and expense.categoryNameEN",
    );
  });
});
