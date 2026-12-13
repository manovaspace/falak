import { authenticatedRequest } from "./auth-client";

export interface TenantDataStatus {
  environment: string;
  allowed_in_env: boolean;
  profiles: string[];
}

export interface TenantDataResult {
  action: string;
  org_id: string;
  anchor_date?: string;
  offset_days?: number;
  profile?: string;
}

export interface TenantDataActionInput {
  kind: "reset" | "seed" | "reset-and-seed";
  confirm?: string;
  offset_days: number;
  profile: string;
  primary_site_name?: string;
  secondary_site_name?: string;
}

export async function fetchTenantDataStatus(): Promise<TenantDataStatus> {
  const res = await authenticatedRequest("/api/v1/tenant-data/status", {
    method: "GET",
  });
  if (!res.ok) {
    throw new Error(`HTTP ${res.status}`);
  }
  return (await res.json()) as TenantDataStatus;
}

export async function postTenantDataAction({
  kind,
  ...body
}: TenantDataActionInput): Promise<TenantDataResult> {
  const res = await authenticatedRequest(`/api/v1/tenant-data/${kind}`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  const data = (await res.json().catch(() => ({}))) as TenantDataResult & {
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
