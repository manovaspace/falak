import type { Member, RoleAssignment } from "@falak/core/api/generated";
import { errorCopyKey, type SharedRefusalKey } from "../../../shared/errors";

export type AccountRole = RoleAssignment["roles"][number];

/** Checkbox order used by the settings editor. */
export const ACCOUNT_ROLE_OPTIONS = [
  "developer",
  "admin",
  "supervisor",
  "staff",
] as const satisfies readonly AccountRole[];

export function isAdminRole(role: AccountRole): boolean {
  return role === "admin" || role === "developer";
}

/** Roles the signed-in account may assign. Admin and developer stay behind `users.admins.manage`. */
export function assignableAccountRoles(
  permissions: ReadonlySet<string>,
): AccountRole[] {
  return ACCOUNT_ROLE_OPTIONS.filter(
    (role) => !isAdminRole(role) || permissions.has("users.admins.manage"),
  );
}

export type AccountRolePolicy = {
  /** The editor opens with `users.staff.manage`, unless the target itself holds an admin role. */
  canEdit: boolean;
  /** Admin/developer options and admin targets need this, not just `users.staff.manage`. */
  canManageAdmins: boolean;
  /** True when the target holds admin/developer and the caller cannot manage admins. */
  adminTargetLocked: boolean;
};

export function accountRolePolicy(
  permissions: ReadonlySet<string>,
  currentRoles: readonly AccountRole[],
): AccountRolePolicy {
  const canAssignRoles = permissions.has("users.staff.manage");
  const canManageAdmins = permissions.has("users.admins.manage");
  const adminTargetLocked = !canManageAdmins && currentRoles.some(isAdminRole);
  return {
    canEdit: canAssignRoles && !adminTargetLocked,
    canManageAdmins,
    adminTargetLocked,
  };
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

/** The editor's account shape. Its legacy base roles are the member's role keys that name one. */
export function roleAssignmentFor(member: Member): RoleAssignment {
  const accountRoles: readonly string[] = ACCOUNT_ROLE_OPTIONS;
  return {
    subject: member.subject,
    display_name: member.display_name,
    roles: member.roles
      .map((role) => role.key)
      .filter((key): key is AccountRole => accountRoles.includes(key)),
    first_seen_at: member.joined_at,
    last_seen_at: member.joined_at,
  };
}
