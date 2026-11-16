import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import { calculateAdaptiveList } from "../lib/useAdaptiveList";

const createTestStore = () => ({
  categories: [
    { id: "c1", name: { fa: "پروتئین", en: "Protein" }, active: true },
    { id: "c2", name: { fa: "مواد اولیه", en: "Ingredients" }, active: true },
    { id: "c3", name: { fa: "نظافت", en: "Cleaning" }, active: true },
    { id: "c4", name: { fa: "ملزومات", en: "Supplies" }, active: true },
  ],
  locations: [
    { id: "l1", name: { fa: "انبار اصلی", en: "Main storage" }, active: true },
    { id: "l2", name: { fa: "آشپزخانه", en: "Kitchen" }, active: true },
    { id: "l3", name: { fa: "سردخانه", en: "Cold room" }, active: true },
    { id: "l4", name: { fa: "سالن", en: "Dining area" }, active: true },
  ],
  items: Array.from({ length: 23 }, (_, i) => ({
    id: `i${i + 1}`,
    name: { fa: `کالا ${i + 1}`, en: `Item ${i + 1}` },
    categoryId: "c1",
    unit: "kg" as const,
    condition: "ambient" as const,
    glyph: "IT",
    color: "gold",
    active: true,
  })),
  reasons: Array.from({ length: 8 }, (_, i) => ({
    id: `r${i + 1}`,
    name: { fa: `دلیل ${i + 1}`, en: `Reason ${i + 1}` },
    active: true,
    type: "waste",
  })),
});

describe("CatalogPage adaptive search and discrete pagination", () => {
  const componentPath = path.resolve(__dirname, "./CatalogPage.tsx");
  const content = fs.readFileSync(componentPath, "utf-8");

  it("imports and binds useAdaptiveList to activeEntities with pageSize: 15", () => {
    assert.ok(
      content.includes("useAdaptiveList"),
      "CatalogPage must import and use useAdaptiveList",
    );
    assert.ok(
      content.includes("activeEntities"),
      "CatalogPage must compute activeEntities from store[catalog]",
    );
    assert.ok(
      content.includes("pageSize: 15"),
      "CatalogPage must configure pageSize: 15",
    );
  });

  it("always renders search through ListToolbar", () => {
    assert.ok(
      !content.includes("shouldShowSearch"),
      "CatalogPage must not hide search behind a count threshold",
    );
    assert.ok(
      content.includes("<ListToolbar"),
      "CatalogPage must render search through ListToolbar",
    );
  });

  it("renders table rows from paginatedItems", () => {
    assert.ok(
      content.includes("paginatedItems"),
      "CatalogPage must render rows using paginatedItems",
    );
  });

  it("renders EntityPagination footer when totalPages > 1 with bilingual labels", () => {
    assert.ok(
      content.includes("EntityPagination"),
      "CatalogPage must import and use EntityPagination",
    );
    assert.ok(
      content.includes("totalPages > 1"),
      "CatalogPage footer must render when totalPages > 1",
    );
    assert.ok(
      content.includes('t("paginationPrevious")'),
      "CatalogPage must provide bilingual prevLabel from the i18n catalog",
    );
    assert.ok(
      content.includes('t("paginationNext")'),
      "CatalogPage must provide bilingual nextLabel from the i18n catalog",
    );
    assert.ok(
      content.includes("pageOf="),
      "CatalogPage must provide pageOf formatter callback",
    );
  });

  it("calculates discrete pagination correctly with pageSize: 15 and enables EntityPagination when totalPages > 1", () => {
    const store = createTestStore();

    const itemsResult = calculateAdaptiveList(
      store.items,
      {
        pageSize: 15,
        filter: (i, q) => i.name.en.toLowerCase().includes(q.toLowerCase()),
      },
      { query: "", chunkMultiplier: 1, page: 1 },
    );
    assert.equal(
      itemsResult.totalPages,
      2,
      "23 items with pageSize 15 must yield 2 pages",
    );
    assert.equal(
      itemsResult.paginatedItems.length,
      15,
      "Page 1 must contain exactly 15 items",
    );

    const page2Result = calculateAdaptiveList(
      store.items,
      {
        pageSize: 15,
        filter: (i, q) => i.name.en.toLowerCase().includes(q.toLowerCase()),
      },
      { query: "", chunkMultiplier: 1, page: 2 },
    );
    assert.equal(
      page2Result.paginatedItems.length,
      8,
      "Page 2 must contain remaining 8 items",
    );
  });

  it("filters by status through inline pills, keeping every option and no allLabel", () => {
    assert.ok(
      !content.includes("filter={{") && !content.includes("chips="),
      "CatalogPage must not use the filter sheet or chips",
    );
    assert.ok(
      content.includes('kind: "toggle"') &&
        content.includes('"aria-label": t("filters")'),
      "CatalogPage must pass a toggle status group through pills",
    );
    assert.ok(
      content.includes("value: statusFilter,"),
      "Catalog status pill value must stay the non-null statusFilter (default active)",
    );
    assert.ok(
      !content.includes("allLabel"),
      "Catalog status defaults to active, so it must not have an allLabel",
    );
  });

  it("memoizes statusFilteredEntities and uses normalizeSearchText for search", () => {
    assert.ok(
      content.includes("normalizeSearchText"),
      "CatalogPage must use normalizeSearchText for search filter",
    );
    assert.ok(
      content.includes("statusFilteredEntities = useMemo("),
      "CatalogPage must wrap statusFilteredEntities in useMemo",
    );
  });
});
