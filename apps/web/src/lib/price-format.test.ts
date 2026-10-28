import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  formatPrice,
  groupPriceDigits,
  priceDigits,
  priceDigitsBefore,
  priceIndexAfterDigits,
} from "./price-format";

describe("price formatting", () => {
  it("groups Latin digits by three in en", () => {
    assert.equal(formatPrice("1250000", "en"), "1,250,000");
    assert.equal(formatPrice("123", "en"), "123");
    assert.equal(formatPrice("1000", "en"), "1,000");
    assert.equal(formatPrice("", "en"), "");
  });

  it("groups with Persian digits and separator in fa", () => {
    assert.equal(formatPrice("1250000", "fa"), "۱٬۲۵۰٬۰۰۰");
    assert.equal(formatPrice("12", "fa"), "۱۲");
  });

  it("re-formats already grouped or Persian input without changing digits", () => {
    assert.equal(formatPrice("۱٬۲۵۰٬۰۰۰", "en"), "1,250,000");
    assert.equal(formatPrice("1,250,000", "fa"), "۱٬۲۵۰٬۰۰۰");
  });

  it("keeps arbitrarily long digit strings exact", () => {
    assert.equal(
      formatPrice("90071992547409931", "en"),
      "90,071,992,547,409,931",
    );
  });

  it("extracts only digits", () => {
    assert.equal(priceDigits("۱٬۲۵۰٬۰۰۰ abc"), "1250000");
  });

  it("groups a raw digit string from the right", () => {
    assert.equal(groupPriceDigits("1234567", "."), "1.234.567");
  });

  it("maps caret between digit count and display index", () => {
    const display = "1,250,000";
    assert.equal(priceIndexAfterDigits(display, 0), 0);
    assert.equal(priceIndexAfterDigits(display, 1), 1);
    assert.equal(priceIndexAfterDigits(display, 4), 5);
    assert.equal(priceIndexAfterDigits(display, 7), 9);
    assert.equal(priceIndexAfterDigits(display, 99), display.length);
    assert.equal(priceDigitsBefore(display, 5), 4);
    assert.equal(priceDigitsBefore(display, 0), 0);
  });
});
