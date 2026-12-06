import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

const content = fs.readFileSync(
  path.resolve(__dirname, "./AddItemDialog.tsx"),
  "utf-8",
);

describe("AddItemDialog", () => {
  it("does not read the preloaded catalog; categories load inside CatalogEntryDialog", () => {
    assert.doesNotMatch(
      content,
      /store\.(items|locations|categories|balances)\b/,
    );
    assert.equal(content.includes("store={store}"), false);
    assert.ok(content.includes('kind="items"'));
  });
});
