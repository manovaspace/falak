import {
  isAuthProductHost,
  productHost,
  tenantHostForSlug,
  tenantSlugFromHost,
  underProductSuffix,
} from "./host";
import { type HostTenant, parseHostTenant } from "./host-tenant";

/** Headers the proxy sets for the tenant host; a client can never supply them. */
export const TENANT_SLUG_HEADER = "x-falak-tenant-slug";
export const TENANT_ORG_HEADER = "x-falak-tenant-org";
export const TENANT_HEADERS = [TENANT_SLUG_HEADER, TENANT_ORG_HEADER] as const;

/**
 * Public pages served on every Falak host (the bare product host, tenant hosts
 * and reserved labels alike) with no tenant lookup and no sign-in. Google's
 * consent screen links to /privacy, so it must answer before any tenant is known.
 */
export const PUBLIC_PATHS: ReadonlySet<string> = new Set(["/privacy"]);

/** The pathname of a path and query, without trailing slashes; "/" for the root. */
function normalizedPathname(pathAndQuery: string): string {
  const path = (pathAndQuery.split("?")[0] ?? "").replace(/\/+$/, "");
  return path || "/";
}

function isPublicPath(pathAndQuery: string): boolean {
  return PUBLIC_PATHS.has(normalizedPathname(pathAndQuery));
}

/**
 * The workspace opener. The proxy rewrites the bare product host's root to it.
 * A direct request on a product or tenant host redirects to that host's root;
 * localhost serves it for local development.
 */
export const PRODUCT_HOME_PATH = "/falak-home";

/** The answer of one tenant lookup, as the proxy sees it. */
export type TenantLookup =
  | { status: "found"; tenant: HostTenant }
  | { status: "missing" }
  | { status: "error" };

/** Default TTL for cached cold tenant lookups in `proxy.ts` (owner decision #1441: 5A). */
export const TENANT_LOOKUP_TTL_MS = 60_000;

/**
 * True for Next.js App Router client-side RSC navigations and prefetches.
 * The document request already resolved the tenant and the API enforces
 * tenant authorization on every call, so skipping the edge lookup here
 * removes an extra roundtrip per in-app click.
 */
export function isRscRequest(
  search: string,
  rscHeader: string | null,
): boolean {
  if (rscHeader === "1") return true;
  if (!search) return false;
  return new URLSearchParams(search).has("_rsc");
}

/**
 * Small bounded TTL cache for tenant lookups. Never caches `{ status: "error" }`
 * so transient API outages recover immediately on the next request.
 */
export function createTenantLookupCache(
  lookup: (slug: string) => Promise<TenantLookup>,
  options: { ttlMs?: number; maxEntries?: number; now?: () => number } = {},
): (slug: string) => Promise<TenantLookup> {
  const ttlMs = options.ttlMs ?? TENANT_LOOKUP_TTL_MS;
  const maxEntries = options.maxEntries ?? 256;
  const now = options.now ?? Date.now;
  const entries = new Map<string, { value: TenantLookup; expiresAt: number }>();

  return async (slug: string) => {
    const t = now();
    const cached = entries.get(slug);
    if (cached && cached.expiresAt > t) return cached.value;
    if (cached) entries.delete(slug);

    const value = await lookup(slug);
    if (value.status !== "error") {
      if (entries.size >= maxEntries) {
        const oldest = entries.keys().next().value;
        if (oldest !== undefined) entries.delete(oldest);
      }
      entries.set(slug, { value, expiresAt: t + ttlMs });
    }
    return value;
  };
}

export type TenantDecision =
  /**
   * Localhost, an unknown host, or a public path (/privacy): served as is. This
   * is local development, never a tenant and never a default tenant.
   */
  | { kind: "pass" }
  /** The bare product host at "/": rewrite to the workspace opener. */
  | { kind: "product-home" }
  /** A tenant host: serve the app with the tenant's identity on the request. */
  | { kind: "tenant"; slug: string; orgId: string }
  /**
   * A retired slug, or a document on a product host other than the opener:
   * send the browser to the bare product host's root.
   */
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
 * Product hosts (the bare host and one reserved label in front of it) serve
 * only the workspace opener at "/" and /privacy. Every other document there
 * redirects to the bare host's root, and nothing signs in without a tenant.
 *
 * `lookup` asks the API about a slug (GET /api/v1/public/tenants/{slug}).
 */
export async function decideTenant(
  host: string | null,
  pathAndQuery: string,
  protocol: string,
  lookup: (slug: string) => Promise<TenantLookup>,
): Promise<TenantDecision> {
  if (isPublicPath(pathAndQuery)) return { kind: "pass" };
  const pathname = normalizedPathname(pathAndQuery);
  const product = productHost(host);
  if (product) {
    if (product.kind === "bare" && pathname === "/") {
      return { kind: "product-home" };
    }
    if (
      product.kind === "reserved" &&
      isAuthProductHost(host) &&
      pathname === "/oauth/authorize"
    ) {
      return { kind: "pass" };
    }
    return {
      kind: "redirect",
      location: `${protocol}//${product.bareHost}/`,
    };
  }
  const slug = tenantSlugFromHost(host);
  if (!slug || !host) {
    // Under a product suffix, a label that is neither a tenant slug nor a
    // reserved name (a.b.falak.<env>, an invalid slug) belongs to no one.
    return underProductSuffix(host) ? { kind: "not-found" } : { kind: "pass" };
  }
  if (pathname === PRODUCT_HOME_PATH) {
    return { kind: "redirect", location: `${protocol}//${host}/` };
  }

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
