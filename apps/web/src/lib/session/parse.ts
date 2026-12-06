import type { Branding } from "@falak/core/api/generated";
import { normalizeBrandColor } from "../branding/palette";
import type { Org } from "../orgs";

export function stringOrNull(value: unknown): string | null {
  if (typeof value !== "string") return null;
  const trimmed = value.trim();
  return trimmed ? trimmed : null;
}

/**
 * Read the session's branding defensively. Colours must be strict #RRGGBB so
 * an unexpected session payload can never reach the theme stylesheet.
 */
export function parseSessionBranding(value: unknown): Branding | null {
  if (typeof value !== "object" || value === null) return null;
  const source = value as Record<string, unknown>;
  const displayName = stringOrNull(source.display_name);
  const primary = normalizeBrandColor(source.primary);
  const accent = normalizeBrandColor(source.accent);
  const primaryForeground = normalizeBrandColor(source.primary_foreground);
  const logoUrl = stringOrNull(source.logo_url);
  const iconUrl = stringOrNull(source.icon_url);

  if (
    displayName === null &&
    primary === null &&
    accent === null &&
    logoUrl === null &&
    iconUrl === null
  ) {
    return null;
  }

  return {
    display_name: displayName,
    primary,
    accent,
    primary_foreground: primaryForeground,
    logo_url: logoUrl,
    icon_url: iconUrl,
  };
}

export function parseSessionOrg(body: {
  org?: unknown;
  org_id?: string;
  org_name?: string;
}): Org | null {
  if (typeof body.org === "object" && body.org !== null) {
    const source = body.org as { id?: unknown; name?: unknown };
    if (typeof source.id === "string" && source.id) {
      return {
        id: source.id,
        name:
          typeof source.name === "string" && source.name
            ? source.name
            : source.id,
      };
    }
  }
  if (typeof body.org_id === "string" && body.org_id) {
    return {
      id: body.org_id,
      name:
        typeof body.org_name === "string" && body.org_name
          ? body.org_name
          : body.org_id,
    };
  }
  return null;
}
