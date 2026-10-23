import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { messages } from "./i18n";

declare const expect: (actual: unknown) => { toBeDefined: () => void };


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

describe("Catalog translations", () => {
  it("provides complete action and safety translation keys in Persian and English", () => {
    const requiredKeys = [
      "edit",
      "delete",
      "deactivate",
      "activate",
      "status",
      "inactive",
      "allStatuses",
      "activeOnly",
      "inactiveOnly",
      "deactivateConfirmTitle",
      "deactivateConfirmBody",
      "deleteConfirmTitle",
      "deleteConfirmBody",
      "cannotDeleteTitle",
      "cannotDeleteItemWithTransactions",
      "cannotDeleteCategoryWithItems",
      "cannotDeleteLocationWithStock",
      "cannotDeleteReasonWithMovements",
      "itemsInCategory",
      "storedItems",
      "totalUnits",
      "skuCount",
      "storageCondition",
    ] as const;

    for (const key of requiredKeys) {
      expect(messages.fa[key]).toBeDefined();
      expect(messages.en[key]).toBeDefined();
    }
  });
});

