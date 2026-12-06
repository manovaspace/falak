"use client";

import type {
  MovementSummary,
  MovementSummaryBucket,
} from "@falak/core/api/generated";
import { useQuery } from "@tanstack/react-query";
import { opsApi } from "../../shared/api";
import type { ActionCounts, Period } from "../period";
import type { ActionType } from "../store";
import { inventoryKeys } from "./inventory";

export type SummaryInterval = "day" | "3h";

const BUSINESS_TIMEZONE = "Asia/Tehran";

/** Report columns follow the viewer's calendar, so buckets are cut in their zone. */
export function viewerTimezone(): string {
  try {
    return (
      Intl.DateTimeFormat().resolvedOptions().timeZone || BUSINESS_TIMEZONE
    );
  } catch {
    return BUSINESS_TIMEZONE;
  }
}

function bucketCounts(
  bucket: MovementSummaryBucket,
): Record<ActionType, number> {
  return {
    receive: bucket.intake,
    transfer: bucket.transfer,
    consume: bucket.usage,
    waste: bucket.waste,
    adjust: bucket.adjust,
  };
}

/** Adds up every operation in the summary, by action. */
export function totalCounts(
  summary: MovementSummary | undefined,
): Record<ActionType, number> {
  const total: Record<ActionType, number> = {
    receive: 0,
    transfer: 0,
    consume: 0,
    waste: 0,
    adjust: 0,
  };
  for (const bucket of summary?.buckets ?? []) {
    for (const [action, count] of Object.entries(bucketCounts(bucket))) {
      total[action as ActionType] += count;
    }
  }
  return total;
}

/**
 * Sums the buckets that start inside each chart column. Adjustments are a stock
 * correction rather than a movement, so the chart leaves them out.
 */
export function countsByColumn(
  summary: MovementSummary | undefined,
  columns: Period[],
): ActionCounts[] {
  const buckets = (summary?.buckets ?? []).map((bucket) => ({
    time: new Date(bucket.start).getTime(),
    counts: bucketCounts(bucket),
  }));
  return columns.map((column) => {
    const from = column.start.getTime();
    const to = column.end.getTime();
    const counts: ActionCounts = {
      receive: 0,
      transfer: 0,
      waste: 0,
      consume: 0,
    };
    for (const bucket of buckets) {
      if (bucket.time < from || bucket.time >= to) continue;
      counts.receive += bucket.counts.receive;
      counts.transfer += bucket.counts.transfer;
      counts.waste += bucket.counts.waste;
      counts.consume += bucket.counts.consume;
    }
    return counts;
  });
}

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
