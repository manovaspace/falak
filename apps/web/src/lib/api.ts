import {
  type AuthenticatedRequest,
  OpsApiClient,
  OpsApiError,
} from "@fryto/ops-core";
import type {
  MovementBatch,
  MovementBatchInput,
} from "@fryto/ops-core/api/generated";

/**
 * Browser authenticated request adapter routing through Next.js rewrite (/api/v1 -> API_INTERNAL_URL).
 * Automatically injects authorization header if token exists in session.
 */
const requestAdapter: AuthenticatedRequest = async (path, init) => {
  const normalizedPath = path.startsWith("/") ? path : `/${path}`;
  const url = `/api/v1${normalizedPath}`;

  const headers = new Headers(init?.headers);
  if (typeof window !== "undefined") {
    const token = localStorage.getItem("fryto-access-token");
    if (token && !headers.has("Authorization")) {
      headers.set("Authorization", `Bearer ${token}`);
    }
  }

  if (!headers.has("Content-Type") && init?.body) {
    headers.set("Content-Type", "application/json");
  }

  return fetch(url, {
    ...init,
    headers,
  });
};

export const opsApi = new OpsApiClient(requestAdapter);
export type { MovementBatch, MovementBatchInput };
export { OpsApiError };
