import assert from "node:assert/strict";
import { describe, it } from "node:test";
import finance from "./manifest";

describe("finance manifest", () => {
  it("lists accounts (finance.accounts.read) and providers (finance.entries.read) after transactions, unpinned", () => {
    const keys = finance.sections.map((section) => section.key);
    const transactionsAt = keys.indexOf("transactions");
    assert.equal(keys[transactionsAt + 1], "accounts");
    assert.equal(keys[transactionsAt + 2], "providers");

    const accounts = finance.sections.find((s) => s.key === "accounts");
    const providers = finance.sections.find((s) => s.key === "providers");
    assert.deepEqual(
      {
        path: accounts?.path,
        labelKey: accounts?.labelKey,
        permission: accounts?.permission,
        icon: accounts?.icon,
        pinned: accounts?.pinned,
      },
      {
        path: "/finance/accounts",
        labelKey: "financeAccounts",
        permission: "finance.accounts.read",
        icon: "wallet",
        pinned: undefined,
      },
    );
    assert.deepEqual(
      {
        path: providers?.path,
        labelKey: providers?.labelKey,
        permission: providers?.permission,
        icon: providers?.icon,
        pinned: providers?.pinned,
      },
      {
        path: "/finance/providers",
        labelKey: "providers",
        permission: "finance.entries.read",
        icon: "truck",
        pinned: undefined,
      },
    );
  });

  it("exposes cheques and guarantees with distinct icons and hides books/calendar sub-routes", () => {
    const cheques = finance.sections.find((s) => s.key === "cheques");
    const books = finance.sections.find((s) => s.key === "chequeBooks");
    const calendar = finance.sections.find((s) => s.key === "chequeCalendar");
    const guarantees = finance.sections.find((s) => s.key === "guarantees");

    assert.equal(cheques?.hidden, undefined);
    assert.equal(cheques?.icon, "receipt");
    assert.equal(cheques?.permission, "finance.cheques.read");

    assert.equal(guarantees?.hidden, undefined);
    assert.equal(guarantees?.icon, "lock");
    assert.equal(guarantees?.permission, "finance.guarantees.manage");
    assert.notEqual(cheques?.icon, guarantees?.icon);

    assert.equal(books?.hidden, true);
    assert.equal(books?.path, "/finance/cheques/books");
    assert.equal(books?.permission, "finance.cheques.read");

    assert.equal(calendar?.hidden, true);
    assert.equal(calendar?.path, "/finance/cheques/calendar");
    assert.equal(calendar?.permission, "finance.cheques.read");
  });
});
