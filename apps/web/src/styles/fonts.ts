/**
 * Estedad Persian Variable Font Configuration
 * Applies 'Estedad' typography across Persian RTL interfaces.
 */

export const ESTEDAD_FONT_FAMILY =
  "'Estedad', 'Vazirmatn', -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif";

export const estedadFontClass = "font-estedad";

export interface FontConfig {
  variableName: string;
  className: string;
  family: string;
}

export const estedadFontConfig: FontConfig = {
  variableName: "--font-estedad",
  className: "font-estedad",
  family: ESTEDAD_FONT_FAMILY,
};
