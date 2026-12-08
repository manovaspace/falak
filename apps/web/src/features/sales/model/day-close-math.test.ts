import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  cashSalesMinor,
  cashTipsMinor,
  differenceKind,
  expectedCash,
  finalizeNoteSatisfied,
  finalizeWarning,
  type MappingCandidate,
  overOrShort,
  resolveLineMapping,
  type TipRow,
  tipRowsProblem,
  tipsSplit,
} from "./day-close-math";

// Cases mirror apps/api/internal/modules/sales/day_close_test.go (TestExpectedCash, TestOverOrShort).
describe("cash box expected and over or short", () => {
  const expectedCases: [string, number, number, number, number, number][] = [
    ["all zeros", 0, 0, 0, 0, 0],
    ["typical restaurant day", 1000000, 500000, 200000, 50000, 1650000],
    ["cash out exceeds inflows", 100000, 50000, 0, 200000, -50000],
    ["negative opening carried forward", -25000, 125000, 10000, 0, 110000],
  ];
  for (const [name, opening, sales, cashIn, cashOut, want] of expectedCases) {
    it(`expected cash: ${name}`, () => {
      assert.equal(expectedCash(opening, sales, cashIn, cashOut), want);
    });
  }

  const overCases: [string, number, number, number][] = [
    ["exact match", 1650000, 1650000, 0],
    ["short by 120000", 1530000, 1650000, -120000],
    ["over by 5000", 185000, 180000, 5000],
    ["negative expected", 0, -10000, 10000],
  ];
  for (const [name, counted, expected, want] of overCases) {
    it(`over or short: ${name}`, () => {
      assert.equal(overOrShort(counted, expected), want);
    });
  }

  it("names the difference as zero, surplus or shortage", () => {
    assert.equal(differenceKind(0), "zero");
    assert.equal(differenceKind(5000), "surplus");
    assert.equal(differenceKind(-120000), "shortage");
  });

  it("sums only cash rows, ignoring spaces around the method key", () => {
    const rows = [
      { paymentMethod: "cash", amountMinor: 100 },
      { paymentMethod: " cash ", amountMinor: 50 },
      { paymentMethod: "card_on_pos", amountMinor: 900 },
    ];
    assert.equal(cashSalesMinor(rows), 150);
    assert.equal(cashTipsMinor(rows), 150);
  });
});

describe("tips split", () => {
  const ali = "p-ali";
  const sara = "p-sara";
  const tips: TipRow[] = [
    {
      paymentMethod: "cash",
      splitMode: "shared",
      personPartyId: null,
      amountMinor: 50000,
    },
    {
      paymentMethod: "cash",
      splitMode: "person",
      personPartyId: ali,
      amountMinor: 30000,
    },
    {
      paymentMethod: "card_on_pos",
      splitMode: "person",
      personPartyId: sara,
      amountMinor: 40000,
    },
    {
      paymentMethod: "card_on_pos",
      splitMode: "person",
      personPartyId: ali,
      amountMinor: 10000,
    },
  ];

  it("separates the shared pool from each person and totals both", () => {
    const split = tipsSplit(tips);
    assert.equal(split.shared, 50000);
    assert.equal(split.persons.get(ali), 40000);
    assert.equal(split.persons.get(sara), 40000);
    assert.equal(split.total, 130000);
    assert.equal(
      split.shared + [...split.persons.values()].reduce((a, b) => a + b, 0),
      split.total,
    );
  });

  it("accepts a shared and a person row for the same method", () => {
    assert.equal(tipRowsProblem(tips), null);
  });

  it("refuses a shared row that names a person", () => {
    assert.equal(
      tipRowsProblem([
        {
          paymentMethod: "cash",
          splitMode: "shared",
          personPartyId: ali,
          amountMinor: 1,
        },
      ]),
      "shared-person",
    );
  });

  it("refuses a person row without a person", () => {
    assert.equal(
      tipRowsProblem([
        {
          paymentMethod: "cash",
          splitMode: "person",
          personPartyId: null,
          amountMinor: 1,
        },
      ]),
      "person-missing",
    );
  });

  it("refuses the same method and person twice", () => {
    const twice: TipRow[] = [
      {
        paymentMethod: "cash",
        splitMode: "person",
        personPartyId: ali,
        amountMinor: 1,
      },
      {
        paymentMethod: "cash",
        splitMode: "person",
        personPartyId: ali,
        amountMinor: 2,
      },
    ];
    assert.equal(tipRowsProblem(twice), "duplicate");
  });

  it("refuses a negative tip", () => {
    assert.equal(
      tipRowsProblem([
        {
          paymentMethod: "cash",
          splitMode: "shared",
          personPartyId: null,
          amountMinor: -1,
        },
      ]),
      "amount",
    );
  });
});

describe("finalize warning", () => {
  it("does not warn when both counts match or are not entered", () => {
    assert.equal(finalizeWarning({ cash: 0, tipBox: 0 }).required, false);
    assert.equal(finalizeWarning({ cash: null, tipBox: null }).required, false);
  });

  it("warns on a cash difference and names it", () => {
    const warning = finalizeWarning({ cash: -120000, tipBox: 0 });
    assert.equal(warning.required, true);
    assert.equal(warning.cashDifference, -120000);
    assert.equal(warning.tipBoxDifference, 0);
  });

  it("warns on a tip-box difference alone and names it", () => {
    const warning = finalizeWarning({ cash: 0, tipBox: 5000 });
    assert.equal(warning.required, true);
    assert.equal(warning.tipBoxDifference, 5000);
  });

  it("needs a note that is not blank when a difference exists", () => {
    const warning = finalizeWarning({ cash: 1, tipBox: null });
    assert.equal(finalizeNoteSatisfied(warning, ""), false);
    assert.equal(finalizeNoteSatisfied(warning, "   "), false);
    assert.equal(finalizeNoteSatisfied(warning, " counted twice "), true);
  });

  it("needs no note without a difference", () => {
    assert.equal(
      finalizeNoteSatisfied(finalizeWarning({ cash: 0, tipBox: 0 }), ""),
      true,
    );
  });
});

describe("line money account mapping", () => {
  const channelId = "ch-takeaway";
  const mappings: MappingCandidate[] = [
    {
      channelId: null,
      paymentMethod: "card_on_pos",
      moneyAccountId: "acc-default",
      moneyAccountName: "POS default",
    },
    {
      channelId,
      paymentMethod: "card_on_pos",
      moneyAccountId: "acc-takeaway",
      moneyAccountName: "POS takeaway",
    },
  ];

  it("prefers the channel-specific mapping over the method default", () => {
    const got = resolveLineMapping(
      { channelId, paymentMethod: "card_on_pos" },
      mappings,
    );
    assert.deepEqual(got, {
      mapped: true,
      moneyAccountId: "acc-takeaway",
      moneyAccountName: "POS takeaway",
    });
  });

  it("falls back to the method default when the channel has none", () => {
    const got = resolveLineMapping(
      { channelId: null, paymentMethod: "card_on_pos" },
      mappings,
    );
    assert.equal(got.mapped && got.moneyAccountId, "acc-default");
  });

  it("reports not mapped when neither mapping exists", () => {
    assert.deepEqual(
      resolveLineMapping(
        { channelId: null, paymentMethod: "wallet" },
        mappings,
      ),
      { mapped: false },
    );
  });
});
