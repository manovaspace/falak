import { OpsApiError } from "@fryto/ops-core";

/** Message safe to show an operator; server messages are already user-readable. */
export function describeError(error: unknown, fallback: string): string {
  if (error instanceof OpsApiError && error.message) return error.message;
  if (error instanceof Error && error.message) return error.message;
  return fallback;
}

/**
 * True when the request never reached the server (offline, aborted, blocked).
 * The API client also wraps a failed fetch as `OpsApiError` with status 0, so
 * that marker is checked first, and patched `fetch` may reject with a plain
 * `Error("Failed to fetch")`, so the message text is checked as well.
 */
function isTransportError(error: unknown): boolean {
  // Status 0 is the client's marker for a request that never got a response;
  // any other API status carries server copy worth showing.
  if (error instanceof OpsApiError) return error.status === 0;
  if (error instanceof TypeError) return true;
  if (
    typeof DOMException !== "undefined" &&
    error instanceof DOMException &&
    error.name === "AbortError"
  ) {
    return true;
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
 * A 409 that says the item's storage condition does not fit the picked
 * location. The API answers in English ("item cannot be stored at this
 * location"), so the operator gets localized copy instead of that string.
 */
export function isStorageMismatch(error: unknown): boolean {
  return (
    error instanceof OpsApiError &&
    error.status === 409 &&
    /cannot be stored|cannot store|storage/i.test(error.message)
  );
}

/** Every string a failed submit may show, localized by the caller. */
export type SubmitErrorCopy = {
  online: boolean;
  networkError: string;
  offlineError: string;
  actionFailedFallback: string;
  storageError: string;
};

/**
 * Copy for a failed submit. Fetch failures only carry a raw browser message
 * ("Failed to fetch"), so they use localized copy; a storage mismatch uses
 * localized copy too, and every other API error keeps its operator-readable
 * server message. `online` is read when the failure happens, so a request that
 * died after the connection dropped shows offline copy.
 */
export function describeSubmitError(
  error: unknown,
  copy: SubmitErrorCopy,
): string {
  if (isTransportError(error)) return copy[networkErrorKey(copy.online)];
  if (isStorageMismatch(error)) return copy.storageError;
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
