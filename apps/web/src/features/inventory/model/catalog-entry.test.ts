import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { Item } from "../../../lib/store";
import {
  buildCatalogEntry,
  type CatalogEntryForm,
  deriveGlyph,
} from "./catalog-entry";

const savedItem: Item = {
  id: "item-1",
  name: { fa: "روغن", en: "روغن" },
  categoryId: "cat-old",
  unit: "liter",
  condition: "fridge",
  glyph: "OL",
  imageSlug: "oil",
  color: "gold",
  active: false,
  minStock: 3,
  stock: 12,
};

function form(overrides: Partial<CatalogEntryForm>): CatalogEntryForm {
  return {
    kind: "items",
    id: "new-id",
    active: true,
    trimmedFa: "روغن زیتون",
    targetItem: undefined,
    categoryId: "cat-1",
    imageSlug: null,
    unit: "kg",
    condition: "ambient",
    color: "sage",
    minStockDraft: "",
    locationCondition: "ambient",
    reasonType: "waste",
    requiresDescription: false,
    ...overrides,
  };
}

describe("deriveGlyph", () => {
  it("uses the first two characters of the first word, upper-cased", () => {
    assert.equal(deriveGlyph("ab cd"), "AB");
    assert.equal(deriveGlyph("a"), "A");
  });

  it("ignores leading and repeated spaces", () => {
    assert.equal(deriveGlyph("   ab   cd "), "AB");
  });

  it("gives an empty glyph for an empty or blank name", () => {
    assert.equal(deriveGlyph(""), "");
    assert.equal(deriveGlyph("   "), "");
  });
});

describe("buildCatalogEntry for items", () => {
  it("builds a new item with a derived glyph, the new id and active", () => {
    const entry = buildCatalogEntry(form({ minStockDraft: "" }));
    assert.deepEqual(entry, {
      kind: "items",
      value: {
        name: { fa: "روغن زیتون", en: "روغن زیتون" },
        categoryId: "cat-1",
        unit: "kg",
        condition: "ambient",
        imageSlug: null,
        glyph: "رو",
        color: "sage",
        minStock: undefined,
        id: "new-id",
        active: true,
      },
    });
  });

  it("turns a non-empty minimum stock draft into a number", () => {
    const entry = buildCatalogEntry(form({ minStockDraft: "2.5" }));
    assert.equal(entry.kind === "items" && entry.value.minStock, 2.5);
  });

  it("keeps the saved glyph when an edit does not change the Persian name", () => {
    const entry = buildCatalogEntry(
      form({ targetItem: savedItem, trimmedFa: "روغن", color: "blue" }),
    );
    assert.equal(entry.kind, "items");
    assert.equal(entry.value.glyph, "OL");
    assert.equal(entry.value.color, "blue");
  });

  it("re-derives the glyph when an edit changes the Persian name", () => {
    const entry = buildCatalogEntry(
      form({ targetItem: savedItem, trimmedFa: "نمک" }),
    );
    assert.equal(entry.kind === "items" && entry.value.glyph, "نم");
  });

  it("edits the saved item in place: its id, active flag and balances survive", () => {
    const entry = buildCatalogEntry(
      form({ targetItem: savedItem, id: "item-1", active: true }),
    );
    assert.equal(entry.kind, "items");
    assert.equal(entry.value.id, "item-1");
    assert.equal(entry.value.active, false);
    assert.equal(entry.value.stock, 12);
  });

  it("clears the minimum stock when the draft is emptied", () => {
    const entry = buildCatalogEntry(
      form({ targetItem: savedItem, minStockDraft: "" }),
    );
    assert.equal(entry.kind === "items" && entry.value.minStock, undefined);
  });
});

describe("buildCatalogEntry for the other kinds", () => {
  it("builds a location with its storage condition as type", () => {
    const entry = buildCatalogEntry(
      form({
        kind: "locations",
        id: "loc-1",
        active: false,
        locationCondition: "freezer",
      }),
    );
    assert.deepEqual(entry, {
      kind: "locations",
      value: {
        id: "loc-1",
        name: { fa: "روغن زیتون", en: "روغن زیتون" },
        type: "freezer",
        active: false,
      },
    });
  });

  it("builds a waste reason with its type and the description flag", () => {
    const entry = buildCatalogEntry(
      form({
        kind: "reasons",
        id: "reason-1",
        reasonType: "consume",
        requiresDescription: true,
      }),
    );
    assert.deepEqual(entry, {
      kind: "reasons",
      value: {
        id: "reason-1",
        name: { fa: "روغن زیتون", en: "روغن زیتون" },
        type: "consume",
        isOther: true,
        active: true,
      },
    });
  });

  it("builds a category with only id, name and active", () => {
    const entry = buildCatalogEntry(
      form({ kind: "categories", id: "cat-9", active: true }),
    );
    assert.deepEqual(entry, {
      kind: "categories",
      value: {
        id: "cat-9",
        name: { fa: "روغن زیتون", en: "روغن زیتون" },
        active: true,
      },
    });
  });
});
