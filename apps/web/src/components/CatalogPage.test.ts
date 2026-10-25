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

  it("imports and binds useAdaptiveList to activeEntities with threshold: 6 and pageSize: 15", () => {
    assert.ok(
      content.includes("useAdaptiveList"),
      "CatalogPage must import and use useAdaptiveList",
    );
    assert.ok(
      content.includes("activeEntities"),
      "CatalogPage must compute activeEntities from store[catalog]",
    );
    assert.ok(
      content.includes("threshold: 6"),
      "CatalogPage must configure threshold: 6",
    );
    assert.ok(
      content.includes("pageSize: 15"),
      "CatalogPage must configure pageSize: 15",
    );
  });

  it("conditionally renders EntitySearchField only when shouldShowSearch is true", () => {
    assert.ok(
      content.includes("shouldShowSearch &&") ||
        content.includes("shouldShowSearch ?"),
      "CatalogPage must conditionally render EntitySearchField based on shouldShowSearch",
    );
    assert.ok(
      content.includes("<EntitySearchField"),
      "CatalogPage must render EntitySearchField inside EntityFilterBar",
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
      content.includes('locale === "fa" ? "قبلی" : "Previous"'),
      "CatalogPage must provide bilingual prevLabel",
    );
    assert.ok(
      content.includes('locale === "fa" ? "بعدی" : "Next"'),
      "CatalogPage must provide bilingual nextLabel",
    );
    assert.ok(
      content.includes("pageOf="),
      "CatalogPage must provide pageOf formatter callback",
    );
  });

  it("omits search field when switching to a tab whose entity count is <= 6 (e.g. categories, locations)", () => {
    const store = createTestStore();

    // Categories tab: 4 categories (<= 6)
    assert.ok(
      store.categories.length <= 6,
      "Categories must have <= 6 entities",
    );
    const categoryResult = calculateAdaptiveList(
      store.categories,
      {
        threshold: 6,
        pageSize: 15,
        filter: (c, q) => c.name.en.toLowerCase().includes(q.toLowerCase()),
      },
      { query: "", chunkMultiplier: 1, page: 1 },
    );
    assert.equal(
      categoryResult.shouldShowSearch,
      false,
      "shouldShowSearch must be false for categories (<= 6)",
    );

    // Locations tab: 4 locations (<= 6)
    assert.ok(store.locations.length <= 6, "Locations must have <= 6 entities");
    const locationResult = calculateAdaptiveList(
      store.locations,
      {
        threshold: 6,
        pageSize: 15,
        filter: (l, q) => l.name.en.toLowerCase().includes(q.toLowerCase()),
      },
      { query: "", chunkMultiplier: 1, page: 1 },
    );
    assert.equal(
      locationResult.shouldShowSearch,
      false,
      "shouldShowSearch must be false for locations (<= 6)",
    );
  });

  it("shows search field when switching to items tab (> 6)", () => {
    const store = createTestStore();

    // Items tab: 23 items (> 6)
    assert.ok(store.items.length > 6, "Items must have > 6 entities");
    const itemsResult = calculateAdaptiveList(
      store.items,
      {
        threshold: 6,
        pageSize: 15,
        filter: (i, q) => i.name.en.toLowerCase().includes(q.toLowerCase()),
      },
      { query: "", chunkMultiplier: 1, page: 1 },
    );
    assert.equal(
      itemsResult.shouldShowSearch,
      true,
      "shouldShowSearch must be true for items (> 6)",
    );
  });

  it("calculates discrete pagination correctly with pageSize: 15 and enables EntityPagination when totalPages > 1", () => {
    const store = createTestStore();

    const itemsResult = calculateAdaptiveList(
      store.items,
      {
        threshold: 6,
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
        threshold: 6,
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
});
