import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  formatIranPhoneDisplay,
  formatIranPhoneSpacing,
  toLatinNumerals,
  toPersianNumerals,
} from "./numerals";

describe("Phone formatting utilities", () => {
  it("formats Latin digits into 4-3-4 spacing", () => {
    assert.equal(formatIranPhoneSpacing("0912"), "0912");
    assert.equal(formatIranPhoneSpacing("09120"), "0912 0");
    assert.equal(formatIranPhoneSpacing("0912000"), "0912 000");
    assert.equal(formatIranPhoneSpacing("09120000001"), "0912 000 0001");
  });

  it("handles Persian numerals correctly", () => {
    assert.equal(formatIranPhoneSpacing("۰۹۱۲۰۰۰۰۰۰۱"), "0912 000 0001");
    assert.equal(formatIranPhoneDisplay("09120000001", true), "۰۹۱۲ ۰۰۰ ۰۰۰۱");
    assert.equal(formatIranPhoneDisplay("09120000001", false), "0912 000 0001");
  });

  it("limits to 11 digits and strips invalid characters", () => {
    assert.equal(formatIranPhoneSpacing("0912-000-0001"), "0912 000 0001");
    assert.equal(formatIranPhoneSpacing("0912 000 0001 999"), "0912 000 0001");
  });

  it("converts numerals bidirectionally", () => {
    assert.equal(toLatinNumerals("۰۹۱۲۳۴۵۶۷۸۹"), "09123456789");
    assert.equal(toPersianNumerals("09123456789"), "۰۹۱۲۳۴۵۶۷۸۹");
  });
});
