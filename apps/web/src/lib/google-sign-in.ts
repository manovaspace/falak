import { apiErrorCode } from "@falak/core";
import { opsApi } from "../shared/api";
import { cleanAddress } from "./clean-address";
import type { MessageKey } from "./i18n";

/**
 * Google sign-in in the browser. The API answers the Google authorization URL;
 * this module checks the origin before it navigates there, reads the one-time
 * error the API leaves in the address bar, and reads the link return. An
 * invitation token, a Google code and a state are passed in request bodies or
 * held in a local variable only: never in a query string, a storage key, a log
 * line or an error report.
 */

/** The only origin the browser may leave the app for, to sign in with Google. */
export const GOOGLE_ORIGIN = "https://accounts.google.com";

/** True only for an https URL whose origin is exactly accounts.google.com. */
export function isGoogleAuthorizationUrl(raw: unknown): raw is string {
  if (typeof raw !== "string") return false;
  try {
    const url = new URL(raw);
    return url.protocol === "https:" && url.origin === GOOGLE_ORIGIN;
  } catch {
    return false;
  }
}

const RETURN_ERROR_KEYS = new Map<string, MessageKey>([
  ["google_not_allowed", "googleNotAllowed"],
  ["google_email_mismatch", "googleEmailMismatch"],
  ["google_cancelled", "googleCancelled"],
  ["invite_invalid", "googleInviteInvalid"],
  ["state_expired", "googleStateExpired"],
  ["sign_up_disabled", "googleSignUpDisabled"],
  ["google_failed", "googleFailed"],
]);

/** The copy for a code the API left in `?error=`. Unknown codes are a generic failure. */
export function googleReturnErrorKey(code: string): MessageKey {
  return RETURN_ERROR_KEYS.get(code) ?? "googleFailed";
}

/** The copy for a refused start request. */
export function googleStartErrorKey(error: unknown): MessageKey {
  switch (apiErrorCode(error)) {
    case "invite_invalid":
      return "googleInviteInvalid";
    case "invite_needs_password":
      return "googleInviteNeedsPassword";
    case "google_already_linked":
      return "googleAlreadyLinked";
    case "workspace_full":
      return "inviteWorkspaceFull";
  }
  return "googleFailed";
}

/**
 * Reads `?error=` from the address bar once and removes it,
 * keeping every other part of the address. Null when no error is present.
 */
export function takeGoogleReturnError(): MessageKey | null {
  if (typeof window === "undefined") return null;
  const url = new URL(window.location.href);
  const code = url.searchParams.get("error");
  if (code === null) return null;
  url.searchParams.delete("error");
  cleanAddress(`${url.pathname}${url.search}${url.hash}`);
  return googleReturnErrorKey(code);
}

/** Sends the browser to Google. Null when it is leaving; a key when the URL is refused. */
export function redirectToGoogle(url: unknown): MessageKey | null {
  if (!isGoogleAuthorizationUrl(url)) return "googleFailed";
  window.location.assign(url);
  return null;
}

/**
 * Starts a Google sign-in for a tenant. The invitation token, when there is
 * one, goes in the request body only. Resolves to the copy key of a refusal,
 * or null when the browser is leaving for Google.
 */
export async function startGoogleSignIn(input: {
  slug: string;
  inviteToken?: string;
}): Promise<MessageKey | null> {
  let authorizationUrl: unknown;
  try {
    const answer = await opsApi.startGoogleSignIn({
      slug: input.slug,
      return_to: "/",
      ...(input.inviteToken ? { invite_token: input.inviteToken } : {}),
    });
    authorizationUrl = answer.authorization_url;
  } catch (error) {
    return googleStartErrorKey(error);
  }
  return redirectToGoogle(authorizationUrl);
}

/** Starts linking Google to the signed-in account. Returns to /me. */
export async function startGoogleLink(
  slug: string,
): Promise<MessageKey | null> {
  let authorizationUrl: unknown;
  try {
    const answer = await opsApi.startGoogleLink({ slug, return_to: "/me" });
    authorizationUrl = answer.authorization_url;
  } catch (error) {
    return googleStartErrorKey(error);
  }
  return redirectToGoogle(authorizationUrl);
}

/** What the link return left in the address bar. */
export type GoogleLinkReturn =
  | { kind: "complete"; code: string; state: string }
  | { kind: "cancelled" }
  | { kind: "failed" };

/**
 * Reads the link return once and removes it from the address bar before any
 * request is made: the Google code and state are in the fragment, the
 * cancellation in the query. Null when the page was not opened by a return.
 */
export function takeGoogleLinkReturn(): GoogleLinkReturn | null {
  if (typeof window === "undefined") return null;
  const url = new URL(window.location.href);
  const fragment = new URLSearchParams(url.hash.slice(1));
  const code = fragment.get("google_code");
  const state = fragment.get("google_state");
  const cancelled = url.searchParams.get("google") === "cancelled";
  if (code === null && state === null && !cancelled) return null;
  url.searchParams.delete("google");
  cleanAddress(`${url.pathname}${url.search}`);
  if (cancelled) return { kind: "cancelled" };
  if (code && state) return { kind: "complete", code, state };
  return { kind: "failed" };
}
