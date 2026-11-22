import { apiErrorCode } from "@falak/core";
import type { SignInMethods } from "@falak/core/api/generated";
import type { MessageKey } from "./i18n";

/**
 * Copy and rules of the account's sign-in methods. The copy is picked from the
 * machine code the API sends, never from its English message.
 */

/** Whether the Google method may be removed now: a password or a second Google account remains. */
export function canDisconnectGoogle(
  methods: Pick<SignInMethods, "has_password" | "google">,
): boolean {
  return methods.has_password || methods.google.length > 1;
}

/** Copy for a refused password change. */
export function passwordErrorKey(error: unknown): MessageKey {
  switch (apiErrorCode(error)) {
    case "current_password_invalid":
      return "currentPasswordInvalid";
    case "password_too_short":
      return "invitePasswordShort";
    case "no_password_identifier":
      return "noPasswordIdentifier";
  }
  return "passwordSaveFailed";
}

/** Copy for a refused Google link completion or start. */
export function linkErrorKey(error: unknown): MessageKey {
  switch (apiErrorCode(error)) {
    case "google_identity_taken":
      return "googleIdentityTaken";
    case "google_already_linked":
      return "googleAlreadyLinked";
    case "state_expired":
      return "googleStateExpired";
  }
  return "googleFailed";
}

/** Copy for a refused Google disconnect. */
export function disconnectErrorKey(error: unknown): MessageKey {
  if (apiErrorCode(error) === "last_sign_in_method") return "googleLastMethod";
  return "googleActionFailed";
}

/** Copy for a refused workspace exit. */
export function leaveErrorKey(error: unknown): MessageKey {
  if (apiErrorCode(error) === "last_owner") return "leaveLastOwner";
  return "leaveFailed";
}
