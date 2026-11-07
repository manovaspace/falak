/**
 * Tenant hosts: <slug>.falak.<env>. The slug is the one DNS label in front of a
 * known suffix. A host that is not one of these (the apex, the legacy
 * fryto-ops host, localhost itself) belongs to no tenant.
 *
 * The host only selects and brands. It never authorizes: every authenticated
 * request is still scoped by the access token's org claim.
 */

/** Suffixes that carry a tenant slug as the single label in front of them. */
export const DEFAULT_TENANT_HOST_SUFFIXES: readonly string[] = [
  ".falak.demo.manova.space",
  ".falak.manova.space",
  ".localhost",
];

/**
 * Labels Orbit Auth never allocates as slugs. They name platform hosts, so a
 * host such as www.falak.manova.space is not a tenant even though it matches.
 * Keep in step with orbit-auth's reserved list.
 */
const RESERVED_LABELS: ReadonlySet<string> = new Set([
  "admin",
  "administrator",
  "api",
  "app",
  "assets",
  "auth",
  "billing",
  "cdn",
  "dev",
  "demo",
  "docs",
  "falak",
  "git",
  "handbook",
  "help",
  "internal",
  "login",
  "logout",
  "mail",
  "manova",
  "orbit",
  "root",
  "signup",
  "smtp",
  "sta",
  "staging",
  "static",
  "status",
  "support",
  "system",
  "test",
  "www",
]);

const SLUG_PATTERN = /^[a-z][a-z0-9-]{1,28}[a-z0-9]$/;

/** True for a label with Orbit Auth's slug format that is not reserved. */
export function isTenantSlug(label: string): boolean {
  return (
    SLUG_PATTERN.test(label) &&
    !label.includes("--") &&
    !RESERVED_LABELS.has(label)
  );
}

/**
 * The suffix list from NEXT_PUBLIC_TENANT_HOST_SUFFIXES (comma separated, each
 * starting with a dot), or the defaults. A malformed entry is ignored.
 */
export function tenantHostSuffixes(
  configured: string | undefined = process.env.NEXT_PUBLIC_TENANT_HOST_SUFFIXES,
): readonly string[] {
  if (!configured?.trim()) return DEFAULT_TENANT_HOST_SUFFIXES;
  const suffixes = configured
    .split(",")
    .map((entry) => entry.trim().toLowerCase())
    .filter((entry) => /^\.[a-z0-9.-]+$/.test(entry) && !entry.includes(".."));
  return suffixes.length > 0 ? suffixes : DEFAULT_TENANT_HOST_SUFFIXES;
}

/** Split a Host header into its lower-case hostname and optional port. */
function splitHost(host: string): { hostname: string; port: string } {
  const trimmed = host.trim().toLowerCase();
  const separator = trimmed.lastIndexOf(":");
  if (separator > -1 && /^\d+$/.test(trimmed.slice(separator + 1))) {
    return {
      hostname: trimmed.slice(0, separator),
      port: trimmed.slice(separator),
    };
  }
  return { hostname: trimmed, port: "" };
}

/**
 * The tenant slug a Host header names, or null when it names no tenant. Exactly
 * one label may precede the suffix and it must be a valid, unreserved slug, so
 * a.b.falak.manova.space, www.falak.manova.space and falak.manova.space are not
 * tenants.
 */
export function tenantSlugFromHost(
  host: string | null | undefined,
  suffixes: readonly string[] = tenantHostSuffixes(),
): string | null {
  if (!host) return null;
  const { hostname } = splitHost(host);
  for (const suffix of suffixes) {
    if (!hostname.endsWith(suffix)) continue;
    const label = hostname.slice(0, hostname.length - suffix.length);
    if (label && !label.includes(".") && isTenantSlug(label)) return label;
  }
  return null;
}

/**
 * The host for another slug under the same suffix and port, used to redirect a
 * retired slug to the organization's current one. Null when host names no
 * tenant.
 */
export function tenantHostForSlug(
  host: string,
  slug: string,
  suffixes: readonly string[] = tenantHostSuffixes(),
): string | null {
  if (tenantSlugFromHost(host, suffixes) === null || !isTenantSlug(slug)) {
    return null;
  }
  const { hostname, port } = splitHost(host);
  for (const suffix of suffixes) {
    if (hostname.endsWith(suffix)) return `${slug}${suffix}${port}`;
  }
  return null;
}
