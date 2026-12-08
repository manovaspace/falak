"use client";

import type { GetChequeCalendarData } from "@falak/core/api/generated";
import { useQuery } from "@tanstack/react-query";
import { opsApi } from "../../../../shared/api";
import { chequeKeys } from "./keys";

export function useChequeCalendar(
  query: NonNullable<GetChequeCalendarData["query"]>,
  enabled = true,
) {
  return useQuery({
    queryKey: chequeKeys.calendar({
      from: query.from,
      to: query.to,
      money_account_id: query.money_account_id,
      site_id: query.site_id,
    }),
    queryFn: () => opsApi.getChequeCalendar(query),
    enabled,
  });
}

export function useChequeReminders(siteId?: string, enabled = true) {
  return useQuery({
    queryKey: chequeKeys.reminders(siteId),
    queryFn: () =>
      opsApi.getChequeReminders(siteId ? { site_id: siteId } : undefined),
    enabled,
  });
}

export function useChequeSites(enabled = true) {
  return useQuery({
    queryKey: chequeKeys.sites(),
    queryFn: () => opsApi.listSites(),
    enabled,
  });
}
