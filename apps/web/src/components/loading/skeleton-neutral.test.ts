import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

function read(relPath: string): string {
  return fs.readFileSync(path.resolve(__dirname, relPath), "utf8");
}

describe("kit skeletons are neutral", () => {
  const css = read("../../app/globals.css");

  it("neutral sweep applies to every kit Skeleton, not only falak-skeleton", () => {
    const rule = css.match(
      /\[data-slot="skeleton"\],\s*\.falak-skeleton\s*\{([^}]*)\}/,
    );
    assert.ok(
      rule,
      'globals.css must style [data-slot="skeleton"] with .falak-skeleton',
    );
    assert.ok(
      rule[1]?.includes("var(--muted)"),
      "the neutral skeleton rule must use var(--muted)",
    );
  });

  it("reduced-motion block also covers every kit Skeleton", () => {
    assert.match(
      css,
      /@media \(prefers-reduced-motion: reduce\) \{\s*\[data-slot="skeleton"\],\s*\.falak-skeleton \{/,
      'the prefers-reduced-motion block must include [data-slot="skeleton"]',
    );
  });
});
