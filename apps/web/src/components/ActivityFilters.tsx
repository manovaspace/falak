"use client";

import { Button, SearchInput } from "@manovaspace/ui";
import { WheelDatePicker } from "@manovaspace/ui/experimental";
import Link from "next/link";
import { useState } from "react";
import { countLabel } from "../lib/count-label";
import { withSelectedOption } from "../lib/data/activity-lookups";
import { useInventoryLocationsPage } from "../lib/data/inventory";
import {
  useCategories,
  useItem,
  useLocation,
  useOperatorsPage,
} from "../lib/data/inventory-lookups";
import type { DateRange } from "../lib/date-filter";
import {
  activePreset,
  DATE_PRESETS,
  type DatePreset,
  effectiveDateRange,
  presetRange,
} from "../lib/date-presets";
import { useI18n } from "../lib/i18n";
import { defaultInventoryListState } from "../lib/inventory-list";
import { localizedName } from "../lib/localized-name";
import {
  type ActionType,
  type ActivityFilter,
  ALL_FILTER_VALUE,
  type Store,
} from "../lib/store";
import { useDebouncedValue } from "../lib/use-debounced-value";
import Icon from "./Icon";
import { InlineLoadError } from "./InlineLoadError";
import { FilterGroup, FilterMultiGroup, type SortOption } from "./ListToolbar";

const ACTION_TYPES: readonly ActionType[] = [
  "receive",
  "transfer",
  "consume",
  "waste",
  "adjust",
];

/** Options per page in the location and operator filters. */
const OPTION_PAGE_SIZE = 20;

export type ActivityFiltersProps = {
  store: Store;
  filter: ActivityFilter;
  onFilterChange: (patch: Partial<ActivityFilter>) => void;
  dateRange: DateRange;
  onDateRangeChange: (range: DateRange) => void;
  today: string;
  /** Whether operators can be filtered by; false hides the dimension (staff). */
  showOperators: boolean;
  /** Name of the selected operator, used when the search page does not carry it. */
  selectedOperatorName: string | undefined;
  /** Supervisors always see a single operator, so "all" is not offered. */
  allowAllOperators: boolean;
  itemsPickerHref: string;
};

/** Body of the history filter sheet, ordered by how often each is used. */
export default function ActivityFilters({
  store,
  filter,
  onFilterChange,
  dateRange,
  onDateRangeChange,
  today,
  showOperators,
  selectedOperatorName,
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

  // Categories are a small reference list, so the whole list is read.
  const categories = useCategories();
  const categoryOptions: SortOption<string>[] = [
    { value: ALL_FILTER_VALUE, label: t("allCategories") },
    ...(categories.data ?? []).map((category) => ({
      value: category.id,
      label: localizedName(category, locale),
    })),
  ];
  const reasonOptions: SortOption<string>[] = [
    { value: ALL_FILTER_VALUE, label: t("allReasons") },
    ...store.reasons.map((reason) => ({
      value: reason.id,
      label: localizedName(reason, locale),
    })),
  ];

  const selectedItems = filter.itemIds.length;
  const singleItem = useItem(
    selectedItems === 1 ? (filter.itemIds[0] ?? "") : "",
  );
  const itemsLabel =
    selectedItems === 0
      ? t("allItems")
      : selectedItems === 1 && singleItem.data
        ? localizedName(singleItem.data, locale)
        : `${localizeDigits(String(selectedItems))} ${countLabel("item", selectedItems, t)}`;

  // Locations are searched and paged by the server. The selected location is
  // looked up by id, so its chip keeps the right label on any page.
  const [locationSearch, setLocationSearch] = useState("");
  const [locationPage, setLocationPage] = useState(1);
  const debouncedLocationSearch = useDebouncedValue(locationSearch, 300);
  const locations = useInventoryLocationsPage(
    {
      ...defaultInventoryListState,
      size: OPTION_PAGE_SIZE,
      q: debouncedLocationSearch,
      page: locationPage,
    },
    true,
  );
  const selectedLocationId =
    filter.locationId && filter.locationId !== ALL_FILTER_VALUE
      ? filter.locationId
      : "";
  const selectedLocation = useLocation(selectedLocationId);
  const locationOptions: SortOption<string>[] = [
    { value: ALL_FILTER_VALUE, label: t("allLocations") },
    ...withSelectedOption(
      locations.items.map((location) => ({
        value: location.id,
        label: localizedName(location, locale),
      })),
      selectedLocationId,
      selectedLocation.data
        ? localizedName(selectedLocation.data, locale)
        : "—",
    ),
  ];

  // Operators are searched and paged by the server, like locations.
  const [operatorSearch, setOperatorSearch] = useState("");
  const [operatorPage, setOperatorPage] = useState(1);
  const debouncedOperatorSearch = useDebouncedValue(operatorSearch, 300);
  const operators = useOperatorsPage(
    {
      q: debouncedOperatorSearch,
      page: operatorPage,
      pageSize: OPTION_PAGE_SIZE,
    },
    showOperators,
  );
  const operatorOptions: SortOption<string>[] = [
    ...(allowAllOperators
      ? [{ value: ALL_FILTER_VALUE, label: t("allUsers") }]
      : []),
    ...withSelectedOption(
      operators.items.map((operator) => ({
        value: operator.operator_id,
        label: operator.operator_name,
      })),
      filter.userId,
      selectedOperatorName ?? "—",
    ),
  ];

  // Reasons only exist for waste, so offering them elsewhere is a dead end.
  const showReasons =
    filter.types.length === 0 || filter.types.includes("waste");

  // Previous/next over one server page; hidden while everything fits on one.
  const renderPager = (
    page: number,
    total: number,
    onPage: (next: number) => void,
  ) => {
    const pageCount = Math.max(1, Math.ceil(total / OPTION_PAGE_SIZE));
    if (pageCount <= 1) return null;
    return (
      <div className="mt-2 flex items-center justify-between gap-2">
        <Button
          variant="outline"
          size="sm"
          className="min-h-11"
          disabled={page <= 1}
          onClick={() => onPage(page - 1)}
        >
          {t("paginationPrevious")}
        </Button>
        <span className="text-xs tabular-nums text-muted-foreground">
          {t("pageOf")
            .replace("{page}", localizeDigits(String(page)))
            .replace("{total}", localizeDigits(String(pageCount)))}
        </span>
        <Button
          variant="outline"
          size="sm"
          className="min-h-11"
          disabled={page >= pageCount}
          onClick={() => onPage(page + 1)}
        >
          {t("paginationNext")}
        </Button>
      </div>
    );
  };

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
              <WheelDatePicker
                placeholder={t("fromDate")}
                value={range.from || undefined}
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
              <WheelDatePicker
                placeholder={t("toDate")}
                value={range.to || undefined}
                min={range.from || undefined}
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

      <div className="space-y-2">
        <SearchInput
          value={locationSearch}
          onChange={(event) => {
            setLocationSearch(event.target.value);
            setLocationPage(1);
          }}
          placeholder={t("search")}
          aria-label={t("filterByLocation")}
        />
        {locations.status === "error" ? (
          <InlineLoadError
            message={t("listLoadFailed")}
            onRetry={locations.retry}
          />
        ) : (
          <FilterGroup
            label={t("filterByLocation")}
            options={locationOptions}
            value={filter.locationId ?? ALL_FILTER_VALUE}
            onChange={(locationId) => onFilterChange({ locationId })}
          />
        )}
        {renderPager(locationPage, locations.total, setLocationPage)}
      </div>

      {showOperators && (
        <div className="space-y-2">
          <SearchInput
            value={operatorSearch}
            onChange={(event) => {
              setOperatorSearch(event.target.value);
              setOperatorPage(1);
            }}
            placeholder={t("search")}
            aria-label={t("operator")}
          />
          {operators.status === "error" ? (
            <InlineLoadError
              message={t("listLoadFailed")}
              onRetry={operators.retry}
            />
          ) : (
            <FilterGroup
              label={t("operator")}
              options={operatorOptions}
              value={filter.userId}
              onChange={(userId) => onFilterChange({ userId })}
            />
          )}
          {renderPager(operatorPage, operators.total, setOperatorPage)}
        </div>
      )}
    </>
  );
}
