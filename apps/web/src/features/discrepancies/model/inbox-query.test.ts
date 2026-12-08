import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  buildInboxSearchParams,
  businessToday,
  defaultInboxState,
  INBOX_SEARCH_MAX_LENGTH,
  type InboxState,
  isIsoDate,
  isOverdue,
  parseInboxState,
  toListQuery,
} from "./inbox-query";

const SITE_ID = "5b1d6a52-2f3e-4c1b-9d0a-7e8f9a0b1c2d";
const RECORD_ID = "0f9e8d7c-6b5a-4938-8271-605f4e3d2c1b";

function params(input: Record<string, string>): URLSearchParams {
  return new URLSearchParams(input);
}

describe("default inbox query", () => {
  it("is open items, oldest first, with no other filter", () => {
    assert.deepEqual(toListQuery(defaultInboxState), {
      status: "open",
      sort: "oldest",
    });
  });

  it("reads no params as the default state", () => {
    assert.deepEqual(parseInboxState(params({})), defaultInboxState);
  });

  it("writes the default state as no params at all", () => {
    assert.equal(buildInboxSearchParams(defaultInboxState).toString(), "");
  });
});

describe("URL round trip", () => {
  it("round-trips a fully filtered state", () => {
    const state: InboxState = {
      status: "all",
      sort: "difference_desc",
      kind: "cash_over_short",
      siteId: SITE_ID,
      module: "finance",
      assignee: "user-subject-1",
      due: "2026-12-10",
      q: "صندوق",
      open: RECORD_ID,
    };
    const text = buildInboxSearchParams(state).toString();
    assert.deepEqual(parseInboxState(new URLSearchParams(text)), state);
  });

  it("omits defaults when building, keeps non-default values", () => {
    const state: InboxState = {
      ...defaultInboxState,
      status: "resolved",
      due: "overdue",
    };
    assert.equal(
      buildInboxSearchParams(state).toString(),
      "status=resolved&due=overdue",
    );
  });

  it("keeps sort when it is not the default", () => {
    const state: InboxState = { ...defaultInboxState, sort: "newest" };
    assert.equal(buildInboxSearchParams(state).toString(), "sort=newest");
  });

  it("omits due=all, the default preset", () => {
    const state: InboxState = { ...defaultInboxState, due: "all" };
    assert.equal(buildInboxSearchParams(state).has("due"), false);
  });
});

describe("parseInboxState drops unknown values", () => {
  it("falls back to defaults for unknown status and sort", () => {
    const state = parseInboxState(
      params({ status: "pending", sort: "random" }),
    );
    assert.equal(state.status, "open");
    assert.equal(state.sort, "oldest");
  });

  it("drops an unknown kind", () => {
    assert.equal(parseInboxState(params({ kind: "made_up" })).kind, null);
  });

  it("accepts each of the nine kinds", () => {
    for (const kind of [
      "quantity_short",
      "quantity_over",
      "price_variance",
      "unbilled_receive",
      "cash_over_short",
      "settlement_mismatch",
      "reconciliation_difference",
      "cheque_bounced",
      "asset_count_difference",
    ]) {
      assert.equal(parseInboxState(params({ kind })).kind, kind);
    }
  });

  it("drops a site that is not a uuid", () => {
    assert.equal(parseInboxState(params({ site: "north" })).siteId, null);
  });

  it("drops a module with characters outside a slug", () => {
    assert.equal(parseInboxState(params({ module: "Sales!" })).module, null);
    assert.equal(parseInboxState(params({ module: "sales" })).module, "sales");
  });

  it("drops an open id that is not a uuid", () => {
    assert.equal(parseInboxState(params({ open: "12" })).open, null);
  });

  it("falls back to all for a due value that is neither a preset nor a date", () => {
    assert.equal(parseInboxState(params({ due: "next-week" })).due, "all");
    assert.equal(parseInboxState(params({ due: "2026-02-30" })).due, "all");
  });

  it("accepts a due date and each preset", () => {
    assert.equal(
      parseInboxState(params({ due: "2026-12-10" })).due,
      "2026-12-10",
    );
    assert.equal(
      parseInboxState(params({ due: "due_today" })).due,
      "due_today",
    );
  });

  it("trims search text and cuts it to the maximum length", () => {
    const long = "x".repeat(INBOX_SEARCH_MAX_LENGTH + 50);
    assert.equal(
      parseInboxState(params({ q: `  ${long}  ` })).q.length,
      INBOX_SEARCH_MAX_LENGTH,
    );
    assert.equal(parseInboxState(params({ q: "   " })).q, "");
  });
});

describe("toListQuery", () => {
  it("sends each set filter under its API name", () => {
    assert.deepEqual(
      toListQuery(
        {
          ...defaultInboxState,
          kind: "quantity_short",
          siteId: SITE_ID,
          module: "inventory",
          assignee: "user-1",
          due: "overdue",
          q: "milk",
        },
        { page: 2, pageSize: 20 },
      ),
      {
        status: "open",
        sort: "oldest",
        kind: "quantity_short",
        site_id: SITE_ID,
        module: "inventory",
        assignee: "user-1",
        due: "overdue",
        q: "milk",
        page: 2,
        page_size: 20,
      },
    );
  });

  it("omits page 1 and an absent page size", () => {
    assert.deepEqual(toListQuery(defaultInboxState, { page: 1 }), {
      status: "open",
      sort: "oldest",
    });
  });

  it("omits due=all", () => {
    assert.equal(
      "due" in toListQuery({ ...defaultInboxState, due: "all" }),
      false,
    );
  });
});

describe("isIsoDate", () => {
  it("accepts real calendar dates only", () => {
    assert.equal(isIsoDate("2026-12-08"), true);
    assert.equal(isIsoDate("2024-02-29"), true);
    assert.equal(isIsoDate("2025-02-29"), false);
    assert.equal(isIsoDate("2026-13-01"), false);
    assert.equal(isIsoDate("2026/12/08"), false);
  });
});

describe("overdue", () => {
  it("is overdue only when due is before today", () => {
    assert.equal(isOverdue("2026-12-07", "2026-12-08"), true);
  });

  it("is not overdue when due equals today", () => {
    assert.equal(isOverdue("2026-12-08", "2026-12-08"), false);
  });

  it("is not overdue when due is later or absent", () => {
    assert.equal(isOverdue("2026-12-09", "2026-12-08"), false);
    assert.equal(isOverdue(null, "2026-12-08"), false);
    assert.equal(isOverdue(undefined, "2026-12-08"), false);
    assert.equal(isOverdue("", "2026-12-08"), false);
  });
});

describe("businessToday", () => {
  it("uses the Tehran calendar day, not UTC", () => {
    // 20:29 UTC is 23:59 in Tehran (UTC+03:30, no DST): still the 8th.
    assert.equal(businessToday(new Date("2026-12-08T20:29:59Z")), "2026-12-08");
    // 20:30 UTC is 00:00 in Tehran on the 9th.
    assert.equal(businessToday(new Date("2026-12-08T20:30:00Z")), "2026-12-09");
  });
});
