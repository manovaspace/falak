import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { contrastRatio } from "../contrast";
import {
  type BrandingTheme,
  brandForeground,
  brandingColorError,
  brandingCss,
  brandTextContrast,
  colorInputValue,
  DEFAULT_BRAND_PRIMARY,
  deriveBrandingTheme,
  isSafeCachedBrandingCss,
  isValidBrandColor,
  normalizeBrandColor,
  scopedBrandingCss,
} from "./palette";

const SURFACES = { light: "#f7f6f1", dark: "#0b0b08" } as const;

const BRAND_COLORS = [
  "#b82132",
  "#ffff00",
  "#0a0a0a",
  "#ff0000",
  "#00ff00",
  "#0000ff",
  "#123456",
  "#ffffff",
];

describe("brand colour validation", () => {
  it("accepts exactly six hex digits and normalises case", () => {
    assert.equal(normalizeBrandColor("  #B82132 "), "#b82132");
    assert.equal(normalizeBrandColor("#ABCDEF"), "#abcdef");
    assert.equal(isValidBrandColor("#000000"), true);
  });

  it("rejects shorthand, alpha, named colours and junk", () => {
    for (const value of [
      "",
      "red",
      "#fff",
      "#GGGGGG",
      "B82132",
      "#B82132FF",
      "transparent",
      "#12 3456",
      null,
    ]) {
      assert.equal(normalizeBrandColor(value), null, String(value));
      assert.equal(isValidBrandColor(value), false, String(value));
    }
  });

  it("mirrors the API's low-contrast rejection", () => {
    assert.equal(brandingColorError("#777777"), "color_low_contrast");
    assert.equal(brandingColorError("#808080"), "color_low_contrast");
    assert.equal(brandingColorError("#ff0000"), "color_low_contrast");
    assert.equal(brandingColorError("#b82132"), null);
    assert.equal(brandingColorError("#ffffff"), null);
  });

  it("validates the accent shape and the API's contrast rule", () => {
    assert.equal(brandingColorError("#b82132", "#777777"), null);
    assert.equal(brandingColorError("#b82132", "#999999"), null);
    assert.equal(brandingColorError("#b82132", "blue"), "invalid_color");
  });

  it("picks the same white/near-black foreground as the API", () => {
    assert.equal(brandForeground("#ffffff").color, "#1a1a1a");
    assert.equal(brandForeground("#b82132").color, "#ffffff");
    assert.ok(brandTextContrast("#b82132") >= 4.5);
  });

  it("falls back to the platform default primary for the native colour input", () => {
    assert.equal(colorInputValue("nope"), DEFAULT_BRAND_PRIMARY);
    assert.equal(colorInputValue("#ABCDEF"), "#abcdef");
  });
});

describe("palette derivation", () => {
  it("is deterministic", () => {
    assert.deepEqual(
      deriveBrandingTheme("#b82132", "#8d1523"),
      deriveBrandingTheme("#b82132", "#8d1523"),
    );
  });

  it("returns null only for an invalid primary", () => {
    assert.equal(deriveBrandingTheme("red"), null);
    assert.ok(deriveBrandingTheme("#b82132"));
    // A malformed accent is ignored so the preview can still render.
    assert.ok(deriveBrandingTheme("#b82132", "blue"));
  });

  for (const primary of BRAND_COLORS) {
    it(`keeps readable text and UI steps for ${primary}`, () => {
      const theme = deriveBrandingTheme(primary) as BrandingTheme;
      assert.ok(theme);
      for (const mode of ["light", "dark"] as const) {
        const palette = theme[mode];
        const surface = SURFACES[mode];
        assert.ok(
          contrastRatio(palette.primaryForeground, palette.primary) >= 4.5,
          `${mode} primary text ${primary}`,
        );
        assert.ok(
          contrastRatio(palette.primary, surface) >= 4.5,
          `${mode} primary on surface ${primary}`,
        );
        assert.ok(
          contrastRatio(palette.primaryHover, palette.primaryForeground) >= 4.5,
          `${mode} hover text ${primary}`,
        );
        assert.ok(
          contrastRatio(palette.ring, surface) >= 3,
          `${mode} ring ${primary}`,
        );
        assert.ok(
          contrastRatio(palette.accentForeground, palette.accent) >= 4.5,
          `${mode} accent text ${primary}`,
        );
        assert.ok(
          contrastRatio(palette.accentHover, palette.accentForeground) >= 4.5,
          `${mode} accent hover ${primary}`,
        );
      }
    });
  }

  it("uses the tenant accent when it is valid", () => {
    const theme = deriveBrandingTheme("#b82132", "#8d1523");
    assert.ok(theme);
    assert.equal(theme.light.accent, "#8d1523");
    assert.equal(theme.dark.accent, "#8d1523");
  });
});

describe("theme stylesheet", () => {
  const theme = deriveBrandingTheme("#b82132");
  assert.ok(theme);

  it("writes root and dark variable blocks only", () => {
    const css = brandingCss(theme);
    assert.match(css, /^:root:root\{/);
    assert.match(css, /\n\.dark\.dark\{/);
    assert.equal(isSafeCachedBrandingCss(css), true);
    assert.doesNotMatch(css, /style=|url\(|@import|expression|javascript:/i);
    assert.match(css, /--primary:#[0-9a-f]{6};/);
    assert.match(css, /--primary-foreground:#[0-9a-f]{6};/);
    assert.match(css, /--ring:#[0-9a-f]{6};/);
    assert.match(css, /--accent-foreground:#[0-9a-f]{6};/);
    assert.match(css, /--sidebar-accent:#[0-9a-f]{6};/);
  });

  it("scopes the live preview without touching the root", () => {
    const css = scopedBrandingCss(
      ".brand-preview--light",
      ".brand-preview--dark",
      theme,
    );
    assert.doesNotMatch(css, /:root/);
    assert.match(css, /^\.brand-preview--light\{/);
    assert.match(css, /\.brand-preview--dark\{/);
  });

  it("rejects cached CSS that is not the exact generated shape", () => {
    assert.equal(isSafeCachedBrandingCss("body{background:url(x)}"), false);
    assert.equal(isSafeCachedBrandingCss(":root{--primary:red;}"), false);
  });
});
