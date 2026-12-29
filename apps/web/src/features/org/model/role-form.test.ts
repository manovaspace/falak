import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { messages } from "../../../lib/i18n";
import {
  roleFormDefaults,
  roleFormSchema,
  toCloneRoleInput,
  toRoleInput,
} from "./role-form";

describe("roleFormSchema", () => {
  it("requires a non-blank name and a valid key when creating", () => {
    const schema = roleFormSchema(false);
    const empty = schema.safeParse({
      name: "   ",
      key: "123-bad",
      permissions: [],
      reason: "",
    });
    assert.equal(empty.success, false);
    if (!empty.success) {
      const byPath = new Map(
        empty.error.issues.map((issue) => [
          String(issue.path[0]),
          issue.message,
        ]),
      );
      assert.equal(byPath.get("name"), "iamRoleNameRequired");
      assert.equal(byPath.get("key"), "iamRoleKeyInvalid");
      assert.ok(Object.hasOwn(messages.en, "iamRoleNameRequired"));
      assert.ok(Object.hasOwn(messages.en, "iamRoleKeyInvalid"));
    }
  });

  it("requires a reason when requiresReason returns true", () => {
    const schema = roleFormSchema(false, (perms) =>
      perms.includes("finance.periods.reopen"),
    );
    const missing = schema.safeParse({
      name: "آقا",
      key: "agha",
      permissions: ["finance.periods.reopen"],
      reason: "   ",
    });
    assert.equal(missing.success, false);
    if (!missing.success) {
      assert.equal(missing.error.issues[0]?.path[0], "reason");
      assert.equal(missing.error.issues[0]?.message, "iamRoleReasonRequired");
    }
    const provided = schema.safeParse({
      name: "آقا",
      key: "agha",
      permissions: ["finance.periods.reopen"],
      reason: "Allow reopening closed periods for reconciliation",
    });
    assert.equal(provided.success, true);
  });

  it("rejects a reason longer than 500 characters", () => {
    const schema = roleFormSchema(false);
    const tooLong = schema.safeParse({
      name: "Lead",
      key: "lead",
      permissions: [],
      reason: "a".repeat(501),
    });
    assert.equal(tooLong.success, false);
    if (!tooLong.success) {
      assert.equal(tooLong.error.issues[0]?.message, "iamRoleReasonTooLong");
    }
  });

  it("skips key validation when editing an existing role", () => {
    const schema = roleFormSchema(true);
    const result = schema.safeParse({
      name: "Branch Accountant",
      key: "",
      permissions: ["finance.entries.read"],
      reason: "",
    });
    assert.equal(result.success, true);
  });

  it("accepts a valid create payload", () => {
    const schema = roleFormSchema(false);
    const result = schema.safeParse({
      name: "  Cashier Lead  ",
      key: "cashier-lead",
      permissions: ["b", "a", "b"],
      reason: "",
    });
    assert.equal(result.success, true);
  });
});

describe("roleFormDefaults and API mappers", () => {
  it("trims and deduplicates permissions for create/update and clone", () => {
    const fields = {
      name: "  Branch Accountant  ",
      key: "  branch-accountant ",
      permissions: ["z.read", "a.write", "z.read"],
      reason: "   ",
    };
    assert.deepEqual(toRoleInput(fields), {
      key: "branch-accountant",
      name: "Branch Accountant",
      permissions: ["a.write", "z.read"],
    });
    assert.deepEqual(toRoleInput(fields, "locked-key"), {
      key: "locked-key",
      name: "Branch Accountant",
      permissions: ["a.write", "z.read"],
    });
    assert.deepEqual(toCloneRoleInput(fields), {
      key: "branch-accountant",
      name: "Branch Accountant",
    });

    const withReason = { ...fields, reason: "  Month-end closing  " };
    assert.deepEqual(toRoleInput(withReason), {
      key: "branch-accountant",
      name: "Branch Accountant",
      permissions: ["a.write", "z.read"],
      reason: "Month-end closing",
    });
    assert.deepEqual(toCloneRoleInput(withReason), {
      key: "branch-accountant",
      name: "Branch Accountant",
      reason: "Month-end closing",
    });
  });

  it("seeds defaults for create, edit, and clone modes", () => {
    assert.deepEqual(
      roleFormDefaults({ editing: null, cloning: null, clonedName: "" }),
      { name: "", key: "", permissions: [], reason: "" },
    );
    const role = {
      key: "supervisor",
      name: "Supervisor",
      system: true,
      permissions: ["inventory.read"],
    };
    assert.deepEqual(
      roleFormDefaults({ editing: role, cloning: null, clonedName: "" }),
      {
        name: "Supervisor",
        key: "supervisor",
        permissions: ["inventory.read"],
        reason: "",
      },
    );
    assert.deepEqual(
      roleFormDefaults({
        editing: null,
        cloning: role,
        clonedName: "Supervisor (copy)",
      }),
      {
        name: "Supervisor (copy)",
        key: "supervisor_copy",
        permissions: ["inventory.read"],
        reason: "",
      },
    );
  });
});
