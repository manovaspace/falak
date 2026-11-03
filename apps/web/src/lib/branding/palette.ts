import {
  contrastRatio,
  relativeLuminance,
  rgbToHex,
  rgbToHsl,
} from "../contrast";

/** The platform default for Fryto (tenant 1), used when branding has no primary. */
export const DEFAULT_BRAND_PRIMARY = "#b82132";
export const BRAND_WHITE = "#ffffff";
/** Matches `branding.NearBlack` in the API so client previews agree with the server. */
export const BRAND_NEAR_BLACK = "#1a1a1a";
export const MIN_PRIMARY_CONTRAST = 4.5;
export const MIN_ACCENT_CONTRAST = 3;

// The surfaces these derived tokens sit on. They mirror the token scale's
// light and dark background values in app/tokens.css.
const LIGHT_SURFACE = "#f7f6f1";
const DARK_SURFACE = "#0b0b08";

const HEX_COLOR = /^#[0-9a-fA-F]{6}$/;
const SAFE_CACHED_CSS =
  /^:root:root\{(?:--[a-z0-9-]+:#[0-9a-f]{6};)+\}\n\.dark\.dark\{(?:--[a-z0-9-]+:#[0-9a-f]{6};)+\}$/;

export type BrandingColorError = "invalid_color" | "color_low_contrast";

export type BrandingPalette = {
  primary: string;
  primaryForeground: string;
  primaryHover: string;
  ring: string;
  accent: string;
  accentForeground: string;
  accentHover: string;
};

export type BrandingTheme = {
  light: BrandingPalette;
  dark: BrandingPalette;
};

const clamp = (value: number, min: number, max: number) =>
  Math.min(Math.max(value, min), max);

/** Strict #RRGGBB normalisation; alpha, shorthand and named colours are rejected. */
export function normalizeBrandColor(value: unknown): string | null {
  if (typeof value !== "string") return null;
  const trimmed = value.trim();
  if (!HEX_COLOR.test(trimmed)) return null;
  return trimmed.toLowerCase();
}

export function isValidBrandColor(value: unknown): boolean {
  return normalizeBrandColor(value) !== null;
}

/** White or near-black, whichever the API would choose for this colour. */
export function brandForeground(color: string): {
  color: string;
  ratio: number;
} {
  const white = contrastRatio(color, BRAND_WHITE);
  const nearBlack = contrastRatio(color, BRAND_NEAR_BLACK);
  return nearBlack > white
    ? { color: BRAND_NEAR_BLACK, ratio: nearBlack }
    : { color: BRAND_WHITE, ratio: white };
}

/** The best contrast a colour can offer against white or near-black. */
export function brandTextContrast(color: string): number {
  return brandForeground(color).ratio;
}

/**
 * Mirror the API's validation exactly so a preview can explain a rejection
 * before the request is made. The API also rejects an accent that cannot reach
 * 3:1 against white or near-black.
 */
export function brandingColorError(
  primary: string,
  accent?: string | null,
): BrandingColorError | null {
  const normalizedPrimary = normalizeBrandColor(primary);
  if (!normalizedPrimary) return "invalid_color";
  if (brandTextContrast(normalizedPrimary) < MIN_PRIMARY_CONTRAST) {
    return "color_low_contrast";
  }

  if (accent === undefined || accent === null || accent.trim() === "") {
    return null;
  }
  const normalizedAccent = normalizeBrandColor(accent);
  if (!normalizedAccent) return "invalid_color";
  if (brandTextContrast(normalizedAccent) < MIN_ACCENT_CONTRAST) {
    return "color_low_contrast";
  }
  return null;
}

/**
 * Move the brand colour away from the page surface until it is readable as
 * text (4.5:1) and its own foreground stays readable (4.5:1). The search is a
 * deterministic 1% lightness walk, so every render and test gets the same
 * result.
 */
function adjustPrimary(
  base: string,
  surface: string,
  direction: -1 | 1,
): string {
  const { h, s, l } = rgbToHsl(base);
  for (let step = 0; step <= 100; step += 1) {
    const lightness = clamp(l + step * direction, 0, 100);
    const candidate = rgbToHex({ h, s, l: lightness });
    if (
      contrastRatio(candidate, surface) >= MIN_PRIMARY_CONTRAST &&
      brandForeground(candidate).ratio >= MIN_PRIMARY_CONTRAST
    ) {
      return candidate;
    }
    if (lightness <= 0 || lightness >= 100) break;
  }
  return direction < 0 ? "#000000" : "#ffffff";
}

/** A hover step that keeps the current foreground readable. */
function adjustHover(base: string, foreground: string): string {
  const { h, s, l } = rgbToHsl(base);
  const preferred = foreground === BRAND_WHITE ? -1 : 1;
  for (const direction of [preferred, -preferred]) {
    for (let step = 1; step <= 20; step += 1) {
      const lightness = clamp(l + step * direction, 0, 100);
      if (lightness === l) continue;
      const candidate = rgbToHex({ h, s, l: lightness });
      if (contrastRatio(candidate, foreground) >= MIN_PRIMARY_CONTRAST) {
        return candidate;
      }
    }
  }
  return base;
}

/** A readable foreground for an accent surface, tinted toward the hue when possible. */
function accentForegroundFor(accent: string): string {
  const { h, s, l } = rgbToHsl(accent);
  const darkForeground = relativeLuminance(accent) > 0.18;
  const direction = darkForeground ? -1 : 1;
  const start = darkForeground ? Math.min(l, 32) : Math.max(l, 68);
  for (let step = 0; step <= 100; step += 1) {
    const lightness = clamp(start + step * direction, 0, 100);
    const candidate = rgbToHex({ h, s, l: lightness });
    if (contrastRatio(candidate, accent) >= MIN_PRIMARY_CONTRAST) {
      return candidate;
    }
    if (lightness <= 0 || lightness >= 100) break;
  }
  return brandForeground(accent).color;
}

/** A soft accent tint of the primary, matching the token scale's light/dark steps. */
function derivedAccent(primary: string, theme: "light" | "dark"): string {
  const { h, s } = rgbToHsl(primary);
  return rgbToHex({ h, s, l: theme === "light" ? 94 : 6 });
}

function paletteFor(
  primary: string,
  accent: string | null,
  theme: "light" | "dark",
): BrandingPalette {
  const surface = theme === "light" ? LIGHT_SURFACE : DARK_SURFACE;
  // Move away from a light surface (darker) or a dark surface (lighter).
  const direction = theme === "light" ? -1 : 1;
  const adjustedPrimary = adjustPrimary(primary, surface, direction);
  const foreground = brandForeground(adjustedPrimary).color;
  const accentBase = accent ?? derivedAccent(adjustedPrimary, theme);
  const accentForeground = accentForegroundFor(accentBase);

  return {
    primary: adjustedPrimary,
    primaryForeground: foreground,
    primaryHover: adjustHover(adjustedPrimary, foreground),
    ring: adjustedPrimary,
    accent: accentBase,
    accentForeground,
    accentHover: adjustHover(accentBase, accentForeground),
  };
}

/**
 * Derive every brand-owned semantic token for both themes. Returns null when
 * the primary is not a strict #RRGGBB value; a malformed accent is ignored so
 * the live preview can still render the rest of the form.
 */
export function deriveBrandingTheme(
  primary: string,
  accent?: string | null,
): BrandingTheme | null {
  const normalizedPrimary = normalizeBrandColor(primary);
  if (!normalizedPrimary) return null;
  const normalizedAccent = accent ? normalizeBrandColor(accent) : null;
  return {
    light: paletteFor(normalizedPrimary, normalizedAccent, "light"),
    dark: paletteFor(normalizedPrimary, normalizedAccent, "dark"),
  };
}

/** CSS declarations for one theme. Values are always validated #rrggbb. */
export function paletteDeclarations(palette: BrandingPalette): string {
  return [
    `--primary:${palette.primary};`,
    `--primary-foreground:${palette.primaryForeground};`,
    `--primary-hover:${palette.primaryHover};`,
    `--ring:${palette.ring};`,
    `--accent:${palette.accent};`,
    `--accent-foreground:${palette.accentForeground};`,
    `--accent-hover:${palette.accentHover};`,
    `--sidebar-primary:${palette.primary};`,
    `--sidebar-primary-foreground:${palette.primaryForeground};`,
    `--sidebar-accent:${palette.accent};`,
    `--sidebar-accent-foreground:${palette.accentForeground};`,
    `--sidebar-ring:${palette.ring};`,
    `--chart-1:${palette.primary};`,
  ].join("");
}

/**
 * The stylesheet applied to the document root for both light and dark. The
 * doubled selectors outrank the token scale's `:root`/`.dark` rules no matter
 * which stylesheet the framework appends last.
 */
export function brandingCss(theme: BrandingTheme): string {
  return `:root:root{${paletteDeclarations(theme.light)}}\n.dark.dark{${paletteDeclarations(theme.dark)}}`;
}

/** A scoped stylesheet for the live preview, so drafting never changes the shell. */
export function scopedBrandingCss(
  lightSelector: string,
  darkSelector: string,
  theme: BrandingTheme,
): string {
  return [
    `${lightSelector}{${paletteDeclarations(theme.light)}}`,
    `${darkSelector}{${paletteDeclarations(theme.dark)}}`,
  ].join("\n");
}

/**
 * The inline boot script accepts only the exact shape `brandingCss` writes.
 * This keeps a stale localStorage value from becoming arbitrary CSS.
 */
export function isSafeCachedBrandingCss(value: unknown): value is string {
  return typeof value === "string" && SAFE_CACHED_CSS.test(value);
}

/** Parse a hex value for the native colour input, falling back to the platform default. */
export function colorInputValue(value: string): string {
  return normalizeBrandColor(value) ?? DEFAULT_BRAND_PRIMARY;
}
