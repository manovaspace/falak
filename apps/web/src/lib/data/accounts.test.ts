import assert from "node:assert/strict";
import { afterEach, describe, it, mock } from "node:test";
import { OpsApiClient, OpsApiError } from "@falak/core/api/client";
import { QueryClient } from "@tanstack/react-query";
import { opsApi } from "../api";
import { messages } from "../i18n";
import {
  accountKeys,
  accountNameMutationOptions,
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
  afterEach(() => {
    mock.restoreAll();
  });

  it("calls opsApi.updateAccountRoles and returns the result", async () => {
    const client = new QueryClient();
    const expected = {
      subject: "sub-1",
      roles: ["supervisor", "staff"] as const,
    };
    const spy = mock.method(opsApi, "updateAccountRoles", async () => expected);

    const options = accountRolesMutationOptions(client);
    const result = await options.mutationFn({
      subject: "sub-1",
      roles: ["supervisor", "staff"],
    });

    assert.deepEqual(result, expected);
    assert.equal(spy.mock.calls.length, 1);
    assert.deepEqual(spy.mock.calls[0]?.arguments, [
      "sub-1",
      ["supervisor", "staff"],
    ]);
  });

  it("propagates errors when updateAccountRoles fails", async () => {
    const client = new QueryClient();
    const failure = new OpsApiError(
      "cannot assign admin or developer role",
      403,
    );
    mock.method(opsApi, "updateAccountRoles", async () => {
      throw failure;
    });

    const options = accountRolesMutationOptions(client);
    await assert.rejects(
      () =>
        options.mutationFn({
          subject: "sub-1",
          roles: ["admin"],
        }),
      failure,
    );
  });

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

describe("accountNameMutationOptions", () => {
  afterEach(() => {
    mock.restoreAll();
  });

  it("calls opsApi.updateAccountDisplayName and returns the result", async () => {
    const client = new QueryClient();
    const expected = { subject: "sub-1", display_name: "Sara Rad" };
    const spy = mock.method(
      opsApi,
      "updateAccountDisplayName",
      async () => expected,
    );

    const options = accountNameMutationOptions(client);
    const result = await options.mutationFn({
      subject: "sub-1",
      name: "Sara Rad",
    });

    assert.deepEqual(result, expected);
    assert.equal(spy.mock.calls.length, 1);
    assert.deepEqual(spy.mock.calls[0]?.arguments, ["sub-1", "Sara Rad"]);
  });

  it("propagates errors when updateAccountDisplayName fails", async () => {
    const client = new QueryClient();
    const failure = new OpsApiError("rename forbidden", 403);
    mock.method(opsApi, "updateAccountDisplayName", async () => {
      throw failure;
    });

    const options = accountNameMutationOptions(client);
    await assert.rejects(
      () => options.mutationFn({ subject: "sub-1", name: "Sara Rad" }),
      failure,
    );
  });

  it("invalidates specific related caches without purging unrelated queries", async () => {
    const client = new QueryClient();
    client.setQueryData(accountKeys.list, { items: [] });
    client.setQueryData(["expenses", "list"], { items: [] });
    client.setQueryData(["inventory", "movements"], { items: [] });
    client.setQueryData(["inventory", "categories"], { items: [] });

    const options = accountNameMutationOptions(client);
    await options.onSuccess();

    assert.equal(client.getQueryState(accountKeys.list)?.isInvalidated, true);
    assert.equal(
      client.getQueryState(["expenses", "list"])?.isInvalidated,
      true,
    );
    assert.equal(
      client.getQueryState(["inventory", "movements"])?.isInvalidated,
      true,
    );
    // Unrelated query must NOT be invalidated:
    assert.equal(
      client.getQueryState(["inventory", "categories"])?.isInvalidated,
      false,
    );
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
      new OpsApiError("at least one Falak admin must remain assigned", 409),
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
      "at least one Falak admin must remain assigned",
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
