import type { Member, RoleAssignment } from "@falak/core/api/generated";
import { errorCopyKey, type SharedRefusalKey } from "../../../shared/errors";

export type AccountRole = RoleAssignment["roles"][number];

export function isAdminRole(role: string): boolean {
  return role === "owner" || role === "admin" || role === "developer";
}

/** Copy key for a failed role write; the raw server message stays out of the UI. */
export type AccountRoleErrorKey =
  | "accountRoleForbidden"
  | "accountRoleLastAdmin"
  | "accountRoleSaveFailed"
  | "lastOwner";

const ACCOUNT_ROLE_CODE_KEYS = new Map<string, AccountRoleErrorKey>([
  ["role_escalation", "accountRoleForbidden"],
  ["admin_role_forbidden", "accountRoleForbidden"],
  ["admin_assignment_forbidden", "accountRoleForbidden"],
  ["last_admin", "accountRoleLastAdmin"],
  ["last_owner", "lastOwner"],
]);

export function accountRoleErrorKey(
  error: unknown,
): AccountRoleErrorKey | SharedRefusalKey {
  return errorCopyKey(error, {
    codes: ACCOUNT_ROLE_CODE_KEYS,
    status: { 403: "accountRoleForbidden" },
    fallback: "accountRoleSaveFailed",
  });
}

/** The editor's account shape, preserving all assigned role keys. */
export function roleAssignmentFor(member: Member): RoleAssignment {
  return {
    subject: member.subject,
    display_name: member.display_name,
    roles: member.roles.map((role) => role.key) as AccountRole[],
    first_seen_at: member.joined_at,
    last_seen_at: member.joined_at,
  };
}
