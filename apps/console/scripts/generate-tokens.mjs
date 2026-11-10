#!/usr/bin/env node
/**
 * Turns public/theme.json into the two artifacts the console consumes:
 *
 *   src/app/tokens.css          CSS custom properties, imported by globals.css
 *   src/lib/tokens.generated.ts the same tokens as data, for TokenProvider
 *
 * Staff console uses the neutral Orbit palette only.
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
