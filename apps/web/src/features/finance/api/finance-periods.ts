"use client";

import { useMutation } from "@tanstack/react-query";
import { opsApi } from "../../../shared/api";

export type FiscalPeriodRef = { year: number; month: number };

/** Close a Jalali fiscal month (`finance.periods.close`). Refusals reach the caller as OpsApiError. */
export function useCloseFiscalPeriod() {
  return useMutation({
    mutationFn: ({ year, month }: FiscalPeriodRef) =>
      opsApi.closeFiscalPeriod(year, month),
  });
}

/** Reopen a closed Jalali fiscal month (`finance.periods.reopen`). */
export function useReopenFiscalPeriod() {
  return useMutation({
    mutationFn: ({ year, month }: FiscalPeriodRef) =>
      opsApi.reopenFiscalPeriod(year, month),
  });
}
