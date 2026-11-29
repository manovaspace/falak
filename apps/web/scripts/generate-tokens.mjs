#!/usr/bin/env node
/**
 * Turns public/brand.tokens.json into the two artifacts the app consumes:
 *
 *   src/app/tokens.css          M3 HCT + shadcn CSS custom properties
 *   src/lib/tokens.generated.ts pre-resolved v2 tokens for OrbitTokensHead & TokenProvider
 *
 * Usage: node scripts/generate-tokens.mjs   (wired to predev and prebuild)
 */
import { readFileSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import {
  parseBrandTokens,
  resolveBrandTokens,
  resolvedBrandTokensToCss,
} from "@manovaspace/tokens";

const appRoot = join(dirname(fileURLToPath(import.meta.url)), "..");
const brandTokensPath = join(appRoot, "public", "brand.tokens.json");
const cssPath = join(appRoot, "src", "app", "tokens.css");
const dataPath = join(appRoot, "src", "lib", "tokens.generated.ts");

const raw = JSON.parse(readFileSync(brandTokensPath, "utf8"));
const brandTokensConfig = parseBrandTokens(raw);
const brandTokens = resolveBrandTokens(raw);

const header =
  "/* Generated from public/brand.tokens.json — run `bun run tokens`. */\n";
writeFileSync(cssPath, header + resolvedBrandTokensToCss(brandTokens));
writeFileSync(
  dataPath,
  `// Generated from public/brand.tokens.json — run \`bun run tokens\`.\n` +
    `import type { BrandTokensConfig, ResolvedBrandTokens } from "@manovaspace/tokens";\n\n` +
    `export const brandTokensConfig = ${JSON.stringify(brandTokensConfig, null, 2)} as BrandTokensConfig;\n\n` +
    `export const brandTokens = ${JSON.stringify(brandTokens, null, 2)} as ResolvedBrandTokens;\n`,
);

console.log(`tokens: wrote ${cssPath} and ${dataPath}`);
