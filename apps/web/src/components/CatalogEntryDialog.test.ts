import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

describe("CatalogEntryDialog accessibility and modal wrapping", () => {
  const filePath = path.resolve(__dirname, "CatalogEntryDialog.tsx");
  const fileContent = fs.readFileSync(filePath, "utf-8");

  it("wraps the dialog using ResponsiveSheet for Radix focus management", () => {
    assert.ok(
      fileContent.includes('import ResponsiveSheet from "./Sheet";'),
      "CatalogEntryDialog must import ResponsiveSheet",
    );
    assert.match(
      fileContent,
      /<ResponsiveSheet\s+variant="modal"/,
      'CatalogEntryDialog must render <ResponsiveSheet variant="modal">',
    );
  });

  it("does not use un-trapped custom backdrops", () => {
    assert.ok(
      !fileContent.includes("dialog-backdrop"),
      "CatalogEntryDialog must not use custom unmanaged dialog-backdrop",
    );
  });

  it("delegates title, modal aria handling, and close/restore to ResponsiveSheet", () => {
    assert.ok(
      fileContent.includes("title={title}"),
      "CatalogEntryDialog must delegate title to ResponsiveSheet",
    );
    assert.ok(
      fileContent.includes("onClose={onClose}"),
      "CatalogEntryDialog must bind onClose to ResponsiveSheet",
    );
  });

  it("uses design tokens only with no inline styles or hardcoded hex colours", () => {
    assert.ok(
      !fileContent.includes("style={{"),
      "CatalogEntryDialog must not use raw inline style attributes",
    );
    assert.ok(
      !/#[0-9a-fA-F]{3,8}\b/.test(fileContent),
      "CatalogEntryDialog must not hardcode hex colours",
    );
  });
});

describe("CatalogEntryDialog category options", () => {
  const content = fs.readFileSync(
    path.resolve(__dirname, "CatalogEntryDialog.tsx"),
    "utf-8",
  );

  it("loads categories through useCategories and not the preloaded store", () => {
    assert.ok(content.includes('useCategories(kind === "items")'));
    assert.doesNotMatch(
      content,
      /store\.(items|locations|categories|balances)\b/,
    );
    assert.equal(content.includes("store: Store"), false);
  });

  it("defaults to the first loaded category until the user picks one", () => {
    assert.ok(content.includes("categories.data?.[0]?.id"));
  });
});
