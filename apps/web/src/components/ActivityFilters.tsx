"use client";

import Link from "next/link";
import { useState } from "react";
import { countLabel } from "../lib/count-label";
import type { DateRange } from "../lib/date-filter";
import {
  activePreset,
  DATE_PRESETS,
  type DatePreset,
  effectiveDateRange,
  presetRange,
} from "../lib/date-presets";
import { type Locale, useI18n } from "../lib/i18n";
import {
  type ActionType,
  type ActivityFilter,
  ALL_FILTER_VALUE,
  type Store,
} from "../lib/store";
import DatePicker from "./DatePicker";
import Icon from "./Icon";
import { FilterGroup, FilterMultiGroup, type SortOption } from "./ListToolbar";

const ACTION_TYPES: readonly ActionType[] = [
  "receive",
  "transfer",
  "consume",
  "waste",
  "adjust",
];

export type ActivityFiltersProps = {
  store: Store;
  filter: ActivityFilter;
  onFilterChange: (patch: Partial<ActivityFilter>) => void;
  dateRange: DateRange;
  onDateRangeChange: (range: DateRange) => void;
  today: string;
  /** Operators the viewer may filter by; `null` hides the dimension (staff). */
  operators: { id: string; name: string }[] | null;
  /** Supervisors always see a single operator, so "all" is not offered. */
  allowAllOperators: boolean;
  itemsPickerHref: string;
};

function localized(entity: { name: Record<Locale, string> }, locale: Locale) {
  return entity.name[locale];
}

/** Body of the history filter sheet, ordered by how often each is used. */
export default function ActivityFilters({
  store,
  filter,
  onFilterChange,
  dateRange,
  onDateRangeChange,
  today,
  operators,
  allowAllOperators,
  itemsPickerHref,
}: ActivityFiltersProps) {
  const { locale, t, localizeDigits } = useI18n();
  const current = activePreset(dateRange, today);
  // Picking "custom" keeps the range as it is, so the preset alone cannot say
  // whether the pickers should be open.
  const [customOpen, setCustomOpen] = useState(current === "custom");
  const shownPreset: DatePreset = customOpen ? "custom" : current;
  const range = effectiveDateRange(dateRange, today);

  const presetLabels: Record<DatePreset, string> = {
    today: t("datePresetToday"),
    yesterday: t("datePresetYesterday"),
    last7: t("datePresetLast7"),
    last30: t("datePresetLast30"),
    all: t("datePresetAll"),
    custom: t("datePresetCustom"),
  };
  const presetOptions: SortOption<DatePreset>[] = [
    ...DATE_PRESETS,
    "custom" as const,
  ].map((value) => ({ value, label: presetLabels[value] }));

  const choosePreset = (preset: DatePreset) => {
    if (preset === "custom") {
      setCustomOpen(true);
      if (range.all) onDateRangeChange({ from: today, to: today });
      return;
    }
    setCustomOpen(false);
    onDateRangeChange(presetRange(preset, today));
  };

  const typeOptions: SortOption<ActionType>[] = ACTION_TYPES.map((type) => ({
    value: type,
    label: t(type),
  }));

  const categoryOptions: SortOption<string>[] = [
    { value: ALL_FILTER_VALUE, label: t("allCategories") },
    ...store.categories.map((category) => ({
      value: category.id,
      label: localized(category, locale),
    })),
  ];
  const locationOptions: SortOption<string>[] = [
    { value: ALL_FILTER_VALUE, label: t("allLocations") },
    ...store.locations.map((location) => ({
      value: location.id,
      label: localized(location, locale),
    })),
  ];
  const reasonOptions: SortOption<string>[] = [
    { value: ALL_FILTER_VALUE, label: t("allReasons") },
    ...store.reasons.map((reason) => ({
      value: reason.id,
      label: localized(reason, locale),
    })),
  ];

  const selectedItems = filter.itemIds.length;
  const firstItem = store.items.find((item) => item.id === filter.itemIds[0]);
  const itemsLabel =
    selectedItems === 0
      ? t("allItems")
      : selectedItems === 1 && firstItem
        ? localized(firstItem, locale)
        : `${localizeDigits(String(selectedItems))} ${countLabel("item", selectedItems, t)}`;

  // Reasons only exist for waste, so offering them elsewhere is a dead end.
  const showReasons =
    filter.types.length === 0 || filter.types.includes("waste");

  return (
    <>
      <div className="space-y-3">
        <FilterGroup
          label={t("date")}
          options={presetOptions}
          value={shownPreset}
          onChange={choosePreset}
        />
        {shownPreset === "custom" && (
          <div className="grid grid-cols-2 gap-3">
            <div className="min-w-0 space-y-1">
              <span className="text-xs font-semibold text-muted-foreground">
                {t("fromDate")}
              </span>
              <DatePicker
                placeholder={t("fromDate")}
                value={range.from}
                onValueChange={(from) =>
                  onDateRangeChange({
                    from,
                    to: range.to && range.to >= from ? range.to : from,
                  })
                }
                className="w-full"
              />
            </div>
            <div className="min-w-0 space-y-1">
              <span className="text-xs font-semibold text-muted-foreground">
                {t("toDate")}
              </span>
              <DatePicker
                placeholder={t("toDate")}
                value={range.to}
                minDate={range.from}
                onValueChange={(to) =>
                  onDateRangeChange({ from: range.from, to })
                }
                className="w-full"
              />
            </div>
          </div>
        )}
      </div>

      <FilterMultiGroup
        label={t("filterByType")}
        options={typeOptions}
        values={filter.types}
        onChange={(types) => onFilterChange({ types })}
      />

      {showReasons && store.reasons.length > 0 && (
        <FilterGroup
          label={t("filterByReason")}
          options={reasonOptions}
          value={filter.reasonId ?? ALL_FILTER_VALUE}
          onChange={(reasonId) => onFilterChange({ reasonId })}
        />
      )}

      <FilterGroup
        label={t("categories")}
        options={categoryOptions}
        value={filter.categoryId ?? ALL_FILTER_VALUE}
        onChange={(categoryId) => onFilterChange({ categoryId })}
      />

      <div className="space-y-2">
        <span className="block text-xs font-semibold text-muted-foreground">
          {t("items")}
        </span>
        <Link
          href={itemsPickerHref}
          className="flex min-h-11 items-center justify-between gap-3 rounded-xl border border-border bg-card px-4 text-sm font-medium text-foreground transition-colors hover:bg-surface-sunken/60 focus-visible:outline-2 focus-visible:outline-primary"
        >
          <span className="truncate">{itemsLabel}</span>
          <Icon
            name="chevron"
            className="size-4 shrink-0 text-muted-foreground"
          />
        </Link>
      </div>

      {store.locations.length > 0 && (
        <FilterGroup
          label={t("filterByLocation")}
          options={locationOptions}
          value={filter.locationId ?? ALL_FILTER_VALUE}
          onChange={(locationId) => onFilterChange({ locationId })}
        />
      )}

      {operators && (
        <FilterGroup
          label={t("operator")}
          options={[
            ...(allowAllOperators
              ? [{ value: ALL_FILTER_VALUE, label: t("allUsers") }]
              : []),
            ...operators.map((operator) => ({
              value: operator.id,
              label: operator.name,
            })),
          ]}
          value={filter.userId}
          onChange={(userId) => onFilterChange({ userId })}
        />
      )}
    </>
  );
}
