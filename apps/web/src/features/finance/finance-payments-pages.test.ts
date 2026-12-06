import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

function read(relPath: string) {
  return fs.readFileSync(path.resolve(__dirname, relPath), "utf-8");
}

describe("finance payments page and sheets", () => {
  const page = read("./FinancePaymentsPage.tsx");
  // The detail sheet is split into the sheet, its sections and its hook.
  // Checks read the whole set.
  const detail = [
    "./FinancePaymentDetailSheet.tsx",
    "./FinancePaymentDetailSections.tsx",
    "./use-finance-payment-detail-sheet.ts",
  ]
    .map((file) => read(file))
    .join("\n");
  // The record sheet is split into the sheet, its fields and spread, and its hook.
  // Checks read the whole set.
  const record = [
    "./RecordFinancePaymentSheet.tsx",
    "./RecordFinancePaymentFields.tsx",
    "./RecordFinancePaymentSpread.tsx",
    "./use-record-finance-payment-sheet.ts",
  ]
    .map((file) => read(file))
    .join("\n");

  it("gates standalone payment creation on finance.payments.record and passes one addAction to AppListPage", () => {
    assert.ok(page.includes("<AppListPage"), "must use AppListPage");
    assert.ok(
      page.includes("canRecord = canRecordPayments(permissions)"),
      "must gate addAction on canRecordPayments",
    );
    assert.equal(
      page.includes("FloatingActionButton"),
      false,
      "must not render a standalone FloatingActionButton",
    );
  });

  it("shows the existing unavailable text and no category for a restricted allocation row", () => {
    assert.ok(
      detail.includes("alloc.restricted") &&
        detail.includes('? t("accountBindingUnavailable")'),
      "restricted rows must show accountBindingUnavailable instead of the entry title",
    );
    assert.ok(
      detail.includes("{!alloc.restricted && ("),
      "restricted rows must not render the category line",
    );
  });

  it("gates prepayment allocation on finance.payments.record and void on finance.payments.void via VoidPaymentSheet", () => {
    assert.ok(detail.includes("canAllocatePrepayment(permissions, payment)"));
    assert.ok(detail.includes("canVoidPayment(permissions, payment)"));
    assert.ok(detail.includes("<VoidPaymentSheet"));
  });

  it("uses closed M1 methods, active MoneyAccount requirement, and POST /payments/spread integration", () => {
    assert.ok(record.includes("CLOSED_PAYMENT_METHODS"));
    assert.ok(record.includes("useSpreadFinancePayment"));
    assert.ok(record.includes("useRecordFinancePayment"));
    assert.ok(record.includes("idempotencyKey"));
  });
});
