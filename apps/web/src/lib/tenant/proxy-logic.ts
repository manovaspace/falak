import { tenantHostForSlug, tenantSlugFromHost } from "./host";
import { type HostTenant, parseHostTenant } from "./host-tenant";

/** Headers the proxy sets for the tenant host; a client can never supply them. */
export const TENANT_SLUG_HEADER = "x-falak-tenant-slug";
export const TENANT_ORG_HEADER = "x-falak-tenant-org";
export const TENANT_HEADERS = [TENANT_SLUG_HEADER, TENANT_ORG_HEADER] as const;

/** The answer of one tenant lookup, as the proxy sees it. */
export type TenantLookup =
  | { status: "found"; tenant: HostTenant }
  | { status: "missing" }
  | { status: "error" };

export type TenantDecision =
  /** The host names no tenant: serve the legacy single-tenant app as before. */
  | { kind: "pass" }
  /** A tenant host: serve the app with the tenant's identity on the request. */
  | { kind: "tenant"; slug: string; orgId: string }
  /** A retired slug: send the browser to the organization's current host. */
  | { kind: "redirect"; location: string }
  /** No organization holds or has held this slug. */
  | { kind: "not-found" }
  /** The lookup failed; never fall through to another tenant or a default. */
  | { kind: "unavailable" };

/**
 * Decide what the edge does with a request, from its Host header alone. The
 * host only selects and brands; it never authorizes. An unknown host is a 404
 * and a failed lookup a 503: neither falls back to a default tenant.
 *
 * `lookup` asks the API about a slug (GET /api/v1/public/tenants/{slug}).
 */
export async function decideTenant(
  host: string | null,
  pathAndQuery: string,
  protocol: string,
  lookup: (slug: string) => Promise<TenantLookup>,
): Promise<TenantDecision> {
  const slug = tenantSlugFromHost(host);
  if (!slug || !host) return { kind: "pass" };

  const answer = await lookup(slug);
  if (answer.status === "missing") return { kind: "not-found" };
  if (answer.status === "error") return { kind: "unavailable" };

  const { tenant } = answer;
  if (tenant.retired || tenant.slug !== slug) {
    const currentHost = tenantHostForSlug(host, tenant.slug);
    if (!currentHost) return { kind: "unavailable" };
    return {
      kind: "redirect",
      location: `${protocol}//${currentHost}${pathAndQuery}`,
    };
  }
  return { kind: "tenant", slug: tenant.slug, orgId: tenant.orgId };
}

/** Parse the API's tenant answer into a lookup result. */
export function lookupFromResponse(
  status: number,
  body: unknown,
): TenantLookup {
  if (status === 404) return { status: "missing" };
  if (status !== 200) return { status: "error" };
  const tenant = parseHostTenant(body);
  return tenant ? { status: "found", tenant } : { status: "error" };
}
