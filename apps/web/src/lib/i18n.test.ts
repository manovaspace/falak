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

describe("Access denial copy", () => {
  it("states the denial calmly in both locales", () => {
    assert.equal(messages.fa.accessTitle, "دسترسی");
    assert.equal(messages.fa.noAccess, "به این بخش دسترسی ندارید");
    assert.equal(
      messages.fa.noAccessHint,
      "برای دسترسی، با مدیر سیستم تماس بگیرید.",
    );
    assert.equal(messages.en.accessTitle, "Access");
    assert.equal(
      messages.en.noAccess,
      "You do not have access to this section",
    );
    assert.equal(messages.en.noAccessHint, "Ask an administrator for access.");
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
