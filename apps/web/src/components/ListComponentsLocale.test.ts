import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

/**
 * Happy DOM does not load `globals.css`, and `check:ui` does not verify CSS
 * `direction` declarations or RTL arrow mirror transforms. Keep the live
 * stylesheet guards here in one place (TextField icon startAddon behaviour is
 * verified by render test in `ui.test.tsx`).
 */
describe("List components locale and direction consistency", () => {
  const cssPath = path.resolve(__dirname, "../app/globals.css");
  const css = fs.readFileSync(cssPath, "utf-8");

  it("does not force direction: ltr on live list containers or review rows", () => {
    const liveClasses = [
      ".management-row {",
      ".review-context {",
      ".review-line {",
    ];

    for (const cls of liveClasses) {
      const startIndex = css.indexOf(cls);
      assert.ok(startIndex !== -1, `Expected to find ${cls} in globals.css`);
      const block = css.slice(startIndex, startIndex + 300);
      assert.equal(
        /direction:\s*ltr;/.test(block),
        false,
        `${cls} must not have hardcoded direction: ltr; it should follow the locale`,
      );
    }
  });

  it("mirrors forward-pointing adjust-strip chevron arrows in RTL mode", () => {
    assert.ok(
      css.includes('html[dir="rtl"] .adjust-strip__arrow'),
      "globals.css must mirror adjust-strip__arrow in RTL",
    );
  });
});
