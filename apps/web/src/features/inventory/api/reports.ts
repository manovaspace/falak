"use client";

import { useQuery } from "@tanstack/react-query";
import type { Period } from "../../../lib/period";
import { opsApi } from "../../../shared/api";
import {
  type SummaryInterval,
  totalCounts,
  viewerTimezone,
} from "../model/reports";
import { inventoryKeys } from "./keys";

/**
 * Operation counts for a time range, aggregated by the API so they stay exact
 * for any period, however much history the restaurant has.
 */
export function useMovementSummary(
  range: Period,
  interval: SummaryInterval,
  enabled = true,
) {
  const from = range.start.toISOString();
  const to = range.end.toISOString();
  const timezone = viewerTimezone();
  return useQuery({
    queryKey: [
      ...inventoryKeys.movements,
      "summary",
      from,
      to,
      interval,
      timezone,
    ],
    queryFn: () => opsApi.getMovementSummary({ from, to, interval, timezone }),
    enabled,
    placeholderData: (previous) => previous,
  });
}

/** Operations recorded since the start of the viewer's calendar day. */
export function useTodayCounts(now: Date = new Date()) {
  const start = new Date(now);
  start.setHours(0, 0, 0, 0);
  const end = new Date(start);
  end.setDate(end.getDate() + 1);
  const summary = useMovementSummary({ start, end }, "day");
  return {
    counts: totalCounts(summary.data),
    isLoading: summary.isPending,
    isError: summary.isError,
    retry: () => {
      void summary.refetch();
    },
  };
}
