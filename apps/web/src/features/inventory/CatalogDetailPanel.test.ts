import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

// The panel and the detail cards it renders, read together.
const content = [
  "./CatalogDetailPanel.tsx",
  "./catalog-detail/ItemDetailCards.tsx",
  "./catalog-detail/LocationDetailCards.tsx",
  "./catalog-detail/CategoryDetailCards.tsx",
  "./catalog-detail/LinkedItems.tsx",
  "./catalog-detail/ReasonDetailCards.tsx",
]
  .map((file) => fs.readFileSync(path.resolve(__dirname, file), "utf-8"))
  .join("\n");

describe("CatalogDetailPanel reads each entry by id", () => {
  it("takes the entry from useItem, useLocation and the category list", () => {
    assert.ok(content.includes('useItem(id, kind === "items")'));
    assert.ok(content.includes('useLocation(id, kind === "locations")'));
    assert.ok(content.includes('useCategories(kind === "categories")'));
  });

  it("does not read the preloaded inventory collections or the stock helpers", () => {
    assert.doesNotMatch(
      content,
      /store\.(items|locations|categories|balances)\b|itemBalance\(|isLowStock\(|isOutOfStock\(/,
    );
  });

  it("renders loading, error and missing states instead of returning null", () => {
    assert.ok(content.includes('state.status === "loading"'));
    assert.ok(content.includes('state.status === "error"'));
    assert.ok(content.includes('state.status === "missing"'));
    assert.ok(content.includes('t("catalogEntryNotFound")'));
    assert.equal(content.includes("if (!entity) return null"), false);
  });

  it("hands the loaded entry to onEdit", () => {
    assert.ok(content.includes("onEdit(entity)"));
  });

  it("hides stock figures unless the caller may read balances", () => {
    assert.ok(content.includes("store.balancesVisible && ("));
    assert.ok(
      content.includes("{store.balancesVisible && <ItemStockByLocation"),
    );
    assert.ok(
      content.includes(
        "{store.balancesVisible && location.itemCount !== undefined",
      ),
    );
  });

  it("counts linked items from the server total rather than a loaded list", () => {
    assert.ok(content.includes("useLinkedItemsPage(params)"));
    const hooks = fs.readFileSync(
      path.resolve(__dirname, "api/inventory.ts"),
      "utf-8",
    );
    assert.ok(hooks.includes("opsApi.listItems(params)"));
    assert.ok(content.includes("const total = result.data?.total ?? 0;"));
  });
});
