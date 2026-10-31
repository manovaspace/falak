import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { defaultActivityFilter } from "../store";
import {
  type ActivityMovementPage,
  activityQueryParams,
  activityTotals,
  nextActivityPage,
} from "./activity";

const input = {
  filter: defaultActivityFilter,
  dateRange: { from: "" },
  sort: "newest" as const,
  today: "2026-10-28",
};

function page(
  total: number,
  opTotal: number,
  rows: number,
): ActivityMovementPage {
  return {
    page: 1,
    page_size: 50,
    total,
    op_total: opTotal,
    items: Array.from(
      { length: rows },
      () => ({}),
    ) as ActivityMovementPage["items"],
  };
}

describe("activityQueryParams", () => {
  it("sends the trimmed search text as q", () => {
    const params = activityQueryParams({ ...input, query: "  کوکاکولا " });
    assert.equal(params.q, "کوکاکولا");
  });

  it("omits q when the search is blank", () => {
    assert.equal("q" in activityQueryParams({ ...input, query: "   " }), false);
    assert.equal("q" in activityQueryParams(input), false);
  });
});

describe("activity page totals", () => {
  it("reads the operation count from op_total and keeps rows in total", () => {
    const totals = activityTotals([page(932, 15, 50)]);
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
    const legacy = {
      page: 1,
      page_size: 50,
      total: 932,
      items: [] as ActivityMovementPage["items"],
    } as ActivityMovementPage;
    const totals = activityTotals([legacy]);
    assert.equal(totals.operationTotal, 932);
    assert.equal(totals.total, 932);
  });
});

describe("nextActivityPage", () => {
  it("pages on rows even when the operation count is much smaller", () => {
    const first = page(932, 15, 50);
    assert.equal(nextActivityPage(first, [first]), 2);
  });

  it("stops once every row is loaded", () => {
    const last = page(2, 1, 2);
    assert.equal(nextActivityPage(last, [last]), undefined);
  });
});
