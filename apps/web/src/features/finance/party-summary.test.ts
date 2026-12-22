import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { showsPartyEditPen } from "./party-detail-view";
import { partySummaryView } from "./party-summary";

describe("partySummaryView", () => {
  it("passes the Toman totals through and flags the transaction list", () => {
    assert.deepEqual(
      partySummaryView({
        transactionCount: 3,
        total: 1_500_000,
        paid: 500_000,
        remaining: 1_000_000,
        unpaidCount: 2,
      }),
      {
        transactionCount: 3,
        total: 1_500_000,
        remaining: 1_000_000,
        unpaidCount: 2,
        hasTransactions: true,
        showUnpaidNote: true,
      },
    );
  });

  it("hides the unpaid note and the transaction action when there is nothing to show", () => {
    const view = partySummaryView({
      transactionCount: 0,
      total: 0,
      paid: 0,
      remaining: 0,
      unpaidCount: 0,
    });
    assert.equal(view.hasTransactions, false);
    assert.equal(view.showUnpaidNote, false);
  });

  it("never reads a bad number as a negative amount", () => {
    const view = partySummaryView({
      transactionCount: -1,
      total: Number.NaN,
      paid: 0,
      remaining: -5,
      unpaidCount: 0,
    });
    assert.equal(view.transactionCount, 0);
    assert.equal(view.total, 0);
    assert.equal(view.remaining, 0);
  });
});

describe("showsPartyEditPen", () => {
  it("shows the pen on the detail view for writers, whatever the load state", () => {
    assert.equal(showsPartyEditPen({ kind: "detail" }, true), true);
  });

  it("hides the pen without finance.entries.write and inside the edit view", () => {
    assert.equal(showsPartyEditPen({ kind: "detail" }, false), false);
    assert.equal(showsPartyEditPen({ kind: "edit" }, true), false);
  });
});
