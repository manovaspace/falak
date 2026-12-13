export const API_BASE = "/api/v1";

/** Budget for one API call once signed in. */
export const REQUEST_TIMEOUT_MS = 15_000;
/** Budget for multipart file uploads on slow connections. */
export const UPLOAD_TIMEOUT_MS = 60_000;
/** Boot refreshes fail faster so the shell can offer a retry instead of spinning. */
export const BOOT_TIMEOUT_MS = 8_000;

export function isTimeout(error: unknown): boolean {
  if (typeof error !== "object" || error === null) return false;
  const name = (error as { name?: unknown }).name;
  return name === "TimeoutError" || name === "AbortError";
}

/**
 * `fetch` with a hard budget. The budget always rejects, even when the
 * transport ignores the abort signal, so a submit cannot stay busy forever.
 * A caller signal (TanStack Query, a wizard unmount) still cancels the request.
 */
export function timedFetch(
  input: Parameters<typeof fetch>[0],
  init: RequestInit | undefined,
  budgetMs: number,
): Promise<Response> {
  const controller = new AbortController();
  const caller = init?.signal;
  const relayAbort = () => controller.abort(caller?.reason);
  if (caller) {
    if (caller.aborted) relayAbort();
    else caller.addEventListener("abort", relayAbort, { once: true });
  }

  let timer: ReturnType<typeof setTimeout> | undefined;
  const timeout = new Promise<never>((_, reject) => {
    timer = setTimeout(() => {
      const error = new Error("request timed out");
      error.name = "TimeoutError";
      controller.abort(error);
      reject(error);
    }, budgetMs);
  });

  return Promise.race([
    fetch(input, { ...init, signal: controller.signal }),
    timeout,
  ]).finally(() => {
    if (timer !== undefined) clearTimeout(timer);
    caller?.removeEventListener("abort", relayAbort);
  });
}

export async function tokenFrom(response: Response): Promise<string> {
  const body = (await response.json()) as { access_token?: string };
  if (!body.access_token) throw new Error("response has no access token");
  return body.access_token;
}
