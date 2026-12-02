import assert from "node:assert/strict";
import { describe, it } from "node:test";
import finance from "./manifest";

describe("finance manifest", () => {
  it("lists accounts (finance.accounts.read) and providers (finance.entries.read) after expenses, unpinned", () => {
    const keys = finance.sections.map((section) => section.key);
    const expensesAt = keys.indexOf("expenses");
    assert.equal(keys[expensesAt + 1], "accounts");
    assert.equal(keys[expensesAt + 2], "providers");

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
});
