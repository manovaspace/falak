import type { AuthenticatedRequest } from "@falak/core";
import type { InvitePreview } from "@falak/core/api/generated";
import { BUSINESS_TIME_ZONE } from "../shared/format-date";
import { toPersianNumerals } from "../shared/numerals";
import type { Locale, MessageKey } from "./i18n";
import { tenantHostForSlug, tenantSlugFromHost } from "./tenant/host";

/**
 * The acceptance page's logic, with no rendering. The invitation token is a
 * bearer secret: it is passed in arguments and bodies only, never put in a URL,
 * a storage key, a log line or a cache key.
 */

const API_BASE = "/api/v1";

/** The minimum password length the invite sign-up accepts (after trimming). */
export const INVITE_PASSWORD_MIN = 8;
/** The longest display name the invite sign-up accepts, in characters. */
export const INVITE_NAME_MAX = 200;

export type InviteTier = InvitePreview["role"];

/**
 * The token from a URL fragment (`#<token>`), or null when the fragment holds
 * no token. The fragment is kept as it is: no decoding, no trimming inside it.
 */
export function tokenFromFragment(hash: string): string | null {
  const token = hash.startsWith("#") ? hash.slice(1) : hash;
  return token.length > 0 && !/\s/.test(token) ? token : null;
}

/**
 * The token a person typed or pasted. A full link is accepted too: the part
 * after the first `#` is the token. Null when nothing usable is left.
 */
export function tokenFromInput(raw: string): string | null {
  const trimmed = raw.trim();
  const hash = trimmed.indexOf("#");
  const candidate = (hash >= 0 ? trimmed.slice(hash + 1) : trimmed).trim();
  return candidate.length > 0 && !/\s/.test(candidate) ? candidate : null;
}

/** The copy key for a tier's one-line description, shared with the invite dialog. */
export function inviteTierHelpKey(tier: InviteTier): MessageKey {
  if (tier === "owner") return "inviteTierHelpOwner";
  if (tier === "admin") return "inviteTierHelpAdmin";
  return "inviteTierHelpMember";
}

/**
 * The expiry as a date with its year, in the business time zone. Persian uses
 * the Persian calendar and Persian digits; English the Gregorian calendar. Null
 * when the stored time does not parse.
 */
export function formatInviteExpiry(
  expiresAt: string,
  locale: Locale,
): string | null {
  const instant = new Date(expiresAt);
  if (Number.isNaN(instant.getTime())) return null;
  const formatted = new Intl.DateTimeFormat(
    locale === "fa" ? "fa-IR-u-ca-persian" : "en-US",
    {
      timeZone: BUSINESS_TIME_ZONE,
      year: "numeric",
      month: "long",
      day: "numeric",
    },
  ).format(instant);
  return locale === "fa" ? toPersianNumerals(formatted) : formatted;
}

/** Whether the person must sign in to an existing account, or create one. */
export function accountPath(preview: InvitePreview): "sign-in" | "sign-up" {
  return preview.account_exists === true ? "sign-in" : "sign-up";
}

/** Which identifier the sign-in form asks for, from the channel the invite used. */
export function signInIdentifierKind(
  channel: string | undefined,
): "phone" | "email" {
  return channel === "phone" ? "phone" : "email";
}

/**
 * The same tenant host with the same path and the token in the fragment, when
 * the page is on a tenant host whose slug is not the invited organization's.
 * Null when the page is on a non-tenant host or already on the right host.
 */
export function otherHostInviteUrl(input: {
  protocol: string;
  host: string;
  pathname: string;
  orgSlug: string;
  token: string;
}): string | null {
  const currentSlug = tenantSlugFromHost(input.host);
  if (currentSlug === null || currentSlug === input.orgSlug) return null;
  const host = tenantHostForSlug(input.host, input.orgSlug);
  if (host === null) return null;
  return `${input.protocol}//${host}${input.pathname}#${input.token}`;
}

export type NameProblem = "required" | "too-long";

/** A display name is 1 to 200 characters after trimming. */
export function checkDisplayName(raw: string): NameProblem | null {
  const name = raw.trim();
  if (name.length === 0) return "required";
  if (Array.from(name).length > INVITE_NAME_MAX) return "too-long";
  return null;
}

export type PasswordProblem = "required" | "too-short";

/** A new password is at least 8 characters after trimming, as the API counts them. */
export function checkNewPassword(raw: string): PasswordProblem | null {
  if (raw.trim().length === 0) return "required";
  if (Array.from(raw.trim()).length < INVITE_PASSWORD_MIN) return "too-short";
  return null;
}

export type PreviewFailure = "invalid" | "rate-limited" | "unavailable";

export type PreviewResult =
  | { ok: true; preview: InvitePreview }
  | { ok: false; reason: PreviewFailure };

type FetchLike = typeof fetch;

async function readJson(response: Response): Promise<unknown> {
  try {
    return await response.json();
  } catch {
    return null;
  }
}

function isInviteTier(value: unknown): value is InviteTier {
  return value === "owner" || value === "admin" || value === "member";
}

function parsePreview(body: unknown): InvitePreview | null {
  if (typeof body !== "object" || body === null) return null;
  const source = body as Record<string, unknown>;
  if (
    typeof source.org_id !== "string" ||
    typeof source.org_name !== "string" ||
    typeof source.org_slug !== "string" ||
    typeof source.expires_at !== "string" ||
    !isInviteTier(source.role)
  ) {
    return null;
  }
  return {
    org_id: source.org_id,
    org_name: source.org_name,
    org_slug: source.org_slug,
    role: source.role,
    expires_at: source.expires_at,
    channel: typeof source.channel === "string" ? source.channel : undefined,
    account_exists: source.account_exists === true,
  };
}

/** Asks the API what an invitation is for. The token travels in the JSON body only. */
export async function previewInvite(
  token: string,
  fetchImpl: FetchLike = fetch,
): Promise<PreviewResult> {
  let response: Response;
  try {
    response = await fetchImpl(`${API_BASE}/public/invites/preview`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Accept: "application/json",
      },
      cache: "no-store",
      referrerPolicy: "no-referrer",
      body: JSON.stringify({ token }),
    });
  } catch {
    return { ok: false, reason: "unavailable" };
  }
  if (
    response.status === 400 ||
    response.status === 404 ||
    response.status === 410
  ) {
    return { ok: false, reason: "invalid" };
  }
  if (response.status === 429) return { ok: false, reason: "rate-limited" };
  if (!response.ok) return { ok: false, reason: "unavailable" };
  const preview = parsePreview(await readJson(response));
  return preview ? { ok: true, preview } : { ok: false, reason: "unavailable" };
}

export type SignUpFailure =
  | "account-exists"
  | "invalid"
  | "code-required"
  | "code-invalid"
  | "sign-up-disabled"
  | "workspace-full"
  | "rate-limited"
  | "unavailable";

/** The gateway's message for a phone sign-up without a code. */
const PHONE_CODE_REQUIRED_MESSAGE = "phone_code is required";
/** The gateway's message for a phone code that is wrong or expired. */
const PHONE_CODE_INVALID_MESSAGE = "the code is wrong or expired";

export type PhoneCodeFailure = "invalid" | "rate-limited" | "unavailable";

export type PhoneCodeResult =
  | { ok: true; expiresAt: string }
  | { ok: false; failure: PhoneCodeFailure };

/**
 * Asks the API to send a one-time code to the phone of a phone invitation. The
 * token travels in the JSON body only. expiresAt is when the code stops working.
 */
export async function requestInvitePhoneCode(
  token: string,
  fetchImpl: FetchLike = fetch,
): Promise<PhoneCodeResult> {
  let response: Response;
  try {
    response = await fetchImpl(`${API_BASE}/public/invites/phone-code`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Accept: "application/json",
      },
      cache: "no-store",
      referrerPolicy: "no-referrer",
      body: JSON.stringify({ token }),
    });
  } catch {
    return { ok: false, failure: "unavailable" };
  }
  if (
    response.status === 400 ||
    response.status === 404 ||
    response.status === 410
  ) {
    return { ok: false, failure: "invalid" };
  }
  if (response.status === 429) return { ok: false, failure: "rate-limited" };
  // A 409 or 503 means phone codes are not available for this invitation.
  if (!response.ok) return { ok: false, failure: "unavailable" };
  const body = (await readJson(response)) as Record<string, unknown> | null;
  if (!body || typeof body.expires_at !== "string" || !body.expires_at) {
    return { ok: false, failure: "unavailable" };
  }
  return { ok: true, expiresAt: body.expires_at };
}

/** The gateway's {"error": ...} message from a parsed body, or null. */
function errorMessage(body: unknown): string | null {
  if (typeof body !== "object" || body === null) return null;
  const error = (body as Record<string, unknown>).error;
  return typeof error === "string" ? error : null;
}

export type SignUpResult =
  | { ok: true; orgId: string; identifier: string | null }
  | { ok: false; reason: SignUpFailure };

/**
 * Creates the account and joins the organization. The answer carries the
 * identifier the person signs in with; it is null for an older server. A 409
 * means an account already uses the invited contact. A phone invitation sends
 * the one-time code as phoneCode; an email invitation sends none.
 */
export async function acceptInviteWithSignup(
  input: {
    token: string;
    displayName: string;
    password: string;
    phoneCode?: string;
  },
  fetchImpl: FetchLike = fetch,
): Promise<SignUpResult> {
  let response: Response;
  try {
    response = await fetchImpl(`${API_BASE}/public/invites/accept`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Accept: "application/json",
      },
      cache: "no-store",
      referrerPolicy: "no-referrer",
      body: JSON.stringify({
        token: input.token,
        display_name: input.displayName.trim(),
        password: input.password,
        ...(input.phoneCode === undefined
          ? {}
          : { phone_code: input.phoneCode }),
      }),
    });
  } catch {
    return { ok: false, reason: "unavailable" };
  }
  if (response.status === 409) return { ok: false, reason: "account-exists" };
  if (response.status === 400) {
    const message = errorMessage(await readJson(response));
    if (message === PHONE_CODE_REQUIRED_MESSAGE) {
      return { ok: false, reason: "code-required" };
    }
    if (message === PHONE_CODE_INVALID_MESSAGE) {
      return { ok: false, reason: "code-invalid" };
    }
    return { ok: false, reason: "invalid" };
  }
  if (response.status === 404) return { ok: false, reason: "invalid" };
  if (response.status === 403) {
    return {
      ok: false,
      reason: (await isWorkspaceFull(response))
        ? "workspace-full"
        : "sign-up-disabled",
    };
  }
  if (response.status === 429) return { ok: false, reason: "rate-limited" };
  if (!response.ok) return { ok: false, reason: "unavailable" };
  const body = (await readJson(response)) as Record<string, unknown> | null;
  if (!body || typeof body.org_id !== "string" || !body.org_id) {
    return { ok: false, reason: "unavailable" };
  }
  const identifier =
    typeof body.identifier === "string" && body.identifier
      ? body.identifier
      : null;
  return { ok: true, orgId: body.org_id, identifier };
}

export type SignedInAcceptFailure =
  | "not-for-account"
  | "workspace-full"
  | "unavailable";

/**
 * Whether a 403 says the organization has no free seat. The envelope's error
 * is the machine code; the invitation stays pending, so the person may retry.
 */
async function isWorkspaceFull(response: Response): Promise<boolean> {
  const body = (await readJson(response)) as { error?: unknown } | null;
  return body?.error === "workspace_full";
}

/**
 * Whether the API refused the invitation itself. Orbit Auth answers one error
 * (400) for a wrong account, a used and an expired invitation, so that it reveals
 * nothing about the recipient; 404 is an unknown one.
 */
export function isInviteRefused(status: number): boolean {
  return status === 400 || status === 404;
}

export type SignedInAcceptResult =
  | { ok: true; orgId: string }
  | { ok: false; reason: SignedInAcceptFailure };

/**
 * Accepts the invitation as the signed-in account, through the authenticated
 * request adapter.
 */
export async function acceptInviteSignedIn(
  token: string,
  request: AuthenticatedRequest,
): Promise<SignedInAcceptResult> {
  let response: Response;
  try {
    response = await request("/invites/accept", {
      method: "POST",
      body: JSON.stringify({ token }),
    });
  } catch {
    return { ok: false, reason: "unavailable" };
  }
  if (isInviteRefused(response.status)) {
    return { ok: false, reason: "not-for-account" };
  }
  if (response.status === 403 && (await isWorkspaceFull(response))) {
    return { ok: false, reason: "workspace-full" };
  }
  if (!response.ok) return { ok: false, reason: "unavailable" };
  const body = (await readJson(response)) as {
    invite?: { org_id?: unknown };
  } | null;
  const orgId = body?.invite?.org_id;
  if (typeof orgId !== "string" || !orgId) {
    return { ok: false, reason: "unavailable" };
  }
  return { ok: true, orgId };
}
