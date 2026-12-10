import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import { parseBrandTokens, resolveBrandTokens } from "@manovaspace/tokens";
import { contrastRatio, parseColor, type Rgb } from "../lib/contrast";

const brandTokensPath = path.resolve(
  __dirname,
  "../../public/brand.tokens.json",
);
const rawBrandTokens = JSON.parse(fs.readFileSync(brandTokensPath, "utf-8"));
const brandConfig = parseBrandTokens(rawBrandTokens);
const resolvedBrand = resolveBrandTokens(rawBrandTokens);

/**
 * The app loads exactly one webfont: the Vazirmatn face that `next/font`
 * self-hosts in `layout.tsx`. Every typography token in brand.tokens.json must
 * therefore resolve to that family.
 */
describe("Typography tokens point at the loaded font", () => {
  const loadedFontRoles = ["sans", "data"] as const;

  for (const role of loadedFontRoles) {
    it(`--font-${role} starts with the next/font Vazirmatn variable`, () => {
      assert.ok(
        brandConfig.font[role].startsWith("var(--font-vazirmatn)"),
        `--font-${role} must use var(--font-vazirmatn); got "${brandConfig.font[role]}"`,
      );
    });

    it(`--font-${role} never names a webfont the app does not load`, () => {
      for (const unloaded of ["Estedad", "Fredoka", "Inter", "IBM Plex Mono"]) {
        assert.ok(
          !brandConfig.font[role].includes(unloaded),
          `--font-${role} names ${unloaded}, which this app never loads`,
        );
      }
    });
  }

  // Documented structure check: `next/font/google` cannot be imported in Bun
  // outside Next.js, and Happy DOM does not load `globals.css`.
  it("loads Vazirmatn through next/font and wires OrbitTokensHead + TokenProvider", () => {
    const layoutPath = path.resolve(__dirname, "layout.tsx");
    const layout = fs.readFileSync(layoutPath, "utf-8");
    assert.ok(
      layout.includes('from "next/font/google"') &&
        layout.includes("Vazirmatn(") &&
        layout.includes('variable: "--font-vazirmatn"') &&
        layout.includes("OrbitTokensHead") &&
        layout.includes("brandTokens"),
      "layout.tsx must self-host Vazirmatn under --font-vazirmatn and provide brandTokens",
    );
  });

  it("sets the body family from the token stack", () => {
    const globalsPath = path.resolve(__dirname, "globals.css");
    const globals = fs.readFileSync(globalsPath, "utf-8");
    assert.ok(
      /body\s*\{[^}]*font-family:\s*var\(--font-sans\)/s.test(globals),
      "globals.css must set body font-family from var(--font-sans)",
    );
  });
});

/**
 * Muted text is the small print on cards, tabs and secondary surfaces. It has
 * to clear WCAG AA (4.5:1) on every surface it can land on across light & dark.
 */
describe("Muted foreground meets WCAG AA", () => {
  const surfaces = ["background", "muted", "secondary"] as const;
  const schemes = ["light", "dark"] as const;

  for (const scheme of schemes) {
    const semantic = resolvedBrand.schemes[scheme].standard.semanticHex;
    for (const surface of surfaces) {
      it(`--muted-foreground on --${surface} in ${scheme}`, () => {
        const foreground = semantic["muted-foreground"];
        const background = semantic[surface];
        assert.ok(
          foreground && background,
          `missing --muted-foreground or --${surface} in ${scheme}`,
        );
        const ratio = contrastRatio(foreground, background);
        assert.ok(
          ratio >= 4.5,
          `--muted-foreground on --${surface} in ${scheme} is ${ratio.toFixed(
            2,
          )}:1, below 4.5:1`,
        );
      });
    }
  }
});

/** Composite a translucent token over an opaque surface, as CSS color-mix does. */
function mix(foreground: string, background: string, alpha: number): Rgb {
  const fg = parseColor(foreground);
  const bg = parseColor(background);
  return {
    r: fg.r * alpha + bg.r * (1 - alpha),
    g: fg.g * alpha + bg.g * (1 - alpha),
    b: fg.b * alpha + bg.b * (1 - alpha),
  };
}

/**
 * The warning tone is used both as status text on page/card surfaces (or 10%
 * tints) and via M3 warningContainer / onWarningContainer. Every resolved pair
 * must clear WCAG AA (4.5:1) in light & dark.
 */
describe("Warning tone meets WCAG AA", () => {
  const surfaces = ["background", "card"] as const;
  const tints = [0.1, 0.15] as const;
  const schemes = ["light", "dark"] as const;

  for (const scheme of schemes) {
    const resolvedScheme = resolvedBrand.schemes[scheme].standard;
    const semantic = resolvedScheme.semanticHex;
    const { m3 } = resolvedScheme;

    it(`onWarningContainer on warningContainer in ${scheme}`, () => {
      const ratio = contrastRatio(m3.onWarningContainer, m3.warningContainer);
      assert.ok(
        ratio >= 4.5,
        `onWarningContainer on warningContainer in ${scheme} is ${ratio.toFixed(2)}:1, below 4.5:1`,
      );
    });

    it(`--status-warning on 10% of --muted in ${scheme}`, () => {
      const foreground = semantic["status-warning"];
      const surfaceColor = semantic.muted;
      assert.ok(foreground && surfaceColor);
      const ratio = contrastRatio(
        foreground,
        mix(foreground, surfaceColor, 0.1),
      );
      assert.ok(
        ratio >= 4.5,
        `--status-warning on 10% of --muted in ${scheme} is ${ratio.toFixed(2)}:1, below 4.5:1`,
      );
    });

    for (const surface of surfaces) {
      for (const tint of tints) {
        it(`--status-warning on ${tint * 100}% of --${surface} in ${scheme}`, () => {
          const foreground = semantic["status-warning"];
          const surfaceColor = semantic[surface];
          assert.ok(
            foreground && surfaceColor,
            `missing --status-warning or --${surface} in ${scheme}`,
          );
          const ratio = contrastRatio(
            foreground,
            mix(foreground, surfaceColor, tint),
          );
          assert.ok(
            ratio >= 4.5,
            `--status-warning on ${tint * 100}% of --${surface} in ${scheme} is ${ratio.toFixed(
              2,
            )}:1, below 4.5:1`,
          );
        });
      }
    }
  }

  it("keeps warning ToneBadge text readable on its gold tint", () => {
    const globalsPath = path.resolve(__dirname, "globals.css");
    const uiPath = path.resolve(__dirname, "../components/ui.tsx");
    const globals = fs.readFileSync(globalsPath, "utf-8");
    const ui = fs.readFileSync(uiPath, "utf-8");
    const root = /:root\s*\{([^}]*)\}/.exec(globals)?.[1] ?? "";
    const usesInkToken =
      ui.includes("text-warning-ink") && ui.includes("bg-gold-soft");
    const foreground = /--warning-ink:\s*(#[0-9a-f]{3,6})/i.exec(root)?.[1];
    const background = /--gold-soft:\s*(#[0-9a-f]{3,6})/i.exec(globals)?.[1];

    assert.ok(
      usesInkToken,
      "warning ToneBadge must colour its text with text-warning-ink on bg-gold-soft",
    );
    assert.ok(
      foreground,
      "globals.css :root must declare --warning-ink as a hex colour",
    );
    assert.ok(background, "globals.css must declare --gold-soft");
    const ratio = contrastRatio(foreground, background);
    assert.ok(
      ratio >= 4.5,
      `warning ToneBadge on --gold-soft is ${ratio.toFixed(2)}:1, below 4.5:1`,
    );
  });
});
