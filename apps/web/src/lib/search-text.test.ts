import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { normalizeSearchText } from "./search-text";

describe("normalizeSearchText", () => {
  it("folds Arabic yeh and kaf to their Persian forms", () => {
    assert.equal(normalizeSearchText("علي"), normalizeSearchText("علی"));
    assert.equal(normalizeSearchText("كيك"), "کیک");
  });

  it("drops ZWNJ, tatweel and harakat, then collapses whitespace", () => {
    assert.equal(normalizeSearchText("می\u200Cوه"), "میوه");
    assert.equal(normalizeSearchText("م\u0640ح\u064Eمد"), "محمد");
    assert.equal(normalizeSearchText("  آب   پرتقال  "), "اب پرتقال");
  });

  it("folds Persian and Arabic digits to ASCII", () => {
    assert.equal(normalizeSearchText("۱۲۳"), "123");
    assert.equal(normalizeSearchText("١٢٣"), "123");
  });

  it("lowercases Latin and removes diacritics", () => {
    assert.equal(normalizeSearchText(" Café "), "cafe");
  });
});
