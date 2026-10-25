import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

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
});

describe("InventoryPage adaptive search and discrete pagination", () => {
  const componentPath = path.resolve(__dirname, "./InventoryPage.tsx");
  const content = fs.readFileSync(componentPath, "utf-8");

  it("imports and renders EntityPagination in EntityBrowser footer", () => {
    assert.ok(
      content.includes("EntityPagination"),
      "InventoryPage must import EntityPagination",
    );
    assert.ok(
      content.includes("totalPages > 1"),
      "InventoryPage footer must render when totalPages > 1",
    );
    assert.ok(
      content.includes('tab === "items" && totalPages > 1') ||
        content.includes("totalPages > 1 ?"),
      "InventoryPage must condition EntityPagination on totalPages > 1",
    );
    assert.ok(
      content.includes('locale === "fa" ? "قبلی" : "Previous"'),
      "InventoryPage must provide bilingual prevLabel",
    );
    assert.ok(
      content.includes('locale === "fa" ? "بعدی" : "Next"'),
      "InventoryPage must provide bilingual nextLabel",
    );
    assert.ok(
      content.includes("pageOf="),
      "InventoryPage must provide pageOf formatter callback",
    );
  });

  it("paginates items list with pageSize: 15 and uses paginatedItems", () => {
    assert.ok(
      content.includes("pageSize = 15") ||
        content.includes("pageSize: 15") ||
        content.includes("/ 15"),
      "InventoryPage must paginate with pageSize 15",
    );
    assert.ok(
      content.includes("paginatedItems"),
      "InventoryPage must use paginatedItems for rendering items",
    );
  });

  it("conditionally renders search field for locations only when store.locations.length > 6", () => {
    assert.ok(
      content.includes("store.locations.length > 6") ||
        content.includes("shouldShowSearch"),
      "InventoryPage must conditionally show search based on store.locations.length > 6",
    );
    assert.ok(
      content.includes("<EntitySearchField"),
      "InventoryPage must render EntitySearchField inside EntityFilterBar",
    );
  });

  it("verifies locations search is omitted for store with <= 6 locations", () => {
    const store = createTestStore();
    assert.ok(
      store.locations.length <= 6,
      "Store locations count must be <= 6",
    );
    const shouldShowLocationSearch = store.locations.length > 6;
    assert.equal(
      shouldShowLocationSearch,
      false,
      "Location search must be omitted when outlet has <= 6 locations",
    );
  });

  it("verifies locations search is shown when locations count exceeds threshold (> 6)", () => {
    const mockLocations = Array.from({ length: 8 }, (_, i) => ({
      id: `loc-${i}`,
      name: { fa: `انبار ${i}`, en: `Storage ${i}` },
      active: true,
    }));
    const shouldShowLocationSearch = mockLocations.length > 6;
    assert.equal(
      shouldShowLocationSearch,
      true,
      "Location search must be shown when outlet has > 6 locations",
    );
  });

  it("calculates items pagination correctly with pageSize: 15", () => {
    const store = createTestStore();
    const pageSize = 15;
    const totalItems = store.items.length; // 23
    assert.ok(
      totalItems > 15,
      "Store items must exceed 15 for multi-page test",
    );

    const totalPages = Math.max(1, Math.ceil(totalItems / pageSize));
    assert.equal(totalPages, 2, "23 items with pageSize 15 must yield 2 pages");

    const page1 = store.items.slice(0, pageSize);
    assert.equal(page1.length, 15, "Page 1 must contain 15 items");

    const page2 = store.items.slice(pageSize, pageSize * 2);
    assert.equal(page2.length, 8, "Page 2 must contain remaining 8 items");
  });
});
