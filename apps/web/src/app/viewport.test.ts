import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

/**
 * Documented structure check: `layout.tsx` imports `next/font/google` (which
 * cannot be imported in Bun outside Next.js) and Happy DOM does not load
 * `globals.css`.
 *
 * WCAG 1.4.4: the page must stay zoomable. Next.js emits the viewport export
 * as a `<meta name="viewport">`, so a `maximumScale` or `userScalable: false`
 * here removes pinch-zoom for every screen at once.
 */
describe("Viewport allows zoom", () => {
  const appDir = __dirname;
  const layout = fs.readFileSync(path.join(appDir, "layout.tsx"), "utf-8");
  const globals = fs.readFileSync(path.join(appDir, "globals.css"), "utf-8");

  it("keeps the initial scale at 1", () => {
    assert.match(
      layout,
      /initialScale:\s*1/,
      "layout.tsx must keep initialScale: 1",
    );
  });

  it("does not cap the viewport scale", () => {
    assert.doesNotMatch(
      layout,
      /maximumScale\s*:/,
      "layout.tsx must not set maximumScale; it disables pinch-zoom",
    );
  });

  it("does not disable user scaling", () => {
    for (const [name, source] of [
      ["layout.tsx", layout],
      ["globals.css", globals],
    ] as const) {
      assert.doesNotMatch(
        source,
        /user-scalable\s*=\s*no/i,
        `${name} must not set user-scalable=no`,
      );
      assert.doesNotMatch(
        source,
        /userScalable\s*:\s*false/,
        `${name} must not set userScalable: false`,
      );
    }
  });

  it("leaves full-screen surfaces able to accept pinch-zoom", () => {
    assert.doesNotMatch(
      globals,
      /touch-action:\s*none/,
      "globals.css must not blanket-disable touch gestures",
    );
    assert.doesNotMatch(
      globals,
      /touch-action:\s*pan-y\s*;/,
      "scroll containers must include pinch-zoom alongside pan-y",
    );
  });
});
