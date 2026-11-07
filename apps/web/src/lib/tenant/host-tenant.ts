import type { Branding } from "@falak/core/api/generated";
import { tenantSlugFromHost } from "./host";

/** The public answer for the tenant host the page was opened on. */
export type HostTenant = {
  orgId: string;
  /** The organization's current slug. */
  slug: string;
  name: string;
  /** True when the host used a retired slug; the proxy redirects those. */
  retired: boolean;
  branding: Branding;
};

type PublicTenantBody = {
  org_id?: unknown;
  slug?: unknown;
  name?: unknown;
  retired?: unknown;
  branding?: unknown;
};

const API_BASE = "/api/v1";

/** Read GET /public/tenants/{slug}. Null when the body is not a tenant. */
export function parseHostTenant(body: unknown): HostTenant | null {
  if (typeof body !== "object" || body === null) return null;
  const source = body as PublicTenantBody;
  if (
    typeof source.org_id !== "string" ||
    !source.org_id ||
    typeof source.slug !== "string" ||
    !source.slug ||
    typeof source.name !== "string"
  ) {
    return null;
  }
  const branding =
    typeof source.branding === "object" && source.branding !== null
      ? (source.branding as Branding)
      : ({
          display_name: null,
          primary: null,
          accent: null,
          primary_foreground: null,
          logo_url: null,
          icon_url: null,
        } satisfies Branding);
  return {
    orgId: source.org_id,
    slug: source.slug,
    name: source.name,
    retired: source.retired === true,
    branding,
  };
}

/**
 * Ask the API about a tenant slug. Resolves null for an unknown tenant and
 * rejects for a failed lookup, so a caller can tell "no such tenant" from "try
 * again".
 */
export async function fetchHostTenant(
  slug: string,
  fetchImpl: typeof fetch = fetch,
): Promise<HostTenant | null> {
  const response = await fetchImpl(
    `${API_BASE}/public/tenants/${encodeURIComponent(slug)}`,
    { headers: { Accept: "application/json" } },
  );
  if (response.status === 404) return null;
  if (!response.ok)
    throw new Error(`tenant lookup answered ${response.status}`);
  const tenant = parseHostTenant(await response.json());
  if (!tenant) throw new Error("tenant lookup returned an invalid tenant");
  return tenant;
}

let pending: Promise<HostTenant | null> | null = null;

/** The slug of the tenant host this page is on, or null on a non-tenant host. */
export function currentHostSlug(): string | null {
  if (typeof window === "undefined") return null;
  return tenantSlugFromHost(window.location.host);
}

/**
 * The tenant of the current host, looked up once per page load. Resolves null
 * on a non-tenant host (the legacy single-tenant host, the apex) and when the
 * lookup fails: the host never authorizes, so a failed lookup falls back to the
 * session's own organization instead of blocking sign-in. The edge proxy has
 * already refused unknown and unavailable tenant hosts before this runs.
 */
export function resolveHostTenant(): Promise<HostTenant | null> {
  const slug = currentHostSlug();
  if (!slug) return Promise.resolve(null);
  if (!pending) {
    pending = fetchHostTenant(slug).catch(() => {
      pending = null;
      return null;
    });
  }
  return pending;
}

/** Forget the cached lookup (tests, and after an organization switch). */
export function resetHostTenant(): void {
  pending = null;
}
