import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import MenuSheet, { getMenuEntries, type MenuTarget } from "./MenuSheet";

const adminPermissions = new Set([
  "inventory.catalog.manage",
  "inventory.balance.read",
  "receipts.read",
  "users.staff.manage",
  "people.manage",
  "reports.read",
]);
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
const developerPermissions = new Set([
  ...adminPermissions,
  "users.admins.manage",
  "system.manage",
]);

describe("MenuSheet navigation items", () => {
  it("only includes non-navbar items for admin users", () => {
    const entries = getMenuEntries(adminPermissions);
    const targets = entries.map((e) => e.target);

    // Kept items
    assert.deepEqual(targets, [
      "profile",
      "reports",
      "catalog",
      "team",
      "people",
      "settings",
    ]);

    // Ensure none of the redundant navbar / operation items are present
    const redundantItems: string[] = [
      "home",
      "operations",
      "inventory",
      "activity",
      "adjust",
    ];
    for (const redundant of redundantItems) {
      assert.equal(
        targets.includes(redundant as MenuTarget),
        false,
        `Redundant item "${redundant}" must not be in MenuSheet`,
      );
    }
  });

  it("only includes profile and settings for non-admin users (staff and supervisor)", () => {
    const staffEntries = getMenuEntries(staffPermissions);
    assert.deepEqual(
      staffEntries.map((e) => e.target),
      ["profile", "settings"],
    );

    const supervisorEntries = getMenuEntries(supervisorPermissions);
    assert.deepEqual(
      supervisorEntries.map((e) => e.target),
      ["profile", "settings"],
    );
  });

  it("adds the brand entry only with settings.branding.manage", () => {
    const withoutBranding = getMenuEntries(adminPermissions).map(
      (entry) => entry.target,
    );
    assert.equal(withoutBranding.includes("brand"), false);

    const withBranding = getMenuEntries(
      new Set([...adminPermissions, "settings.branding.manage"]),
    ).map((entry) => entry.target);
    assert.deepEqual(withBranding, [
      "profile",
      "reports",
      "catalog",
      "team",
      "people",
      "settings",
      "brand",
    ]);
  });

  it("includes reports, catalog, and team for developer users", () => {
    const devEntries = getMenuEntries(developerPermissions);
    assert.deepEqual(
      devEntries.map((e) => e.target),
      ["profile", "reports", "catalog", "team", "people", "settings"],
    );
  });
});

describe("MenuSheet footer logout and SystemVersion", () => {
  const filePath = path.resolve(__dirname, "./MenuSheet.tsx");
  const fileContent = fs.readFileSync(filePath, "utf-8");

  it("exports MenuSheet component", () => {
    assert.equal(typeof MenuSheet, "function");
  });

  it("imports Button from @manovaspace/ui and SystemVersion from @manovaspace/versioning", () => {
    assert.ok(
      fileContent.includes("Button") && fileContent.includes("@manovaspace/ui"),
      "Must import Button from @manovaspace/ui",
    );
    assert.ok(
      fileContent.includes("SystemVersion") &&
        fileContent.includes("@manovaspace/versioning"),
      "Must import SystemVersion from @manovaspace/versioning",
    );
  });

  it("declares onLogout optional prop in MenuSheetProps", () => {
    assert.ok(
      /onLogout\?:\s*\(\)\s*=>\s*void/.test(fileContent),
      "Must declare onLogout?: () => void in MenuSheetProps",
    );
  });

  it("passes footer to NavMobileSheet with logout button and SystemVersion", () => {
    assert.ok(
      fileContent.includes("footer="),
      "Must pass footer prop to NavMobileSheet",
    );
    assert.ok(
      fileContent.includes("<SystemVersion"),
      "Must render SystemVersion inside footer",
    );
    assert.ok(
      fileContent.includes('placement="inline"'),
      "SystemVersion must use placement='inline'",
    );
    assert.ok(
      fileContent.includes("packageVersion={webPackage.version}"),
      "SystemVersion must specify packageVersion={webPackage.version}",
    );
  });

  it("renders logout button with logout icon and destructive semantic tokens", () => {
    assert.ok(
      fileContent.includes('<Icon name="logout" />'),
      "Must use logout icon",
    );
    assert.ok(
      fileContent.includes('t("logout")'),
      "Must use bilingual t('logout')",
    );
    assert.ok(
      fileContent.includes("text-destructive"),
      "Must style logout button with text-destructive",
    );
    assert.ok(
      fileContent.includes("onLogout()"),
      "Logout button must trigger onLogout callback",
    );
    assert.ok(
      fileContent.includes("onOpenChange(false)"),
      "Logout button must close sheet on click",
    );
  });

  it("contains zero raw inline style attributes or hardcoded hex colors", () => {
    assert.equal(
      /style\s*=\s*\{\{/.test(fileContent),
      false,
      "Must not contain raw inline styles",
    );
    assert.equal(
      /#[0-9a-fA-F]{3,8}\b/.test(fileContent),
      false,
      "Must not contain hardcoded hex colors",
    );
  });
});
