import type { CapabilityManifest } from "@falak/core/api/generated";

export type { CapabilityManifest };

/** Where a permission is checked. `siteId` narrows a site-scoped grant to one site. */
export type CapabilityScope = { siteId?: string | null };

/** A permission check. The web asks this; the server still enforces every call. */
export type Can = (permission: string, scope?: CapabilityScope) => boolean;

/** The four field states the server reports in `CapabilityManifest.fields`. */
export type FieldState = "hidden" | "masked" | "read_only" | "editable";

/** How a form field renders (IAM design section 8). */
export type FieldMode = "editable" | "readonly" | "masked" | "absent";

/**
 * Whether the manifest grants a permission. Without `siteId` any grant counts.
 * With `siteId`, an org-wide grant counts and a site-scoped grant counts only
 * for a listed site; a location-only grant cannot be matched to a site here,
 * so it does not count.
 */
export function can(
  manifest: CapabilityManifest | null | undefined,
  permission: string,
  scope: CapabilityScope = {},
): boolean {
  if (!manifest || !Object.hasOwn(manifest.permissions, permission)) {
    return false;
  }
  const grant = manifest.permissions[permission];
  if (!grant) return false;
  if (scope.siteId === undefined || scope.siteId === null) return true;
  if (grant.scope === "org") return true;
  return grant.scope === "sites" && (grant.sites ?? []).includes(scope.siteId);
}

/** The state the manifest gives a field group, or null when the manifest does not name it. */
export function fieldState(
  manifest: CapabilityManifest | null | undefined,
  fieldKey: string,
): FieldState | null {
  if (!manifest || !Object.hasOwn(manifest.fields, fieldKey)) return null;
  return manifest.fields[fieldKey] ?? null;
}

/** Whether the active organization has the module switched on. */
export function moduleEnabled(
  manifest: CapabilityManifest | null | undefined,
  module: string,
): boolean {
  return manifest?.modules.includes(module) ?? false;
}

/** A `Can` bound to one manifest. With no manifest yet, every check is false. */
export function canFor(manifest: CapabilityManifest | null | undefined): Can {
  return (permission, scope) => can(manifest, permission, scope);
}

/** A `Can` over a fixed list of permission names, for tests and fixtures. */
export function canOf(permissions: Iterable<string>): Can {
  const granted = new Set(permissions);
  return (permission) => granted.has(permission);
}
