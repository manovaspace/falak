import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  addAllMatching,
  applyItemPicker,
  type ItemPickerState,
  initialItemPickerState,
  matchesItemQuery,
  orderByStock,
  type PickerRow,
  pageOf,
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

  it("orders items with stock first and keeps each group's order", () => {
    const rows = [
      { id: "a", balance: 0 },
      { id: "b", balance: 5 },
      { id: "c", balance: 0 },
      { id: "d", balance: -2 },
    ];
    const ordered = orderByStock(rows, (row) => row.balance);
    assert.deepEqual(
      ordered.map((row) => row.id),
      ["b", "d", "a", "c"],
    );
    assert.deepEqual(
      rows.map((row) => row.id),
      ["a", "b", "c", "d"],
    );
  });
});

describe("item picker search, filter and sort", () => {
  const row = (
    id: string,
    en: string,
    balance: number,
    categoryId = "dairy",
    counted = false,
  ): PickerRow => ({
    id,
    name: { en, fa: en },
    categoryId,
    balance,
    counted,
  });
  const rows = [
    row("milk", "Milk", 0, "dairy"),
    row("apple", "Apple", 4, "fruit", true),
    row("yogurt", "Yogurt", 2, "dairy"),
    row("banana", "Banana", 0, "fruit"),
    row("cheese", "Cheese", 7, "dairy", true),
  ];
  const state = (patch: Partial<ItemPickerState>): ItemPickerState => ({
    ...initialItemPickerState,
    ...patch,
  });
  const ids = (list: PickerRow[]) => list.map((entry) => entry.id);

  it("sorts by name by default", () => {
    assert.deepEqual(ids(applyItemPicker(rows, state({}), "en")), [
      "apple",
      "banana",
      "cheese",
      "milk",
      "yogurt",
    ]);
  });

  it("puts stock first and keeps name order inside each group", () => {
    assert.deepEqual(
      ids(applyItemPicker(rows, state({ sort: "stockFirst" }), "en")),
      ["apple", "cheese", "yogurt", "banana", "milk"],
    );
  });

  it("sorts by highest stock with name order on ties", () => {
    assert.deepEqual(
      ids(applyItemPicker(rows, state({ sort: "stockHigh" }), "en")),
      ["cheese", "apple", "yogurt", "banana", "milk"],
    );
  });

  it("filters by several categories at once", () => {
    const result = applyItemPicker(
      rows,
      state({ categoryIds: ["dairy", "fruit"], query: "" }),
      "en",
    );
    assert.equal(result.length, 5);
    assert.deepEqual(
      ids(applyItemPicker(rows, state({ categoryIds: ["fruit"] }), "en")),
      ["apple", "banana"],
    );
  });

  it("filters by stock presence and by count status", () => {
    assert.deepEqual(
      ids(applyItemPicker(rows, state({ stock: "inStock" }), "en")),
      ["apple", "cheese", "yogurt"],
    );
    assert.deepEqual(
      ids(applyItemPicker(rows, state({ stock: "outOfStock" }), "en")),
      ["banana", "milk"],
    );
    assert.deepEqual(
      ids(applyItemPicker(rows, state({ count: "uncounted" }), "en")),
      ["banana", "milk", "yogurt"],
    );
    assert.deepEqual(
      ids(applyItemPicker(rows, state({ count: "counted" }), "en")),
      ["apple", "cheese"],
    );
  });

  it("combines search with filters", () => {
    assert.deepEqual(
      ids(
        applyItemPicker(
          rows,
          state({ query: "e", categoryIds: ["dairy"], stock: "inStock" }),
          "en",
        ),
      ),
      ["cheese"],
    );
  });

  it("clamps the page to the available range", () => {
    const list = Array.from({ length: 23 }, (_, index) => index);
    assert.deepEqual(pageOf(list, 3, 10), {
      page: 3,
      totalPages: 3,
      rows: [20, 21, 22],
    });
    assert.equal(pageOf(list, 9, 10).page, 3);
    assert.equal(pageOf([], 1, 10).totalPages, 1);
  });
});
