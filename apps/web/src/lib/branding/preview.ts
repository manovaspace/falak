import { type BrandingTheme, scopedBrandingCss } from "./palette";

// The preview must show true light and dark surfaces even when the shell is in
// the other mode, so each panel carries the token scale's own base variables.
const LIGHT_BASE = [
  "--background:hsl(40 15.8% 96.3%);",
  "--foreground:hsl(0 0% 10.2%);",
  "--card:hsl(0 0% 100%);",
  "--card-foreground:hsl(0 0% 10.2%);",
  "--secondary:hsl(45 12.5% 93.7%);",
  "--secondary-foreground:hsl(0 0% 10.2%);",
  "--muted:hsl(45 12.5% 93.7%);",
  "--muted-foreground:hsl(205.7 3.3% 41.4%);",
  "--border:hsl(40 10.3% 88.6%);",
  "--input:hsl(40 10.3% 88.6%);",
  "color-scheme:light;",
].join("");

const DARK_BASE = [
  "--background:hsl(40 15.8% 3.7%);",
  "--foreground:hsl(0 0% 89.8%);",
  "--card:hsl(0 0% 0%);",
  "--card-foreground:hsl(0 0% 89.8%);",
  "--secondary:hsl(45 12.5% 6.3%);",
  "--secondary-foreground:hsl(0 0% 89.8%);",
  "--muted:hsl(45 12.5% 6.3%);",
  "--muted-foreground:hsl(205.7 3.3% 58.6%);",
  "--border:hsl(40 10.3% 11.4%);",
  "--input:hsl(40 10.3% 11.4%);",
  "color-scheme:dark;",
].join("");

export const BRAND_PREVIEW_LIGHT_SELECTOR = ".brand-preview--light";
export const BRAND_PREVIEW_DARK_SELECTOR = ".brand-preview--dark";

export function brandPreviewCss(theme: BrandingTheme, scope = ""): string {
  const prefix = scope ? `${scope} ` : "";
  const lightSelector = `${prefix}${BRAND_PREVIEW_LIGHT_SELECTOR}`;
  const darkSelector = `${prefix}${BRAND_PREVIEW_DARK_SELECTOR}`;
  const brand = scopedBrandingCss(lightSelector, darkSelector, theme);
  return [
    brand,
    `${lightSelector}{${LIGHT_BASE}}`,
    `${darkSelector}{${DARK_BASE}}`,
  ].join("\n");
}
