import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

describe("People page local-only warning", () => {
  // Assembled so this test file itself does not contain the removed key.
  const key = ["people", "LocalOnlyWarning"].join("");
  const pagePath = path.resolve(__dirname, "./page.tsx");
  const i18nPath = path.resolve(__dirname, "../../../../lib/i18n.tsx");

  it("does not render the false local-only warning in page.tsx", () => {
    const source = fs.readFileSync(pagePath, "utf-8");
    assert.equal(source.includes(key), false);
  });

  it("does not define the local-only warning key in i18n.tsx", () => {
    const source = fs.readFileSync(i18nPath, "utf-8");
    assert.equal(source.includes(key), false);
  });
});
