#!/usr/bin/env node
/**
 * Turns public/theme.json into the two artifacts the app consumes:
 *
 *   src/app/tokens.css          CSS custom properties, imported by globals.css
 *   src/lib/tokens.generated.ts the same tokens as data, for TokenProvider
 *
 * Running it at build time keeps theme.json the only place a colour is written
 * down, without pulling token math into the app's module graph.
 *
 * Usage: node scripts/generate-tokens.mjs   (wired to predev and prebuild)
 */
import { readFileSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import {
  defaultTokensRaw,
  mergeTokenOverridesRaw,
  parseTokenOverridePayload,
  tokensToRuntimeCss,
} from "@manovaspace/tokens";

const appRoot = join(dirname(fileURLToPath(import.meta.url)), "..");
const themePath = join(appRoot, "public", "theme.json");
const cssPath = join(appRoot, "src", "app", "tokens.css");
const dataPath = join(appRoot, "src", "lib", "tokens.generated.ts");

const override = parseTokenOverridePayload(
  JSON.parse(readFileSync(themePath, "utf8")),
);
const tokens = mergeTokenOverridesRaw(defaultTokensRaw, override);

const header =
  "/* Generated from public/theme.json — run `bun run tokens`. */\n";
writeFileSync(cssPath, header + tokensToRuntimeCss(tokens));
writeFileSync(
  dataPath,
  `// Generated from public/theme.json — run \`bun run tokens\`.\n` +
    `import type { OrbitTokensRaw } from "@manovaspace/tokens";\n\n` +
    `export const tokens = ${JSON.stringify(tokens, null, 2)} as OrbitTokensRaw;\n`,
);

console.log(`tokens: wrote ${cssPath} and ${dataPath}`);
