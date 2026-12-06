import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

// The page and the row, header, pagination and status pieces it renders.
const content = [
  "./CatalogPage.tsx",
  "./CatalogTableHeader.tsx",
  "./CatalogTableRows.tsx",
  "./CatalogMobileList.tsx",
  "./CatalogPagination.tsx",
  "./StatusBadge.tsx",
]
  .map((file) => fs.readFileSync(path.resolve(__dirname, file), "utf-8"))
  .join("\n");

describe("CatalogPage server-backed lists", () => {
  it("reads items and locations through the server query, not the preloaded store", () => {
    assert.ok(
      content.includes("useInventoryItemsPage(") &&
        content.includes("useInventoryLocationsPage("),
      "CatalogPage must page items and locations on the server through the shared hooks",
    );
  });

  it("reads categories from useCategories and reasons from the static store list", () => {
    assert.ok(
      content.includes("useCategories("),
      "CatalogPage must read categories from useCategories",
    );
    assert.ok(
      content.includes("store.reasons"),
      "CatalogPage may keep reading the static reasons list",
    );
  });

  it("does not read the preloaded inventory collections", () => {
    assert.doesNotMatch(
      content,
      /store\.(items|locations|categories|balances)\b|itemBalance\(|isLowStock\(|isOutOfStock\(/,
    );
    assert.equal(
      content.includes("useAdaptiveList"),
      false,
      "CatalogPage must not filter a preloaded collection with useAdaptiveList",
    );
  });

  it("drives search through the server query and debounces typing", () => {
    assert.ok(
      content.includes("useDebouncedValue(searchInput.trim()"),
      "search must be debounced before it reaches the server",
    );
    assert.ok(
      content.includes("value: searchInput"),
      "AppListPage search must show the typed value",
    );
  });

  it("pages with EntityPagination and the bilingual labels", () => {
    assert.ok(content.includes("EntityPagination"));
    assert.ok(content.includes("totalPages > 1"));
    assert.ok(content.includes('t("paginationPrevious")'));
    assert.ok(content.includes('t("paginationNext")'));
    assert.ok(content.includes("pageOf="));
  });

  it("shows a load error with a retry instead of an empty table", () => {
    assert.ok(
      content.includes("InlineLoadError") &&
        content.includes('rowsStatus === "error"'),
      "a failed list must render InlineLoadError with retry",
    );
  });

  it("renders through AppListPage with no ListPage, ListToolbar or framed variant", () => {
    assert.ok(
      content.includes("<AppListPage"),
      "CatalogPage must render through AppListPage",
    );
    assert.doesNotMatch(
      content,
      /<ListPage\b|<ListToolbar\b|<PageAddButton\b|variant="framed"/,
      "CatalogPage must not use the old list shell",
    );
    assert.equal(
      content.includes("<FloatingActionButton"),
      false,
      "The list add action comes from addAction, not a page-level FloatingActionButton",
    );
  });

  it("filters by status in the filter sheet, keeping every option and no allLabel", () => {
    assert.ok(
      !content.includes("pills={{"),
      "CatalogPage must not render the always-visible pill row",
    );
    assert.ok(
      content.includes("filters={{") && content.includes("chips:"),
      "CatalogPage must open status in the filter sheet and show it as a chip",
    );
    assert.ok(
      content.includes("value: statusFilter,"),
      "Catalog status value must stay the non-null statusFilter (default active)",
    );
    assert.ok(
      !content.includes("allLabel"),
      "Catalog status defaults to active, so it must not have an allLabel",
    );
  });
});
