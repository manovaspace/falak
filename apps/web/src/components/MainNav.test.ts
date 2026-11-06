import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { describe, it } from "node:test";
import { NAV_ITEMS, type NavItemKey, navItemsFor } from "../lib/access";

const staffPermissions = new Set([
  "inventory.catalog.read",
  "inventory.write",
  "movements.read.own",
]);
const supervisorPermissions = new Set([
  "inventory.catalog.read",
  "inventory.balance.read",
  "inventory.adjust",
  "inventory.write",
  "movements.read.all",
]);
const adminPermissions = new Set([
  "inventory.catalog.manage",
  "inventory.catalog.read",
  "inventory.balance.read",
  "inventory.adjust",
  "inventory.write",
  "movements.read.all",
  "receipts.read",
  "receipts.write",
  "receipts.export",
  "receipts.payments.record",
  "users.staff.manage",
  "reports.read",
  "settings.branding.manage",
]);

describe("MainNav item ordering", () => {
  it("defines navigation items in display order", () => {
    const expectedKeys: NavItemKey[] = [
      "home",
      "balance",
      "operations",
      "receipts",
      "history",
      "reports",
      "catalog",
      "team",
      "people",
      "settings",
      "brand",
    ];
    assert.deepEqual(
      NAV_ITEMS.map((item) => item.key),
      expectedKeys,
    );
  });

  it("assigns appropriate icons to each destination", () => {
    const iconMap = Object.fromEntries(
      NAV_ITEMS.map((item) => [item.key, item.icon]),
    );
    assert.equal(iconMap.home, "home");
    assert.equal(iconMap.balance, "box");
    assert.equal(iconMap.operations, "plus");
    assert.equal(iconMap.receipts, "receipt");
    assert.equal(iconMap.history, "history");
    assert.equal(iconMap.reports, "chart");
    assert.equal(iconMap.catalog, "list");
    assert.equal(iconMap.team, "users");
    assert.equal(iconMap.people, "users");
    assert.equal(iconMap.settings, "settings");
    assert.equal(iconMap.brand, "swatch");
  });

  it("derives the mobile bar from permissions, not a role string", () => {
    const mobileKeys = (permissions: ReadonlySet<string>) =>
      navItemsFor(permissions)
        .filter((item) => item.section !== "management")
        .map((item) => item.key);

    assert.deepEqual(mobileKeys(staffPermissions), [
      "home",
      "operations",
      "history",
    ]);
    assert.deepEqual(mobileKeys(supervisorPermissions), [
      "home",
      "balance",
      "operations",
      "history",
    ]);
    assert.deepEqual(mobileKeys(adminPermissions), [
      "home",
      "balance",
      "operations",
      "receipts",
      "history",
    ]);
  });

  it("hides entries the account cannot open", () => {
    assert.equal(
      navItemsFor(staffPermissions).some((item) => item.key === "balance"),
      false,
    );
    assert.equal(
      navItemsFor(staffPermissions).some((item) => item.key === "receipts"),
      false,
    );
    assert.equal(
      navItemsFor(supervisorPermissions).some((item) => item.key === "catalog"),
      false,
    );
  });

  it("accounts for safe-area-inset-bottom in mobile bottom nav styles", () => {
    const css = readFileSync(resolve(__dirname, "../app/globals.css"), "utf8");
    assert.match(css, /\.main-nav[\s\S]*?env\(safe-area-inset-bottom\)/);
  });
});
