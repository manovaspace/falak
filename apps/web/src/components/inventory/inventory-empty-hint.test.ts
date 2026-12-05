import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

const page = fs.readFileSync(
  path.resolve(__dirname, "../InventoryPage.tsx"),
  "utf-8",
);
const empty = fs.readFileSync(
  path.resolve(__dirname, "EmptyStates.tsx"),
  "utf-8",
);

describe("inventory empty hint respects catalog manage permission", () => {
  it("passes canManageCatalog into inventoryItemsEmptyState", () => {
    assert.match(
      page,
      /inventoryItemsEmptyState\(t,\s*store\.canManageCatalog\)/,
      "empty-state hint must know whether the caller can manage the catalog",
    );
  });

  it("shows the write hint only when canManageCatalog is true", () => {
    assert.match(
      empty,
      /canManageCatalog \? t\("noItemsYetHint"\) : t\("noItemsYetHintReadOnly"\)/,
      "write hint must sit behind canManageCatalog",
    );
  });
});
