import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { navigationFor } from "../lib/access";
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

  it("shows the finance module with receipts to admin and hides it from staff", () => {
    const enabled = new Set(["inventory", "finance"]);
    const financeFor = (permissions: ReadonlySet<string>) =>
      navigationFor(permissions, enabled).modules.find(
        (group) => group.manifest.key === "finance",
      );

    const adminFinance = financeFor(new Set(adminPermissions));
    assert.equal(
      adminFinance?.sections.some((section) => section.key === "receipts"),
      true,
    );
    assert.equal(financeFor(new Set(staffPermissions)), undefined);
  });
});
