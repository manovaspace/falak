import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

const SRC_ROOT = path.resolve(__dirname, "../../..");
const SELF = "inventory-preload-removed.test.ts";

// Structure guard kept as a single source check: no check:arch, check:ui, or
// typecheck rule prevents re-introducing these deleted whole-collection preload
// symbols and store reads across apps/web/src.
// Symbols and reads that belonged to the removed whole-collection preload.
const BANNED_TOKENS = [
  "collectPages",
  "MAX_PAGES",
  "inventoryTruncated",
  "useInventoryData",
  "useSourceBalances",
  "dropUnknownItemIds",
  "itemBalance(",
  "isLowStock(",
  "isOutOfStock(",
  "stockAlerts(",
  "store.items",
  "store.locations",
  "store.categories",
  "store.balances",
];

// Whole-token match: MAX_PAGES must not hit MEMBER_SCAN_MAX_PAGES, and
// store.balances must not hit store.balancesVisible.
function tokenPattern(token: string): RegExp {
  const escaped = token.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
  const start = /^\w/.test(token) ? "\\b" : "";
  const end = /\w$/.test(token) ? "\\b" : "";
  return new RegExp(`${start}${escaped}${end}`);
}

function sourceFiles(dir: string): string[] {
  const files: string[] = [];
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) {
      files.push(...sourceFiles(full));
    } else if (
      /\.tsx?$/.test(entry.name) &&
      !/\.test\.tsx?$/.test(entry.name) &&
      entry.name !== SELF
    ) {
      files.push(full);
    }
  }
  return files;
}

describe("inventory preload is removed", () => {
  const files = sourceFiles(SRC_ROOT);

  it("scans the web app source", () => {
    assert.ok(files.length > 0, `no source files found under ${SRC_ROOT}`);
  });

  for (const token of BANNED_TOKENS) {
    it(`no non-test source file contains ${token}`, () => {
      const pattern = tokenPattern(token);
      for (const file of files) {
        const content = fs.readFileSync(file, "utf-8");
        assert.ok(
          !pattern.test(content),
          `${path.relative(SRC_ROOT, file)} contains banned token "${token}"`,
        );
      }
    });
  }
});
