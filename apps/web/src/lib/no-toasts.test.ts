import assert from "node:assert/strict";
import { describe, it } from "node:test";

describe("toast removal", () => {
  it("has no toast( call anywhere under apps/web/src", async () => {
    const fs = await import("node:fs");
    const path = await import("node:path");
    const root = path.resolve(__dirname, "..");
    const offenders: string[] = [];

    const walk = (directory: string) => {
      for (const entry of fs.readdirSync(directory, {
        withFileTypes: true,
      })) {
        const fullPath = path.join(directory, entry.name);
        if (entry.isDirectory()) {
          walk(fullPath);
          continue;
        }
        if (!/\.(ts|tsx)$/.test(entry.name)) continue;
        if (/\.test\.(ts|tsx)$/.test(entry.name)) continue;
        const source = fs.readFileSync(fullPath, "utf-8");
        if (source.includes("toast(")) {
          offenders.push(path.relative(root, fullPath));
        }
      }
    };

    walk(root);

    assert.deepEqual(
      offenders,
      [],
      "toast() has no provider mounted; saves must confirm inline instead",
    );
  });
});
