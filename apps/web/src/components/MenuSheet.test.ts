import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { getMenuEntries, type MenuTarget } from "./MenuSheet";

describe("MenuSheet navigation items", () => {
  it("only includes non-navbar items for admin users", () => {
    const entries = getMenuEntries("admin");
    const targets = entries.map((e) => e.target);

    // Kept items
    assert.deepEqual(targets, [
      "profile",
      "reports",
      "catalog",
      "team",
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
    const staffEntries = getMenuEntries("staff");
    assert.deepEqual(
      staffEntries.map((e) => e.target),
      ["profile", "settings"],
    );

    const supervisorEntries = getMenuEntries("supervisor");
    assert.deepEqual(
      supervisorEntries.map((e) => e.target),
      ["profile", "settings"],
    );
  });

  it("includes reports, catalog, and team for system_admin users", () => {
    const sysAdminEntries = getMenuEntries("system_admin");
    assert.deepEqual(
      sysAdminEntries.map((e) => e.target),
      ["profile", "reports", "catalog", "team", "settings"],
    );
  });
});
