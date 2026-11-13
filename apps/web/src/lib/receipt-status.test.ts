import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { receiptDetailStatus, receiptRowStatus } from "./receipt-status";
import type { Receipt } from "./store";

const receipt = (
  overrides: Partial<Receipt>,
): Pick<Receipt, "status" | "isOverdue"> => ({
  status: "unpaid",
  isOverdue: false,
  ...overrides,
});

describe("receipt status copy", () => {
  it("puts overdue before the payment status with danger tone", () => {
    const overdueStatus = receiptRowStatus(
      receipt({ status: "partial", isOverdue: true }),
    );
    assert.equal(overdueStatus.labelKey, "receiptStatusOverdue");
    assert.equal(overdueStatus.tone, "danger");
  });

  it("maps each payment status to its row label and tone", () => {
    assert.deepEqual(receiptRowStatus(receipt({ status: "paid" })), {
      labelKey: "receiptStatusPaid",
      tone: "success",
    });
    assert.deepEqual(receiptRowStatus(receipt({ status: "partial" })), {
      labelKey: "receiptStatusPartial",
      tone: "warning",
    });
    assert.deepEqual(receiptRowStatus(receipt({ status: "unpaid" })), {
      labelKey: "receiptStatusUnpaid",
      tone: "muted",
    });
  });

  it("uses the detail-sheet labels for the pill", () => {
    assert.equal(
      receiptDetailStatus(receipt({ status: "paid" })).labelKey,
      "statusPaid",
    );
    assert.equal(
      receiptDetailStatus(receipt({ status: "partial" })).labelKey,
      "statusPartial",
    );
    assert.equal(
      receiptDetailStatus(receipt({ status: "unpaid" })).labelKey,
      "statusUnpaid",
    );
  });
});
