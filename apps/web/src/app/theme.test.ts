import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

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
