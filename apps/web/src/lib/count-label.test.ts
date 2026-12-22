import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { type CountKind, countLabel } from "./count-label";
import { type Locale, type MessageKey, messages } from "./i18n";

function translatorFor(locale: Locale) {
  return (key: MessageKey) => messages[locale][key];
}

const COUNTS = [0, 1, 2, 197];

describe("countLabel", () => {
  it("uses the Persian singular noun for every count", () => {
    const t = translatorFor("fa");
    const expected: Record<CountKind, string> = {
      item: "کالا",
      location: "مکان",
      category: "دسته‌بندی",
      reason: "دلیل",
      transaction: "تراکنش",
      operation: "گردش",
      row: "ردیف",
      icon: "آیکون",
      member: "عضو",
    };

    for (const kind of Object.keys(expected) as CountKind[]) {
      for (const count of COUNTS) {
        assert.equal(countLabel(kind, count, t), expected[kind]);
      }
    }
  });

  it("uses the English singular only for one", () => {
    const t = translatorFor("en");
    const one: Record<CountKind, string> = {
      item: "item",
      location: "location",
      category: "category",
      reason: "reason",
      transaction: "transaction",
      operation: "operation",
      row: "row",
      icon: "icon",
      member: "member",
    };
    const many: Record<CountKind, string> = {
      item: "items",
      location: "locations",
      category: "categories",
      reason: "reasons",
      transaction: "transactions",
      operation: "operations",
      row: "rows",
      icon: "icons",
      member: "members",
    };

    for (const kind of Object.keys(one) as CountKind[]) {
      assert.equal(countLabel(kind, 0, t), many[kind]);
      assert.equal(countLabel(kind, 1, t), one[kind]);
      assert.equal(countLabel(kind, 2, t), many[kind]);
      assert.equal(countLabel(kind, 197, t), many[kind]);
    }
  });
});
