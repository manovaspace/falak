"use client";

import { apiErrorCode } from "@falak/core";
import type {
  IamAssignment,
  IamAssignmentInput,
  IamAuditEntry,
  IamPermission,
  IamRole,
  IamRoleInput,
  RoleAssignmentScope,
} from "@falak/core/api/generated";
import {
  type QueryClient,
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { OpsApiError, opsApi } from "../api";
import type { MessageKey } from "../i18n";
import { accountKeys } from "./accounts";

/** Audit rows per request; the API caps any page at 100. */
export const IAM_AUDIT_PAGE_SIZE = 20;

export const iamKeys = {
  all: ["iam"] as const,
  permissions: ["iam", "permissions"] as const,
  roles: ["iam", "roles"] as const,
  assignmentsAll: ["iam", "assignments"] as const,
  assignments: (subject: string) => ["iam", "assignments", subject] as const,
  auditAll: ["iam", "audit"] as const,
  audit: (action: string, subject: string) =>
    ["iam", "audit", action, subject] as const,
};

/** Every access write changes the audit log and may change the account list. */
function invalidateAccess(client: QueryClient) {
  return Promise.all([
    client.invalidateQueries({ queryKey: iamKeys.roles }),
    client.invalidateQueries({ queryKey: iamKeys.assignmentsAll }),
    client.invalidateQueries({ queryKey: iamKeys.auditAll }),
    client.invalidateQueries({ queryKey: accountKeys.list }),
  ]);
}

export type PermissionGroup = {
  /** First segment of the permission key, for example `inventory`. */
  module: string;
  permissions: IamPermission[];
};

/** The module segment of a permission key; a key without a dot is its own module. */
export function permissionModule(key: string): string {
  const [module] = key.split(".");
  return module?.trim() || key;
}

/**
 * Groups the permission catalog by module and sorts each group by key, so the
 * editor stays stable no matter what order the API returns.
 */
export function groupPermissions(
  permissions: readonly IamPermission[],
): PermissionGroup[] {
  const groups = new Map<string, IamPermission[]>();
  const sorted = [...permissions].sort((left, right) =>
    left.key.localeCompare(right.key),
  );
  for (const permission of sorted) {
    const module = permissionModule(permission.key);
    const bucket = groups.get(module);
    if (bucket) bucket.push(permission);
    else groups.set(module, [permission]);
  }
  return [...groups].map(([module, entries]) => ({
    module,
    permissions: entries,
  }));
}

const MODULE_LABEL_KEYS: Record<string, MessageKey> = {
  inventory: "iamModuleInventory",
  movements: "iamModuleMovements",
  receipts: "iamModuleReceipts",
  users: "iamModuleUsers",
  iam: "iamModuleIam",
  system: "iamModuleSystem",
  settings: "iamModuleSettings",
  reports: "iamModuleReports",
  people: "iamModulePeople",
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
  ["role_not_found", "iamErrorNotFound"],
  ["assignment_not_found", "iamErrorNotFound"],
  ["role_escalation", "iamErrorEscalation"],
  ["location_not_found", "iamErrorLocation"],
  ["last_owner", "lastOwner"],
]);

/**
 * API refusals carry a stable machine message. The UI maps those to copy and
 * never shows the server's English text.
 */
export function iamErrorKey(error: unknown): MessageKey {
  const status = error instanceof OpsApiError ? error.status : 0;
  const code = apiErrorCode(error);
  // Code first; text fallback for APIs deployed before codes (remove after the next demo deploy).
  const byCode = code ? IAM_CODE_KEYS.get(code) : undefined;
  if (byCode) return byCode;
  const message =
    error instanceof OpsApiError ? error.message.trim().toLowerCase() : "";
  switch (message) {
    case "escalation":
      return "iamErrorEscalation";
    case "system_role":
      return "iamErrorSystemRole";
    case "role_in_use":
      return "iamErrorRoleInUse";
    case "last_admin":
      return "iamErrorLastAdmin";
    case "role_exists":
      return "iamErrorRoleExists";
    case "unknown_permission":
      return "iamErrorUnknownPermission";
    case "invalid_role":
    case "invalid role body":
    case "name or permissions is required":
      return "iamErrorInvalidRole";
    case "role_not_found":
    case "assignment_not_found":
    case "invalid role identifier":
      return "iamErrorNotFound";
    case "location not found":
      return "iamErrorLocation";
    default:
      if (status === 403) return "iamErrorForbidden";
      if (status === 404) return "iamErrorNotFound";
      return "iamErrorSave";
  }
}

/** Whole-organization grant, or one role at one location. */
export type AssignmentScopeChoice =
  | { kind: "organization" }
  | { kind: "location"; locationId: string };

/** The request body's scope field; an organization grant sends none. */
export function assignmentScope(
  choice: AssignmentScopeChoice,
): RoleAssignmentScope | undefined {
  if (choice.kind === "organization") return undefined;
  return { type: "location", id: choice.locationId.trim() };
}

/** Copy key for an incomplete scope choice, or null when it may be sent. */
export function scopeValidationKey(
  choice: AssignmentScopeChoice,
): MessageKey | null {
  if (choice.kind === "location" && !choice.locationId.trim()) {
    return "iamScopeLocationRequired";
  }
  return null;
}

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

export function useIamPermissions(enabled = true) {
  return useQuery({
    queryKey: iamKeys.permissions,
    queryFn: () => opsApi.listIamPermissions(),
    enabled,
    staleTime: 5 * 60_000,
  });
}

export function useIamRoles(enabled = true) {
  return useQuery({
    queryKey: iamKeys.roles,
    queryFn: () => opsApi.listIamRoles(),
    enabled,
  });
}

export function useCreateIamRole() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: IamRoleInput) => opsApi.createIamRole(input),
    onSuccess: () => invalidateAccess(client),
  });
}

export function useUpdateIamRole() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ key, input }: { key: string; input: IamRoleInput }) =>
      opsApi.updateIamRole(key, {
        name: input.name,
        permissions: input.permissions,
      }),
    onSuccess: () => invalidateAccess(client),
  });
}

export function useDeleteIamRole() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (key: string) => opsApi.deleteIamRole(key),
    onSuccess: () => invalidateAccess(client),
  });
}

/** Grants for one subject; disabled until a subject is chosen. */
export function useIamAssignments(subject: string | null, enabled = true) {
  return useQuery({
    queryKey: iamKeys.assignments(subject ?? ""),
    queryFn: () => opsApi.listIamAssignments(subject ?? ""),
    enabled: enabled && Boolean(subject),
  });
}

export function useCreateIamAssignment() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: IamAssignmentInput) =>
      opsApi.createIamAssignment(input),
    onSuccess: () => invalidateAccess(client),
  });
}

export function useDeleteIamAssignment() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => opsApi.deleteIamAssignment(id),
    onSuccess: () => invalidateAccess(client),
  });
}

/**
 * One audit page set, filtered by action and subject. The next page is fetched
 * with the cursor the API returned, so new rows never shift the list.
 */
export function useIamAudit({
  action,
  subject,
  enabled = true,
}: {
  action?: string;
  subject?: string;
  enabled?: boolean;
}) {
  const normalizedSubject = subject?.trim() ?? "";
  return useInfiniteQuery({
    queryKey: iamKeys.audit(action ?? "", normalizedSubject),
    queryFn: ({ pageParam }) =>
      opsApi.listIamAudit({
        cursor: pageParam,
        action: action || undefined,
        subject: normalizedSubject || undefined,
        page_size: IAM_AUDIT_PAGE_SIZE,
      }),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => last.next_cursor,
    enabled,
  });
}

export type { IamAssignment, IamAuditEntry, IamPermission, IamRole };
