"use client";

import type { PlanMeter, PlanStatus } from "@falak/core/api/generated";
import { useQuery } from "@tanstack/react-query";
import { opsApi } from "../../shared/api";
import { queryRoots } from "../../shared/query-keys";
import type { Locale } from "../i18n";

export type { PlanMeter, PlanStatus };

export const PLAN_STATUS_QUERY_KEY = queryRoots.planStatus;

export function usePlanStatus() {
  return useQuery({
    queryKey: PLAN_STATUS_QUERY_KEY,
    queryFn: () => opsApi.getPlanStatus(),
    staleTime: 60 * 1000, // one minute: usage moves with every expense and item
  });
}

export type MeterLevel = "unlimited" | "ok" | "near" | "full";

/**
 * How close a meter is to its plan limit. A null limit is unlimited, a limit
 * of 0 is already full, and 80% of the limit or more is near.
 */
export function meterLevel(used: number, limit: number | null): MeterLevel {
  if (limit === null) return "unlimited";
  if (used >= limit) return "full";
  if (used >= 0.8 * limit) return "near";
  return "ok";
}

/** Usage as a fraction of the limit, clamped to 0..1. Zero when unlimited. */
export function meterRatio(used: number, limit: number | null): number {
  if (limit === null) return 0;
  if (limit <= 0) return 1;
  return Math.min(1, Math.max(0, used / limit));
}

const GIGABYTE = 1024 ** 3;
const MEGABYTE = 1024 ** 2;

/**
 * A byte count in GB when it reaches one gigabyte, otherwise MB, with one
 * decimal and Persian digits in `fa`.
 */
export function formatStorage(
  bytes: number,
  locale: Locale,
): { amount: string; unit: "MB" | "GB" } {
  const unit = bytes >= GIGABYTE ? "GB" : "MB";
  const value = bytes / (unit === "GB" ? GIGABYTE : MEGABYTE);
  const amount = new Intl.NumberFormat(locale === "fa" ? "fa-IR" : "en-US", {
    minimumFractionDigits: 1,
    maximumFractionDigits: 1,
  }).format(value);
  return { amount, unit };
}
