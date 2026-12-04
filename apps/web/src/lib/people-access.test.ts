import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { canManagePeoplePermissions } from "./people-access";

describe("canManagePeoplePermissions", () => {
  it("needs people.manage and people.payroll.read together", () => {
    assert.equal(
      canManagePeoplePermissions(
        new Set(["people.manage", "people.payroll.read"]),
      ),
      true,
    );
  });

  it("refuses people.manage without payroll read", () => {
    assert.equal(canManagePeoplePermissions(new Set(["people.manage"])), false);
  });

  it("refuses payroll read without people.manage", () => {
    assert.equal(
      canManagePeoplePermissions(new Set(["people.payroll.read"])),
      false,
    );
  });

  it("refuses an account with neither permission", () => {
    assert.equal(canManagePeoplePermissions(new Set()), false);
  });
});
