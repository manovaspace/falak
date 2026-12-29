import type {
  IamAssignment,
  IamAssignmentInput,
  IamAuditEntry,
  IamPermission,
  IamPermissionGroup,
  IamRole,
  RoleAssignmentScope,
} from "@falak/core/api/generated";
import type { MessageKey } from "../../../lib/i18n";
import { systemRoleLabelKey } from "../../../lib/members";
import { errorCopyKey } from "../../../shared/errors";

export type PermissionGroup = IamPermissionGroup;

/** The module segment of a permission key; a key without a dot is its own module. */
export function permissionModule(key: string): string {
  const [module] = key.split(".");
  return module?.trim() || key;
}

/**
 * Normalizes the module-grouped permission catalog returned by the API so
 * module order and key order inside each group stay deterministic. Also
 * accepts a flat permission list for caller/test convenience.
 */
export function groupPermissions(
  input: readonly IamPermissionGroup[] | readonly IamPermission[],
): PermissionGroup[] {
  if (input.length === 0) return [];
  const first = input[0];
  if (first && "permissions" in first) {
    return [...(input as readonly IamPermissionGroup[])]
      .sort((left, right) => left.module.localeCompare(right.module))
      .map((group) => ({
        module: group.module,
        permissions: [...group.permissions].sort((left, right) =>
          left.key.localeCompare(right.key),
        ),
      }));
  }
  const groups = new Map<string, IamPermission[]>();
  const sorted = [...(input as readonly IamPermission[])].sort((left, right) =>
    left.key.localeCompare(right.key),
  );
  for (const permission of sorted) {
    const module =
      permission.module?.trim() || permissionModule(permission.key);
    const bucket = groups.get(module);
    if (bucket) bucket.push(permission);
    else groups.set(module, [permission]);
  }
  return [...groups]
    .sort(([left], [right]) => left.localeCompare(right))
    .map(([module, entries]) => ({
      module,
      permissions: entries,
    }));
}

const MODULE_LABEL_KEYS: Record<string, MessageKey> = {
  inventory: "iamModuleInventory",
  movements: "iamModuleMovements",
  transactions: "iamModuleTransactions",
  finance: "iamModuleTransactions",
  users: "iamModuleUsers",
  iam: "iamModuleIam",
  structure: "iamModuleStructure",
  system: "iamModuleSystem",
  settings: "iamModuleSettings",
  reports: "iamModuleReports",
  people: "iamModulePeople",
  assets: "iamModuleAssets",
  sales: "iamModuleSales",
  parties: "iamModuleParties",
  imports: "iamModuleImports",
  discrepancies: "iamModuleDiscrepancies",
};

/** Copy key for a known module, or null so the caller can show the raw name. */
export function permissionModuleLabelKey(module: string): MessageKey | null {
  return MODULE_LABEL_KEYS[module] ?? null;
}

/** Actions the API audits, newest first in the log. */
export const AUDIT_ACTIONS = [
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
] as const;

export type AuditAction = (typeof AUDIT_ACTIONS)[number];

const AUDIT_ACTION_LABEL_KEYS: Record<string, MessageKey> = {
  "role.created": "auditActionRoleCreated",
  "role.updated": "auditActionRoleUpdated",
  "role.deleted": "auditActionRoleDeleted",
  "assignment.granted": "auditActionAssignmentGranted",
  "assignment.revoked": "auditActionAssignmentRevoked",
  "assignment.replaced": "auditActionAssignmentReplaced",
  "subject.first_seen": "auditActionSubjectFirstSeen",
  "module.enabled": "auditActionModuleEnabled",
  "module.disabled": "auditActionModuleDisabled",
  "org.provisioned": "auditActionOrgProvisioned",
  "assignments.removed": "auditActionAssignmentsRemoved",
  "staff.tenant.create": "auditActionStaffTenantCreate",
  "staff.owner.invite": "auditActionStaffOwnerInvite",
  "staff.tenant.domain_retry": "auditActionStaffTenantDomainRetry",
  "access.request_resolved": "auditActionAccessRequestResolved",
};

/** Copy key for a known audit action, or null so the caller can show the raw action. */
export function auditActionLabelKey(action: string): MessageKey | null {
  return AUDIT_ACTION_LABEL_KEYS[action] ?? null;
}

const IAM_CODE_KEYS = new Map<string, MessageKey>([
  ["system_role", "iamErrorSystemRole"],
  ["role_in_use", "iamErrorRoleInUse"],
  ["last_admin", "iamErrorLastAdmin"],
  ["role_exists", "iamErrorRoleExists"],
  ["unknown_permission", "iamErrorUnknownPermission"],
  ["invalid_role", "iamErrorInvalidRole"],
  ["reason_required", "iamErrorReasonRequired"],
  ["role_not_found", "iamErrorNotFound"],
  ["assignment_not_found", "iamErrorNotFound"],
  ["role_escalation", "iamErrorEscalation"],
  ["site_not_found", "iamErrorSite"],
  ["location_not_found", "iamErrorLocation"],
  ["invalid_scope", "iamErrorInvalidScope"],
  ["last_owner", "lastOwner"],
]);

export const IAM_ERROR_OPTIONS = {
  codes: IAM_CODE_KEYS,
  status: { 403: "iamErrorForbidden", 404: "iamErrorNotFound" },
  fallback: "iamErrorSave",
} as const satisfies {
  codes: ReadonlyMap<string, MessageKey>;
  status: Readonly<Record<number, MessageKey>>;
  fallback: MessageKey;
};

/**
 * API refusals carry a stable machine message. The UI maps those to copy and
 * never shows the server's English text.
 */
export function iamErrorKey(error: unknown): MessageKey {
  return errorCopyKey<MessageKey>(error, IAM_ERROR_OPTIONS);
}

/** Whole-organization grant, or one role at one site or location. */
export type AssignmentScopeChoice =
  | { kind: "organization" }
  | { kind: "site"; siteId: string }
  | { kind: "location"; locationId: string };

/** The request body's scope field; an organization grant sends none. */
export function assignmentScope(
  choice: AssignmentScopeChoice,
): RoleAssignmentScope | undefined {
  if (choice.kind === "organization") return undefined;
  if (choice.kind === "site") {
    return { type: "site", id: choice.siteId.trim() };
  }
  return { type: "location", id: choice.locationId.trim() };
}

/** Copy key for an incomplete scope choice, or null when it may be sent. */
export function scopeValidationKey(
  choice: AssignmentScopeChoice,
): MessageKey | null {
  if (choice.kind === "site" && !choice.siteId.trim()) {
    return "iamScopeSiteRequired";
  }
  if (choice.kind === "location" && !choice.locationId.trim()) {
    return "iamScopeLocationRequired";
  }
  return null;
}

export type SiteOption = { id: string; name: string; active: boolean };

/** One grant body, validated before it leaves the form. */
export function assignmentInput(
  subject: string,
  role: string,
  choice: AssignmentScopeChoice,
): IamAssignmentInput | null {
  const trimmedRole = role.trim();
  if (!trimmedRole || scopeValidationKey(choice) !== null) return null;
  return {
    subject,
    role: trimmedRole,
    scope: assignmentScope(choice),
  };
}

/** Full audit pages flattened for the log table. */
export function auditEntries(
  pages: ReadonlyArray<{ items: IamAuditEntry[] }>,
): IamAuditEntry[] {
  return pages.flatMap((page) => page.items);
}

/** Role name for a key, falling back to the key while roles load or after deletion. */
export function roleName(roles: readonly IamRole[], key: string): string {
  return roles.find((role) => role.key === key)?.name ?? key;
}

/**
 * Display label for a role key: the translated system role label, else the
 * role's own name (custom roles), else the key.
 */
export function roleDisplayName(
  roles: readonly IamRole[],
  key: string,
  t: (key: MessageKey) => string,
): string {
  const labelKey = systemRoleLabelKey(key);
  if (labelKey) return t(labelKey);
  return roleName(roles, key);
}

export type {
  IamAssignment,
  IamAuditEntry,
  IamPermission,
  IamPermissionGroup,
  IamRole,
};

/** Role keys follow the API's identifier rule: a letter, then a-z, 0-9, dot, dash, underscore. */
export const ROLE_KEY_PATTERN = /^[a-z][a-z0-9_.-]*$/;

/** Filters out the Manova-only developer role from tenant role views. */
export function visibleTenantRoles(roles: readonly IamRole[]): IamRole[] {
  return roles.filter((role) => role.key !== "developer");
}

/** True when both lists hold the same permission keys, ignoring order and duplicates. */
export function samePermissions(
  left: readonly string[],
  right: readonly string[],
): boolean {
  const a = [...new Set(left)].sort();
  const b = [...new Set(right)].sort();
  return a.length === b.length && a.every((value, index) => value === b[index]);
}

/**
 * Matches the API rule: a role change touching any high or critical permission
 * (directly or through one-level implies) requires a non-empty audit reason.
 */
export function permissionsRequireAuditReason(
  permissions: readonly string[],
  catalog: readonly IamPermission[],
): boolean {
  if (permissions.length === 0 || catalog.length === 0) return false;
  const byKey = new Map(catalog.map((entry) => [entry.key, entry]));
  for (const key of permissions) {
    const spec = byKey.get(key);
    if (!spec) continue;
    if (spec.risk === "high" || spec.risk === "critical") return true;
    for (const implied of spec.implies) {
      const impliedSpec = byKey.get(implied);
      if (
        impliedSpec &&
        (impliedSpec.risk === "high" || impliedSpec.risk === "critical")
      ) {
        return true;
      }
    }
  }
  return false;
}
