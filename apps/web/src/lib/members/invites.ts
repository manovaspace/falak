import type { MemberInvite } from "@falak/core/api/generated";
import type { MemberTier } from "./access";

/** Longest email the invite form accepts. */
const INVITE_EMAIL_MAX = 320;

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

/** A resend keeps the invite's tier; members are the default when the API sends none. */
export function inviteTier(invite: MemberInvite): MemberTier {
  return invite.tier ?? "member";
}

const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

export function isValidInviteEmail(value: string): boolean {
  const address = value.trim();
  return address.length <= INVITE_EMAIL_MAX && EMAIL_PATTERN.test(address);
}
