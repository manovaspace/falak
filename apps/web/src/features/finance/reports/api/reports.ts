"use client";

import type {
  GetCashReportData,
  GetProfitAndLossReportData,
  GetTotalsReportData,
} from "@falak/core/api/generated";
import { useQuery } from "@tanstack/react-query";
import { opsApi } from "../../../../shared/api";
import { useCan } from "../../../../shared/capabilities";
import { financeReportKeys } from "./keys";

export function useReferenceUnits(enabled = true) {
  const can = useCan();
  return useQuery({
    queryKey: financeReportKeys.referenceUnits(),
    queryFn: () => opsApi.listReferenceUnits(),
    enabled: enabled && can("reports.read"),
    staleTime: 5 * 60 * 1000,
  });
}

export function useProfitAndLossReport(
  query: GetProfitAndLossReportData["query"],
  enabled = true,
) {
  const can = useCan();
  return useQuery({
    queryKey: financeReportKeys.pnl(query),
    queryFn: () => opsApi.getProfitAndLossReport(query),
    enabled: enabled && can("reports.read"),
  });
}

export function useCashReport(
  query: GetCashReportData["query"],
  enabled = true,
) {
  const can = useCan();
  return useQuery({
    queryKey: financeReportKeys.cash(query),
    queryFn: () => opsApi.getCashReport(query),
    enabled: enabled && can("reports.read"),
  });
}

export function useTotalsReport(
  query: GetTotalsReportData["query"],
  enabled = true,
) {
  const can = useCan();
  return useQuery({
    queryKey: financeReportKeys.totals(query),
    queryFn: () => opsApi.getTotalsReport(query),
    enabled: enabled && can("reports.read"),
  });
}

export function triggerBlobDownload(blob: Blob, filename: string): void {
  const url = URL.createObjectURL(blob);
  const anchor = document.createElement("a");
  anchor.href = url;
  anchor.download = filename;
  anchor.click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}
