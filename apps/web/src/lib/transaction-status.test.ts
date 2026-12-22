import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { Transaction } from "./store";
import { transactionDetailStatus } from "./transaction-status";

const transaction = (
  overrides: Partial<Transaction>,
): Pick<Transaction, "status" | "isOverdue"> => ({
  status: "unpaid",
  isOverdue: false,
  ...overrides,
});

describe("transaction status copy", () => {
  it("uses the detail-sheet labels for the pill", () => {
    assert.equal(
      transactionDetailStatus(transaction({ status: "paid" })).labelKey,
      "statusPaid",
    );
    assert.equal(
      transactionDetailStatus(transaction({ status: "partial" })).labelKey,
      "statusPartial",
    );
    assert.equal(
      transactionDetailStatus(transaction({ status: "unpaid" })).labelKey,
      "statusUnpaid",
    );
  });
});
