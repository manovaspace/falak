import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { collectPages } from "./inventory";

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

describe("collectPages", () => {
  it("returns fewer rows than one page as not truncated", async () => {
    const { fetchPage, calls } = serve(1, 2);
    const result = await collectPages(fetchPage, 5);
    assert.deepEqual(result, { items: [0], truncated: false });
    assert.deepEqual(calls, [1]);
  });

  it("returns exactly the cap with nothing more as not truncated", async () => {
    const { fetchPage, calls } = serve(6, 2);
    const result = await collectPages(fetchPage, 3);
    assert.equal(result.items.length, 6);
    assert.equal(result.truncated, false);
    assert.deepEqual(calls, [1, 2, 3]);
  });

  it("stops at the cap when more rows exist and reports truncation", async () => {
    const { fetchPage, calls } = serve(9, 2);
    const result = await collectPages(fetchPage, 3);
    assert.equal(result.items.length, 3 * 2);
    assert.equal(result.truncated, true);
    assert.deepEqual(calls, [1, 2, 3]);
  });

  it("returns empty and not truncated for an empty first page", async () => {
    const { fetchPage, calls } = serve(0, 2);
    const result = await collectPages(fetchPage, 5);
    assert.deepEqual(result, { items: [], truncated: false });
    assert.deepEqual(calls, [1]);
  });
});
