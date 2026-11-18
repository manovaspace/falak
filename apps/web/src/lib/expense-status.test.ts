import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { expenseDetailStatus, expenseRowStatus } from "./expense-status";
import type { Expense } from "./store";

const expense = (
  overrides: Partial<Expense>,
): Pick<Expense, "status" | "isOverdue"> => ({
  status: "unpaid",
  isOverdue: false,
  ...overrides,
});

describe("expense status copy", () => {
  it("puts overdue before the payment status with danger tone", () => {
    const overdueStatus = expenseRowStatus(
      expense({ status: "partial", isOverdue: true }),
    );
    assert.equal(overdueStatus.labelKey, "expenseStatusOverdue");
    assert.equal(overdueStatus.tone, "danger");
  });

  it("maps each payment status to its row label and tone", () => {
    assert.deepEqual(expenseRowStatus(expense({ status: "paid" })), {
      labelKey: "expenseStatusPaid",
      tone: "success",
    });
    assert.deepEqual(expenseRowStatus(expense({ status: "partial" })), {
      labelKey: "expenseStatusPartial",
      tone: "warning",
    });
    assert.deepEqual(expenseRowStatus(expense({ status: "unpaid" })), {
      labelKey: "expenseStatusUnpaid",
      tone: "muted",
    });
  });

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
