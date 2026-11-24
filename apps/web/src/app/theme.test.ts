import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import {
  defaultTokensRaw,
  mergeTokenOverrides,
  type OrbitTokenOverride,
} from "@manovaspace/tokens";
import { contrastRatio, parseColor, type Rgb } from "../lib/contrast";

/**
 * The app loads exactly one webfont: the Vazirmatn face that `next/font`
 * self-hosts in `layout.tsx`. Every typography token must therefore resolve to
 * that family; a token that names a font nobody loads silently falls back to
 * the system stack, which is how numbers ended up in a different typeface from
 * the surrounding text.
 */
describe("Typography tokens point at the loaded font", () => {
  const themePath = path.resolve(__dirname, "../../public/theme.json");
  const theme = JSON.parse(fs.readFileSync(themePath, "utf-8")) as {
    tokens: { typography: { fontFamily: Record<string, string> } };
  };
  const families = theme.tokens.typography.fontFamily;

  const loadedFontRoles = [
    "sans",
    "prose",
    "latin",
    "arabic",
    "data",
    "numeric",
  ];

  for (const role of loadedFontRoles) {
    it(`--font-${role} starts with the next/font Vazirmatn variable`, () => {
      assert.ok(
        families[role]?.startsWith("var(--font-vazirmatn)"),
        `--font-${role} must use var(--font-vazirmatn); got "${families[role]}"`,
      );
    });
  }

  it("never names a webfont the app does not load", () => {
    for (const [role, stack] of Object.entries(families)) {
      for (const unloaded of ["Estedad", "Fredoka", "Inter", "IBM Plex Mono"]) {
        assert.ok(
          !stack.includes(unloaded),
          `--font-${role} names ${unloaded}, which this app never loads`,
        );
      }
    }
  });

  it("resolves --font-mono to fonts shipped with the operating system", () => {
    const mono = families.mono ?? "";
    assert.ok(mono.startsWith("ui-monospace"), `got "${mono}"`);
    assert.ok(mono.endsWith("monospace"), `got "${mono}"`);
  });

  it("loads Vazirmatn through next/font and exposes --font-vazirmatn", () => {
    const layoutPath = path.resolve(__dirname, "layout.tsx");
    const layout = fs.readFileSync(layoutPath, "utf-8");
    assert.ok(
      layout.includes('from "next/font/google"') &&
        layout.includes("Vazirmatn(") &&
        layout.includes('variable: "--font-vazirmatn"'),
      "layout.tsx must self-host Vazirmatn under --font-vazirmatn",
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
 * to clear WCAG AA (4.5:1) on every light surface it can land on, and the dark
 * palette is derived from the light one, so the same assertion guards both.
 */
describe("Muted foreground meets WCAG AA", () => {
  const themePath = path.resolve(__dirname, "../../public/theme.json");
  const theme = JSON.parse(fs.readFileSync(themePath, "utf-8")) as {
    tokens: OrbitTokenOverride;
  };
  const tokens = mergeTokenOverrides(defaultTokensRaw, theme.tokens);
  const surfaces = ["background", "muted", "secondary"] as const;
  const schemes = ["light", "dark"] as const;

  for (const scheme of schemes) {
    const semantic = tokens.semantic[scheme];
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
 * The warning tone is used both as the status text and as a 10–15% tint behind
 * that text (offline banner, flagged badges, expense statuses). It has to clear
 * WCAG AA for small text in both schemes; the light value is authored in
 * theme.json and the dark value is derived from it.
 */
describe("Warning tone meets WCAG AA", () => {
  const themePath = path.resolve(__dirname, "../../public/theme.json");
  const theme = JSON.parse(fs.readFileSync(themePath, "utf-8")) as {
    tokens: OrbitTokenOverride;
  };
  const tokens = mergeTokenOverrides(defaultTokensRaw, theme.tokens);
  const surfaces = ["background", "card", "muted", "secondary"] as const;
  const tints = [0.1, 0.15] as const;
  const schemes = ["light", "dark"] as const;

  for (const scheme of schemes) {
    const semantic = tokens.semantic[scheme];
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

  it("keeps .badge--warning text readable on its gold tint", () => {
    const globalsPath = path.resolve(__dirname, "globals.css");
    const globals = fs.readFileSync(globalsPath, "utf-8");
    const badge = /\.badge--warning\s*\{([^}]*)\}/s.exec(globals)?.[1] ?? "";
    const root = /:root\s*\{([^}]*)\}/.exec(globals)?.[1] ?? "";
    const usesInkToken = /color:\s*var\(--warning-ink\)/.test(badge);
    const foreground = /--warning-ink:\s*(#[0-9a-f]{3,6})/i.exec(root)?.[1];
    const background = /--gold-soft:\s*(#[0-9a-f]{3,6})/i.exec(globals)?.[1];

    assert.ok(
      usesInkToken,
      ".badge--warning must colour its text with var(--warning-ink)",
    );
    assert.ok(
      foreground,
      "globals.css :root must declare --warning-ink as a hex colour",
    );
    assert.ok(background, "globals.css must declare --gold-soft");
    const ratio = contrastRatio(foreground, background);
    assert.ok(
      ratio >= 4.5,
      `.badge--warning on --gold-soft is ${ratio.toFixed(2)}:1, below 4.5:1`,
    );
  });
});
