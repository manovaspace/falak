import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  formatTransactionDate,
  formatTransactionDueDate,
  progressPercent,
} from "./transaction-payments";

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

  it("clamps an overpaid transaction at 100", () => {
    assert.equal(progressPercent(12_000_000, 10_000_000), 100);
  });

  it("returns 0 when the amount is zero, never NaN", () => {
    assert.equal(progressPercent(0, 0), 0);
    assert.equal(progressPercent(500, 0), 0);
  });
});

describe("transaction date formatting", () => {
  const now2026 = new Date("2026-12-11T10:00:00.000Z");

  it("omits the current year by default in both en and fa", () => {
    assert.equal(
      formatTransactionDate("2026-10-01T10:00:00.000Z", "en", { now: now2026 }),
      "Oct 1",
    );
    const fa = formatTransactionDate("2026-10-01T10:00:00.000Z", "fa", {
      now: now2026,
    });
    assert.match(fa, /[۰-۹]/);
    assert.doesNotMatch(fa, /۱۴۰۵/);
  });

  it("keeps the year when the date is in another year", () => {
    assert.equal(
      formatTransactionDate("2025-10-01T10:00:00.000Z", "en", { now: now2026 }),
      "Oct 1, 2025",
    );
    const fa = formatTransactionDate("2025-10-01T10:00:00.000Z", "fa", {
      now: now2026,
    });
    assert.match(fa, /۱۴۰۴/);
  });

  it("allows callers to force including the current year", () => {
    assert.equal(
      formatTransactionDate("2026-10-01T10:00:00.000Z", "en", {
        omitCurrentYear: false,
        now: now2026,
      }),
      "Oct 1, 2026",
    );
    const fa = formatTransactionDate("2026-10-01T10:00:00.000Z", "fa", {
      omitCurrentYear: false,
      now: now2026,
    });
    assert.match(fa, /۱۴۰۵/);
  });

  it("keeps a calendar due date on the same day", () => {
    assert.equal(formatTransactionDueDate("2026-11-05", "en"), "Nov 5, 2026");
    assert.match(formatTransactionDueDate("2026-11-05", "fa"), /[۰-۹]/);
  });

  it("returns an empty string for a missing due date", () => {
    assert.equal(formatTransactionDueDate(undefined, "en"), "");
  });

  it("returns an em-dash for an invalid date", () => {
    assert.equal(formatTransactionDate("not-a-date", "en"), "—");
    assert.equal(formatTransactionDate("", "fa"), "—");
  });
});
