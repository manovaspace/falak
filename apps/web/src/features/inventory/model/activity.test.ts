import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { StockMovement } from "@falak/core/api/generated";
import type { DateRange } from "../../../lib/date-filter";
import { type ActivityFilter, defaultActivityFilter } from "../../../lib/store";
import { activityQueryKey } from "../api/keys";
import {
  ACTIVITY_PAGE_SIZE,
  type ActivityMovementPage,
  type ActivityQueryInput,
  activityListQuery,
  activityOperatorNames,
  activityQueryParams,
  activityRowKey,
  activityRows,
  activityTotals,
  activityTransactions,
  nextActivityPage,
} from "./activity";

const today = "2026-10-28";

function movement(
  patch: Partial<StockMovement> & Pick<StockMovement, "id">,
): StockMovement {
  return {
    item_id: "item-1",
    location_id: "loc-1",
    movement_type: "CONSUME",
    quantity: -1,
    batch_id: null,
    operator_id: "user-1",
    operator_name: "Operator",
    created_at: "2026-10-28T10:00:00.000Z",
    ...patch,
    id: patch.id,
  };
}

function page(
  rows: StockMovement[],
  total = rows.length,
  opTotal = total,
  pageNumber = 1,
): ActivityMovementPage {
  return {
    page: pageNumber,
    page_size: ACTIVITY_PAGE_SIZE,
    total,
    op_total: opTotal,
    items: rows,
  };
}

function input(
  patch: Partial<ActivityFilter> = {},
  dateRange: DateRange = { from: "", all: true },
  query?: string,
): ActivityQueryInput {
  return {
    filter: { ...defaultActivityFilter, ...patch },
    dateRange,
    sort: "newest",
    today,
    query,
  };
}

function params(
  patch: Partial<ActivityFilter> = {},
  dateRange: DateRange = { from: "", all: true },
  query?: string,
) {
  return activityQueryParams(input(patch, dateRange, query));
}

describe("activityQueryParams", () => {
  it("sends the trimmed search text as q", () => {
    assert.deepEqual(params({}, { from: "", all: true }, "  کوکاکولا "), {
      sort: "newest",
      q: "کوکاکولا",
    });
  });

  it("omits q when the search is blank", () => {
    assert.deepEqual(params({}, { from: "", all: true }, "   "), {
      sort: "newest",
    });
  });

  it("maps each action type to the ledger movement type", () => {
    assert.deepEqual(params({ types: ["receive", "waste"] }), {
      sort: "newest",
      movement_type: "intake,waste",
    });
  });

  it("maps item ids to one item_ids parameter", () => {
    assert.deepEqual(params({ itemIds: ["item-a", "item-b"] }), {
      sort: "newest",
      item_ids: "item-a,item-b",
    });
  });

  it("maps the category filter to category_id", () => {
    assert.deepEqual(params({ categoryId: "cat-1" }), {
      sort: "newest",
      category_id: "cat-1",
    });
  });

  it("maps the location filter to location_id", () => {
    assert.deepEqual(params({ locationId: "loc-3" }), {
      sort: "newest",
      location_id: "loc-3",
    });
  });

  it("maps the reason filter to reason_code", () => {
    assert.deepEqual(params({ reasonId: "spoiled" }), {
      sort: "newest",
      reason_code: "spoiled",
    });
  });

  it("maps the operator filter to operator_id", () => {
    assert.deepEqual(params({ userId: "user-9" }), {
      sort: "newest",
      operator_id: "user-9",
    });
  });

  it("maps a custom date range to from and to", () => {
    assert.deepEqual(params({}, { from: "2026-10-20", to: "2026-10-22" }), {
      sort: "newest",
      from: "2026-10-20",
      to: "2026-10-22",
    });
  });

  it("omits both date bounds for all time", () => {
    assert.deepEqual(params({}, { from: "", all: true }), {
      sort: "newest",
    });
  });

  it("drops 'all' sentinel values instead of sending them", () => {
    assert.deepEqual(
      params({
        categoryId: "all",
        locationId: "all",
        reasonId: "all",
        userId: "all",
      }),
      { sort: "newest" },
    );
  });
});

describe("shared activity list query", () => {
  it("starts at page one and keeps one key per filter", () => {
    const query = activityListQuery(
      input({ types: ["waste"], itemIds: ["item-1"] }, undefined, " milk "),
    );
    assert.equal(query.page, 1);
    assert.equal(query.q, "milk");
    assert.deepEqual(query.filters.type, ["waste"]);
    assert.deepEqual(query.filters.items, ["item-1"]);
  });

  it("changes the query key when a filter changes, dropping accumulated pages", () => {
    const first = activityQueryKey(params());
    const filtered = activityQueryKey(params({ types: ["waste"] }));
    assert.notDeepEqual(first, filtered);
  });
});

describe("activity page totals", () => {
  it("reads the operation count from op_total and keeps rows in total", () => {
    const rows = Array.from({ length: 50 }, (_, index) =>
      movement({ id: `row-${index}` }),
    );
    const totals = activityTotals([page(rows, 932, 15)]);
    assert.equal(totals.operationTotal, 15);
    assert.equal(totals.total, 932);
    assert.equal(totals.loadedRows, 50);
  });

  it("returns zeros before the first page arrives", () => {
    assert.deepEqual(activityTotals(undefined), {
      total: 0,
      operationTotal: 0,
      loadedRows: 0,
    });
  });

  it("falls back to the row total when the API predates op_total", () => {
    const rows = [movement({ id: "row-1" })];
    const legacy = {
      page: 1,
      page_size: 50,
      total: 932,
      items: rows,
    } as ActivityMovementPage;
    const totals = activityTotals([legacy]);
    assert.equal(totals.operationTotal, 932);
    assert.equal(totals.total, 932);
  });
});

describe("activity rows across pages", () => {
  it("appends pages without repeating a row that shifted forward", () => {
    const first = movement({ id: "row-a" });
    const shared = movement({ id: "row-b" });
    const next = movement({ id: "row-c" });
    const pages = [
      page([first, shared], 3, 2, 1),
      page([shared, next], 3, 2, 2),
    ];

    assert.deepEqual(
      activityRows(pages).map((row) => row.id),
      ["row-a", "row-b", "row-c"],
    );
    assert.equal(activityTotals(pages).loadedRows, 3);
  });

  it("merges a batch split across pages into one operation", () => {
    const out = movement({
      id: "row-out",
      batch_id: "batch-1",
      movement_type: "TRANSFER_OUT",
      quantity: -2,
      location_id: "loc-1",
    });
    const into = movement({
      id: "row-in",
      batch_id: "batch-1",
      movement_type: "TRANSFER_IN",
      quantity: 2,
      location_id: "loc-2",
      created_at: "2026-10-28T10:00:00.000Z",
    });
    const pages = [page([out], 2, 1, 1), page([into], 2, 1, 2)];

    const transactions = activityTransactions(pages, "newest");
    assert.equal(transactions.length, 1);
    assert.equal(transactions[0]?.lines.length, 1);
    assert.equal(transactions[0]?.lines[0]?.to, "loc-2");
  });

  it("reverses grouped operations for oldest-first", () => {
    const older = movement({
      id: "row-older",
      created_at: "2026-10-27T10:00:00.000Z",
    });
    const newer = movement({
      id: "row-newer",
      created_at: "2026-10-28T10:00:00.000Z",
    });
    const pages = [page([newer, older], 2, 2, 1)];

    assert.deepEqual(
      activityTransactions(pages, "oldest").map((tx) => tx.id),
      ["row-older", "row-newer"],
    );
  });

  it("falls back to batch identity when a legacy row has no id", () => {
    assert.equal(
      activityRowKey({
        id: "",
        batch_id: "batch-1",
        movement_type: "WASTE",
        item_id: "item-1",
        created_at: "2026-10-28T10:00:00.000Z",
      }),
      "batch-1:WASTE:item-1:2026-10-28T10:00:00.000Z",
    );
  });
});

describe("nextActivityPage", () => {
  it("pages on rows even when the operation count is much smaller", () => {
    const rows = Array.from({ length: 50 }, (_, index) =>
      movement({ id: `row-${index}` }),
    );
    const first = page(rows, 932, 15);
    assert.equal(nextActivityPage(first, [first]), 2);
  });

  it("stops once every row is loaded", () => {
    const last = page(
      [movement({ id: "row-1" }), movement({ id: "row-2" })],
      2,
      1,
    );
    assert.equal(nextActivityPage(last, [last]), undefined);
  });

  it("counts unique rows when the same row repeats on the next page", () => {
    const shifted = movement({ id: "row-1" });
    const next = movement({ id: "row-2" });
    const first = page([shifted], 2, 1, 1);
    const second = page([shifted, next], 2, 1, 2);
    // Two unique rows are loaded, so the repeated copy must not ask for page three.
    assert.equal(nextActivityPage(second, [first, second]), undefined);
  });

  it("stops after 10 loaded pages", () => {
    const pages = Array.from({ length: 10 }, (_, pageIndex) =>
      page([movement({ id: `row-${pageIndex}` })], 1000, 1, pageIndex + 1),
    );
    const ninth = pages[8];
    const tenth = pages[9];
    assert.ok(ninth && tenth);
    assert.equal(nextActivityPage(ninth, pages.slice(0, 9)), 10);
    assert.equal(nextActivityPage(tenth, pages), undefined);
  });
});

describe("activityOperatorNames", () => {
  it("maps each operator id to the name its ledger rows carry", () => {
    const names = activityOperatorNames([
      page([
        movement({ id: "a", operator_id: "u1", operator_name: "Sara" }),
        movement({ id: "b", operator_id: "u2", operator_name: "Reza" }),
      ]),
    ]);
    assert.equal(names.get("u1"), "Sara");
    assert.equal(names.get("u2"), "Reza");
    assert.equal(names.get("u3"), undefined);
  });

  it("keeps the first non-empty name and ignores blank names", () => {
    const names = activityOperatorNames([
      page([
        movement({ id: "a", operator_id: "u1", operator_name: "" }),
        movement({ id: "b", operator_id: "u1", operator_name: "Sara" }),
        movement({ id: "c", operator_id: "u1", operator_name: "Other" }),
      ]),
    ]);
    assert.equal(names.get("u1"), "Sara");
  });

  it("is empty before any page is loaded", () => {
    assert.equal(activityOperatorNames(undefined).size, 0);
  });
});
