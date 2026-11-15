import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

// Palette classes bypass the tenant palette, which reaches semantic tokens only.
const RAW_PALETTE =
  /\b(bg|text|border|ring|fill|stroke|from|to|via)-(red|green|emerald|amber|yellow|orange|blue|sky|indigo|violet|purple|pink|rose|teal|cyan|lime|slate|gray|zinc|neutral|stone)-\d{2,3}\b/;

// Files that still use raw palette classes. Each needs an audit; do not add
// new entries without a reason.
const ALLOW_LIST: string[] = [];

describe("no raw palette classes", () => {
  it("keeps tsx files under components and app on semantic tokens", () => {
    const webRoot = path.resolve(__dirname, "../..");
    const roots = [
      path.join(webRoot, "src/components"),
      path.join(webRoot, "src/app"),
    ];
    const offenders: string[] = [];

    const walk = (directory: string) => {
      for (const entry of fs.readdirSync(directory, { withFileTypes: true })) {
        const fullPath = path.join(directory, entry.name);
        if (entry.isDirectory()) {
          walk(fullPath);
          continue;
        }
        if (!/\.tsx$/.test(entry.name)) continue;
        if (/\.(test|stories)\.tsx$/.test(entry.name)) continue;
        const source = fs.readFileSync(fullPath, "utf-8");
        if (RAW_PALETTE.test(source)) {
          offenders.push(
            path.relative(webRoot, fullPath).split(path.sep).join("/"),
          );
        }
      }
    };

    for (const root of roots) walk(root);

    const unexpected = offenders.filter((file) => !ALLOW_LIST.includes(file));
    assert.deepEqual(
      unexpected,
      [],
      "Use semantic tokens (status-success, status-warning, status-danger, destructive, primary, muted) instead of Tailwind palette classes",
    );
  });
});
