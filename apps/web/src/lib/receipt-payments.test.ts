import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  formatReceiptDate,
  formatReceiptDueDate,
  matchesStatus,
  progressPercent,
} from "./receipt-payments";
import type { Receipt } from "./store";

function makeReceipt(overrides: Partial<Receipt> = {}): Receipt {
  return {
    id: "r1",
    categoryId: "c1",
    amount: 10_000_000,
    paid: 0,
    remaining: 10_000_000,
    status: "unpaid",
    isOverdue: false,
    payments: [],
    purchaseAt: "2026-10-01T10:00:00.000Z",
    uploaderSubject: "subject-1",
    uploaderName: "Sara",
    createdAt: "2026-10-01T10:00:00.000Z",
    ...overrides,
  };
}

describe("progressPercent", () => {
  it("returns the paid share of the amount", () => {
    assert.equal(progressPercent(2_000_000, 10_000_000), 20);
  });

  it("returns 0 when nothing is paid", () => {
    assert.equal(progressPercent(0, 10_000_000), 0);
  });

  it("rounds to the nearest whole percent", () => {
    assert.equal(progressPercent(1, 3), 33);
    assert.equal(progressPercent(2, 3), 67);
  });

  it("clamps an overpaid receipt at 100", () => {
    assert.equal(progressPercent(12_000_000, 10_000_000), 100);
  });

  it("returns 0 when the amount is zero, never NaN", () => {
    assert.equal(progressPercent(0, 0), 0);
    assert.equal(progressPercent(500, 0), 0);
  });
});

describe("matchesStatus", () => {
  it("buckets an unpaid receipt", () => {
    const receipt = makeReceipt();
    assert.equal(matchesStatus(receipt, "unpaid"), true);
    assert.equal(matchesStatus(receipt, "partial"), false);
    assert.equal(matchesStatus(receipt, "paid"), false);
    assert.equal(matchesStatus(receipt, "overdue"), false);
  });

  it("buckets a partial receipt", () => {
    const receipt = makeReceipt({
      paid: 4_000_000,
      remaining: 6_000_000,
      status: "partial",
    });
    assert.equal(matchesStatus(receipt, "partial"), true);
    assert.equal(matchesStatus(receipt, "unpaid"), false);
    assert.equal(matchesStatus(receipt, "paid"), false);
  });

  it("buckets a paid receipt", () => {
    const receipt = makeReceipt({
      paid: 10_000_000,
      remaining: 0,
      status: "paid",
    });
    assert.equal(matchesStatus(receipt, "paid"), true);
    assert.equal(matchesStatus(receipt, "partial"), false);
  });

  it("treats an overdue partial receipt as overdue, not partial", () => {
    const receipt = makeReceipt({
      paid: 4_000_000,
      remaining: 6_000_000,
      status: "partial",
      isOverdue: true,
      dueOn: "2026-10-01",
    });
    assert.equal(matchesStatus(receipt, "overdue"), true);
    assert.equal(matchesStatus(receipt, "partial"), false);
  });

  it("matches every receipt under all", () => {
    assert.equal(matchesStatus(makeReceipt(), "all"), true);
    assert.equal(
      matchesStatus(
        makeReceipt({ status: "paid", paid: 10_000_000, remaining: 0 }),
        "all",
      ),
      true,
    );
  });
});

describe("receipt date formatting", () => {
  it("formats a timestamp with the locale calendar and numerals", () => {
    assert.equal(
      formatReceiptDate("2026-10-01T10:00:00.000Z", "en"),
      "Oct 1, 2026",
    );
    assert.match(formatReceiptDate("2026-10-01T10:00:00.000Z", "fa"), /[۰-۹]/);
  });

  it("keeps a calendar due date on the same day", () => {
    assert.equal(formatReceiptDueDate("2026-11-05", "en"), "Nov 5, 2026");
    assert.match(formatReceiptDueDate("2026-11-05", "fa"), /[۰-۹]/);
  });

  it("returns an empty string for a missing due date", () => {
    assert.equal(formatReceiptDueDate(undefined, "en"), "");
  });
});
