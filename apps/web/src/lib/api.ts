import { OpsApiClient, OpsApiError } from "@falak/core";
import type {
  MovementBatch,
  MovementBatchInput,
} from "@falak/core/api/generated";
import { authenticatedRequest } from "./auth-client";

export const opsApi = new OpsApiClient(authenticatedRequest);
export type { MovementBatch, MovementBatchInput };
export { OpsApiError };

async function errorFrom(response: Response): Promise<OpsApiError> {
  let message = `Request failed (${response.status})`;
  let requestId = response.headers.get("X-Request-ID") ?? undefined;
  try {
    const body = (await response.json()) as {
      message?: unknown;
      requestId?: unknown;
    };
    if (typeof body.message === "string" && body.message.trim())
      message = body.message;
    if (typeof body.requestId === "string" && body.requestId)
      requestId = body.requestId;
  } catch {
    // A body that is not JSON keeps the status-based message.
  }
  return new OpsApiError(message, response.status, requestId);
}

/**
 * JSON request for endpoints the generated client does not cover yet. Auth and
 * the token retry stay in `authenticatedRequest`, same as the generated client.
 */
export async function requestJson<T>(
  path: string,
  init?: RequestInit,
): Promise<T> {
  const response = await authenticatedRequest(path, init);
  if (!response.ok) throw await errorFrom(response);
  return (await response.json()) as T;
}
