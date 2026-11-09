import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

describe("inventory action cards", () => {
  const css = fs.readFileSync(path.resolve(__dirname, "./globals.css"), "utf8");

  it("fills the brand card with the primary colour and its kit foreground", () => {
    assert.match(
      css,
      /\.action-card--brand,\s*\.action-card--green \{\s*color: var\(--primary-foreground\);\s*background-color: var\(--primary\);/,
    );
  });

  it("gives every line of the brand card the primary foreground", () => {
    for (const selector of [
      ".action-card--brand .action-card__copy",
      ".action-card--brand .action-card__copy small",
      ".action-card--brand .action-card__count-value",
      ".action-card--brand .action-card__count-label",
      ".action-card--brand .action-card__arrow",
    ]) {
      assert.ok(
        css.includes(`${selector},`) || css.includes(`${selector} {`),
        selector,
      );
    }
  });
});
