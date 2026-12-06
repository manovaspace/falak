import { apiErrorCode, OpsApiError } from "@falak/core";
import type { Member, MemberInvite } from "@falak/core/api/generated";
import { toLatinNumerals, toPersianNumerals } from "../shared/numerals";
import { type Locale, type MessageKey, messages } from "./i18n";

/** Organization tiers, least to most privileged. */
export type MemberTier = Member["tier"];

export const MEMBER_TIERS: readonly MemberTier[] = ["member", "admin", "owner"];

/** Rows per page in the members list. */
export const MEMBER_PAGE_SIZE = 20;

/** The API caps `page_size` at 100, so full scans read in pages of that size. */
export const MEMBER_SCAN_PAGE_SIZE = 100;

/** Longest search the API accepts, counted in characters. */
export const MEMBER_SEARCH_MAX = 200;

/** Longest email the invite form accepts. */
const INVITE_EMAIL_MAX = 320;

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

/** The API's invite path: the acceptance page, with the token in the fragment. */
const INVITE_PATH_PREFIX = "/invite#";

/**
 * The full acceptance link: the API's `invite_path` (`/invite#<token>`) joined
 * to the origin the page is served from, the fragment kept. The token is never
 * sent to a server with the link. Null when the API sent no usable invite path.
 */
export function inviteLinkFor(
  origin: string,
  invitePath: string | null | undefined,
): string | null {
  const path = invitePath?.trim() ?? "";
  if (
    !path.startsWith(INVITE_PATH_PREFIX) ||
    path.length === INVITE_PATH_PREFIX.length
  ) {
    return null;
  }
  try {
    return new URL(path, origin).toString();
  } catch {
    return null;
  }
}

/** What the members screen was doing when a request failed. */
export type MemberOperation =
  | "list"
  | "invite"
  | "resend"
  | "revoke"
  | "tier"
  | "suspend"
  | "reactivate"
  | "remove";

export type MemberErrorContext = {
  action: MemberOperation;
  /** Read when the failure happens, so a request that died offline gets offline copy. */
  online: boolean;
};

function isInviteAction(action: MemberOperation): boolean {
  return action === "invite" || action === "resend";
}

function lastOwnerKey(action: MemberOperation): MessageKey {
  if (action === "tier") return "memberErrorLastOwnerTier";
  if (action === "suspend") return "memberErrorLastOwnerSuspend";
  return "lastOwner";
}

/**
 * Localized copy for a failed members request. Named refusals are matched by
 * their machine code only; the English message is never read or shown. Status
 * families (transport, session, rate limit, server, 403, 404, 409, 400) pick the
 * remaining copy. An unknown refusal says so, instead of a generic failure.
 */
export function memberErrorKey(
  error: unknown,
  context: MemberErrorContext,
): MessageKey {
  if (!(error instanceof OpsApiError)) {
    if (error instanceof TypeError) {
      return context.online ? "networkError" : "offlineError";
    }
    return "memberErrorFailed";
  }
  const { status } = error;
  const code = apiErrorCode(error);
  if (code === "last_owner") return lastOwnerKey(context.action);
  if (code === "invalid_tier") return "memberErrorTier";
  if (code === "invalid_contact") return "memberErrorContact";
  if (code === "invite_expired") return "memberErrorExpired";
  if (code === "role_required") return "memberErrorRoleRequired";
  if (code === "plan_limit_reached" && isInviteAction(context.action)) {
    return "memberErrorSeatsFull";
  }
  if (code === "not_owner") return "memberErrorNotOwner";
  if (code === "session_expired") return "memberErrorSession";
  if (status === 0) return context.online ? "networkError" : "offlineError";
  if (status === 401) return "memberErrorSession";
  if (status === 429) return "memberErrorRateLimited";
  if (status >= 500) return "memberErrorUnavailable";
  if (status === 403) return "memberErrorForbidden";
  if (status === 404) return "memberErrorNotFound";
  if (status === 409) {
    if (isInviteAction(context.action)) {
      return "memberErrorAlreadyInvited";
    }
    return "memberErrorConflict";
  }
  if (status === 400) return "memberErrorInvalid";
  return "memberErrorRejected";
}

/** One server page request. The search is left out when it is empty. */
export type MemberPageQuery = { q?: string; page: number; page_size: number };

export type MemberListPlan =
  | { mode: "page"; query: MemberPageQuery }
  | { mode: "scan"; q: string };

/** Trims a search and caps it at the API's limit, counting characters. */
export function memberSearchText(raw: string): string {
  return Array.from(raw.trim()).slice(0, MEMBER_SEARCH_MAX).join("");
}

/**
 * How the list is fetched. The API filters by search only. Without a tier or
 * status filter it pages the search itself. With one, the caller reads every
 * page of the search and filters and pages the result locally, so the counts
 * and the pages stay right.
 */
export function memberListPlan(input: {
  search: string;
  page: number;
  filter: MemberFilter;
}): MemberListPlan {
  const q = memberSearchText(input.search);
  if (input.filter.tier !== "all" || input.filter.status !== "all") {
    return { mode: "scan", q };
  }
  return {
    mode: "page",
    query: {
      ...(q ? { q } : {}),
      page: Math.max(1, input.page),
      page_size: MEMBER_PAGE_SIZE,
    },
  };
}

/** Members that match the tier and status filters, in the API's order. */
export function filterMembers(
  members: readonly Member[],
  filter: MemberFilter,
): Member[] {
  return members.filter(
    (member) =>
      (filter.tier === "all" || member.tier === filter.tier) &&
      (filter.status === "all" || member.status === filter.status),
  );
}

export type MemberPageSlice = {
  items: Member[];
  page: number;
  pageCount: number;
  total: number;
};

/** One page of a locally held list. The page number is clamped to the last page. */
export function paginateMembers(
  members: readonly Member[],
  page: number,
  pageSize: number = MEMBER_PAGE_SIZE,
): MemberPageSlice {
  const total = members.length;
  const pageCount = Math.max(1, Math.ceil(total / pageSize));
  const current = Math.min(Math.max(1, page), pageCount);
  const start = (current - 1) * pageSize;
  return {
    items: members.slice(start, start + pageSize),
    page: current,
    pageCount,
    total,
  };
}

export type InviteState = "pending" | "expired" | "accepted" | "revoked";

const REVOKED_INVITE_STATUSES = new Set([
  "cancelled",
  "canceled",
  "declined",
  "revoked",
]);

/**
 * What the API's own words say about an invitation, ignoring the clock. The
 * API does not document its status words, so only the words listed here finish
 * an invite; an unknown word stays `pending` rather than being guessed at.
 */
function reportedInviteState(invite: MemberInvite): InviteState {
  const status = invite.status.trim().toLowerCase();
  if (invite.accepted_at || status === "accepted" || status === "used") {
    return "accepted";
  }
  if (REVOKED_INVITE_STATUSES.has(status)) return "revoked";
  if (status === "expired") return "expired";
  return "pending";
}

/**
 * Where an invitation stands at `now`: the reported state, except that a
 * pending invite whose expiry time has passed is `expired`. An expiry time that
 * does not parse is treated as not expired.
 */
export function inviteState(
  invite: MemberInvite,
  now: Date = new Date(),
): InviteState {
  const reported = reportedInviteState(invite);
  if (reported !== "pending" || !invite.expires_at) return reported;
  const expiresAt = Date.parse(invite.expires_at);
  return !Number.isNaN(expiresAt) && expiresAt < now.getTime()
    ? "expired"
    : "pending";
}

/**
 * Invitations that are still open or have run out. One whose time has run out stays
 * in this list, because it can still be resent or revoked; `inviteState` tells
 * the two apart for display.
 */
export function isPendingInvite(invite: MemberInvite): boolean {
  const state = reportedInviteState(invite);
  return state === "pending" || state === "expired";
}

/**
 * Pending invitations first, then the expired ones, each group in the order
 * the API gave. Returns a new array.
 */
export function sortPendingInvites(
  invites: readonly MemberInvite[],
  now: Date = new Date(),
): MemberInvite[] {
  const rank = (invite: MemberInvite) =>
    inviteState(invite, now) === "expired" ? 1 : 0;
  return invites
    .map((invite, index) => ({ invite, index }))
    .sort((a, b) => rank(a.invite) - rank(b.invite) || a.index - b.index)
    .map(({ invite }) => invite);
}

/**
 * Whether resending needs the invite form instead of a plain resend: a member
 * invitation carries its Falak role, and one stored without a role must get one
 * before it is sent again.
 */
export function resendNeedsRole(invite: MemberInvite): boolean {
  return inviteTier(invite) === "member" && !invite.role;
}

/** The phone or email an invite was sent to; empty when neither is set. */
export function inviteContact(invite: MemberInvite): string {
  return invite.phone || invite.email || "";
}

/** A stored +98 mobile reads as people type it (09…); any other contact is returned as it is. */
export function contactForDisplay(contact: string): string {
  return /^\+989\d{9}$/.test(contact) ? `0${contact.slice(3)}` : contact;
}

/** A contact as shown: a phone in the reader's digits, an email exactly as written. */
export function contactText(
  contact: string,
  localizeDigits: (value: string) => string,
): string {
  return contact.includes("@")
    ? contact
    : localizeDigits(contactForDisplay(contact));
}

/** A resend keeps the invite's tier; members are the default when the API sends none. */
export function inviteTier(invite: MemberInvite): MemberTier {
  return invite.tier ?? "member";
}

/** The contact fields a member's name can fall back to. The members list carries a name only today. */
export type MemberIdentity = {
  display_name?: string | null;
  phone?: string | null;
  email?: string | null;
};

/**
 * What to call a member: the first non-empty of display name, phone (in the
 * locale's digits) and email; otherwise the localized unnamed-member label.
 * The subject id is never returned, so no member or audit actor is shown as an id.
 */
export function memberDisplayName(
  member: MemberIdentity,
  locale: Locale,
): string {
  const name = (member.display_name ?? "").trim().replace(/\s+/g, " ");
  if (name) return name;
  const phone = member.phone?.trim();
  if (phone) {
    const readable = contactForDisplay(phone);
    return locale === "fa"
      ? toPersianNumerals(readable)
      : toLatinNumerals(readable);
  }
  const email = member.email?.trim();
  if (email) return email;
  return messages[locale].memberUnnamed;
}

const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

export function isValidInviteEmail(value: string): boolean {
  const address = value.trim();
  return address.length <= INVITE_EMAIL_MAX && EMAIL_PATTERN.test(address);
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
]);

/**
 * The translated label key for one of the eight system roles, matched on the
 * trimmed, lower-cased key or name. Null for anything else, so a custom role
 * keeps its own name.
 */
export function systemRoleLabelKey(roleKeyOrName: string): MessageKey | null {
  return SYSTEM_ROLE_LABEL_KEYS.get(roleKeyOrName.trim().toLowerCase()) ?? null;
}
