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

  it("skips key validation when editing an existing role", () => {
    const schema = roleFormSchema(true);
    const result = schema.safeParse({
      name: "Branch Accountant",
      key: "",
      permissions: ["finance.entries.read"],
    });
    assert.equal(result.success, true);
  });

  it("accepts a valid create payload", () => {
    const schema = roleFormSchema(false);
    const result = schema.safeParse({
      name: "  Cashier Lead  ",
      key: "cashier-lead",
      permissions: ["b", "a", "b"],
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
  });

  it("seeds defaults for create, edit, and clone modes", () => {
    assert.deepEqual(
      roleFormDefaults({ editing: null, cloning: null, clonedName: "" }),
      { name: "", key: "", permissions: [] },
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
      },
    );
  });
});
