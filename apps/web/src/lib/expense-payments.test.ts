import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  formatExpenseDate,
  formatExpenseDueDate,
  progressPercent,
} from "./expense-payments";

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

  it("clamps an overpaid expense at 100", () => {
    assert.equal(progressPercent(12_000_000, 10_000_000), 100);
  });

  it("returns 0 when the amount is zero, never NaN", () => {
    assert.equal(progressPercent(0, 0), 0);
    assert.equal(progressPercent(500, 0), 0);
  });
});

describe("expense date formatting", () => {
  it("formats a timestamp with the locale calendar and numerals", () => {
    assert.equal(
      formatExpenseDate("2026-10-01T10:00:00.000Z", "en"),
      "Oct 1, 2026",
    );
    assert.match(formatExpenseDate("2026-10-01T10:00:00.000Z", "fa"), /[۰-۹]/);
  });

  it("keeps a calendar due date on the same day", () => {
    assert.equal(formatExpenseDueDate("2026-11-05", "en"), "Nov 5, 2026");
    assert.match(formatExpenseDueDate("2026-11-05", "fa"), /[۰-۹]/);
  });

  it("returns an empty string for a missing due date", () => {
    assert.equal(formatExpenseDueDate(undefined, "en"), "");
  });

  it("returns an em-dash for an invalid date", () => {
    assert.equal(formatExpenseDate("not-a-date", "en"), "—");
    assert.equal(formatExpenseDate("", "fa"), "—");
  });
});
