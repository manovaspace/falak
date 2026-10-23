import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { NAV_ITEMS, type NavItemKey } from "./MainNav";

describe("MainNav item ordering", () => {
  it("defines exactly 5 navigation items in strict LTR order", () => {
    const expectedKeys: NavItemKey[] = [
      "home",
      "balance",
      "operations",
      "adjust",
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
    assert.equal(iconMap.adjust, "adjust");
    assert.equal(iconMap.history, "history");
  });
});
