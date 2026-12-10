import { readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import {
  defaultTokensRaw,
  mergeTokenOverridesRaw,
  parseBrandTokens,
  parseTokenOverridePayload,
  resolveBrandTokens,
  resolvedBrandTokensToCss,
  tokensToRuntimeCss,
} from "@manovaspace/tokens";

/**
 * Generates `src/app/tokens.css` and `src/lib/tokens.generated.ts` for an app.
 *
 * - `mode: "brand"`: reads `public/brand.tokens.json` (used by `@falak/web`).
 * - `mode: "theme"`: reads `public/theme.json` (used by `@falak/console`).
 */
export function generateTokens({ appRoot, mode }) {
  const cssPath = join(appRoot, "src", "app", "tokens.css");
  const dataPath = join(appRoot, "src", "lib", "tokens.generated.ts");

  if (mode === "brand") {
    const brandTokensPath = join(appRoot, "public", "brand.tokens.json");
    const raw = JSON.parse(readFileSync(brandTokensPath, "utf8"));
    const brandTokensConfig = parseBrandTokens(raw);
    const brandTokens = resolveBrandTokens(raw);

    const header =
      "/* Generated from public/brand.tokens.json — run `bun run tokens`. */\n";
    writeFileSync(
      cssPath,
      header + resolvedBrandTokensToCss(brandTokens, { layer: "tokens" }),
    );
    writeFileSync(
      dataPath,
      "// Generated from public/brand.tokens.json — run `bun run tokens`.\n" +
        'import type { BrandTokensConfig, ResolvedBrandTokens } from "@manovaspace/tokens";\n\n' +
        `export const brandTokensConfig = ${JSON.stringify(brandTokensConfig, null, 2)} as BrandTokensConfig;\n\n` +
        `export const brandTokens = ${JSON.stringify(brandTokens, null, 2)} as ResolvedBrandTokens;\n`,
    );
    console.log(`tokens: wrote ${cssPath} and ${dataPath}`);
    return;
  }

  if (mode === "theme") {
    const themePath = join(appRoot, "public", "theme.json");
    const override = parseTokenOverridePayload(
      JSON.parse(readFileSync(themePath, "utf8")),
    );
    const tokens = mergeTokenOverridesRaw(defaultTokensRaw, override);

    const header =
      "/* Generated from public/theme.json — run `bun run tokens`. */\n";
    writeFileSync(cssPath, header + tokensToRuntimeCss(tokens));
    writeFileSync(
      dataPath,
      "// Generated from public/theme.json — run `bun run tokens`.\n" +
        'import type { OrbitTokensRaw } from "@manovaspace/tokens";\n\n' +
        `export const tokens = ${JSON.stringify(tokens, null, 2)} as OrbitTokensRaw;\n`,
    );
    console.log(`tokens: wrote ${cssPath} and ${dataPath}`);
    return;
  }

  throw new Error(`Unknown token generation mode: ${String(mode)}`);
}
