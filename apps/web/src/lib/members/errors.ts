import { apiErrorCode, OpsApiError } from "@falak/core";
import type { MessageKey } from "../i18n";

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
