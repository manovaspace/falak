import { apiErrorCode, OpsApiError } from "@falak/core";

/**
 * Best-effort message from an error, or the fallback. Server and browser
 * messages are English, so this is not safe for a Persian-only surface; use
 * `describeSubmitError` where the copy must be localized.
 */
export function describeError(error: unknown, fallback: string): string {
  if (error instanceof OpsApiError && error.message) return error.message;
  if (error instanceof Error && error.message) return error.message;
  return fallback;
}

/**
 * True when the request never reached the server (offline, aborted, timed out,
 * blocked). The API client also wraps a failed fetch as `OpsApiError` with
 * status 0, so that marker is checked first, and patched `fetch` may reject
 * with a plain `Error("Failed to fetch")`, so the message text is checked as
 * well.
 */
function isTransportError(error: unknown): boolean {
  // Status 0 is the client's marker for a request that never got a response;
  // any other status means the server answered, even if only with an error.
  if (error instanceof OpsApiError) return error.status === 0;
  if (error instanceof TypeError) return true;
  if (typeof DOMException !== "undefined" && error instanceof DOMException) {
    if (error.name === "AbortError" || error.name === "TimeoutError") {
      return true;
    }
  }
  if (error instanceof Error) {
    return (
      error.name === "NetworkError" ||
      /failed to fetch|networkerror|load failed/i.test(error.message)
    );
  }
  return false;
}

/**
 * Which localized transport copy fits the device. Offline is not the same as
 * an unreachable server, so it gets its own key instead of blaming the server.
 */
export type NetworkErrorKey = "networkError" | "offlineError";

export function networkErrorKey(online: boolean): NetworkErrorKey {
  return online ? "networkError" : "offlineError";
}

/**
 * True when the API refused the item for the picked location's storage
 * condition (`storage_mismatch`). Matched by machine code only; the English
 * message is never read.
 */
export function isStorageMismatch(error: unknown): boolean {
  return apiErrorCode(error) === "storage_mismatch";
}

/**
 * True when the location does not hold enough stock (`insufficient_stock`).
 * Staff usually cannot see the balance, so this refusal is the only stock
 * signal they get and needs localized copy.
 */
function isInsufficientStock(error: unknown): boolean {
  return apiErrorCode(error) === "insufficient_stock";
}

/** Every string a failed submit may show, localized by the caller. */
export type SubmitErrorCopy = {
  online: boolean;
  networkError: string;
  offlineError: string;
  actionFailedFallback: string;
  storageError: string;
  insufficientStock: string;
  subscriptionSuspended: string;
  subscriptionExpired: string;
  planLimitReached: string;
};

/**
 * Copy for a failed submit. API text is English, so it is never echoed: a
 * transport failure (offline, aborted, timed out, blocked) picks localized
 * network or offline copy, a storage mismatch picks the localized storage
 * copy, an "insufficient stock" conflict picks localized stock copy, and every
 * other API error falls back to localized "the action failed, try again" copy
 * beside the retry button. A non-API error keeps its own message when it has
 * one. `online` is read when the failure happens, so a request that died after
 * the connection dropped shows offline copy.
 */
export function describeSubmitError(
  error: unknown,
  copy: SubmitErrorCopy,
): string {
  if (isTransportError(error)) return copy[networkErrorKey(copy.online)];
  if (isStorageMismatch(error)) return copy.storageError;
  if (isInsufficientStock(error)) return copy.insufficientStock;
  switch (apiErrorCode(error)) {
    case "subscription_suspended":
      return copy.subscriptionSuspended;
    case "subscription_expired":
      return copy.subscriptionExpired;
    case "plan_limit_reached":
      return copy.planLimitReached;
  }
  if (error instanceof OpsApiError) return copy.actionFailedFallback;
  return describeError(error, copy.actionFailedFallback);
}

/**
 * What kind of copy a failed write deserves. The raw server message is
 * English, so screens pick a localized string from this instead of echoing it.
 */
export type ApiErrorKind = "conflict" | "invalid" | "failed";

export function apiErrorKind(error: unknown): ApiErrorKind {
  if (error instanceof OpsApiError) {
    if (error.status === 409) return "conflict";
    if (error.status === 400) return "invalid";
  }
  return "failed";
}

/** Localized copy for a failed catalog write, chosen by HTTP status family. */
export type ApiErrorMessageKey =
  | "actionConflict"
  | "actionInvalid"
  | "actionFailedFallback"
  | "subscriptionSuspendedError"
  | "subscriptionExpiredError"
  | "planLimitReached"
  | "moduleNotInPlanError"
  | "expenseVersionConflict"
  | "expenseRevisionNotFound"
  | "expenseAccountRequired"
  | "entryCoreFieldRequired"
  | "entryCoreFieldHidden"
  | "entryHasActivePaymentsError"
  | "entryVoidedError"
  | "entryPeriodClosedError"
  | "entryOwnerPartyRequiredError"
  | "valuationRateInvalid"
  | "paymentExceedsRemaining"
  | "paymentAllocationExceedsRemaining"
  | "paymentAllocationExceedsUnallocated";

const API_ERROR_MESSAGE_KEYS: Record<ApiErrorKind, ApiErrorMessageKey> = {
  conflict: "actionConflict",
  invalid: "actionInvalid",
  failed: "actionFailedFallback",
};

/**
 * Machine codes the API sends in the error envelope, mapped to their copy. The
 * code is matched first; anything else falls back to the status family.
 */
const API_ERROR_CODE_KEYS = new Map<string, ApiErrorMessageKey>([
  ["subscription_suspended", "subscriptionSuspendedError"],
  ["subscription_expired", "subscriptionExpiredError"],
  ["plan_limit_reached", "planLimitReached"],
  ["module_not_in_plan", "moduleNotInPlanError"],
  ["expense_version_conflict", "expenseVersionConflict"],
  ["expense_revision_not_found", "expenseRevisionNotFound"],
  ["payment_account_required", "expenseAccountRequired"],
  ["expense_core_field_required", "entryCoreFieldRequired"],
  ["expense_core_field_hidden", "entryCoreFieldHidden"],
  ["expense_has_active_payments", "entryHasActivePaymentsError"],
  ["expense_voided", "entryVoidedError"],
  ["period_closed", "entryPeriodClosedError"],
  ["entry_owner_party_required", "entryOwnerPartyRequiredError"],
  ["valuation_rate_invalid", "valuationRateInvalid"],
  ["payment_exceeds_remaining", "paymentExceedsRemaining"],
  ["payment_allocation_exceeds_remaining", "paymentAllocationExceedsRemaining"],
  [
    "payment_allocation_exceeds_unallocated",
    "paymentAllocationExceedsUnallocated",
  ],
]);

/**
 * i18n key for a failed catalog or inventory write. The API answers in English,
 * so screens render this key through `t` instead of echoing the server text.
 * A known machine code wins over the status family.
 */
export function apiErrorMessageKey(error: unknown): ApiErrorMessageKey {
  const code = apiErrorCode(error);
  const codeKey =
    code === undefined ? undefined : API_ERROR_CODE_KEYS.get(code);
  if (codeKey) return codeKey;
  return API_ERROR_MESSAGE_KEYS[apiErrorKind(error)];
}
