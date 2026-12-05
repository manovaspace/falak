import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { currentJalaliPeriodKey } from "./jalali-period";

describe("currentJalaliPeriodKey", () => {
  it("returns 1405-01 on 1 Farvardin 1405 (2026-03-21)", () => {
    assert.equal(
      currentJalaliPeriodKey(new Date("2026-03-21T12:00:00Z")),
      "1405-01",
    );
  });

  it("returns 1404-12 on 29 Esfand 1404 (2026-03-20)", () => {
    assert.equal(
      currentJalaliPeriodKey(new Date("2026-03-20T12:00:00Z")),
      "1404-12",
    );
  });

  it("uses the Tehran civil date, not the UTC date", () => {
    // 21:00 UTC is 00:30 on 2026-03-21 in Tehran (UTC+03:30), so Farvardin 1405.
    assert.equal(
      currentJalaliPeriodKey(new Date("2026-03-20T21:00:00Z")),
      "1405-01",
    );
  });

  it("returns 1405-09 on 2026-12-05", () => {
    assert.equal(
      currentJalaliPeriodKey(new Date("2026-12-05T12:00:00Z")),
      "1405-09",
    );
  });
});
