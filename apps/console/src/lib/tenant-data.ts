import { API_PROXY_BASE_URL } from "./api";

export interface StaffTenantDataStatus {
  environment: string;
  requires_step_up: boolean;
  has_mfa: boolean;
  profiles: string[];
}

export interface TenantDataResult {
  action: string;
  org_id: string;
  anchor_date?: string;
  offset_days?: number;
  profile?: string;
  sites?: string[];
}

export interface TenantDataPayload {
  confirm?: string;
  reason?: string;
  offset_days?: number;
  profile?: string;
  primary_site_name?: string;
  secondary_site_name?: string;
  stepUpToken?: string;
}

async function requestTenantData<T>(
  orgID: string,
  path: string,
  method: "GET" | "POST",
  payload?: TenantDataPayload,
): Promise<T> {
  const headers: Record<string, string> = {
    "Content-Type": "application/json",
  };
  if (payload?.stepUpToken?.trim()) {
    headers["X-Step-Up-Token"] = payload.stepUpToken.trim();
  }
  const { stepUpToken: _ignored, ...body } = payload ?? {};
  const res = await fetch(
    `${API_PROXY_BASE_URL}/api/v1/staff/tenants/${encodeURIComponent(orgID)}/data/${path}`,
    {
      method,
      headers,
      body: method === "POST" ? JSON.stringify(body) : undefined,
      credentials: "same-origin",
    },
  );
  const data = (await res.json().catch(() => ({}))) as T & {
    message?: string;
    error?: { message?: string };
  };
  if (!res.ok) {
    throw new Error(
      data.error?.message || data.message || `HTTP ${res.status}`,
    );
  }
  return data;
}

export function getStaffTenantDataStatus(orgID: string) {
  return requestTenantData<StaffTenantDataStatus>(orgID, "status", "GET");
}

export function resetStaffTenantData(
  orgID: string,
  payload: TenantDataPayload,
) {
  return requestTenantData<TenantDataResult>(orgID, "reset", "POST", payload);
}

export function seedStaffTenantData(orgID: string, payload: TenantDataPayload) {
  return requestTenantData<TenantDataResult>(orgID, "seed", "POST", payload);
}

export function resetAndSeedStaffTenantData(
  orgID: string,
  payload: TenantDataPayload,
) {
  return requestTenantData<TenantDataResult>(
    orgID,
    "reset-and-seed",
    "POST",
    payload,
  );
}
