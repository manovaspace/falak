import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  defaultInboxState,
  type InboxListQuery,
  toListQuery,
} from "./inbox-query";
import { PAGE_SIZE, pageQueries, uniqueById } from "./paging";

describe("pageQueries", () => {
  it("keeps the first page's query unchanged when Show more adds pages", () => {
    const [first] = pageQueries(defaultInboxState, 2);
    assert.deepEqual(
      first,
      toListQuery(defaultInboxState, { pageSize: PAGE_SIZE }),
    );
  });

  it("builds one query per loaded page with the same filters and page size", () => {
    const state = { ...defaultInboxState, kind: "quantity_short" as const };
    const queries = pageQueries(state, 3);
    assert.equal(queries.length, 3);
    assert.deepEqual(
      queries.map((query) => query.page),
      [undefined, 2, 3],
    );
    for (const query of queries) {
      const { page: _page, ...rest } = query;
      assert.equal(rest.page_size, PAGE_SIZE);
      assert.equal(rest.status, "open");
      assert.equal(rest.sort, "oldest");
      assert.equal(rest.kind, "quantity_short");
    }
  });

  it("covers every earlier page's rows with the query of each page", () => {
    const queries: InboxListQuery[] = pageQueries(defaultInboxState, 4);
    const covered = queries.map((query) => query.page ?? 1);
    assert.deepEqual(covered, [1, 2, 3, 4]);
  });
});

describe("uniqueById", () => {
  it("keeps the first occurrence of each id, in order", () => {
    const rows = [
      { id: "a", n: 1 },
      { id: "b", n: 2 },
      { id: "a", n: 3 },
    ];
    assert.deepEqual(uniqueById(rows), [
      { id: "a", n: 1 },
      { id: "b", n: 2 },
    ]);
  });
});
