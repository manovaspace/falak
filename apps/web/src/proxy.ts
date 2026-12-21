import { type NextRequest, NextResponse } from "next/server";
import {
  createTenantLookupCache,
  decideTenant,
  isRscRequest,
  lookupFromResponse,
  PRODUCT_HOME_PATH,
  TENANT_HEADERS,
  TENANT_LOOKUP_TTL_MS,
  TENANT_ORG_HEADER,
  TENANT_SLUG_HEADER,
  type TenantLookup,
} from "./lib/tenant/proxy-logic";

const LOOKUP_TIMEOUT_MS = 2_500;

/** Ask the API about a tenant slug. Any failure is an error, never a default. */
async function fetchTenant(slug: string): Promise<TenantLookup> {
  const apiOrigin = (
    process.env.API_INTERNAL_URL || "http://localhost:10101"
  ).replace(/\/$/, "");
  try {
    const response = await fetch(
      `${apiOrigin}/api/v1/public/tenants/${encodeURIComponent(slug)}`,
      {
        headers: { Accept: "application/json" },
        cache: "no-store",
        signal: AbortSignal.timeout(LOOKUP_TIMEOUT_MS),
      },
    );
    const body = response.status === 200 ? await response.json() : null;
    return lookupFromResponse(response.status, body);
  } catch {
    return { status: "error" };
  }
}

const lookupTenant = createTenantLookupCache(fetchTenant, {
  ttlMs: TENANT_LOOKUP_TTL_MS,
});

/**
 * The tenant edge: <slug>.falak.<env>. It maps the Host header to a tenant
 * before any page renders. The host only selects and brands; it never
 * authorizes, because every API request is still scoped by the access token's
 * org claim.
 *
 * - localhost and unknown hosts pass through (local development only); they
 *   name no tenant and never fall back to one
 * - the bare product host serves the workspace opener at "/" (rewritten to
 *   PRODUCT_HOME_PATH); every other document on a product host (the bare host
 *   or a reserved label such as auth.) redirects to the bare host's root
 * - an unknown tenant is a 404 page and a failed lookup a 503 page, never a
 *   default tenant
 * - a retired slug redirects to the organization's current host
 * - the x-falak-tenant-* request headers are removed from every request first,
 *   so a client cannot pretend to be a tenant
 * - client-side RSC navigations/prefetches skip the API lookup (owner decision
 *   #1441: 5A); document loads use a bounded 60 s TTL cache
 */
export async function proxy(request: NextRequest) {
  const headers = new Headers(request.headers);
  for (const name of TENANT_HEADERS) headers.delete(name);

  const { pathname, search, protocol } = request.nextUrl;
  if (isRscRequest(search, request.headers.get("rsc"))) {
    return NextResponse.next({ request: { headers } });
  }

  const decision = await decideTenant(
    request.headers.get("host"),
    `${pathname}${search}`,
    protocol,
    lookupTenant,
  );

  switch (decision.kind) {
    case "redirect":
      return NextResponse.redirect(decision.location, 307);
    case "product-home":
      return NextResponse.rewrite(new URL(PRODUCT_HOME_PATH, request.url), {
        request: { headers },
      });
    case "not-found":
      return NextResponse.rewrite(new URL("/tenant-not-found", request.url), {
        status: 404,
      });
    case "unavailable":
      return NextResponse.rewrite(new URL("/tenant-unavailable", request.url), {
        status: 503,
      });
    case "tenant":
      headers.set(TENANT_SLUG_HEADER, decision.slug);
      headers.set(TENANT_ORG_HEADER, decision.orgId);
      return NextResponse.next({ request: { headers } });
    default:
      return NextResponse.next({ request: { headers } });
  }
}

export const config = {
  // Documents only: not the API rewrite, Next internals, or files with an
  // extension (the public brand assets, favicons, fonts).
  matcher: ["/((?!api/|_next/|.*\\..*).*)"],
};
