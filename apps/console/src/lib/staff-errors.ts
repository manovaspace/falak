import { apiErrorCode, OpsApiError, parseApiErrorBody } from "@falak/core";
import type { MessageKey } from "./i18n";

/**
 * Copy key for a failed staff write. The API answers in English, so dialogs
 * render these keys through `t` and never show the server `message`. Only the
 * codes a staff user can act on get their own copy; every other refusal shares
 * the generic one.
 */
export type StaffWriteErrorKey = Extract<
  MessageKey,
  | "reason_min_length"
  | "staff_write_failed"
  | "staff_connection_error"
  | "staff_plan_not_found"
  | "staff_module_not_in_plan"
  | "staff_limit_negative"
  | "staff_request_resolved"
  | "staff_owner_contact_invalid"
  | "staff_slug_taken"
  | "staff_tenant_provision_incomplete"
  | "staff_service_unavailable"
  | "staff_user_not_found"
  | "staff_user_state_conflict"
  | "reason_max_length"
>;

const STAFF_CODE_KEYS = new Map<string, StaffWriteErrorKey>([
  ["reason_required", "reason_min_length"],
  ["plan_not_found", "staff_plan_not_found"],
  ["module_not_in_plan", "staff_module_not_in_plan"],
  ["invalid_limits", "staff_limit_negative"],
  ["request_already_resolved", "staff_request_resolved"],
  ["owner_contact_invalid", "staff_owner_contact_invalid"],
  ["slug_taken", "staff_slug_taken"],
  ["tenant_provision_incomplete", "staff_tenant_provision_incomplete"],
  ["user_not_found", "staff_user_not_found"],
  ["user_state_conflict", "staff_user_state_conflict"],
  ["invalid_reason", "reason_max_length"],
]);

/**
 * The reason check runs before the request. It uses the code the API sends for
 * the same refusal, so the copy path is the same for both.
 */
export function staffReasonError(): OpsApiError {
  return new OpsApiError(
    "reason is required",
    400,
    undefined,
    "reason_required",
  );
}

/**
 * Turns a generated-client result with `error` set into an `OpsApiError`. The
 * client returns a network failure as `error` with no `response`, which maps to
 * status 0 (the transport marker).
 */
export function staffRequestError(result: {
  error?: unknown;
  response?: Response;
}): OpsApiError {
  if (!result.response) {
    return new OpsApiError("request did not complete", 0);
  }
  const status = result.response.status;
  const parsed = parseApiErrorBody(result.error);
  return new OpsApiError(
    parsed.message ?? `staff request failed (${status})`,
    status,
    parsed.requestId,
    parsed.code,
    parsed.details,
  );
}

/** Client-side owner contact refusal, with the same code the API sends for it. */
export function staffOwnerContactError(): OpsApiError {
  return new OpsApiError(
    "owner contact is not valid",
    400,
    undefined,
    "owner_contact_invalid",
  );
}

/**
 * Localized copy key for a failed staff write. Any non-API error is a connection
 * problem. A 503 means the organization service is not configured here, which
 * has its own sentence because nothing was saved.
 */
export function staffWriteErrorKey(error: unknown): StaffWriteErrorKey {
  if (!(error instanceof OpsApiError) || error.status === 0) {
    return "staff_connection_error";
  }
  if (error.status === 503) return "staff_service_unavailable";
  const code = apiErrorCode(error);
  const byCode = code ? STAFF_CODE_KEYS.get(code) : undefined;
  return byCode ?? "staff_write_failed";
}
