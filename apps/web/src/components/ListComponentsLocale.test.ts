import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

describe("List components locale and direction consistency", () => {
  const cssPath = path.resolve(__dirname, "../app/globals.css");
  const css = fs.readFileSync(cssPath, "utf-8");

  it("does not force direction: ltr on list containers or cards", () => {
    const listClasses = [
      ".activity-row {",
      ".entity-card {",
      ".management-row {",
      ".action-grid {",
      ".location-card {",
      ".review-context {",
      ".review-line {",
    ];

    for (const cls of listClasses) {
      const startIndex = css.indexOf(cls);
      assert.ok(startIndex !== -1, `Expected to find ${cls} in globals.css`);
      const block = css.slice(startIndex, startIndex + 300);
      const directionLtrMatch = /direction:\s*ltr;/.test(block);
      assert.equal(
        directionLtrMatch,
        false,
        `${cls} must not have hardcoded direction: ltr; it should follow the locale`,
      );
    }
  });

  it("uses logical positioning properties for input icons and action card arrows", () => {
    // .action-card__arrow should use inset-inline-end instead of physical right
    const arrowBlock = css.slice(
      css.indexOf(".action-card__arrow {"),
      css.indexOf(".action-card__arrow {") + 200,
    );
    assert.ok(
      arrowBlock.includes("inset-inline-end"),
      ".action-card__arrow must use inset-inline-end for bidirectional alignment",
    );

    // .field__control > svg should use inset-inline-start
    const fieldIconBlock = css.slice(
      css.indexOf(".field__control > svg {"),
      css.indexOf(".field__control > svg {") + 200,
    );
    assert.ok(
      fieldIconBlock.includes("inset-inline-start"),
      ".field__control > svg must use inset-inline-start for bidirectional alignment",
    );
  });

  it("mirrors forward-pointing chevron arrows in RTL mode", () => {
    assert.ok(
      css.includes('html[dir="rtl"] .activity-row__arrow'),
      "globals.css must mirror activity-row__arrow in RTL",
    );
    assert.ok(
      css.includes('html[dir="rtl"] .adjust-strip__arrow'),
      "globals.css must mirror adjust-strip__arrow in RTL",
    );
    assert.ok(
      css.includes('html[dir="rtl"] .action-card__arrow'),
      "globals.css must mirror action-card__arrow in RTL",
    );
  });
});
