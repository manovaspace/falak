import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { NAV_ITEMS, navItemsFor } from "../lib/access";
import { operationsForRole } from "../lib/operations";
import { RECEIPT_CATEGORIES } from "../lib/store";

const adminPermissions = new Set([
  "inventory.catalog.manage",
  "inventory.balance.read",
  "receipts.read",
  "users.staff.manage",
  "reports.read",
]);
const staffPermissions = new Set([
  "inventory.catalog.read",
  "inventory.write",
  "movements.read.own",
]);

describe("Receipts Subsystem", () => {
  it("defines standard predefined receipt categories", () => {
    assert.equal(RECEIPT_CATEGORIES.length, 6);
    const slugs = RECEIPT_CATEGORIES.map((c) => c.slug);
    assert.deepEqual(slugs, [
      "ingredients",
      "produce",
      "packaging",
      "equipment",
      "utilities",
      "other",
    ]);
  });

  it("configures operations menu based on user role", () => {
    const adminOps = operationsForRole("admin");
    assert.deepEqual(adminOps, [
      "receive",
      "transfer",
      "consume",
      "waste",
      "adjust",
      "receipt",
    ]);

    const devOps = operationsForRole("developer");
    assert.deepEqual(devOps, [
      "receive",
      "transfer",
      "consume",
      "waste",
      "adjust",
      "receipt",
    ]);

    const staffOps = operationsForRole("staff");
    assert.deepEqual(staffOps, ["receive", "transfer", "consume", "waste"]);
    assert.equal(staffOps.includes("receipt"), false);
    assert.equal(staffOps.includes("adjust"), false);
  });

  it("configures navbar with receipts as 4th item for admin and hides for staff", () => {
    assert.equal(NAV_ITEMS[3]?.key, "receipts");
    assert.equal(NAV_ITEMS[3]?.icon, "receipt");

    const adminNav = navItemsFor(adminPermissions);
    assert.equal(
      adminNav.some((item) => item.key === "receipts"),
      true,
    );

    const staffNav = navItemsFor(staffPermissions);
    assert.equal(
      staffNav.some((item) => item.key === "receipts"),
      false,
    );
  });
});
