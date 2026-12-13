import type { AuthenticatedRequest } from "@falak/core";
import { accessBlockFromResponse, reportAccessBlock } from "../access-block";
import { observeCapabilitiesVersion } from "../capabilities-version";
import {
  API_BASE,
  REQUEST_TIMEOUT_MS,
  timedFetch,
  UPLOAD_TIMEOUT_MS,
} from "./http";
import { refresh } from "./refresh";
import { getAccessToken } from "./store";

/** Authenticated request adapter for the typed API client; paths are relative to /api/v1. */
export const authenticatedRequest: AuthenticatedRequest = async (
  path,
  init,
) => {
  const url = `${API_BASE}${path.startsWith("/") ? path : `/${path}`}`;
  const send = async (token: string | null) => {
    const headers = new Headers(init?.headers);
    if (token) headers.set("Authorization", `Bearer ${token}`);
    if (!headers.has("Content-Type") && init?.body) {
      headers.set("Content-Type", "application/json");
    }
    const isMultipart =
      headers.get("Content-Type")?.startsWith("multipart/form-data") ||
      (typeof FormData !== "undefined" && init?.body instanceof FormData);
    const response = await timedFetch(
      url,
      { ...init, headers, credentials: "include" },
      isMultipart ? UPLOAD_TIMEOUT_MS : REQUEST_TIMEOUT_MS,
    );
    observeCapabilitiesVersion(response);
    return response;
  };
  let response = await noteAccessBlock(await send(getAccessToken()));
  if (response.status === 401 && (await refresh())) {
    response = await noteAccessBlock(await send(getAccessToken()));
  }
  return response;
};

/**
 * A 403 may be a module or organization gate rather than a permission denial.
 * Record it so the shell can replace the page, without consuming the response
 * the caller still reads.
 */
async function noteAccessBlock(response: Response): Promise<Response> {
  if (response.status === 403) {
    const block = await accessBlockFromResponse(response);
    if (block) reportAccessBlock(block);
  }
  return response;
}
