import type {
  GetCashReportData,
  GetProfitAndLossReportData,
  GetTotalsReportData,
} from "@falak/core/api/generated";
import { queryRoots } from "../../../../shared/query-keys";

export const financeReportKeys = {
  root: queryRoots.financeReports,
  referenceUnits: () =>
    [...queryRoots.financeReports, "reference-units"] as const,
  pnl: (query: GetProfitAndLossReportData["query"]) =>
    [...queryRoots.financeReports, "pnl", query ?? {}] as const,
  cash: (query: GetCashReportData["query"]) =>
    [...queryRoots.financeReports, "cash", query ?? {}] as const,
  totals: (query: GetTotalsReportData["query"]) =>
    [...queryRoots.financeReports, "totals", query ?? {}] as const,
};
