import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  DEFAULT_INVENTORY_SORT,
  defaultInventoryListState,
  type InventoryListState,
  inventoryItemsQuery,
  inventoryLocationsQuery,
  isInventoryFilter,
  isInventorySort,
  parseInventoryListState,
  serializeInventoryListState,
} from "./inventory-list";
import { clampPage } from "./list";

describe("inventory list URL state", () => {
  it("parses an empty query to the defaults", () => {
    assert.deepEqual(parseInventoryListState(""), defaultInventoryListState);
    assert.equal(defaultInventoryListState.sort, DEFAULT_INVENTORY_SORT);
    assert.equal(defaultInventoryListState.filter, "all");
  });

  it("serializes defaults to an empty string", () => {
    assert.equal(serializeInventoryListState(defaultInventoryListState), "");
  });

  it("round-trips q, page, size, sort and filter", () => {
    const state: InventoryListState = {
      q: "tomato",
      page: 3,
      size: 10,
      sort: "stockHigh",
      filter: "low",
    };
    const serialized = serializeInventoryListState(state);
    assert.equal(
      serialized,
      "page=3&size=10&q=tomato&sort=stockHigh&filter=low",
    );
    assert.deepEqual(parseInventoryListState(serialized), state);
  });

  it("keeps page and size from the shared list contract", () => {
    assert.equal(
      serializeInventoryListState({
        ...defaultInventoryListState,
        page: 2,
        size: 10,
      }),
      "page=2&size=10",
    );
  });

  it("trims search and ignores malformed sort, filter, page and size", () => {
    const parsed = parseInventoryListState(
      "?q=%20%20olive%20%20&sort=bogus&filter=stale&page=0&size=99",
    );
    assert.deepEqual(parsed, {
      q: "olive",
      page: 1,
      size: 20,
      sort: DEFAULT_INVENTORY_SORT,
      filter: "all",
    });
  });

  it("accepts every typed sort and filter value", () => {
    for (const sort of ["nameAsc", "nameDesc", "stockLow", "stockHigh"]) {
      assert.equal(isInventorySort(sort), true);
      assert.equal(parseInventoryListState(`?sort=${sort}`).sort, sort);
    }
    for (const filter of ["all", "low", "out"]) {
      assert.equal(isInventoryFilter(filter), true);
      assert.equal(parseInventoryListState(`?filter=${filter}`).filter, filter);
    }
    assert.equal(isInventorySort("name"), false);
    assert.equal(isInventoryFilter("critical"), false);
  });
});

describe("inventory API query builders", () => {
  const state: InventoryListState = {
    q: "  tomato ",
    page: 2,
    size: 10,
    sort: "stockLow",
    filter: "out",
  };

  it("sends q, page and size to /items", () => {
    assert.deepEqual(inventoryItemsQuery(state), {
      page: 2,
      page_size: 10,
      q: "tomato",
    });
  });

  it("omits an empty search instead of sending q=", () => {
    assert.deepEqual(inventoryItemsQuery({ ...state, q: "   " }), {
      page: 2,
      page_size: 10,
    });
  });

  it("pages /locations without pretending it supports q", () => {
    assert.deepEqual(inventoryLocationsQuery(state), {
      page: 2,
      page_size: 10,
    });
  });
});

describe("inventory paging when the total shrinks", () => {
  it("moves back to the last page that still has rows", () => {
    assert.equal(clampPage(10, 197, 20), 10);
    // Archiving the last row on page 10 leaves 180 rows: page 9 is the end.
    assert.equal(clampPage(10, 180, 20), 9);
    // A search narrows the list to a single page.
    assert.equal(clampPage(10, 4, 20), 1);
    // Everything archived: page 1 still exists as the empty state.
    assert.equal(clampPage(10, 0, 20), 1);
  });

  it("respects the size currently stored for the list", () => {
    assert.equal(clampPage(5, 45, 10), 5);
    assert.equal(clampPage(5, 44, 10), 5);
    assert.equal(clampPage(5, 40, 10), 4);
    assert.equal(clampPage(5, 40, 20), 2);
  });
});
