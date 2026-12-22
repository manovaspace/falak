import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  catalogEntryFormDefaults,
  catalogEntryFormSchema,
  toCatalogEntry,
} from "./catalog-entry-form";

describe("catalogEntryFormSchema", () => {
  it("requires a non-blank nameFa for every kind", () => {
    const schema = catalogEntryFormSchema("locations", "");
    const invalid = schema.safeParse({
      ...catalogEntryFormDefaults("locations", undefined),
      nameFa: "   ",
    });
    assert.equal(invalid.success, false);
  });

  it("requires a category when kind is items and none is picked or defaulted", () => {
    const defaults = catalogEntryFormDefaults("items", undefined);
    const missingCategory = catalogEntryFormSchema("items", "").safeParse({
      ...defaults,
      nameFa: "Milk",
    });
    assert.equal(missingCategory.success, false);

    const withFallback = catalogEntryFormSchema("items", "cat-1").safeParse({
      ...defaults,
      nameFa: "Milk",
    });
    assert.equal(withFallback.success, true);
  });
});

describe("catalogEntryFormDefaults and toCatalogEntry", () => {
  it("seeds defaults for a new item and maps to CatalogEntry", () => {
    const defaults = catalogEntryFormDefaults("items", undefined);
    const entry = toCatalogEntry({
      kind: "items",
      id: "item-1",
      active: true,
      targetItem: undefined,
      fallbackCategoryId: "cat-1",
      fields: {
        ...defaults,
        nameFa: "  شیر  ",
        minStockDraft: "12.5",
      },
    });
    assert.equal(entry.kind, "items");
    if (entry.kind === "items") {
      assert.equal(entry.value.name.fa, "شیر");
      assert.equal(entry.value.categoryId, "cat-1");
      assert.equal(entry.value.minStock, 12.5);
    }
  });

  it("seeds defaults for editing a location and reason", () => {
    const loc = catalogEntryFormDefaults("locations", {
      id: "loc-1",
      name: { fa: "سردخانه", en: "Cold" },
      type: "fridge",
      active: true,
    });
    assert.equal(loc.nameFa, "سردخانه");
    assert.equal(loc.locationCondition, "fridge");

    const reason = catalogEntryFormDefaults("reasons", {
      id: "r-1",
      name: { fa: "سایر", en: "Other" },
      type: "consume",
      isOther: true,
      active: true,
    });
    assert.equal(reason.reasonType, "consume");
    assert.equal(reason.requiresDescription, true);
  });

  it("seeds and maps category parentId, nameEn, and iconSlug", () => {
    const defaults = catalogEntryFormDefaults("categories", {
      id: "cat-2",
      parentId: "cat-1",
      iconSlug: "dairy",
      name: { fa: "لبنیات", en: "Dairy" },
      active: true,
    });
    assert.equal(defaults.nameEn, "Dairy");
    assert.equal(defaults.parentId, "cat-1");
    assert.equal(defaults.iconSlug, "dairy");

    const entry = toCatalogEntry({
      kind: "categories",
      id: "cat-2",
      active: true,
      targetItem: undefined,
      fallbackCategoryId: "",
      fields: {
        ...defaults,
        nameFa: "ماست",
        nameEn: "Yogurt",
        parentId: null,
        iconSlug: "cup",
      },
    });
    assert.equal(entry.kind, "categories");
    if (entry.kind === "categories") {
      assert.equal(entry.value.name.fa, "ماست");
      assert.equal(entry.value.name.en, "Yogurt");
      assert.equal(entry.value.parentId, null);
      assert.equal(entry.value.iconSlug, "cup");
    }
  });
});
