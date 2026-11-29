import {
  type BrandingTheme,
  brandingCss,
  deriveBrandingTheme,
  isSafeCachedBrandingCss,
} from "./palette";

export const BRANDING_STYLE_ID = "falak-tenant-branding";
export const BRANDING_CACHE_PREFIX = "falak-branding:";
export const BRANDING_LAST_KEY = "falak-branding:last";

export type CachedBranding = {
  display_name: string | null;
  primary: string;
  accent?: string | null;
  css: string;
};

function cacheKey(orgId: string): string {
  return `${BRANDING_CACHE_PREFIX}${orgId}`;
}

/**
 * Write the stylesheet this viewer already saw for one organization. Every
 * storage failure is ignored: the API remains the source of truth.
 */
export function cacheBrandingTheme(
  orgId: string,
  theme: BrandingTheme,
  branding: {
    display_name: string | null;
    primary: string;
    accent?: string | null;
  },
): void {
  if (!orgId) return;
  const css = brandingCss(theme);
  if (!isSafeCachedBrandingCss(css)) return;
  try {
    localStorage.setItem(
      cacheKey(orgId),
      JSON.stringify({
        display_name: branding.display_name,
        primary: branding.primary,
        accent: branding.accent ?? null,
        css,
      } satisfies CachedBranding),
    );
    localStorage.setItem(BRANDING_LAST_KEY, orgId);
  } catch {}
}

export function readCachedBranding(orgId: string): CachedBranding | null {
  if (!orgId) return null;
  try {
    return parseCachedBranding(localStorage.getItem(cacheKey(orgId)));
  } catch {
    return null;
  }
}

/** The last organization's cached stylesheet, for the pre-hydration boot script. */
export function readLastCachedBranding(): CachedBranding | null {
  try {
    const orgId = localStorage.getItem(BRANDING_LAST_KEY);
    return orgId ? readCachedBranding(orgId) : null;
  } catch {
    return null;
  }
}

export function clearCachedBranding(orgId?: string): void {
  try {
    if (orgId) {
      localStorage.removeItem(cacheKey(orgId));
      if (localStorage.getItem(BRANDING_LAST_KEY) === orgId) {
        localStorage.removeItem(BRANDING_LAST_KEY);
      }
      return;
    }
    const keys: string[] = [];
    for (let index = 0; index < localStorage.length; index += 1) {
      const key = localStorage.key(index);
      if (key?.startsWith(BRANDING_CACHE_PREFIX)) keys.push(key);
    }
    for (const key of keys) localStorage.removeItem(key);
  } catch {}
}

export function parseCachedBranding(raw: string | null): CachedBranding | null {
  if (!raw) return null;
  try {
    const value = JSON.parse(raw) as Partial<CachedBranding>;
    if (!isSafeCachedBrandingCss(value.css)) return null;
    if (typeof value.primary !== "string") return null;
    return {
      display_name:
        typeof value.display_name === "string" ? value.display_name : null,
      primary: value.primary,
      accent: typeof value.accent === "string" ? value.accent : null,
      css: value.css,
    };
  } catch {
    return null;
  }
}

/**
 * Apply both theme blocks to the document. A style element, not an inline
 * style attribute, so light and dark can carry different values.
 */
export function applyBrandingTheme(
  theme: BrandingTheme | null,
  doc: Document | null = typeof document === "undefined" ? null : document,
): void {
  if (!doc?.head) return;
  const existing = doc.getElementById(BRANDING_STYLE_ID);
  if (!theme) {
    existing?.remove();
    return;
  }
  const css = brandingCss(theme);
  if (!isSafeCachedBrandingCss(css)) return;
  const style =
    existing && existing.tagName === "STYLE"
      ? (existing as HTMLStyleElement)
      : doc.createElement("style");
  style.id = BRANDING_STYLE_ID;
  style.textContent = css;
  if (existing?.tagName !== "STYLE") doc.head.appendChild(style);
}

/** Apply the cached theme before React has a session (used outside the inline boot script). */
export function applyCachedBrandingTheme(
  doc: Document | null = typeof document === "undefined" ? null : document,
): void {
  const cached = readLastCachedBranding();
  if (!cached || !doc?.head) return;
  const existing = doc.getElementById(BRANDING_STYLE_ID);
  if (existing && existing.tagName === "STYLE") {
    (existing as HTMLStyleElement).textContent = cached.css;
    return;
  }
  const style = doc.createElement("style");
  style.id = BRANDING_STYLE_ID;
  style.textContent = cached.css;
  doc.head.appendChild(style);
}

/** Derive the M3 HCT variables a branding record should apply, or null when it has no primary. */
export function themeForBranding(
  branding: { primary: string | null; accent?: string | null } | null,
): BrandingTheme | null {
  if (!branding?.primary) return null;
  return deriveBrandingTheme(branding.primary);
}
