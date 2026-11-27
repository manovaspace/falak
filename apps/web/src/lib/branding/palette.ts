import {
  contrastRatio,
  parseTenantSeed,
  type ResolvedSchemeTokens,
  resolveTenantBranding,
  TokenContrastError,
  TokenSchemaError,
} from "@manovaspace/tokens";
import { brandTokensConfig } from "../tokens.generated";

/** The platform default primary, used when branding has no primary. */
export const DEFAULT_BRAND_PRIMARY = "#2563eb";
export const BRAND_WHITE = "#ffffff";
/** Matches `branding.NearBlack` in the API so client previews agree with the server. */
export const BRAND_NEAR_BLACK = "#1a1a1a";
export const MIN_PRIMARY_CONTRAST = 4.5;

const HEX_COLOR = /^#[0-9a-fA-F]{6}$/;
const HEX_LOWER = /^#[0-9a-f]{6}$/;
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
  declarations: Record<string, string>;
};

export type BrandingTheme = {
  light: BrandingPalette;
  dark: BrandingPalette;
};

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
 * Validate tenant `seed.primary` using `@manovaspace/tokens` v2 schema +
 * M3 HCT WCAG contrast check (`TokenContrastError`) plus direct seed contrast
 * parity with the API (`4.5:1` against white or `#1a1a1a`).
 */
export function brandingColorError(primary: string): BrandingColorError | null {
  const normalizedPrimary = normalizeBrandColor(primary);
  if (!normalizedPrimary) return "invalid_color";
  if (brandTextContrast(normalizedPrimary) < MIN_PRIMARY_CONTRAST) {
    return "color_low_contrast";
  }
  try {
    const seed = parseTenantSeed({ seed: { primary: normalizedPrimary } });
    resolveTenantBranding(seed, brandTokensConfig);
    return null;
  } catch (caught) {
    if (caught instanceof TokenContrastError) return "color_low_contrast";
    if (caught instanceof TokenSchemaError) return "invalid_color";
    return "invalid_color";
  }
}

function toBrandingPalette(scheme: ResolvedSchemeTokens): BrandingPalette {
  const { m3 } = scheme;
  const declarations: Record<string, string> = {};
  for (const [name, value] of Object.entries(scheme.mdSysColorVars)) {
    const normalized = value.toLowerCase();
    if (HEX_LOWER.test(normalized)) declarations[name] = normalized;
  }
  for (const [key, value] of Object.entries(scheme.semanticHex)) {
    const normalized = value.toLowerCase();
    if (HEX_LOWER.test(normalized)) declarations[`--${key}`] = normalized;
  }

  return {
    primary: m3.primary,
    primaryForeground: m3.onPrimary,
    primaryHover: m3.primaryHover,
    ring: m3.primary,
    accent: m3.secondaryContainer,
    accentForeground: m3.onSecondaryContainer,
    accentHover: m3.secondaryContainerHover,
    declarations,
  };
}

/**
 * Derive M3 HCT semantic tokens for light and dark from `seed.primary`.
 * Returns null when `primary` is not a strict `#RRGGBB` value or fails
 * M3 HCT token resolution.
 */
export function deriveBrandingTheme(primary: string): BrandingTheme | null {
  const normalizedPrimary = normalizeBrandColor(primary);
  if (!normalizedPrimary) return null;
  try {
    const seed = parseTenantSeed({ seed: { primary: normalizedPrimary } });
    const { resolved } = resolveTenantBranding(seed, brandTokensConfig);
    return {
      light: toBrandingPalette(resolved.schemes.light.standard),
      dark: toBrandingPalette(resolved.schemes.dark.standard),
    };
  } catch {
    return null;
  }
}

/** CSS declarations for one theme. Values are always validated #rrggbb. */
export function paletteDeclarations(palette: BrandingPalette): string {
  return Object.entries(palette.declarations)
    .map(([key, value]) => `${key}:${value};`)
    .join("");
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
