import { OpsApiError } from "@fryto/ops-core";

/** Message safe to show an operator; server messages are already user-readable. */
export function describeError(error: unknown, fallback: string): string {
  if (error instanceof OpsApiError && error.message) return error.message;
  if (error instanceof Error && error.message) return error.message;
  return fallback;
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
