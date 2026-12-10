import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  availableReportUnits,
  buildReportsSearch,
  filterPartyBalances,
  reportsStateFromSearch,
  visibleCashAccounts,
} from "./report-query";

describe("reportsStateFromSearch", () => {
  it("defaults to pnl tab, TOMAN unit, site group_by, and current Jalali month in Asia/Tehran", () => {
    // 2026-12-08 is Azar 17, 1405 (1405-09-01 = 2026-11-22, 1405-09-30 = 2026-12-21).
    const state = reportsStateFromSearch("", new Date("2026-12-08T12:00:00Z"));
    assert.equal(state.tab, "pnl");
    assert.equal(state.unit, "TOMAN");
    assert.equal(state.groupBy, "site");
    assert.equal(state.from, "2026-11-22");
    assert.equal(state.to, "2026-12-21");
  });

  it("parses cash and totals tabs with their query parameters", () => {
    const cash = reportsStateFromSearch("?tab=cash&at=2026-12-05&site_id=s1");
    assert.equal(cash.tab, "cash");
    assert.equal(cash.at, "2026-12-05");
    assert.equal(cash.siteId, "s1");

    const totals = reportsStateFromSearch(
      "?tab=totals&group_by=nature&unit=GOLD_18K_GRAM",
    );
    assert.equal(totals.tab, "totals");
    assert.equal(totals.groupBy, "nature");
    assert.equal(totals.unit, "GOLD_18K_GRAM");
  });

  it("round-trips non-default state through buildReportsSearch", () => {
    const params = buildReportsSearch({
      tab: "totals",
      unit: "USD",
      from: "2026-11-22",
      to: "2026-12-21",
      at: "",
      siteId: "site-1",
      groupBy: "category",
    });
    assert.equal(
      params.toString(),
      "tab=totals&unit=USD&from=2026-11-22&to=2026-12-21&site_id=site-1&group_by=category",
    );
  });

  it("parses and builds party-balances tab without extra report filters", () => {
    const state = reportsStateFromSearch("?tab=party-balances");
    assert.equal(state.tab, "party-balances");
    assert.equal(buildReportsSearch(state).toString(), "tab=party-balances");
  });
});

describe("filterPartyBalances", () => {
  it("filters party balances by counterparty name case-insensitively", () => {
    const rows = [
      {
        counterparty_party_id: "p1",
        counterparty_name: "تامین‌کننده بهار",
        payable_minor_units: "10000",
        receivable_minor_units: "0",
        unapplied_credit_minor_units: "0",
        current_minor_units: "10000",
        days_1_30_minor_units: "0",
        days_31_60_minor_units: "0",
        days_61_90_minor_units: "0",
        days_90_plus_minor_units: "0",
      },
      {
        counterparty_party_id: "p2",
        counterparty_name: "Pars Dairy",
        payable_minor_units: "0",
        receivable_minor_units: "5000",
        unapplied_credit_minor_units: "2000",
        current_minor_units: "0",
        days_1_30_minor_units: "0",
        days_31_60_minor_units: "0",
        days_61_90_minor_units: "0",
        days_90_plus_minor_units: "0",
      },
    ];
    assert.equal(filterPartyBalances(rows, "").length, 2);
    assert.deepEqual(
      filterPartyBalances(rows, "pars").map((r) => r.counterparty_party_id),
      ["p2"],
    );
    assert.deepEqual(
      filterPartyBalances(rows, "بهار").map((r) => r.counterparty_party_id),
      ["p1"],
    );
  });
});

describe("visibleCashAccounts", () => {
  it("keeps active accounts and non-zero inactive accounts, hiding zero-balance inactive ones", () => {
    const result = visibleCashAccounts([
      {
        account_id: "a1",
        kind: "cash",
        label: "Active zero",
        currency: "IRR",
        is_tip_box: false,
        is_active: true,
        balance_minor_units: "0",
      },
      {
        account_id: "a2",
        kind: "bank",
        label: "Inactive zero",
        currency: "IRR",
        is_tip_box: false,
        is_active: false,
        balance_minor_units: "0",
      },
      {
        account_id: "a3",
        kind: "bank",
        label: "Inactive non-zero",
        currency: "IRR",
        is_tip_box: false,
        is_active: false,
        balance_minor_units: "50000",
      },
    ]);
    assert.deepEqual(
      result.map((r) => r.account_id),
      ["a1", "a3"],
    );
  });
});

describe("availableReportUnits", () => {
  it("offers TOMAN, USD and GOLD_18K_GRAM and never IRR", () => {
    const units = availableReportUnits([
      { code: "IRR" },
      { code: "USD" },
      { code: "GOLD_18K_GRAM" },
    ]);
    assert.deepEqual(units, ["TOMAN", "USD", "GOLD_18K_GRAM"]);
  });
});
