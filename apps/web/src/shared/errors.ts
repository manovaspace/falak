import { apiErrorCode, OpsApiError } from "@falak/core";

export { apiErrorCode };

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
export function isTransportError(error: unknown): boolean {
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
      error.name === "AbortError" ||
      error.name === "TimeoutError" ||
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

/** True when the API answered 404: the record is gone or never existed. */
export function isNotFound(error: unknown): boolean {
  return error instanceof OpsApiError && error.status === 404;
}

/** True when the API answered 403: the role may not do this. */
export function isForbidden(error: unknown): boolean {
  return error instanceof OpsApiError && error.status === 403;
}

/** True when the API answered 429: rate limit reached. */
export function isRateLimited(error: unknown): boolean {
  return error instanceof OpsApiError && error.status === 429;
}

export type ErrorRefusalInfo = {
  reason?: string;
  missingPermission?: string;
  fixableBy?: readonly string[];
};

export function refusalFromError(error: unknown): ErrorRefusalInfo | null {
  if (!(error instanceof OpsApiError) || error.status !== 403) {
    return null;
  }
  return {
    reason: error.reason ?? "forbidden",
    missingPermission: error.missingPermission,
    fixableBy: error.fixableBy,
  };
}

/**
 * Refusals that mean the same on every screen. An area that names one of
 * these codes itself keeps its own copy; every other area gets this one.
 */
export type SharedRefusalKey =
  | "subscriptionSuspendedError"
  | "subscriptionExpiredError"
  | "planLimitReached"
  | "moduleNotInPlanError";

const SHARED_REFUSAL_KEYS = new Map<string, SharedRefusalKey>([
  ["subscription_suspended", "subscriptionSuspendedError"],
  ["subscription_expired", "subscriptionExpiredError"],
  ["plan_limit_reached", "planLimitReached"],
  ["module_not_in_plan", "moduleNotInPlanError"],
]);

/** How one area words its failures: by machine code, by status, then a fallback. */
export type ErrorCopy<K extends string> = {
  /** Machine codes this area names. They win over the shared refusals. */
  codes?: ReadonlyMap<string, K>;
  /** Copy by HTTP status, read only when no code matched. */
  status?: Readonly<Partial<Record<number, K>>>;
  /** Copy for everything else, transport failures included. */
  fallback: K;
};

/**
 * The i18n key for a failed request. The API answers in English, so screens
 * never show its message: the area's own machine codes are matched first, then
 * the shared refusals, then the HTTP status, then the area's fallback.
 */
export function errorCopyKey<K extends string>(
  error: unknown,
  copy: ErrorCopy<K>,
): K | SharedRefusalKey {
  const code = apiErrorCode(error);
  if (code !== undefined) {
    const own = copy.codes?.get(code);
    if (own) return own;
    const shared = SHARED_REFUSAL_KEYS.get(code);
    if (shared) return shared;
  }
  if (error instanceof OpsApiError) {
    const byStatus = copy.status?.[error.status];
    if (byStatus) return byStatus;
  }
  return copy.fallback;
}

/** Localized copy for a failed catalog write, chosen by HTTP status family. */
export type ApiErrorMessageKey =
  | SharedRefusalKey
  | "actionConflict"
  | "actionInvalid"
  | "actionFailedFallback"
  | "transactionVersionConflict"
  | "transactionRevisionNotFound"
  | "transactionAccountRequired"
  | "transactionFileTooLarge"
  | "transactionFileType"
  | "entryCoreFieldRequired"
  | "entryCoreFieldHidden"
  | "entryHasActivePaymentsError"
  | "entryVoidedError"
  | "entryPeriodClosedError"
  | "entryOwnerPartyRequiredError"
  | "valuationRateInvalid"
  | "paymentExceedsRemaining"
  | "paymentAllocationExceedsRemaining"
  | "paymentAllocationExceedsUnallocated"
  | "payslipsRefusedFractional"
  | "workLogRefusedDayTaken"
  | "workLogRefusedNoRate"
  | "workLogRefusedOutsideEngagement"
  | "workLogRefusedWrongEngagementType"
  | "workLogRefusedRateDate"
  | "workLogRefusedFractionalRate"
  | "workLogRefusedInvalidDate"
  | "tipsRefusedNoTipBox"
  | "tipsRefusedFractional"
  | "advanceRefusedCategory"
  | "advanceSettlementExceedsOwed"
  | "advanceRefusedNotStaff"
  | "advanceRefusedAmountLimit"
  | "storageMismatch"
  | "purchaseModuleNotEnabledError"
  | "purchaseLinesDisabledError"
  | "purchaseLineInvalidError"
  | "purchaseLineItemUnavailableError"
  | "purchaseLocationNotFoundError"
  | "purchaseItemNotFoundError"
  | "purchaseReceiptNotFoundError"
  | "purchaseReceiptLinkNotFoundError"
  | "purchaseReceiptVoidedError"
  | "purchaseReceiptAlreadyLinkedError"
  | "purchaseReceiptItemMismatchError"
  | "purchaseReceiveNotCorrectableError"
  | "purchaseReceiveLinkedError"
  | "assetErrorNotFound"
  | "assetErrorClassNotFound"
  | "assetErrorCodeTaken"
  | "assetErrorVersionConflict"
  | "assetErrorInvalidTransition"
  | "assetErrorDisposalKindRequired"
  | "assetErrorInvalidUnit"
  | "assetErrorCountNotFound"
  | "assetErrorCountNotOpen"
  | "assetErrorCountAlreadyOpen"
  | "assetErrorCountLineInvalid"
  | "assetErrorCustodianNotFound"
  | "providerNameTakenError"
  | "cannotDeactivateCategoryWithChildren"
  | "cannotDeactivateCategoryWithItems";

/** Machine codes of catalog, inventory and ledger writes, mapped to their copy. */
const API_ERROR_COPY: ErrorCopy<ApiErrorMessageKey> = {
  codes: new Map<string, ApiErrorMessageKey>([
    ["expense_version_conflict", "transactionVersionConflict"],
    ["expense_revision_not_found", "transactionRevisionNotFound"],
    ["payment_account_required", "transactionAccountRequired"],
    ["expense_core_field_required", "entryCoreFieldRequired"],
    ["expense_core_field_hidden", "entryCoreFieldHidden"],
    ["expense_has_active_payments", "entryHasActivePaymentsError"],
    ["expense_voided", "entryVoidedError"],
    ["period_closed", "entryPeriodClosedError"],
    ["entry_owner_party_required", "entryOwnerPartyRequiredError"],
    ["valuation_rate_invalid", "valuationRateInvalid"],
    ["payment_exceeds_remaining", "paymentExceedsRemaining"],
    [
      "payment_allocation_exceeds_remaining",
      "paymentAllocationExceedsRemaining",
    ],
    [
      "payment_allocation_exceeds_unallocated",
      "paymentAllocationExceedsUnallocated",
    ],
    ["fractional_toman", "payslipsRefusedFractional"],
    ["work_log_day_taken", "workLogRefusedDayTaken"],
    ["work_log_no_rate", "workLogRefusedNoRate"],
    ["work_log_outside_engagement", "workLogRefusedOutsideEngagement"],
    ["work_log_wrong_engagement_type", "workLogRefusedWrongEngagementType"],
    ["engagement_rate_date_taken", "workLogRefusedRateDate"],
    ["invalid_date", "workLogRefusedInvalidDate"],
    ["sales_tip_box_not_found", "tipsRefusedNoTipBox"],
    ["advance_category_missing", "advanceRefusedCategory"],
    ["advance_settlement_exceeds_open", "advanceSettlementExceedsOwed"],
    ["invalid_people_record", "advanceRefusedNotStaff"],
    ["amount_limit_exceeded", "advanceRefusedAmountLimit"],
    ["storage_mismatch", "storageMismatch"],
    ["file_too_large", "transactionFileTooLarge"],
    ["unsupported_file_type", "transactionFileType"],
    ["module_not_enabled", "purchaseModuleNotEnabledError"],
    ["expense_lines_disabled", "purchaseLinesDisabledError"],
    ["expense_line_invalid", "purchaseLineInvalidError"],
    ["expense_line_item_unavailable", "purchaseLineItemUnavailableError"],
    ["location_not_found", "purchaseLocationNotFoundError"],
    ["item_not_found", "purchaseItemNotFoundError"],
    ["receipt_not_found", "purchaseReceiptNotFoundError"],
    ["receipt_link_not_found", "purchaseReceiptLinkNotFoundError"],
    ["receipt_voided", "purchaseReceiptVoidedError"],
    ["receipt_already_linked", "purchaseReceiptAlreadyLinkedError"],
    ["receipt_item_mismatch", "purchaseReceiptItemMismatchError"],
    ["expense_receive_not_correctable", "purchaseReceiveNotCorrectableError"],
    ["receive_not_correctable", "purchaseReceiveNotCorrectableError"],
    ["expense_receive_linked", "purchaseReceiveLinkedError"],
    ["asset_not_found", "assetErrorNotFound"],
    ["asset_class_not_found", "assetErrorClassNotFound"],
    ["asset_code_taken", "assetErrorCodeTaken"],
    ["asset_version_conflict", "assetErrorVersionConflict"],
    ["asset_invalid_transition", "assetErrorInvalidTransition"],
    ["asset_disposal_kind_required", "assetErrorDisposalKindRequired"],
    ["asset_invalid_unit", "assetErrorInvalidUnit"],
    ["asset_count_not_found", "assetErrorCountNotFound"],
    ["asset_count_not_open", "assetErrorCountNotOpen"],
    ["asset_count_already_open", "assetErrorCountAlreadyOpen"],
    ["asset_count_line_invalid", "assetErrorCountLineInvalid"],
    ["asset_custodian_not_found", "assetErrorCustodianNotFound"],
    ["provider_name_taken", "providerNameTakenError"],
    ["category_has_active_children", "cannotDeactivateCategoryWithChildren"],
    ["category_has_active_items", "cannotDeactivateCategoryWithItems"],
  ]),
  status: {
    409: "actionConflict",
    400: "actionInvalid",
    413: "transactionFileTooLarge",
    415: "transactionFileType",
  },
  fallback: "actionFailedFallback",
};

/**
 * i18n key for a failed catalog, inventory or ledger write. The API answers in
 * English, so screens render this key through `t` instead of the server text.
 */
export function apiErrorMessageKey(error: unknown): ApiErrorMessageKey {
  return errorCopyKey(error, API_ERROR_COPY);
}
