import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { operationsForRole } from "../lib/operations";
import { RECEIPT_CATEGORIES } from "../lib/store";
import { getNavItemsForRole, NAV_ITEMS } from "./MainNav";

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

    const adminNav = getNavItemsForRole("admin");
    assert.equal(adminNav.length, 5);
    assert.equal(adminNav[3]?.key, "receipts");

    const staffNav = getNavItemsForRole("staff");
    assert.equal(staffNav.length, 3);
    assert.equal(
      staffNav.some((item) => item.key === "receipts"),
      false,
    );
  });
});
