import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import {
  defaultPaymentMethodForAccount,
  readRecentPaymentAccountIds,
  recordRecentPaymentAccountId,
  sortAccountsForPayment,
} from "./payment-account-defaults";

describe("defaultPaymentMethodForAccount", () => {
  it("maps account kinds to natural default payment methods", () => {
    assert.equal(defaultPaymentMethodForAccount("cash_box"), "cash");
    assert.equal(defaultPaymentMethodForAccount("petty_cash"), "cash");
    assert.equal(defaultPaymentMethodForAccount("bank_card"), "card_to_card");
    assert.equal(defaultPaymentMethodForAccount("personal"), "card_to_card");
    assert.equal(
      defaultPaymentMethodForAccount("bank_account"),
      "bank_transfer",
    );
    assert.equal(
      defaultPaymentMethodForAccount("bank_account", "6037-9911-2222-3333"),
      "card_to_card",
    );
    assert.equal(defaultPaymentMethodForAccount("pos_terminal"), "other");
    assert.equal(defaultPaymentMethodForAccount("marketplace"), "other");
    assert.equal(defaultPaymentMethodForAccount(undefined), "cash");
  });
});

describe("sortAccountsForPayment", () => {
  it("puts preferred account first, then recent accounts, then kind order", () => {
    const accounts = [
      { id: "mp", kind: "marketplace" as const, label: "اسنپ‌فود" },
      { id: "bank", kind: "bank_account" as const, label: "بانک ملت" },
      { id: "card", kind: "bank_card" as const, label: "کارت ملی" },
      { id: "petty", kind: "petty_cash" as const, label: "تنخواه علی" },
      { id: "cash", kind: "cash_box" as const, label: "صندوق اصلی" },
    ];
    const sorted = sortAccountsForPayment(accounts, {
      preferredAccountId: "bank",
      recentIds: ["mp", "card"],
    });
    assert.deepEqual(
      sorted.map((a) => a.id),
      ["bank", "mp", "card", "petty", "cash"],
    );
  });
});

describe("recent payment accounts storage", () => {
  afterEach(() => {
    globalThis.localStorage?.removeItem(
      "falak:finance:recent-payment-accounts",
    );
  });

  it("keeps most recently used account ids deduplicated and capped at 5", () => {
    if (typeof globalThis.localStorage === "undefined") return;
    for (const id of ["a", "b", "c", "d", "e", "f", "b"]) {
      recordRecentPaymentAccountId(id);
    }
    assert.deepEqual(readRecentPaymentAccountIds(), ["b", "f", "e", "d", "c"]);
  });
});
