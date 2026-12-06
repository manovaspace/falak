import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { InventoryBalance } from "@falak/core/api/generated";
import { OpsApiError } from "../../../shared/api";
import { lookupKeys } from "../api/keys";
import { fetchAll } from "../api/lookups.fetchers";
import {
  alertCounts,
  balanceQuantity,
  balanceStatus,
  chunkIds,
  lookupOutcome,
  operatorsQuery,
  queryStatus,
  uniqueIds,
} from "./lookups";

/** Serves `total` rows in pages of `pageSize`, like the list endpoints do. */
function serve(total: number, pageSize: number) {
  const calls: number[] = [];
  const fetchPage = async (page: number) => {
    calls.push(page);
    const start = (page - 1) * pageSize;
    const items = Array.from(
      { length: Math.max(0, Math.min(pageSize, total - start)) },
      (_, i) => start + i,
    );
    return { items, total };
  };
  return { fetchPage, calls };
}

const balance = (
  itemId: string,
  locationId: string,
  stock: number,
): InventoryBalance =>
  ({
    item_id: itemId,
    location_id: locationId,
    current_stock: stock,
  }) as InventoryBalance;

describe("uniqueIds", () => {
  it("drops empty values and repeats, keeping first-seen order", () => {
    assert.deepEqual(uniqueIds(["b", "", null, "a", "b", undefined, "c"]), [
      "b",
      "a",
      "c",
    ]);
  });

  it("returns nothing for an empty input", () => {
    assert.deepEqual(uniqueIds([]), []);
  });
});

describe("chunkIds", () => {
  it("splits into consecutive chunks with a shorter last chunk", () => {
    assert.deepEqual(chunkIds(["a", "b", "c", "d", "e"], 2), [
      ["a", "b"],
      ["c", "d"],
      ["e"],
    ]);
  });

  it("returns no chunks for no ids", () => {
    assert.deepEqual(chunkIds([], 100), []);
  });

  it("keeps exactly-full chunks whole", () => {
    assert.deepEqual(chunkIds(["a", "b"], 2), [["a", "b"]]);
  });

  it("rejects a size below one", () => {
    assert.throws(() => chunkIds(["a"], 0), RangeError);
    assert.throws(() => chunkIds(["a"], 1.5), RangeError);
  });
});

describe("fetchAll", () => {
  it("loads a total smaller than one page as complete", async () => {
    const { fetchPage, calls } = serve(1, 100);
    const result = await fetchAll(fetchPage);
    assert.deepEqual(result, { items: [0], complete: true });
    assert.deepEqual(calls, [1]);
  });

  it("walks every page until the total is reached", async () => {
    const { fetchPage, calls } = serve(250, 100);
    const result = await fetchAll(fetchPage);
    assert.equal(result.items.length, 250);
    assert.equal(result.complete, true);
    assert.deepEqual(calls, [1, 2, 3]);
  });

  it("is complete at exactly the row cap", async () => {
    const { fetchPage } = serve(2000, 100);
    const result = await fetchAll(fetchPage);
    assert.equal(result.items.length, 2000);
    assert.equal(result.complete, true);
  });

  it("stops past the row cap and reports incomplete", async () => {
    const { fetchPage, calls } = serve(2500, 100);
    const result = await fetchAll(fetchPage);
    assert.equal(result.items.length, 2000);
    assert.equal(result.complete, false);
    assert.equal(calls.length, 20);
  });

  it("reports incomplete when a page is empty before the total", async () => {
    const fetchPage = async () => ({ items: [], total: 5 });
    const result = await fetchAll(fetchPage);
    assert.deepEqual(result, { items: [], complete: false });
  });

  it("reports complete for an empty collection", async () => {
    const { fetchPage, calls } = serve(0, 100);
    const result = await fetchAll(fetchPage);
    assert.deepEqual(result, { items: [], complete: true });
    assert.deepEqual(calls, [1]);
  });
});

describe("status helpers", () => {
  const missing = new OpsApiError(
    "not found",
    404,
    undefined,
    "item_not_found",
  );
  const other404 = new OpsApiError(
    "not found",
    404,
    undefined,
    "location_not_found",
  );
  const serverError = new OpsApiError("boom", 500, undefined, "API_ERROR");

  it("reports a pending read as loading and a loaded one as ready", () => {
    assert.equal(
      queryStatus({ isError: false, error: null, data: undefined }),
      "loading",
    );
    assert.equal(
      queryStatus({ isError: false, error: null, data: {} }),
      "ready",
    );
  });

  it("reports a failed read as error", () => {
    assert.equal(
      queryStatus({ isError: true, error: serverError, data: undefined }),
      "error",
    );
  });

  it("reports a 404 with the matching envelope code as missing", () => {
    assert.equal(
      lookupOutcome(
        { isError: true, error: missing, data: undefined },
        "item_not_found",
      ),
      "missing",
    );
  });

  it("reports a 404 with another code, or no code given, as error", () => {
    assert.equal(
      lookupOutcome(
        { isError: true, error: other404, data: undefined },
        "item_not_found",
      ),
      "error",
    );
    assert.equal(
      lookupOutcome({ isError: true, error: missing, data: undefined }),
      "error",
    );
  });

  it("reports a non-API failure as error, not missing", () => {
    assert.equal(
      lookupOutcome(
        { isError: true, error: new Error("network"), data: undefined },
        "item_not_found",
      ),
      "error",
    );
  });

  it("reports a balance failure, including 403, as unavailable", () => {
    const forbidden = new OpsApiError(
      "no",
      403,
      undefined,
      "permission_required",
    );
    assert.equal(
      balanceStatus({ isError: true, error: forbidden, data: undefined }),
      "unavailable",
    );
    assert.equal(
      balanceStatus({ isError: false, error: null, data: undefined }),
      "loading",
    );
    assert.equal(
      balanceStatus({ isError: false, error: null, data: 3 }),
      "ready",
    );
  });
});

describe("balanceQuantity", () => {
  it("returns the stock of the matching pair", () => {
    const rows = [balance("i1", "l1", 4), balance("i1", "l2", 9)];
    assert.equal(balanceQuantity(rows, "i1", "l2"), 9);
  });

  it("treats a missing row as zero stock", () => {
    assert.equal(balanceQuantity([], "i1", "l1"), 0);
    assert.equal(balanceQuantity([balance("i2", "l1", 7)], "i1", "l1"), 0);
  });
});

describe("alertCounts", () => {
  it("sums low and out into the total", () => {
    assert.deepEqual(alertCounts({ low: 2, out: 3 }), {
      low: 2,
      out: 3,
      total: 5,
    });
  });

  it("reads zero when no counts are loaded", () => {
    assert.deepEqual(alertCounts(undefined), { low: 0, out: 0, total: 0 });
  });
});

describe("operatorsQuery", () => {
  it("trims the search and omits a blank one", () => {
    assert.deepEqual(operatorsQuery({ q: "  sara ", page: 2, pageSize: 20 }), {
      page: 2,
      page_size: 20,
      q: "sara",
    });
    assert.deepEqual(operatorsQuery({ q: "   ", page: 1, pageSize: 20 }), {
      page: 1,
      page_size: 20,
    });
  });
});

describe("lookupKeys", () => {
  it("starts every key with inventory so inventory writes refresh it", () => {
    const keys: (readonly unknown[])[] = [
      lookupKeys.item("i1"),
      lookupKeys.location("l1"),
      lookupKeys.category("c1"),
      lookupKeys.categories,
      lookupKeys.alerts,
      lookupKeys.balanceAt("i1", "l1"),
      lookupKeys.operatorsPage({ page: 1, page_size: 20 }),
      lookupKeys.itemNames(["i1"]),
      lookupKeys.locationNames(["l1"]),
    ];
    for (const key of keys) assert.equal(key[0], "inventory");
  });

  it("keeps by-id keys distinct per id and kind", () => {
    assert.notDeepEqual(lookupKeys.item("x"), lookupKeys.location("x"));
    assert.notDeepEqual(lookupKeys.item("x"), lookupKeys.item("y"));
  });
});
