import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { DayClose } from "@falak/core/api/generated";
import type { DayCloseDraft } from "./day-close-draft";
import { draftFromDayClose } from "./day-close-draft";
import {
  liveDifferences,
  liveExpectedCash,
  liveExpectedTipBox,
  subtotalsBy,
} from "./day-close-live";

// A saved open day close as the server reads it (amounts in rials, 10 per toman).
function savedRecord(): DayClose {
  return {
    id: "dc-1",
    site_id: "site-1",
    business_date: "2026-12-07",
    status: "open",
    version: 3,
    total_minor: 1800000,
    tips_total_minor: 80000,
    lines: [
      {
        id: "l1",
        payment_method: "cash",
        amount_minor: 1000000,
        position: 0,
        channel_id: null,
        channel_name: null,
        order_count: 12,
      },
      {
        id: "l2",
        payment_method: "card_on_pos",
        amount_minor: 800000,
        position: 1,
        channel_id: null,
        channel_name: null,
        order_count: 9,
      },
    ],
    tips: [
      {
        id: "t1",
        payment_method: "cash",
        split_mode: "shared",
        amount_minor: 50000,
        position: 0,
        person_party_id: null,
        person_name: null,
      },
      {
        id: "t2",
        payment_method: "cash",
        split_mode: "person",
        amount_minor: 30000,
        position: 1,
        person_party_id: "p1",
        person_name: "Ali",
      },
    ],
    opening_cash_minor: 500000,
    cash_sales_minor: 1000000,
    cash_in_minor: 200000,
    cash_out_minor: 50000,
    expected_cash_minor: 1650000,
    counted_cash_minor: null,
    over_short_minor: null,
    tip_box_opening_minor: 100000,
    tip_box_expected_minor: 180000,
    tip_box_counted_minor: null,
    tip_box_over_short_minor: null,
    posted_entry_ids: [],
    valuations: [],
    allowed_actions: ["edit", "finalize"],
    created_by_subject: "u",
    created_at: "2026-12-07T10:00:00Z",
    updated_at: "2026-12-07T10:00:00Z",
  } as unknown as DayClose;
}

describe("live cash box figures", () => {
  it("matches the server expected cash when nothing was edited", () => {
    const record = savedRecord();
    assert.equal(liveExpectedCash(record, draftFromDayClose(record)), 1650000);
  });

  it("moves expected cash with an edited opening and cash sales", () => {
    const record = savedRecord();
    const draft: DayCloseDraft = {
      ...draftFromDayClose(record),
      openingCash: "60000",
      lines: [
        {
          key: "a",
          channelId: null,
          paymentMethod: "cash",
          amount: "150000",
          orderCount: "",
        },
      ],
    };
    // opening 500000 -> 600000 rials (+100000); cash sales 1000000 -> 1500000 (+500000).
    // Expected: 1650000 + 100000 + 500000 = 2250000.
    assert.equal(liveExpectedCash(record, draft), 2250000);
  });

  it("is unknown until the day is saved", () => {
    assert.equal(
      liveExpectedCash(null, draftFromDayClose(savedRecord())),
      null,
    );
  });

  it("gives a surplus when more cash is counted than expected", () => {
    const record = savedRecord();
    const draft = { ...draftFromDayClose(record), countedCash: "165500" };
    // counted 1655000 rials - expected 1650000 = +5000 rials (surplus)
    assert.equal(liveDifferences(record, draft).cash, 5000);
  });

  it("gives a shortage when less cash is counted than expected", () => {
    const record = savedRecord();
    const draft = { ...draftFromDayClose(record), countedCash: "150000" };
    assert.equal(liveDifferences(record, draft).cash, 1500000 - 1650000);
  });

  it("reports no cash difference until the cash is counted", () => {
    const record = savedRecord();
    assert.equal(liveDifferences(record, draftFromDayClose(record)).cash, null);
  });
});

describe("live tip box figures", () => {
  it("moves the tip box expected balance with the opening and cash tips", () => {
    const record = savedRecord();
    const draft = draftFromDayClose(record);
    assert.equal(liveExpectedTipBox(record, draft), 180000);
    const changed = {
      ...draft,
      tips: [
        {
          key: "x",
          paymentMethod: "cash",
          splitMode: "shared" as const,
          personPartyId: null,
          amount: "10000",
        },
      ],
      tipBoxOpening: "20000",
    };
    // opening 100000 -> 200000 (+100000); cash tips 80000 -> 100000 (+20000)
    assert.equal(liveExpectedTipBox(record, changed), 180000 + 100000 + 20000);
  });

  it("reports a tip-box difference once the tip box is counted", () => {
    const record = savedRecord();
    const draft = { ...draftFromDayClose(record), tipBoxCounted: "17000" };
    assert.equal(liveDifferences(record, draft).tipBox, 170000 - 180000);
  });
});

describe("subtotals", () => {
  it("sums sales lines per channel or method", () => {
    const totals = subtotalsBy([
      { key: "cash", amountMinor: 100 },
      { key: "card_on_pos", amountMinor: 50 },
      { key: "cash", amountMinor: 25 },
    ]);
    assert.equal(totals.get("cash"), 125);
    assert.equal(totals.get("card_on_pos"), 50);
  });
});
