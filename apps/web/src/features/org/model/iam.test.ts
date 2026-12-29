import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { OpsApiClient, OpsApiError } from "@falak/core/api/client";
import type { IamPermission, IamRole } from "@falak/core/api/generated";
import {
  AUDIT_ACTIONS,
  assignmentInput,
  assignmentScope,
  auditActionLabelKey,
  groupPermissions,
  iamErrorKey,
  permissionModule,
  permissionModuleLabelKey,
  permissionsRequireAuditReason,
  samePermissions,
  scopeValidationKey,
  visibleTenantRoles,
} from "./iam";

function perm(
  key: string,
  description: string,
  module = key.split(".")[0] || key,
): IamPermission {
  return {
    key,
    module,
    title_fa: key,
    title_en: key,
    description,
    description_fa: description,
    description_en: description,
    risk: "low",
    scopes: ["org"],
    implies: [],
    privileged: false,
  };
}

describe("permission grouping", () => {
  const catalog = [
    perm("users.staff.manage", "Assign staff roles"),
    perm("inventory.balance.read", "Read inventory balances"),
    perm("inventory.catalog.manage", "Edit the catalog"),
    perm("system.manage", "Manage system settings"),
    perm("iam.audit.read", "Read the audit log"),
  ];

  it("groups by module in alphabetical order", () => {
    const groups = groupPermissions(catalog);

    assert.deepEqual(
      groups.map((group) => group.module),
      ["iam", "inventory", "system", "users"],
    );
    assert.deepEqual(
      groups[1]?.permissions.map((permission) => permission.key),
      ["inventory.balance.read", "inventory.catalog.manage"],
    );
  });

  it("normalizes already-grouped API responses", () => {
    const groups = groupPermissions([
      {
        module: "inventory",
        permissions: [
          perm("inventory.catalog.manage", "Edit the catalog"),
          perm("inventory.balance.read", "Read inventory balances"),
        ],
      },
      {
        module: "iam",
        permissions: [perm("iam.audit.read", "Read the audit log")],
      },
    ]);

    assert.deepEqual(
      groups.map((group) => group.module),
      ["iam", "inventory"],
    );
    assert.deepEqual(
      groups[1]?.permissions.map((permission) => permission.key),
      ["inventory.balance.read", "inventory.catalog.manage"],
    );
  });

  it("keeps the API description with each permission", () => {
    const groups = groupPermissions([...catalog].reverse());
    const balance = groups
      .find((group) => group.module === "inventory")
      ?.permissions.find(
        (permission) => permission.key === "inventory.balance.read",
      );

    assert.equal(balance?.description, "Read inventory balances");
  });

  it("keeps a key without a dot in its own group", () => {
    const entry = perm("custom", "No module prefix");
    const groups = groupPermissions([entry]);

    assert.deepEqual(groups, [
      {
        module: "custom",
        permissions: [entry],
      },
    ]);
    assert.equal(permissionModule("custom"), "custom");
    assert.equal(permissionModule("inventory.catalog.manage"), "inventory");
  });

  it("only names modules the copy knows", () => {
    assert.equal(permissionModuleLabelKey("inventory"), "iamModuleInventory");
    assert.equal(permissionModuleLabelKey("finance"), "iamModuleTransactions");
    assert.equal(permissionModuleLabelKey("iam"), "iamModuleIam");
    assert.equal(permissionModuleLabelKey("structure"), "iamModuleStructure");
    assert.equal(permissionModuleLabelKey("assets"), "iamModuleAssets");
    assert.equal(permissionModuleLabelKey("sales"), "iamModuleSales");
    assert.equal(permissionModuleLabelKey("parties"), "iamModuleParties");
    assert.equal(permissionModuleLabelKey("imports"), "iamModuleImports");
    assert.equal(
      permissionModuleLabelKey("discrepancies"),
      "iamModuleDiscrepancies",
    );
    assert.equal(permissionModuleLabelKey("custom"), null);
  });
});

describe("IAM error mapping", () => {
  it("maps each named refusal by its machine code", () => {
    const cases: Array<[string, number, string]> = [
      ["role_escalation", 403, "iamErrorEscalation"],
      ["system_role", 409, "iamErrorSystemRole"],
      ["role_in_use", 409, "iamErrorRoleInUse"],
      ["last_admin", 409, "iamErrorLastAdmin"],
      ["role_exists", 409, "iamErrorRoleExists"],
      ["unknown_permission", 400, "iamErrorUnknownPermission"],
      ["invalid_role", 400, "iamErrorInvalidRole"],
      ["reason_required", 400, "iamErrorReasonRequired"],
      ["role_not_found", 404, "iamErrorNotFound"],
      ["assignment_not_found", 404, "iamErrorNotFound"],
      ["site_not_found", 404, "iamErrorSite"],
      ["location_not_found", 404, "iamErrorLocation"],
      ["invalid_scope", 400, "iamErrorInvalidScope"],
    ];

    for (const [code, status, key] of cases) {
      assert.equal(
        iamErrorKey(
          new OpsApiError(
            "a readable English sentence",
            status,
            undefined,
            code,
          ),
        ),
        key,
        code,
      );
    }
  });

  it("does not pick a named copy from the English message alone", () => {
    assert.equal(
      iamErrorKey(new OpsApiError("last_admin", 409)),
      "iamErrorSave",
    );
    assert.equal(
      iamErrorKey(new OpsApiError("location not found", 409)),
      "iamErrorSave",
    );
  });

  it("maps the API's machine codes whatever the message says", () => {
    const cases: Array<[string, string]> = [
      ["role_in_use", "iamErrorRoleInUse"],
      ["role_exists", "iamErrorRoleExists"],
      ["invalid_role", "iamErrorInvalidRole"],
      ["assignment_not_found", "iamErrorNotFound"],
    ];

    for (const [code, key] of cases) {
      assert.equal(
        iamErrorKey(
          new OpsApiError("a readable English sentence", 409, undefined, code),
        ),
        key,
        code,
      );
    }
  });

  it("maps the escalation, location and last-owner codes", () => {
    assert.equal(
      iamErrorKey(
        new OpsApiError("escalation", 403, undefined, "role_escalation"),
      ),
      "iamErrorEscalation",
    );
    assert.equal(
      iamErrorKey(
        new OpsApiError(
          "location not found",
          404,
          undefined,
          "location_not_found",
        ),
      ),
      "iamErrorLocation",
    );
    assert.equal(
      iamErrorKey(
        new OpsApiError(
          "at least one owner must remain assigned",
          409,
          undefined,
          "last_owner",
        ),
      ),
      "lastOwner",
    );
  });

  it("falls back on the status when the message is not one it knows", () => {
    assert.equal(
      iamErrorKey(new OpsApiError("insufficient permission", 403)),
      "iamErrorForbidden",
    );
    assert.equal(iamErrorKey(new OpsApiError("boom", 404)), "iamErrorNotFound");
    assert.equal(iamErrorKey(new OpsApiError("boom", 500)), "iamErrorSave");
    assert.equal(iamErrorKey(new Error("offline")), "iamErrorSave");
  });
});

describe("assignment scope selector", () => {
  it("sends no scope for a whole-organization grant", () => {
    assert.equal(assignmentScope({ kind: "organization" }), undefined);
    assert.equal(scopeValidationKey({ kind: "organization" }), null);
  });

  it("sends a site scope for a site-scoped grant", () => {
    assert.deepEqual(assignmentScope({ kind: "site", siteId: " site-1 " }), {
      type: "site",
      id: "site-1",
    });
    assert.equal(scopeValidationKey({ kind: "site", siteId: "site-1" }), null);
    assert.deepEqual(
      assignmentInput("sub-1", "supervisor", {
        kind: "site",
        siteId: "site-1",
      }),
      {
        subject: "sub-1",
        role: "supervisor",
        scope: { type: "site", id: "site-1" },
      },
    );
  });

  it("requires a site before a site-scoped grant is sent", () => {
    assert.equal(
      scopeValidationKey({ kind: "site", siteId: "   " }),
      "iamScopeSiteRequired",
    );
    assert.equal(
      assignmentInput("sub-1", "supervisor", { kind: "site", siteId: "   " }),
      null,
    );
  });

  it("sends a location scope for a scoped grant", () => {
    assert.deepEqual(
      assignmentScope({ kind: "location", locationId: "loc-1" }),
      { type: "location", id: "loc-1" },
    );
    assert.equal(
      scopeValidationKey({ kind: "location", locationId: "loc-1" }),
      null,
    );
  });

  it("requires a location before a scoped grant is sent", () => {
    assert.equal(
      scopeValidationKey({ kind: "location", locationId: "   " }),
      "iamScopeLocationRequired",
    );
  });
});

describe("audit actions", () => {
  it("lists every audited action from the API contract", () => {
    assert.deepEqual(
      [...AUDIT_ACTIONS],
      [
        "role.created",
        "role.updated",
        "role.deleted",
        "assignment.granted",
        "assignment.revoked",
        "assignment.replaced",
        "subject.first_seen",
        "module.enabled",
        "module.disabled",
        "org.provisioned",
        "assignments.removed",
      ],
    );
  });

  it("labels known actions and leaves new ones raw", () => {
    assert.equal(
      auditActionLabelKey("assignment.granted"),
      "auditActionAssignmentGranted",
    );
    assert.equal(auditActionLabelKey("role.updated"), "auditActionRoleUpdated");
    assert.equal(
      auditActionLabelKey("staff.owner.invite"),
      "auditActionStaffOwnerInvite",
    );
    assert.equal(
      auditActionLabelKey("staff.tenant.domain_retry"),
      "auditActionStaffTenantDomainRetry",
    );
    assert.equal(
      auditActionLabelKey("access.request_resolved"),
      "auditActionAccessRequestResolved",
    );
    assert.equal(auditActionLabelKey("future.action"), null);
  });
});

describe("OpsApiClient IAM operations", () => {
  function client(
    response: unknown,
    calls: Array<{ path: string; init?: RequestInit }>,
  ) {
    return new OpsApiClient(async (path, init) => {
      calls.push({ path, init });
      return new Response(JSON.stringify(response), {
        status: 200,
        headers: { "Content-Type": "application/json" },
      });
    });
  }

  it("reads the permission catalog and roles from /iam", async () => {
    const calls: Array<{ path: string; init?: RequestInit }> = [];
    const api = client([], calls);

    await api.listIamPermissions();
    await api.listIamRoles();

    assert.deepEqual(
      calls.map((call) => call.path),
      ["/iam/permissions", "/iam/roles"],
    );
    assert.equal(calls[0]?.init?.method, "GET");
  });

  it("creates a role with the key, name and permissions", async () => {
    const calls: Array<{ path: string; init?: RequestInit }> = [];
    const api = client(
      { key: "auditor", name: "Auditor", system: false, permissions: [] },
      calls,
    );

    await api.createIamRole({
      key: "auditor",
      name: "Auditor",
      permissions: ["iam.audit.read"],
    });

    assert.equal(calls[0]?.path, "/iam/roles");
    assert.equal(calls[0]?.init?.method, "POST");
    const body = calls[0]?.init?.body;
    assert.ok(body instanceof ArrayBuffer);
    assert.deepEqual(JSON.parse(new TextDecoder().decode(body)), {
      key: "auditor",
      name: "Auditor",
      permissions: ["iam.audit.read"],
    });
  });

  it("assigns a role with an optional location scope", async () => {
    const calls: Array<{ path: string; init?: RequestInit }> = [];
    const api = client(
      { id: "assignment-1", subject: "sub-1", role: "staff" },
      calls,
    );

    await api.createIamAssignment({
      subject: "sub-1",
      role: "staff",
      scope: { type: "location", id: "loc-1" },
    });

    assert.equal(calls[0]?.path, "/iam/assignments");
    assert.equal(calls[0]?.init?.method, "POST");
    const body = calls[0]?.init?.body;
    assert.ok(body instanceof ArrayBuffer);
    assert.deepEqual(JSON.parse(new TextDecoder().decode(body)), {
      subject: "sub-1",
      role: "staff",
      scope: { type: "location", id: "loc-1" },
    });
  });

  it("assigns a role with an optional site scope", async () => {
    const calls: Array<{ path: string; init?: RequestInit }> = [];
    const api = client(
      { id: "assignment-2", subject: "sub-1", role: "supervisor" },
      calls,
    );

    await api.createIamAssignment({
      subject: "sub-1",
      role: "supervisor",
      scope: { type: "site", id: "site-1" },
    });

    assert.equal(calls[0]?.path, "/iam/assignments");
    assert.equal(calls[0]?.init?.method, "POST");
    const body = calls[0]?.init?.body;
    assert.ok(body instanceof ArrayBuffer);
    assert.deepEqual(JSON.parse(new TextDecoder().decode(body)), {
      subject: "sub-1",
      role: "supervisor",
      scope: { type: "site", id: "site-1" },
    });
  });

  it("lists assignments for one subject", async () => {
    const calls: Array<{ path: string; init?: RequestInit }> = [];
    const api = client([], calls);

    await api.listIamAssignments("sub 1");

    const url = new URL(`http://api.invalid${calls[0]?.path ?? ""}`);
    assert.equal(url.pathname, "/iam/assignments");
    assert.equal(url.searchParams.get("subject"), "sub 1");
  });

  it("reads the audit log with cursor, action and subject filters", async () => {
    const calls: Array<{ path: string; init?: RequestInit }> = [];
    const api = client({ items: [], page: 1, page_size: 20, total: 0 }, calls);

    await api.listIamAudit({
      cursor: "cursor-1",
      action: "role.created",
      subject: "sub-1",
      page_size: 20,
    });

    const url = new URL(`http://api.invalid${calls[0]?.path ?? ""}`);
    assert.equal(url.pathname, "/iam/audit");
    assert.equal(url.searchParams.get("cursor"), "cursor-1");
    assert.equal(url.searchParams.get("action"), "role.created");
    assert.equal(url.searchParams.get("subject"), "sub-1");
    assert.equal(url.searchParams.get("page_size"), "20");
  });

  it("clones a role through /iam/roles/{key}/clone", async () => {
    const calls: Array<{ path: string; init?: RequestInit }> = [];
    const api = client(
      {
        key: "night_cashier",
        name: "Night cashier",
        system: false,
        permissions: [],
      },
      calls,
    );

    await api.cloneIamRole("cashier", {
      key: "night_cashier",
      name: "Night cashier",
    });

    assert.equal(calls[0]?.path, "/iam/roles/cashier/clone");
    assert.equal(calls[0]?.init?.method, "POST");
    const body = calls[0]?.init?.body;
    assert.ok(body instanceof ArrayBuffer);
    assert.deepEqual(JSON.parse(new TextDecoder().decode(body)), {
      key: "night_cashier",
      name: "Night cashier",
    });
  });

  it("deletes a role with optional move_to and reason query params", async () => {
    const calls: Array<{ path: string; init?: RequestInit }> = [];
    const api = new OpsApiClient(async (path, init) => {
      calls.push({ path, init });
      return new Response(null, { status: 204 });
    });

    await api.deleteIamRole("branch_cashier");
    await api.deleteIamRole("branch_cashier", "cashier", "  retired role  ");

    assert.equal(calls[0]?.path, "/iam/roles/branch_cashier");
    assert.equal(calls[0]?.init?.method, "DELETE");
    const url = new URL(`http://api.invalid${calls[1]?.path ?? ""}`);
    assert.equal(url.pathname, "/iam/roles/branch_cashier");
    assert.equal(url.searchParams.get("move_to"), "cashier");
    assert.equal(url.searchParams.get("reason"), "retired role");
    assert.equal(calls[1]?.init?.method, "DELETE");
  });
});

describe("iamErrorKey shared refusals", () => {
  it("names a suspended subscription instead of a generic save failure", () => {
    assert.equal(
      iamErrorKey(
        new OpsApiError(
          "English text",
          402,
          undefined,
          "subscription_suspended",
        ),
      ),
      "subscriptionSuspendedError",
    );
  });
});

describe("samePermissions", () => {
  it("ignores order and duplicates", () => {
    assert.equal(
      samePermissions(["b.read", "a.read", "a.read"], ["a.read", "b.read"]),
      true,
    );
  });

  it("detects a different permission set of the same size", () => {
    assert.equal(
      samePermissions(["a.read", "a.write"], ["a.read", "b.read"]),
      false,
    );
  });

  it("detects a length mismatch after dropping duplicates", () => {
    assert.equal(samePermissions(["a.read", "b.read"], ["a.read"]), false);
  });

  it("treats two empty lists as the same", () => {
    assert.equal(samePermissions([], []), true);
    assert.equal(samePermissions([], ["a.read"]), false);
  });
});

describe("visibleTenantRoles", () => {
  it("drops only the developer role", () => {
    const role = (key: string): IamRole => ({
      key,
      name: key,
      system: true,
      permissions: [],
    });
    assert.deepEqual(
      visibleTenantRoles([role("developer"), role("owner"), role("staff")]).map(
        (entry) => entry.key,
      ),
      ["owner", "staff"],
    );
    assert.deepEqual(visibleTenantRoles([]), []);
  });
});

describe("permissionsRequireAuditReason", () => {
  const catalog: IamPermission[] = [
    perm("finance.entries.read", "Read entries"),
    {
      ...perm("finance.periods.reopen", "Reopen periods"),
      risk: "high",
    },
    {
      ...perm("iam.roles.manage", "Manage roles"),
      risk: "critical",
    },
    {
      ...perm("wrapper.action", "Implies high risk"),
      implies: ["finance.periods.reopen"],
    },
  ];

  it("returns false for low/medium permissions only", () => {
    assert.equal(
      permissionsRequireAuditReason(["finance.entries.read"], catalog),
      false,
    );
    assert.equal(permissionsRequireAuditReason([], catalog), false);
  });

  it("returns true for direct high or critical permissions", () => {
    assert.equal(
      permissionsRequireAuditReason(["finance.periods.reopen"], catalog),
      true,
    );
    assert.equal(
      permissionsRequireAuditReason(["iam.roles.manage"], catalog),
      true,
    );
  });

  it("returns true when an implied permission is high or critical", () => {
    assert.equal(
      permissionsRequireAuditReason(["wrapper.action"], catalog),
      true,
    );
  });
});
