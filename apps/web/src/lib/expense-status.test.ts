import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { expenseDetailStatus } from "./expense-status";
import type { Expense } from "./store";

const expense = (
  overrides: Partial<Expense>,
): Pick<Expense, "status" | "isOverdue"> => ({
  status: "unpaid",
  isOverdue: false,
  ...overrides,
});

describe("expense status copy", () => {
  it("uses the detail-sheet labels for the pill", () => {
    assert.equal(
      expenseDetailStatus(expense({ status: "paid" })).labelKey,
      "statusPaid",
    );
    assert.equal(
      expenseDetailStatus(expense({ status: "partial" })).labelKey,
      "statusPartial",
    );
    assert.equal(
      expenseDetailStatus(expense({ status: "unpaid" })).labelKey,
      "statusUnpaid",
    );
  });
});
