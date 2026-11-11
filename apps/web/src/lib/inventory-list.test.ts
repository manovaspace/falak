import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  DEFAULT_INVENTORY_ITEM_SORT,
  DEFAULT_INVENTORY_LOCATION_SORT,
  DEFAULT_INVENTORY_STATUS,
  defaultInventoryListState,
  EMPTY_ITEM_STATUS_COUNTS,
  INVENTORY_ITEM_SORTS,
  INVENTORY_LOCATION_SORTS,
  INVENTORY_STATUSES,
  type InventoryListState,
  inventoryItemsQuery,
  inventoryLocationsQuery,
  inventoryStatusCounts,
  isInventoryItemSort,
  isInventoryLocationSort,
  isInventoryStatus,
  parseInventoryListState,
  serializeInventoryListState,
  withInventoryItemSort,
  withInventoryLocationFilter,
  withInventoryLocationSort,
  withInventorySearch,
  withInventoryStatus,
} from "./inventory-list";
import { clampPage } from "./list";

describe("inventory list URL state", () => {
  it("parses an empty query to the defaults", () => {
    assert.deepEqual(parseInventoryListState(""), defaultInventoryListState);
    assert.equal(
      defaultInventoryListState.itemSort,
      DEFAULT_INVENTORY_ITEM_SORT,
    );
    assert.equal(
      defaultInventoryListState.locationSort,
      DEFAULT_INVENTORY_LOCATION_SORT,
    );
    assert.equal(defaultInventoryListState.status, DEFAULT_INVENTORY_STATUS);
  });

  it("serializes defaults to an empty string", () => {
    assert.equal(serializeInventoryListState(defaultInventoryListState), "");
  });

  it("round-trips q, page, size, both sorts and status", () => {
    const state: InventoryListState = {
      q: "tomato",
      page: 3,
      size: 10,
      itemSort: "stock_desc",
      locationSort: "items_desc",
      status: "low",
    };
    const serialized = serializeInventoryListState(state);
    assert.equal(
      serialized,
      "page=3&size=10&q=tomato&sort=stock_desc&location_sort=items_desc&status=low",
    );
    assert.deepEqual(parseInventoryListState(serialized), state);
  });

  it("round-trips location parameter when present", () => {
    const state: InventoryListState = {
      q: "tomato",
      page: 2,
      size: 20,
      itemSort: "name_asc",
      locationSort: "name_asc",
      status: "all",
      location: "warehouse-1",
    };
    const serialized = serializeInventoryListState(state);
    assert.equal(serialized, "page=2&q=tomato&location=warehouse-1");
    assert.deepEqual(parseInventoryListState(serialized), state);
  });

  it("parses location parameter with trimming and ignores empty", () => {
    assert.equal(
      parseInventoryListState("?location=%20cold-room%20").location,
      "cold-room",
    );
    assert.equal(parseInventoryListState("?location=").location, undefined);
    assert.equal(
      parseInventoryListState("?location=%20%20").location,
      undefined,
    );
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

  it("trims search and ignores malformed sort, status, page and size", () => {
    const parsed = parseInventoryListState(
      "?q=%20%20olive%20%20&sort=stockLow&location_sort=nameAsc&status=stale&page=0&size=99",
    );
    assert.deepEqual(parsed, {
      q: "olive",
      page: 1,
      size: 20,
      itemSort: DEFAULT_INVENTORY_ITEM_SORT,
      locationSort: DEFAULT_INVENTORY_LOCATION_SORT,
      status: DEFAULT_INVENTORY_STATUS,
    });
  });

  it("accepts every typed sort and status value", () => {
    for (const sort of INVENTORY_ITEM_SORTS) {
      assert.equal(isInventoryItemSort(sort), true);
      assert.equal(parseInventoryListState(`?sort=${sort}`).itemSort, sort);
    }
    for (const sort of INVENTORY_LOCATION_SORTS) {
      assert.equal(isInventoryLocationSort(sort), true);
      assert.equal(
        parseInventoryListState(`?location_sort=${sort}`).locationSort,
        sort,
      );
    }
    for (const status of INVENTORY_STATUSES) {
      assert.equal(isInventoryStatus(status), true);
      assert.equal(parseInventoryListState(`?status=${status}`).status, status);
    }
    assert.equal(isInventoryItemSort("stockLow"), false);
    assert.equal(isInventoryItemSort("items_desc"), false);
    assert.equal(isInventoryLocationSort("stock_desc"), false);
    assert.equal(isInventoryStatus("critical"), false);
  });
});

describe("inventory deep links", () => {
  it("maps the legacy ?filter=low|out link to the status parameter", () => {
    for (const filter of ["low", "out"] as const) {
      const state = parseInventoryListState(`?filter=${filter}`);
      assert.equal(state.status, filter);
      assert.equal(inventoryItemsQuery(state).status, filter);
    }
  });

  it("keeps the status after search, sort and page navigation", () => {
    const linked = parseInventoryListState("?filter=low");
    const navigated = withInventoryItemSort(
      withInventorySearch({ ...linked, page: 4, size: 10 }, "tomato"),
      "stock_asc",
    );
    const restored = parseInventoryListState(
      serializeInventoryListState(navigated),
    );
    assert.equal(restored.status, "low");
    assert.deepEqual(inventoryItemsQuery(restored), {
      page: 1,
      page_size: 10,
      q: "tomato",
      status: "low",
      sort: "stock_asc",
    });
  });

  it("prefers an explicit status over the legacy filter alias", () => {
    assert.equal(
      parseInventoryListState("?status=low&filter=out").status,
      "low",
    );
    assert.equal(
      parseInventoryListState("?filter=stale").status,
      DEFAULT_INVENTORY_STATUS,
    );
  });
});

describe("inventory API query builders", () => {
  const state: InventoryListState = {
    q: "  tomato ",
    page: 2,
    size: 10,
    itemSort: "stock_asc",
    locationSort: "items_desc",
    status: "out",
  };

  it("sends q, status, sort, page and page_size to /items", () => {
    assert.deepEqual(inventoryItemsQuery(state), {
      page: 2,
      page_size: 10,
      q: "tomato",
      status: "out",
      sort: "stock_asc",
    });
    assert.deepEqual(Object.keys(inventoryItemsQuery(state)).sort(), [
      "page",
      "page_size",
      "q",
      "sort",
      "status",
    ]);
  });

  it("omits an empty search and the all status instead of sending blanks", () => {
    assert.deepEqual(
      inventoryItemsQuery({ ...state, q: "   ", status: "all" }),
      {
        page: 2,
        page_size: 10,
        sort: "stock_asc",
      },
    );
  });

  it("includes location_id in /items query when location is present", () => {
    assert.deepEqual(
      inventoryItemsQuery({ ...state, location: "loc-uuid-123" }),
      {
        page: 2,
        page_size: 10,
        q: "tomato",
        status: "out",
        sort: "stock_asc",
        location_id: "loc-uuid-123",
      },
    );
  });

  it("sends q, sort, page and page_size to /locations, never status", () => {
    const query = inventoryLocationsQuery(state);
    assert.deepEqual(query, {
      page: 2,
      page_size: 10,
      q: "tomato",
      sort: "items_desc",
    });
    assert.equal("status" in query, false);
  });

  it("omits an empty location search", () => {
    assert.deepEqual(inventoryLocationsQuery({ ...state, q: "   " }), {
      page: 2,
      page_size: 10,
      sort: "items_desc",
    });
  });

  it("resets the page when search, status or either sort changes", () => {
    assert.equal(withInventorySearch(state, "olive").page, 1);
    assert.equal(withInventoryStatus(state, "low").page, 1);
    assert.equal(withInventoryItemSort(state, "name_desc").page, 1);
    assert.equal(withInventoryLocationSort(state, "name_asc").page, 1);
    assert.equal(withInventoryLocationFilter(state, "loc-1").page, 1);
  });

  it("sets, trims, and clears location filter while resetting page to 1", () => {
    const withLoc = withInventoryLocationFilter(state, "  storage-room  ");
    assert.equal(withLoc.location, "storage-room");
    assert.equal(withLoc.page, 1);
    assert.equal(withLoc.q, state.q);

    const clearedUndefined = withInventoryLocationFilter(withLoc, undefined);
    assert.equal(clearedUndefined.location, undefined);
    assert.equal(clearedUndefined.page, 1);

    const clearedBlank = withInventoryLocationFilter(withLoc, "   ");
    assert.equal(clearedBlank.location, undefined);
    assert.equal(clearedBlank.page, 1);
  });

  it("keeps the other controls when one control changes", () => {
    const searched = withInventorySearch(state, "  olive ");
    assert.equal(searched.q, "olive");
    assert.equal(searched.itemSort, state.itemSort);
    assert.equal(searched.locationSort, state.locationSort);
    assert.equal(searched.status, state.status);

    const status = withInventoryStatus(state, "low");
    assert.equal(status.status, "low");
    assert.equal(status.q, state.q);
    assert.equal(status.itemSort, state.itemSort);

    const itemSort = withInventoryItemSort(state, "name_asc");
    assert.equal(itemSort.itemSort, "name_asc");
    assert.equal(itemSort.locationSort, state.locationSort);

    const locationSort = withInventoryLocationSort(state, "items_asc");
    assert.equal(locationSort.locationSort, "items_asc");
    assert.equal(locationSort.itemSort, state.itemSort);
  });
});

describe("inventory status counts", () => {
  it("reads chip totals from status_counts, not the loaded rows", () => {
    // A status-filtered page can hold three rows while the server still counts
    // the whole search result for every chip.
    const page = {
      items: [{ id: "i1" }, { id: "i2" }, { id: "i3" }],
      status_counts: { all: 23, low: 4, out: 2 },
    };
    const counts = inventoryStatusCounts(page);
    assert.deepEqual(counts, { all: 23, low: 4, out: 2 });
    assert.notEqual(counts.all, page.items.length);
  });

  it("uses zero counts before the first page arrives", () => {
    assert.deepEqual(
      inventoryStatusCounts(undefined),
      EMPTY_ITEM_STATUS_COUNTS,
    );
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
