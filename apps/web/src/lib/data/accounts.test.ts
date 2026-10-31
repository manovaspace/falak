import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { OpsApiClient, OpsApiError } from "@fryto/ops-core/api/client";
import { QueryClient } from "@tanstack/react-query";
import { messages } from "../i18n";
import {
  accountKeys,
  accountRoleErrorKey,
  accountRolePolicy,
  accountRolesMutationOptions,
  assignableAccountRoles,
} from "./accounts";

describe("OpsApiClient.updateAccountRoles", () => {
  it("puts the subject in the path and the roles in the body", async () => {
    const calls: Array<{ path: string; init?: RequestInit }> = [];
    const api = new OpsApiClient(async (path, init) => {
      calls.push({ path, init });
      return new Response(
        JSON.stringify({ subject: "sub-1", roles: ["supervisor", "staff"] }),
        {
          status: 200,
          headers: { "Content-Type": "application/json" },
        },
      );
    });

    const result = await api.updateAccountRoles("sub-1", [
      "supervisor",
      "staff",
    ]);

    assert.deepEqual(result, {
      subject: "sub-1",
      roles: ["supervisor", "staff"],
    });
    assert.equal(calls.length, 1);
    assert.equal(calls[0]?.path, "/admin/users/sub-1/roles");
    assert.equal(calls[0]?.init?.method, "PUT");
    const body = calls[0]?.init?.body;
    assert.ok(body instanceof ArrayBuffer);
    assert.deepEqual(JSON.parse(new TextDecoder().decode(body)), {
      roles: ["supervisor", "staff"],
    });
  });
});

describe("accountRolesMutationOptions", () => {
  it("invalidates the accounts list after a role change", async () => {
    const client = new QueryClient();
    client.setQueryData(accountKeys.list, {
      page: 1,
      page_size: 100,
      total: 0,
      items: [],
    });

    const options = accountRolesMutationOptions(client);
    await options.onSuccess();

    assert.equal(client.getQueryState(accountKeys.list)?.isInvalidated, true);
  });
});

describe("accountRolePolicy", () => {
  const staffManager = new Set(["users.staff.manage"]);
  const developer = new Set(["users.staff.manage", "users.admins.manage"]);

  it("lets a staff manager edit staff and supervisor accounts", () => {
    for (const roles of [["staff"], ["supervisor"]] as const) {
      const policy = accountRolePolicy(staffManager, roles);
      assert.equal(policy.canEdit, true);
      assert.equal(policy.canManageAdmins, false);
      assert.equal(policy.adminTargetLocked, false);
    }
    assert.deepEqual(assignableAccountRoles(staffManager), [
      "supervisor",
      "staff",
    ]);
  });

  it("does not let a staff manager grant or remove admin or developer", () => {
    assert.equal(assignableAccountRoles(staffManager).includes("admin"), false);
    assert.equal(
      assignableAccountRoles(staffManager).includes("developer"),
      false,
    );
    for (const roles of [
      ["admin"],
      ["developer"],
      ["admin", "staff"],
    ] as const) {
      const policy = accountRolePolicy(staffManager, roles);
      assert.equal(policy.canEdit, false);
      assert.equal(policy.adminTargetLocked, true);
    }
  });

  it("lets a developer grant every role and edit admin targets", () => {
    const policy = accountRolePolicy(developer, ["admin"]);
    assert.equal(policy.canEdit, true);
    assert.equal(policy.canManageAdmins, true);
    assert.equal(policy.adminTargetLocked, false);
    assert.deepEqual(assignableAccountRoles(developer), [
      "developer",
      "admin",
      "supervisor",
      "staff",
    ]);
  });

  it("does not open the editor without users.staff.manage", () => {
    assert.equal(
      accountRolePolicy(new Set<string>(), ["staff"]).canEdit,
      false,
    );
  });
});

describe("accountRoleErrorKey", () => {
  it("maps 403 and 409 to their own localized copy", () => {
    const forbidden = accountRoleErrorKey(
      new OpsApiError("cannot assign admin or developer role", 403),
    );
    const lastAdmin = accountRoleErrorKey(
      new OpsApiError("at least one Fryto admin must remain assigned", 409),
    );

    assert.equal(forbidden, "accountRoleForbidden");
    assert.equal(lastAdmin, "accountRoleLastAdmin");
    for (const key of [forbidden, lastAdmin]) {
      assert.ok(messages.fa[key]);
      assert.ok(messages.en[key]);
    }
    assert.notEqual(
      messages.en[forbidden],
      "cannot assign admin or developer role",
    );
    assert.notEqual(
      messages.en[lastAdmin],
      "at least one Fryto admin must remain assigned",
    );
  });

  it("falls back to generic copy for other failures", () => {
    assert.equal(
      accountRoleErrorKey(new OpsApiError("server error", 500)),
      "accountRoleSaveFailed",
    );
    assert.equal(
      accountRoleErrorKey(new TypeError("Failed to fetch")),
      "accountRoleSaveFailed",
    );
    assert.equal(accountRoleErrorKey(undefined), "accountRoleSaveFailed");
  });
});
