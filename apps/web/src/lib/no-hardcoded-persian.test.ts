import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

// Persian and Arabic script: letters, Persian digits and presentation forms.
const PERSIAN_SCRIPT = /[؀-ۿﭐ-﷿ﹰ-﻿]/;

// Paths are relative to apps/web/src. Every entry states why Persian script is allowed there.
const ALLOW: Record<string, string> = {
  "lib/i18n.tsx": "message catalog",
  "lib/numerals.ts": "Persian and Arabic-Indic digit maps (locale data)",
  "lib/price-format.ts": "digit and grouping-mark data (locale data)",
  "lib/search-text.ts":
    "Arabic to Persian letter normalisation map (locale data)",
  "components/ui.tsx": "digit character class in a regex, not UI text",
  "lib/display-name.ts":
    "bilingual { fa, en } name data, selected by locale at render",
  "lib/data/mappers.ts":
    "bilingual { fa, en } waste-reason name data, selected by locale at render",
  "lib/item-logos.ts": "seed item names (nameFa) for logo matching",
  "lib/permission-labels.ts":
    "bilingual permission label and description data, keyed by permission id (locale data)",
  "app/layout.tsx":
    "root layout: metadata and pre-paint bootstrap, no i18n provider on the server",
  "app/global-error.tsx":
    "root error boundary renders outside the i18n provider",
  "app/not-found.tsx":
    "root 404 server component, static copy, no i18n provider",
  "app/tenant-not-found/page.tsx":
    "tenant proxy page, server component, bilingual static copy",
  "app/tenant-unavailable/page.tsx":
    "tenant proxy page, server component, bilingual static copy",
  "app/privacy/page.tsx":
    "public privacy policy, server component, static Persian copy, no i18n provider",
  "app/falak-home/page.tsx":
    "workspace opener, server component, static bilingual copy, no i18n provider",
  "components/OpenWorkspaceForm.tsx":
    "workspace opener form, static Persian copy and error text, no i18n provider",
};

// Storybook stories and fixtures hold sample content, not shipped UI text.
const STORY_FILE = /^stories\/|\.stories\.tsx?$/;

const ROOT = path.resolve(__dirname, "..");

function sourceFiles(directory: string, out: string[] = []): string[] {
  for (const entry of fs.readdirSync(directory, { withFileTypes: true })) {
    const fullPath = path.join(directory, entry.name);
    if (entry.isDirectory()) {
      sourceFiles(fullPath, out);
      continue;
    }
    if (!/\.(ts|tsx)$/.test(entry.name)) continue;
    if (/\.test\.(ts|tsx)$/.test(entry.name)) continue;
    out.push(path.relative(ROOT, fullPath).split(path.sep).join("/"));
  }
  return out;
}

describe("no hard-coded Persian outside the i18n catalog", () => {
  it("every allow-list entry exists", () => {
    const missing = Object.keys(ALLOW).filter(
      (rel) => !fs.existsSync(path.join(ROOT, rel)),
    );
    assert.deepEqual(missing, [], "allow-list entries that no longer exist");
  });

  it("has no Persian script outside the allow-lists", () => {
    const violations: string[] = [];
    for (const rel of sourceFiles(ROOT)) {
      if (STORY_FILE.test(rel) || rel in ALLOW) continue;
      const lines = fs.readFileSync(path.join(ROOT, rel), "utf-8").split("\n");
      lines.forEach((line, index) => {
        if (PERSIAN_SCRIPT.test(line)) {
          violations.push(`apps/web/src/${rel}:${index + 1}: ${line.trim()}`);
        }
      });
    }
    assert.equal(
      violations.length,
      0,
      `Persian text must come from the i18n catalog (t("key")); found:\n${violations.join("\n")}`,
    );
  });
});
