import type { Member } from "@falak/core/api/generated";
import type { MessageKey } from "../i18n";

/** Organization tiers, least to most privileged. */
export type MemberTier = Member["tier"];

export const MEMBER_TIERS: readonly MemberTier[] = ["member", "admin", "owner"];

/** Rows per page in the members list. */
export const MEMBER_PAGE_SIZE = 20;

/** The API caps `page_size` at 100, so full scans read in pages of that size. */
export const MEMBER_SCAN_PAGE_SIZE = 100;

/** Longest search the API accepts, counted in characters. */
export const MEMBER_SEARCH_MAX = 200;

export type MemberFilter = {
  tier: "all" | MemberTier;
  status: "all" | "active" | "suspended";
};

export const DEFAULT_MEMBER_FILTER: MemberFilter = {
  tier: "all",
  status: "all",
};

/** How many filter groups are narrowed; `all` does not count. */
export function memberFilterCount(filter: MemberFilter): number {
  return (filter.tier === "all" ? 0 : 1) + (filter.status === "all" ? 0 : 1);
}

/** Tiers a caller may invite with. Admin and owner are offered only to an owner. */
export function invitableTiers(caller: MemberTier | null): MemberTier[] {
  if (caller === "owner") return [...MEMBER_TIERS];
  if (caller === "admin") return ["member"];
  return [];
}

/** Tiers a caller may move a member to. Only an owner changes tiers. */
export function tierChangeOptions(
  caller: MemberTier | null,
  target: MemberTier,
): MemberTier[] {
  if (caller !== "owner") return [];
  return MEMBER_TIERS.filter((tier) => tier !== target);
}

/** Whether the caller may suspend or remove a member of this tier. Admins act on plain members only. */
export function canManageMember(
  caller: MemberTier | null,
  target: MemberTier,
): boolean {
  if (caller === "owner") return true;
  return caller === "admin" && target === "member";
}

export type MemberRowActions = {
  tierOptions: MemberTier[];
  suspend: boolean;
  reactivate: boolean;
  remove: boolean;
};

/**
 * The row actions a caller gets. Nobody changes their own tier, suspends,
 * reactivates or removes themselves here. A suspended member gets reactivate
 * instead of suspend; an active one gets suspend. Owners act on anyone, admins
 * on plain members only (canManageMember).
 */
export function memberRowActions(input: {
  caller: MemberTier | null;
  target: Member;
  self: string | null;
}): MemberRowActions {
  const { caller, target, self } = input;
  if (self !== null && target.subject === self) {
    return {
      tierOptions: [],
      suspend: false,
      reactivate: false,
      remove: false,
    };
  }
  const manage = canManageMember(caller, target.tier);
  return {
    tierOptions: tierChangeOptions(caller, target.tier),
    suspend: manage && target.status === "active",
    reactivate: manage && target.status === "suspended",
    remove: manage,
  };
}

export function memberTierLabelKey(tier: MemberTier): MessageKey {
  if (tier === "owner") return "memberTierOwner";
  if (tier === "admin") return "memberTierAdmin";
  return "memberTierMember";
}

export function memberStatusLabelKey(status: string): MessageKey {
  if (status === "active") return "active";
  if (status === "suspended") return "memberStatusSuspended";
  return "memberStatusUnknown";
}

const SYSTEM_ROLE_LABEL_KEYS: ReadonlyMap<string, MessageKey> = new Map([
  ["owner", "roleOwner"],
  ["admin", "admin"],
  ["developer", "developer"],
  ["site_manager", "roleSiteManager"],
  ["accountant", "roleAccountant"],
  ["cashier", "roleCashier"],
  ["supervisor", "supervisor"],
  ["staff", "staff"],
  ["mcp_user", "roleMcpUser"],
]);

/**
 * The translated label key for one of the eight system roles, matched on the
 * trimmed, lower-cased key or name. Null for anything else, so a custom role
 * keeps its own name.
 */
export function systemRoleLabelKey(roleKeyOrName: string): MessageKey | null {
  return SYSTEM_ROLE_LABEL_KEYS.get(roleKeyOrName.trim().toLowerCase()) ?? null;
}

/** Display label for one role key, preferring roleNames, then translated system role, then raw key. */
export function roleLabel(
  roleKey: string,
  t: (key: MessageKey) => string,
  roleNames?: ReadonlyMap<string, string>,
): string {
  const custom = roleNames?.get(roleKey);
  if (custom) return custom;
  const labelKey = systemRoleLabelKey(roleKey);
  return labelKey ? t(labelKey) : roleKey;
}

/** Joined display labels for all roles in a session. */
export function sessionRoleLabels(
  roles: readonly string[],
  t: (key: MessageKey) => string,
  roleNames?: ReadonlyMap<string, string>,
  fallbackRole?: string,
): string {
  const effective =
    roles.length > 0 ? roles : fallbackRole ? [fallbackRole] : [];
  return effective
    .map((key) => roleLabel(key, t, roleNames))
    .join(t("listSeparator"));
}
