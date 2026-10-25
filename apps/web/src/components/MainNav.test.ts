import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { getNavItemsForRole, NAV_ITEMS, type NavItemKey } from "./MainNav";

describe("MainNav item ordering", () => {
  it("defines exactly 5 navigation items in strict LTR order", () => {
    const expectedKeys: NavItemKey[] = [
      "home",
      "balance",
      "operations",
      "receipts",
      "history",
    ];
    assert.deepEqual(
      NAV_ITEMS.map((item) => item.key),
      expectedKeys,
    );
  });

  it("assigns appropriate icons to all 5 navigation items", () => {
    const iconMap = Object.fromEntries(
      NAV_ITEMS.map((item) => [item.key, item.icon]),
    );
    assert.equal(iconMap.home, "home");
    assert.equal(iconMap.balance, "box");
    assert.equal(iconMap.operations, "plus");
    assert.equal(iconMap.receipts, "receipt");
    assert.equal(iconMap.history, "history");
  });

  it("hides balance and receipts navigation items for staff role", () => {
    const staffKeys = getNavItemsForRole("staff").map((item) => item.key);
    assert.deepEqual(staffKeys, ["home", "operations", "history"]);
    assert.equal(staffKeys.includes("balance"), false);
    assert.equal(staffKeys.includes("receipts"), false);

    const adminKeys = getNavItemsForRole("admin").map((item) => item.key);
    assert.equal(adminKeys.length, 5);

    const supervisorKeys = getNavItemsForRole("supervisor").map(
      (item) => item.key,
    );
    assert.equal(supervisorKeys.length, 5);

    const developerKeys = getNavItemsForRole("developer").map(
      (item) => item.key,
    );
    assert.equal(developerKeys.length, 5);
  });
});
