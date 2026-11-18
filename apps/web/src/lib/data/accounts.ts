"use client";

import type { RoleAssignment } from "@falak/core/api/generated";
import {
  type QueryClient,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { OpsApiError, opsApi } from "../api";
import { expenseKeys } from "./expenses";
import { inventoryKeys } from "./inventory";

export const accountKeys = {
  all: ["accounts"] as const,
  list: ["accounts", "list"] as const,
};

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
  | "accountRoleSaveFailed";

export function accountRoleErrorKey(error: unknown): AccountRoleErrorKey {
  if (error instanceof OpsApiError) {
    if (error.status === 403) return "accountRoleForbidden";
    if (error.status === 409) return "accountRoleLastAdmin";
  }
  return "accountRoleSaveFailed";
}

/** Accounts for the admin settings list. Needs `users.staff.manage`; the first page holds up to 100 accounts. */
export function useAccounts(enabled: boolean) {
  return useQuery({
    queryKey: accountKeys.list,
    queryFn: () => opsApi.listRoleAssignments({ page_size: 100 }),
    enabled,
  });
}

/** Mutation options shared by the hook and its test. */
export function accountNameMutationOptions(client: QueryClient) {
  return {
    mutationFn: ({ subject, name }: { subject: string; name: string }) =>
      opsApi.updateAccountDisplayName(subject, name),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: accountKeys.all });
      void client.invalidateQueries({ queryKey: expenseKeys.all });
      void client.invalidateQueries({ queryKey: inventoryKeys.movements });
      void client.invalidateQueries({ queryKey: inventoryKeys.operators });
    },
  };
}

/** Saves another account's name. Names are shown across expenses and history, so those caches are refreshed too. */
export function useUpdateAccountName() {
  const client = useQueryClient();
  return useMutation(accountNameMutationOptions(client));
}

/** Mutation options shared by the hook and its test. */
export function accountRolesMutationOptions(client: QueryClient) {
  return {
    mutationFn: ({
      subject,
      roles,
    }: {
      subject: string;
      roles: AccountRole[];
    }) => opsApi.updateAccountRoles(subject, roles),
    onSuccess: () => client.invalidateQueries({ queryKey: accountKeys.list }),
  };
}

/** Replaces an account's roles; the account list refetches with the saved assignment. */
export function useUpdateAccountRoles() {
  const client = useQueryClient();
  return useMutation(accountRolesMutationOptions(client));
}
