import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import {
  type CatalogQuery,
  catalogPageQuery,
  smallCatalogRows,
} from "./CatalogPage";

const componentPath = path.resolve(__dirname, "./CatalogPage.tsx");
const content = fs.readFileSync(componentPath, "utf-8");

describe("catalogPageQuery", () => {
  it("sends paging, name order and nothing else for a blank search with all statuses", () => {
    const query = catalogPageQuery({
      q: "",
      page: 2,
      status: "all",
      sort: "nameAsc",
    });
    assert.deepEqual(query, {
      page: 2,
      page_size: 20,
      sort: "name_asc",
    } satisfies CatalogQuery);
  });

  it("trims the search and sends it as q", () => {
    const query = catalogPageQuery({
      q: "  روغن ",
      page: 1,
      status: "active",
      sort: "nameDesc",
    });
    assert.equal(query.q, "روغن");
    assert.equal(query.sort, "name_desc");
  });

  it("maps the active and inactive pills to is_active and omits it for all", () => {
    const base = { q: "", page: 1, sort: "nameAsc" as const };
    assert.equal(
      catalogPageQuery({ ...base, status: "active" }).is_active,
      true,
    );
    assert.equal(
      catalogPageQuery({ ...base, status: "inactive" }).is_active,
      false,
    );
    assert.equal(
      "is_active" in catalogPageQuery({ ...base, status: "all" }),
      false,
    );
  });

  it("treats a whitespace-only search as no search", () => {
    const query = catalogPageQuery({
      q: "   ",
      page: 1,
      status: "all",
      sort: "nameAsc",
    });
    assert.equal("q" in query, false);
  });
});

describe("smallCatalogRows", () => {
  const entries = [
    { id: "c2", name: { fa: "نظافت", en: "Cleaning" }, active: true },
    { id: "c1", name: { fa: "پروتئین", en: "Protein" }, active: true },
    { id: "c3", name: { fa: "ملزومات", en: "Supplies" }, active: false },
  ];

  it("keeps only active entries for the active pill, sorted by name", () => {
    const rows = smallCatalogRows(entries, {
      q: "",
      status: "active",
      sort: "nameAsc",
      locale: "en",
    });
    assert.deepEqual(
      rows.map((row) => row.id),
      ["c2", "c1"],
    );
  });

  it("keeps only inactive entries for the inactive pill", () => {
    const rows = smallCatalogRows(entries, {
      q: "",
      status: "inactive",
      sort: "nameAsc",
      locale: "en",
    });
    assert.deepEqual(
      rows.map((row) => row.id),
      ["c3"],
    );
  });

  it("reverses the order for name descending and does not change the input", () => {
    const before = entries.map((entry) => entry.id);
    const rows = smallCatalogRows(entries, {
      q: "",
      status: "all",
      sort: "nameDesc",
      locale: "en",
    });
    // English names descending: Supplies, Protein, Cleaning.
    assert.deepEqual(
      rows.map((row) => row.id),
      ["c3", "c1", "c2"],
    );
    assert.deepEqual(
      entries.map((entry) => entry.id),
      before,
    );
  });

  it("matches the search against the name in the active locale", () => {
    const rows = smallCatalogRows(entries, {
      q: "PROTEIN",
      status: "all",
      sort: "nameAsc",
      locale: "en",
    });
    assert.deepEqual(
      rows.map((row) => row.id),
      ["c1"],
    );
    assert.equal(
      smallCatalogRows(entries, {
        q: "protein",
        status: "all",
        sort: "nameAsc",
        locale: "fa",
      }).length,
      0,
    );
  });
});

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
