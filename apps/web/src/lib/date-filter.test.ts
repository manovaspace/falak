import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  type DateRange,
  getTodayDateString,
  isTransactionInDateRange,
  updateDateRangeFrom,
  updateDateRangeTo,
} from "./date-filter";

describe("date-filter logic", () => {
  describe("getTodayDateString", () => {
    it("formats dates as YYYY-MM-DD", () => {
      const fixed = new Date(2026, 9, 23, 14, 0, 0); // Oct 23, 2026
      assert.equal(getTodayDateString(fixed), "2026-10-23");
    });
  });

  describe("updateDateRangeFrom", () => {
    it("automatically sets 'to' to 'from' value if 'to' does not have a value", () => {
      const current: DateRange = { from: "2026-10-20" };
      const updated = updateDateRangeFrom(current, "2026-10-22");
      assert.deepEqual(updated, { from: "2026-10-22", to: "2026-10-22" });
    });

    it("automatically sets 'to' to 'from' value if current 'to' is empty string", () => {
      const current: DateRange = { from: "2026-10-20", to: "" };
      const updated = updateDateRangeFrom(current, "2026-10-22");
      assert.deepEqual(updated, { from: "2026-10-22", to: "2026-10-22" });
    });

    it("updates 'to' if the user changes 'from' to a date that is after current 'to'", () => {
      const current: DateRange = { from: "2026-10-15", to: "2026-10-18" };
      const updated = updateDateRangeFrom(current, "2026-10-20");
      assert.deepEqual(updated, { from: "2026-10-20", to: "2026-10-20" });
    });

    it("does not touch 'to' if 'from' is changed to something in past or before 'to'", () => {
      const current: DateRange = { from: "2026-10-15", to: "2026-10-25" };
      const updated = updateDateRangeFrom(current, "2026-10-10");
      assert.deepEqual(updated, { from: "2026-10-10", to: "2026-10-25" });
    });

    it("does not touch 'to' if 'from' is changed to equal 'to'", () => {
      const current: DateRange = { from: "2026-10-15", to: "2026-10-25" };
      const updated = updateDateRangeFrom(current, "2026-10-25");
      assert.deepEqual(updated, { from: "2026-10-25", to: "2026-10-25" });
    });
  });

  describe("updateDateRangeTo", () => {
    it("allows 'to' to be optional/undefined", () => {
      const current: DateRange = { from: "2026-10-15", to: "2026-10-20" };
      const updated = updateDateRangeTo(current, undefined);
      assert.deepEqual(updated, { from: "2026-10-15", to: undefined });
    });

    it("sets 'to' when valid date is provided", () => {
      const current: DateRange = { from: "2026-10-15" };
      const updated = updateDateRangeTo(current, "2026-10-20");
      assert.deepEqual(updated, { from: "2026-10-15", to: "2026-10-20" });
    });

    it("clamps 'to' to 'from' if a date before 'from' is given", () => {
      const current: DateRange = { from: "2026-10-15", to: "2026-10-20" };
      const updated = updateDateRangeTo(current, "2026-10-10");
      assert.deepEqual(updated, { from: "2026-10-15", to: "2026-10-15" });
    });
  });

  describe("isTransactionInDateRange", () => {
    it("matches single-day transactions when 'to' is undefined", () => {
      const range: DateRange = { from: "2026-10-20" };

      // Morning of 2026-10-20
      assert.equal(
        isTransactionInDateRange("2026-10-20T08:00:00.000Z", range),
        true,
      );
      // Evening of 2026-10-20
      assert.equal(
        isTransactionInDateRange("2026-10-20T23:59:59.000Z", range),
        true,
      );
      // Previous day
      assert.equal(
        isTransactionInDateRange("2026-10-19T23:59:59.000Z", range),
        false,
      );
      // Next day
      assert.equal(
        isTransactionInDateRange("2026-10-21T00:00:00.000Z", range),
        false,
      );
    });

    it("matches multi-day transactions between 'from' and 'to'", () => {
      const range: DateRange = { from: "2026-10-20", to: "2026-10-22" };

      assert.equal(
        isTransactionInDateRange("2026-10-20T00:00:00.000Z", range),
        true,
      );
      assert.equal(
        isTransactionInDateRange("2026-10-21T12:30:00.000Z", range),
        true,
      );
      assert.equal(
        isTransactionInDateRange("2026-10-22T23:59:59.000Z", range),
        true,
      );
      assert.equal(
        isTransactionInDateRange("2026-10-23T00:00:00.000Z", range),
        false,
      );
      assert.equal(
        isTransactionInDateRange("2026-10-19T23:59:59.000Z", range),
        false,
      );
    });
  });
});
