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
  it("shows the Workspace, the enabled modules in catalog order, then Me", () => {
    assert.deepEqual(
      dockItemsFor(adminPermissions, ALL_MODULES).map((item) => item.id),
      ["workspace", "inventory", "finance", "people", "me"],
    );
  });

  it("caps the module slots at three", () => {
    assert.equal(DOCK_MODULE_LIMIT, 3);
    const items = dockItemsFor(adminPermissions, ALL_MODULES);
    assert.equal(items.length - 2, DOCK_MODULE_LIMIT);
  });

  it("derives the dock from permissions, not a role string", () => {
    assert.deepEqual(
      dockItemsFor(staffPermissions, ALL_MODULES).map((item) => item.id),
      ["workspace", "inventory", "me"],
    );
    assert.deepEqual(
      dockItemsFor(supervisorPermissions, ALL_MODULES).map((item) => item.id),
      ["workspace", "inventory", "me"],
    );
  });

  it("drops a module the organization has switched off", () => {
    assert.deepEqual(
      dockItemsFor(adminPermissions, new Set(["inventory", "people"])).map(
        (item) => item.id,
      ),
      ["workspace", "inventory", "people", "me"],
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
      workspace: "/",
      inventory: "/inventory",
      finance: "/finance",
      people: "/people",
      me: "/me",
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

  it("marks Me and the Workspace, and counts organization pages as the Workspace", () => {
    assert.equal(activeDockId("/me", items), "me");
    assert.equal(activeDockId("/", items), "workspace");
    assert.equal(activeDockId("/org/members", items), "workspace");
    assert.equal(activeDockId("/unknown", items), "workspace");
  });

  it("falls back to the Workspace for a module without a dock slot", () => {
    const withoutPeople = dockItemsFor(
      adminPermissions,
      new Set(["inventory"]),
    );
    assert.equal(activeDockId("/people/staff", withoutPeople), "workspace");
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
