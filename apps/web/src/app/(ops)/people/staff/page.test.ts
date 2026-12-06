import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import { messages } from "../../../../lib/i18n/messages";

describe("People page local-only warning", () => {
  // Assembled so this test file itself does not contain the removed key.
  const key = ["people", "LocalOnlyWarning"].join("");
  const pagePath = path.resolve(__dirname, "./page.tsx");

  it("does not render the false local-only warning in page.tsx", () => {
    const source = fs.readFileSync(pagePath, "utf-8");
    assert.equal(source.includes(key), false);
  });

  it("does not define the local-only warning key in the copy catalog", () => {
    assert.equal(key in messages.fa || key in messages.en, false);
  });
});
