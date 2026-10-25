import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { calculateAdaptiveList } from "./useAdaptiveList";

describe("calculateAdaptiveList", () => {
  const dummyItems = Array.from({ length: 20 }, (_, i) => ({
    id: `item-${i + 1}`,
    name: `Item ${i + 1}`,
  }));

  it("omits search when total count is at or below threshold", () => {
    const smallList = dummyItems.slice(0, 5);
    const result = calculateAdaptiveList(
      smallList,
      {
        filter: (item, q) => item.name.toLowerCase().includes(q.toLowerCase()),
        threshold: 6,
      },
      { query: "", chunkMultiplier: 1, page: 1 },
    );
    assert.equal(result.shouldShowSearch, false);
    assert.equal(result.totalCount, 5);
  });

  it("shows search when total count exceeds threshold", () => {
    const result = calculateAdaptiveList(
      dummyItems,
      {
        filter: (item, q) => item.name.toLowerCase().includes(q.toLowerCase()),
        threshold: 6,
      },
      { query: "", chunkMultiplier: 1, page: 1 },
    );
    assert.equal(result.shouldShowSearch, true);
    assert.equal(result.totalCount, 20);
  });

  it("slices initial progressive chunk and loads more correctly", () => {
    const r1 = calculateAdaptiveList(
      dummyItems,
      {
        filter: (item, q) => item.name.toLowerCase().includes(q.toLowerCase()),
        chunkSize: 8,
      },
      { query: "", chunkMultiplier: 1, page: 1 },
    );
    assert.equal(r1.visibleItems.length, 8);
    assert.equal(r1.hasMore, true);
    assert.equal(r1.remainingCount, 12);

    const r2 = calculateAdaptiveList(
      dummyItems,
      {
        filter: (item, q) => item.name.toLowerCase().includes(q.toLowerCase()),
        chunkSize: 8,
      },
      { query: "", chunkMultiplier: 2, page: 1 },
    );
    assert.equal(r2.visibleItems.length, 16);
    assert.equal(r2.hasMore, true);
    assert.equal(r2.remainingCount, 4);

    const r3 = calculateAdaptiveList(
      dummyItems,
      {
        filter: (item, q) => item.name.toLowerCase().includes(q.toLowerCase()),
        chunkSize: 8,
      },
      { query: "", chunkMultiplier: 3, page: 1 },
    );
    assert.equal(r3.visibleItems.length, 20);
    assert.equal(r3.hasMore, false);
    assert.equal(r3.remainingCount, 0);
  });

  it("paginates discretely and handles page navigation", () => {
    const p1 = calculateAdaptiveList(
      dummyItems,
      {
        filter: (item, q) => item.name.toLowerCase().includes(q.toLowerCase()),
        pageSize: 6,
      },
      { query: "", chunkMultiplier: 1, page: 1 },
    );
    assert.equal(p1.totalPages, 4);
    assert.equal(p1.page, 1);
    assert.equal(p1.paginatedItems.length, 6);
    assert.equal(p1.paginatedItems[0]?.id, "item-1");

    const p2 = calculateAdaptiveList(
      dummyItems,
      {
        filter: (item, q) => item.name.toLowerCase().includes(q.toLowerCase()),
        pageSize: 6,
      },
      { query: "", chunkMultiplier: 1, page: 2 },
    );
    assert.equal(p2.page, 2);
    assert.equal(p2.paginatedItems[0]?.id, "item-7");
  });

  it("filters items by query case-insensitively", () => {
    const res = calculateAdaptiveList(
      dummyItems,
      {
        filter: (item, q) => item.name.toLowerCase().includes(q.toLowerCase()),
        pageSize: 10,
      },
      { query: "Item 1", chunkMultiplier: 1, page: 1 },
    );
    // Matches item-1, item-10, item-11, ... item-19 (total 11 items)
    assert.equal(res.totalMatching, 11);
    assert.equal(res.paginatedItems.length, 10);
    assert.equal(res.totalPages, 2);
  });

  it("handles empty items array gracefully", () => {
    const res = calculateAdaptiveList(
      [],
      {
        filter: (item: { name: string }, q) => item.name.includes(q),
      },
      { query: "", chunkMultiplier: 1, page: 1 },
    );
    assert.equal(res.totalCount, 0);
    assert.equal(res.totalMatching, 0);
    assert.equal(res.totalPages, 1);
    assert.equal(res.page, 1);
    assert.equal(res.visibleItems.length, 0);
    assert.equal(res.paginatedItems.length, 0);
    assert.equal(res.hasMore, false);
    assert.equal(res.remainingCount, 0);
    assert.equal(res.shouldShowSearch, false);
  });

  it("clamps page number within bounds", () => {
    const resOver = calculateAdaptiveList(
      dummyItems,
      {
        filter: (item, q) => item.name.includes(q),
        pageSize: 5,
      },
      { query: "", chunkMultiplier: 1, page: 999 },
    );
    assert.equal(resOver.page, 4);
    assert.equal(resOver.paginatedItems.length, 5);

    const resUnder = calculateAdaptiveList(
      dummyItems,
      {
        filter: (item, q) => item.name.includes(q),
        pageSize: 5,
      },
      { query: "", chunkMultiplier: 1, page: -5 },
    );
    assert.equal(resUnder.page, 1);
    assert.equal(resUnder.paginatedItems.length, 5);
  });

  it("trims search query and ignores whitespace-only query", () => {
    const res = calculateAdaptiveList(
      dummyItems,
      {
        filter: (item, q) => item.name.includes(q),
      },
      { query: "   ", chunkMultiplier: 1, page: 1 },
    );
    assert.equal(res.totalMatching, 20);
    assert.equal(res.visibleItems.length, 12); // default chunkSize is 12
  });
});
