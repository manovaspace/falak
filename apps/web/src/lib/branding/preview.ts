import { type BrandingTheme, scopedBrandingCss } from "./palette";

export const BRAND_PREVIEW_LIGHT_SELECTOR = ".brand-preview--light";
export const BRAND_PREVIEW_DARK_SELECTOR = ".brand-preview--dark";

export function brandPreviewCss(theme: BrandingTheme, scope = ""): string {
  const prefix = scope ? `${scope} ` : "";
  const lightSelector = `${prefix}${BRAND_PREVIEW_LIGHT_SELECTOR}`;
  const darkSelector = `${prefix}${BRAND_PREVIEW_DARK_SELECTOR}`;
  const brand = scopedBrandingCss(lightSelector, darkSelector, theme);
  return [
    brand,
    `${lightSelector}{color-scheme:light;}`,
    `${darkSelector}{color-scheme:dark;}`,
  ].join("\n");
}
