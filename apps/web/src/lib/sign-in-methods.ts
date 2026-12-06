import type { SignInMethods } from "@falak/core/api/generated";
import { errorCopyKey } from "../shared/errors";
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
  return errorCopyKey<MessageKey>(error, {
    codes: new Map<string, MessageKey>([
      ["current_password_invalid", "currentPasswordInvalid"],
      ["password_too_short", "invitePasswordShort"],
      ["no_password_identifier", "noPasswordIdentifier"],
    ]),
    fallback: "passwordSaveFailed",
  });
}

/** Copy for a refused Google link completion or start. */
export function linkErrorKey(error: unknown): MessageKey {
  return errorCopyKey<MessageKey>(error, {
    codes: new Map<string, MessageKey>([
      ["google_identity_taken", "googleIdentityTaken"],
      ["google_already_linked", "googleAlreadyLinked"],
      ["state_expired", "googleStateExpired"],
    ]),
    fallback: "googleFailed",
  });
}

/** Copy for a refused Google disconnect. */
export function disconnectErrorKey(error: unknown): MessageKey {
  return errorCopyKey<MessageKey>(error, {
    codes: new Map<string, MessageKey>([
      ["last_sign_in_method", "googleLastMethod"],
    ]),
    fallback: "googleActionFailed",
  });
}

/** Copy for a refused workspace exit. */
export function leaveErrorKey(error: unknown): MessageKey {
  return errorCopyKey<MessageKey>(error, {
    codes: new Map<string, MessageKey>([["last_owner", "leaveLastOwner"]]),
    fallback: "leaveFailed",
  });
}
