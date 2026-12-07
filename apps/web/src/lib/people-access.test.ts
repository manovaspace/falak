import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { canOf } from "./capabilities";
import { canManagePeoplePermissions } from "./people-access";

describe("canManagePeoplePermissions", () => {
  it("needs people.manage and people.payroll.read together", () => {
    assert.equal(
      canManagePeoplePermissions(
        canOf(["people.manage", "people.payroll.read"]),
      ),
      true,
    );
  });

  it("refuses people.manage without payroll read", () => {
    assert.equal(canManagePeoplePermissions(canOf(["people.manage"])), false);
  });

  it("refuses payroll read without people.manage", () => {
    assert.equal(
      canManagePeoplePermissions(canOf(["people.payroll.read"])),
      false,
    );
  });

  it("refuses an account with neither permission", () => {
    assert.equal(canManagePeoplePermissions(canOf([])), false);
  });
});
