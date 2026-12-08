"use client";

import { useSearchParams } from "next/navigation";
import { useEffect, useState } from "react";
import type { AppListPageFilters } from "../../components/page/AppListPage";
import type { MessageKey } from "../../lib/i18n";
import { replaceListSearch } from "../../lib/list";
import { singleField } from "../../lib/list/filter-fields";
import {
  type AccountSort,
  accountSortFromParam,
  STALE_DAYS_PRESETS,
  type StaleDays,
  staleDaysFromParam,
} from "./model/money-account-reconcile";

/** Value of the stale-days filter field: `"all"` or one preset as text. */
export type StaleFilter = "all" | `${StaleDays}`;

/**
 * URL-backed `staleDays` and `sort` of the accounts list. Each change replaces
 * the query string and keeps the params this list does not own.
 */
export function useAccountReconcileListParams() {
  const searchParams = useSearchParams();
  const [staleDays, setStaleDays] = useState<StaleDays | undefined>(() =>
    staleDaysFromParam(searchParams.get("staleDays")),
  );
  const [sort, setSort] = useState<AccountSort>(() =>
    accountSortFromParam(searchParams.get("sort")),
  );

  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    if (staleDays === undefined) params.delete("staleDays");
    else params.set("staleDays", String(staleDays));
    if (sort === "name") params.delete("sort");
    else params.set("sort", sort);
    replaceListSearch(params);
  }, [staleDays, sort]);

  return { staleDays, setStaleDays, sort, setSort };
}

/**
 * Adds the "not reconciled for N days" field, its chip and its reset to the
 * shared filter sheet built for the accounts list.
 */
export function withStaleDaysFilter(
  base: AppListPageFilters | undefined,
  {
    staleDays,
    onStaleDaysChange,
    t,
    localizeDigits,
  }: {
    staleDays: StaleDays | undefined;
    onStaleDaysChange: (days: StaleDays | undefined) => void;
    t: (key: MessageKey) => string;
    localizeDigits: (value: string) => string;
  },
): AppListPageFilters {
  const filters: AppListPageFilters = base ?? {
    chips: [],
    sheet: { fields: [], onReset: () => undefined, resetDisabled: true },
  };
  const label = (days: number) =>
    t("accountsStaleOption").replace("{n}", localizeDigits(String(days)));
  const value: StaleFilter = staleDays === undefined ? "all" : `${staleDays}`;
  const field = singleField<StaleFilter>({
    id: "staleDays",
    label: t("accountsStaleFilterLabel"),
    options: STALE_DAYS_PRESETS.map((days) => ({
      value: `${days}`,
      label: label(days),
    })),
    value,
    allValue: "all",
    onChange: (next) =>
      onStaleDaysChange(next === "all" ? undefined : staleDaysFromParam(next)),
  });
  const activeCount =
    (filters.activeCount ?? 0) + (staleDays === undefined ? 0 : 1);
  const chips = [...filters.chips];
  if (staleDays !== undefined) {
    chips.push({
      id: "staleDays",
      label: t("accountsStaleChip").replace(
        "{n}",
        localizeDigits(String(staleDays)),
      ),
      onRemove: () => onStaleDaysChange(undefined),
    });
  }
  return {
    ...filters,
    chips,
    activeCount,
    onClearChips: () => {
      filters.onClearChips?.();
      onStaleDaysChange(undefined);
    },
    sheet: {
      ...filters.sheet,
      fields: [...filters.sheet.fields, field],
      onReset: () => {
        filters.sheet.onReset();
        onStaleDaysChange(undefined);
      },
      resetDisabled: activeCount === 0,
    },
  };
}
