import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { messages } from "./i18n";

describe("i18n navigation keys", () => {
  it("provides correct Persian navigation labels", () => {
    assert.equal(messages.fa.home, "خانه");
    assert.equal(messages.fa.balance, "موجودی");
    assert.equal(messages.fa.operations, "عملیات");
    assert.equal(messages.fa.adjustNav, "اصلاح");
    assert.equal(messages.fa.history, "تاریخچه");
  });

  it("provides correct English navigation labels", () => {
    assert.equal(messages.en.home, "Home");
    assert.equal(messages.en.balance, "Balance");
    assert.equal(messages.en.operations, "Operations");
    assert.equal(messages.en.adjustNav, "Adjust");
    assert.equal(messages.en.history, "History");
  });
});
