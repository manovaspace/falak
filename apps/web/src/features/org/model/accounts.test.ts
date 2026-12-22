import assert from "node:assert/strict";
import { afterEach, describe, it, mock } from "node:test";
import { OpsApiClient, OpsApiError } from "@falak/core/api/client";
import { QueryClient } from "@tanstack/react-query";
import { messages } from "../../../lib/i18n";
import { opsApi } from "../../../shared/api";
import { accountNameMutationOptions } from "../api/accounts";
import { accountKeys, memberKeys } from "../api/keys";
import {
  accountRoleErrorKey,
  isAdminRole,
  roleAssignmentFor,
} from "./accounts";

describe("OpsApiClient.updateAccountDisplayName", () => {
  it("puts the subject in the IAM members path and the display name in the body", async () => {
    const calls: Array<{ path: string; init?: RequestInit }> = [];
    const api = new OpsApiClient(async (path, init) => {
      calls.push({ path, init });
      return new Response(
        JSON.stringify({ subject: "sub-1", display_name: "Sara Rad" }),
        {
          status: 200,
          headers: { "Content-Type": "application/json" },
        },
      );
    });

    const result = await api.updateAccountDisplayName("sub-1", "Sara Rad");

    assert.deepEqual(result, {
      subject: "sub-1",
      display_name: "Sara Rad",
    });
    assert.equal(calls.length, 1);
    assert.equal(calls[0]?.path, "/iam/members/sub-1/display-name");
    assert.equal(calls[0]?.init?.method, "PUT");
    const body = calls[0]?.init?.body;
    assert.ok(body instanceof ArrayBuffer);
    assert.deepEqual(JSON.parse(new TextDecoder().decode(body)), {
      display_name: "Sara Rad",
    });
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
    const memberPageKey = memberKeys.page({ page: 1, page_size: 100 });
    client.setQueryData(accountKeys.list, { items: [] });
    client.setQueryData(memberPageKey, { items: [], total: 0 });
    client.setQueryData(["transactions", "list"], { items: [] });
    client.setQueryData(["inventory", "movements"], { items: [] });
    client.setQueryData(["inventory", "categories"], { items: [] });

    const options = accountNameMutationOptions(client);
    await options.onSuccess();

    assert.equal(client.getQueryState(accountKeys.list)?.isInvalidated, true);
    assert.equal(client.getQueryState(memberPageKey)?.isInvalidated, true);
    assert.equal(
      client.getQueryState(["transactions", "list"])?.isInvalidated,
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

describe("isAdminRole", () => {
  it("treats owner, admin, and developer as admin-managed roles", () => {
    assert.equal(isAdminRole("owner"), true);
    assert.equal(isAdminRole("admin"), true);
    assert.equal(isAdminRole("developer"), true);
    assert.equal(isAdminRole("site_manager"), false);
    assert.equal(isAdminRole("staff"), false);
  });
});

describe("accountRoleErrorKey", () => {
  it("maps API codes whatever the message says", () => {
    assert.equal(
      accountRoleErrorKey(
        new OpsApiError(
          "a readable sentence",
          403,
          undefined,
          "role_escalation",
        ),
      ),
      "accountRoleForbidden",
    );
    assert.equal(
      accountRoleErrorKey(
        new OpsApiError(
          "a readable sentence",
          403,
          undefined,
          "admin_assignment_forbidden",
        ),
      ),
      "accountRoleForbidden",
    );
    assert.equal(
      accountRoleErrorKey(
        new OpsApiError("a readable sentence", 409, undefined, "last_admin"),
      ),
      "accountRoleLastAdmin",
    );
    assert.equal(
      accountRoleErrorKey(
        new OpsApiError("a readable sentence", 409, undefined, "last_owner"),
      ),
      "lastOwner",
    );
  });

  it("maps 403 and the last_admin code to their own localized copy", () => {
    const forbidden = accountRoleErrorKey(
      new OpsApiError("cannot assign admin or developer role", 403),
    );
    const lastAdmin = accountRoleErrorKey(
      new OpsApiError("a readable sentence", 409, undefined, "last_admin"),
    );
    // A conflict without the code is not assumed to be the last-admin rule.
    assert.equal(
      accountRoleErrorKey(new OpsApiError("conflict", 409)),
      "accountRoleSaveFailed",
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

describe("roleAssignmentFor", () => {
  it("preserves all assigned role keys including custom roles", () => {
    const joined = "2026-01-02T00:00:00Z";
    const assignment = roleAssignmentFor({
      subject: "u-1",
      display_name: "Sara",
      tier: "member",
      status: "active",
      joined_at: joined,
      roles: [
        { key: "staff", name: "Staff" },
        { key: "auditor", name: "Auditor" },
      ],
    });
    assert.deepEqual(assignment, {
      subject: "u-1",
      display_name: "Sara",
      roles: ["staff", "auditor"],
      first_seen_at: joined,
      last_seen_at: joined,
    });
  });
});
