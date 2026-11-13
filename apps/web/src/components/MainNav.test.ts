import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import { activeDockId, DOCK_MODULE_LIMIT, dockItemsFor } from "./MainNav";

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
  "reports.read",
  "users.staff.manage",
  "people.manage",
  "iam.roles.read",
  "iam.audit.read",
  "settings.branding.manage",
]);
const ALL_MODULES = new Set(["inventory", "finance", "people"]);

describe("phone dock items", () => {
  it("shows All Modules, then the enabled modules in catalog order", () => {
    assert.deepEqual(
      dockItemsFor(adminPermissions, ALL_MODULES).map((item) => item.id),
      ["allModules", "inventory", "finance", "people"],
    );
  });

  it("caps the module slots at three", () => {
    assert.equal(DOCK_MODULE_LIMIT, 3);
    const items = dockItemsFor(adminPermissions, ALL_MODULES);
    assert.equal(items.length - 1, DOCK_MODULE_LIMIT);
  });

  it("derives the dock from permissions, not a role string", () => {
    assert.deepEqual(
      dockItemsFor(staffPermissions, ALL_MODULES).map((item) => item.id),
      ["allModules", "inventory"],
    );
    assert.deepEqual(
      dockItemsFor(supervisorPermissions, ALL_MODULES).map((item) => item.id),
      ["allModules", "inventory"],
    );
  });

  it("drops a module the organization has switched off", () => {
    assert.deepEqual(
      dockItemsFor(adminPermissions, new Set(["inventory", "people"])).map(
        (item) => item.id,
      ),
      ["allModules", "inventory", "people"],
    );
  });

  it("opens each module at its first page the account may see", () => {
    const hrefs = Object.fromEntries(
      dockItemsFor(adminPermissions, ALL_MODULES).map((item) => [
        item.id,
        item.href,
      ]),
    );
    assert.deepEqual(hrefs, {
      allModules: "/",
      inventory: "/inventory",
      finance: "/finance",
      people: "/people",
    });
  });
});

describe("phone dock active item", () => {
  const items = dockItemsFor(adminPermissions, ALL_MODULES);

  it("marks the module a page belongs to", () => {
    assert.equal(activeDockId("/inventory/items", items), "inventory");
    assert.equal(activeDockId("/inventory/history/abc", items), "inventory");
    assert.equal(activeDockId("/finance/receipts", items), "finance");
    assert.equal(activeDockId("/people/staff/abc", items), "people");
  });

  it("marks All Modules, returns null for Me, and counts organization pages as All Modules", () => {
    assert.equal(activeDockId("/me", items), null);
    assert.equal(activeDockId("/", items), "allModules");
    assert.equal(activeDockId("/org/members", items), "allModules");
    assert.equal(activeDockId("/unknown", items), "allModules");
  });

  it("falls back to All Modules for a module without a dock slot", () => {
    const withoutPeople = dockItemsFor(
      adminPermissions,
      new Set(["inventory"]),
    );
    assert.equal(activeDockId("/people/staff", withoutPeople), "allModules");
  });
});

describe("MainNav component", () => {
  const source = fs.readFileSync(
    path.resolve(__dirname, "./MainNav.tsx"),
    "utf8",
  );

  it("renders the kit bottom tab bar as a floating dock below lg", () => {
    assert.ok(source.includes("MobileBottomTabBar"));
    assert.ok(source.includes("lg:hidden"));
    assert.ok(source.includes('t("mainNavigation")'));
    assert.ok(source.includes("inset-x-4 bottom-4"));
  });

  it("colours only the current dock item with the brand colour", () => {
    assert.ok(source.includes('ariaCurrent ? "text-primary"'));
    assert.ok(
      source.includes("[&_[data-slot=mobile-tab-indicator]]:bg-primary"),
    );
  });

  it("uses no inline styles or hard-coded hex colours", () => {
    assert.equal(/style\s*=\s*\{\{/.test(source), false);
    assert.equal(/#[0-9a-fA-F]{3,8}\b/.test(source), false);
  });
});
