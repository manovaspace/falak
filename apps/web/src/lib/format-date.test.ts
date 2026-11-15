import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { formatDateTime } from "./format-date";

// 21:00 UTC is 00:30 on the next calendar day in Tehran (UTC+3:30).
const instant = "2026-11-13T21:00:00Z";

describe("formatDateTime", () => {
  it("prints the Tehran day in English, not the UTC day", () => {
    const out = formatDateTime(instant, "en");
    assert.match(out, /Nov 14,/);
    assert.doesNotMatch(out, /Nov 13/);
    assert.match(out, /12:30\s?AM/);
  });

  it("prints the Tehran day in Persian with Persian digits only", () => {
    const out = formatDateTime(instant, "fa");
    assert.match(out, /۲۳ آبان/);
    assert.match(out, /۰۰:۳۰/);
    assert.match(out, /[۰-۹]/);
    assert.doesNotMatch(out, /[0-9]/);
  });

  it("prints only the date when time is false", () => {
    assert.equal(formatDateTime(instant, "en", { time: false }), "Nov 14");
  });

  it("prints only the time when date is false", () => {
    assert.match(
      formatDateTime(instant, "en", { date: false }),
      /^12:30\s?AM$/,
    );
  });

  it("prints the locale's short date and time when short is true", () => {
    assert.match(
      formatDateTime(instant, "en", { short: true }),
      /^11\/14\/26,\s12:30\s?AM$/,
    );
    assert.doesNotMatch(
      formatDateTime(instant, "fa", { short: true }),
      /[0-9]/,
    );
  });

  it("accepts a Date instance", () => {
    assert.equal(
      formatDateTime(new Date(instant), "en", { time: false }),
      "Nov 14",
    );
  });
});
