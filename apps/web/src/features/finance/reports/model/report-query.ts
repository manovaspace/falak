import type {
  CashAccountRow,
  PartyBalance,
  TotalsReport,
} from "@falak/core/api/generated";
import { currentJalaliMonthRange } from "../../../../lib/people/jalali-period";

export type ReportTab = "pnl" | "cash" | "totals" | "party-balances";
export type ReportUnit = "TOMAN" | "USD" | "GOLD_18K_GRAM";
export type TotalsGroupBy = TotalsReport["group_by"];

const REPORT_UNITS: readonly ReportUnit[] = ["TOMAN", "USD", "GOLD_18K_GRAM"];
const TOTALS_GROUPS: readonly TotalsGroupBy[] = [
  "site",
  "category",
  "recorder",
  "nature",
];

export type ReportsUrlState = {
  tab: ReportTab;
  unit: ReportUnit;
  from: string;
  to: string;
  at: string;
  siteId: string;
  groupBy: TotalsGroupBy;
};

export function parseReportTab(raw: string | null): ReportTab {
  if (raw === "cash" || raw === "totals" || raw === "party-balances") {
    return raw;
  }
  return "pnl";
}

export function parseReportUnit(raw: string | null): ReportUnit {
  if (raw && (REPORT_UNITS as readonly string[]).includes(raw)) {
    return raw as ReportUnit;
  }
  return "TOMAN";
}

export function parseTotalsGroupBy(raw: string | null): TotalsGroupBy {
  if (raw && (TOTALS_GROUPS as readonly string[]).includes(raw)) {
    return raw as TotalsGroupBy;
  }
  return "site";
}

export function reportsStateFromSearch(
  search: string,
  now: Date = new Date(),
): ReportsUrlState {
  const params = new URLSearchParams(search);
  const tab = parseReportTab(params.get("tab"));
  const defaultMonth = currentJalaliMonthRange(now);
  const fromParam = params.get("from")?.trim() ?? "";
  const toParam = params.get("to")?.trim() ?? "";
  return {
    tab,
    unit: parseReportUnit(params.get("unit")),
    from: fromParam || (tab === "pnl" ? defaultMonth.from : ""),
    to: toParam || (tab === "pnl" ? defaultMonth.to : ""),
    at: params.get("at")?.trim() ?? "",
    siteId: params.get("site_id")?.trim() ?? "",
    groupBy: parseTotalsGroupBy(params.get("group_by")),
  };
}

export function buildReportsSearch(state: ReportsUrlState): URLSearchParams {
  const params = new URLSearchParams();
  if (state.tab !== "pnl") params.set("tab", state.tab);
  if (state.tab === "party-balances") {
    return params;
  }
  if (state.tab !== "cash" && state.unit !== "TOMAN") {
    params.set("unit", state.unit);
  }
  if (state.tab === "cash") {
    if (state.at) params.set("at", state.at);
  } else {
    if (state.from) params.set("from", state.from);
    if (state.to) params.set("to", state.to);
  }
  if (state.siteId) params.set("site_id", state.siteId);
  if (state.tab === "totals" && state.groupBy !== "site") {
    params.set("group_by", state.groupBy);
  }
  return params;
}

export function filterPartyBalances(
  items: readonly PartyBalance[],
  search: string,
): PartyBalance[] {
  const q = search.trim().toLocaleLowerCase();
  if (!q) return [...items];
  return items.filter((item) =>
    (item.counterparty_name ?? "").toLocaleLowerCase().includes(q),
  );
}

/**
 * Cash tab shows all non-zero accounts and hides zero-balance inactive accounts.
 */
export function visibleCashAccounts(
  accounts: readonly CashAccountRow[],
): CashAccountRow[] {
  return accounts.filter(
    (account) => account.is_active || account.balance_minor_units !== "0",
  );
}

/**
 * Reports only offer TOMAN, USD and GOLD_18K_GRAM — never IRR.
 */
export function availableReportUnits(
  apiUnits: readonly { code: string }[],
): ReportUnit[] {
  const available = new Set(apiUnits.map((u) => u.code));
  return REPORT_UNITS.filter((code) => code === "TOMAN" || available.has(code));
}
