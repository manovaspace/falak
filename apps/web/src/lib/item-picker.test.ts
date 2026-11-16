import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  addAllMatching,
  categoryFilterOptions,
  type ItemPickerState,
  initialItemPickerState,
  itemPickerRequest,
  matchesItemQuery,
  toggleSelection,
} from "./item-picker";

describe("item picker", () => {
  it("matches English names case-insensitively", () => {
    const item = { name: { en: "Tomato Paste", fa: "رب گوجه" } };
    assert.equal(matchesItemQuery(item, "tomato", "en"), true);
    assert.equal(matchesItemQuery(item, "PASTE", "en"), true);
    assert.equal(matchesItemQuery(item, "oil", "en"), false);
  });

  it("matches Persian names typed with Arabic yeh and kaf", () => {
    const item = { name: { en: "Yogurt", fa: "ماست پاک" } };
    assert.equal(matchesItemQuery(item, "پاك", "fa"), true);
    assert.equal(matchesItemQuery(item, "ماست", "fa"), true);
  });

  it("toggles an id without mutating the input", () => {
    const selected = ["a"];
    assert.deepEqual(toggleSelection(selected, "b"), ["a", "b"]);
    assert.deepEqual(toggleSelection(selected, "a"), []);
    assert.deepEqual(selected, ["a"]);
  });

  it("keeps selections hidden by search and does not duplicate ids", () => {
    assert.deepEqual(addAllMatching(["x"], ["a", "b"]), ["x", "a", "b"]);
    assert.deepEqual(addAllMatching(["x", "a"], ["a", "b"]), ["x", "a", "b"]);
  });
});

describe("item picker server request", () => {
  const picker = (patch: Partial<ItemPickerState>): ItemPickerState => ({
    ...initialItemPickerState,
    ...patch,
  });

  it("sends the trimmed search, the page and the picker page size", () => {
    const request = itemPickerRequest(picker({ query: "  milk ", page: 3 }), {
      canReadStock: true,
    });
    assert.equal(request.state.q, "milk");
    assert.equal(request.state.page, 3);
    assert.equal(request.state.size, 10);
  });

  it("sends the source location so each row carries its stock there", () => {
    const request = itemPickerRequest(initialItemPickerState, {
      locationId: "loc-1",
      canReadStock: true,
    });
    assert.equal(request.state.location, "loc-1");
    const receive = itemPickerRequest(initialItemPickerState, {
      canReadStock: true,
    });
    assert.equal(receive.state.location, undefined);
  });

  it("maps name sort to name_asc and both stock sorts to stock_desc", () => {
    const byName = itemPickerRequest(picker({ sort: "nameAsc" }), {
      canReadStock: true,
    });
    assert.equal(byName.state.itemSort, "name_asc");
    for (const sort of ["stockFirst", "stockHigh"] as const) {
      const request = itemPickerRequest(picker({ sort }), {
        canReadStock: true,
      });
      assert.equal(request.state.itemSort, "stock_desc");
    }
  });

  it("maps the stock filter to in_stock and out-of-stock status", () => {
    const inStock = itemPickerRequest(picker({ stock: "inStock" }), {
      canReadStock: true,
    });
    assert.equal(inStock.inStock, true);
    assert.equal(inStock.state.status, "all");
    const outOfStock = itemPickerRequest(picker({ stock: "outOfStock" }), {
      canReadStock: true,
    });
    assert.equal(outOfStock.inStock, false);
    assert.equal(outOfStock.state.status, "out");
  });

  it("sends the category as one UUID or none", () => {
    assert.equal(
      itemPickerRequest(picker({ categoryId: "dairy" }), { canReadStock: true })
        .category,
      "dairy",
    );
    assert.equal(
      itemPickerRequest(initialItemPickerState, { canReadStock: true })
        .category,
      "",
    );
  });

  it("forces in-stock only for movement sources that can read stock", () => {
    const forced = itemPickerRequest(initialItemPickerState, {
      locationId: "loc-1",
      canReadStock: true,
      inStockOnly: true,
      activeOnly: true,
    });
    assert.equal(forced.inStock, true);
    assert.equal(forced.activeOnly, true);
  });

  it("drops every stock parameter when the role cannot read stock", () => {
    const request = itemPickerRequest(
      picker({ sort: "stockHigh", stock: "outOfStock" }),
      { locationId: "loc-1", canReadStock: false, inStockOnly: true },
    );
    assert.equal(request.state.itemSort, "name_asc");
    assert.equal(request.state.status, "all");
    assert.equal(request.inStock, false);
    assert.equal(request.state.location, "loc-1");
  });

  it("carries the stock-only location without setting the row filter", () => {
    const request = itemPickerRequest(initialItemPickerState, {
      stockLocationId: "loc-2",
      canReadStock: true,
    });
    assert.equal(request.stockLocationId, "loc-2");
    assert.equal(request.state.location, undefined);
  });

  it("drops the stock-only location when the role cannot read stock", () => {
    const request = itemPickerRequest(initialItemPickerState, {
      stockLocationId: "loc-2",
      canReadStock: false,
    });
    assert.equal(request.stockLocationId, undefined);
  });
});

describe("categoryFilterOptions", () => {
  it("lists the all option first, then categories in the localized name", () => {
    const categories = [
      { id: "dairy", name: { fa: "لبنیات", en: "Dairy" } },
      { id: "fruit", name: { fa: "میوه", en: "Fruit" } },
    ];
    assert.deepEqual(categoryFilterOptions(categories, "en", "All"), [
      { value: "", label: "All" },
      { value: "dairy", label: "Dairy" },
      { value: "fruit", label: "Fruit" },
    ]);
    assert.deepEqual(categoryFilterOptions([], "fa", "همه")[0], {
      value: "",
      label: "همه",
    });
  });
});
