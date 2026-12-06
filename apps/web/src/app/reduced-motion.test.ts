import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

/**
 * Documented CSS structure check: Happy DOM does not load `globals.css`, and
 * no lint rule enforces `@media (prefers-reduced-motion: reduce)` coverage.
 */
const css = fs.readFileSync(path.resolve(__dirname, "globals.css"), "utf-8");

/** Every block body for `query`, matched by brace depth, not a greedy regex. */
function mediaBlocks(source: string, query: string): string[] {
  const blocks: string[] = [];
  let from = 0;
  while (true) {
    const start = source.indexOf(query, from);
    if (start === -1) break;
    const open = source.indexOf("{", start);
    let depth = 0;
    let end = source.length;
    for (let i = open; i < source.length; i += 1) {
      if (source[i] === "{") {
        depth += 1;
      } else if (source[i] === "}") {
        depth -= 1;
        if (depth === 0) {
          end = i;
          break;
        }
      }
    }
    blocks.push(source.slice(open + 1, end));
    from = end + 1;
  }
  assert.ok(blocks.length > 0, `Expected ${query} in globals.css`);
  return blocks;
}

const blocks = mediaBlocks(css, "@media (prefers-reduced-motion: reduce)");

describe("prefers-reduced-motion", () => {
  it("has a block that shortens or disables animation and transition", () => {
    const motionBlock = blocks.find(
      (block) => block.includes("animation") && block.includes("transition"),
    );
    assert.ok(
      motionBlock,
      "expected a reduced-motion block covering animation and transition",
    );
  });

  it("covers dialogs, hover lifts and fade-in utilities", () => {
    const motionBlock = blocks.find(
      (block) =>
        block.includes(".dialog-backdrop") &&
        block.includes(".action-card:hover") &&
        block.includes('[class*="animate-[fade-in"]'),
    );
    assert.ok(
      motionBlock,
      "reduced motion must cover the dialog, card lift and fade-in utilities",
    );
    assert.match(motionBlock, /transform: none/, "hover lifts must not move");
    assert.match(motionBlock, /animation-duration|animation: none/);
    assert.match(motionBlock, /transition-duration/);
  });
});
