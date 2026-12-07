import type { EntityFilterChip } from "@manovaspace/ui";
import { useDelayedLoading } from "@manovaspace/ui/loading";
import { useEffect, useMemo, useState } from "react";
import { usePermissions } from "../../../lib/auth";
import { countLabel } from "../../../lib/count-label";
import type { DateRange } from "../../../lib/date-filter";
import {
  activePreset,
  effectiveDateRange,
  getBusinessToday,
  presetRange,
} from "../../../lib/date-presets";
import { useI18n } from "../../../lib/i18n";
import type { ListLabels } from "../../../lib/list";
import { localizedName } from "../../../lib/localized-name";
import {
  type ActivityFilter,
  ALL_FILTER_VALUE,
  defaultActivityFilter,
  type Store,
  type User,
} from "../../../lib/store";
import { dateRangeLabel, useActivityFilterFields } from "../ActivityFilters";
import { useActivityMovements } from "../api/activity";
import { useCategories, useItem, useLocation, useNames } from "../api/lookups";
import { type ActivitySort, activityListQuery } from "../model/activity";
import { transactionNameRefs } from "../model/activity-lookups";

export function useActivityPage({
  store,
  filter,
  onFilterChange,
  dateRange,
  onDateRangeChange,
  user,
}: {
  store: Store;
  filter: ActivityFilter;
  onFilterChange: (filter: ActivityFilter) => void;
  dateRange: DateRange;
  onDateRangeChange: (range: DateRange) => void;
  user: User;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const permissions = usePermissions();
  const [sort, setSort] = useState<ActivitySort>("newest");
  const [filtersOpen, setFiltersOpen] = useState(false);
  const [itemPickerOpen, setItemPickerOpen] = useState(false);
  const [search, setSearch] = useState("");
  const [debouncedSearch, setDebouncedSearch] = useState("");
  const today = getBusinessToday();

  // The API does the matching, so wait for a pause in typing before asking.
  useEffect(() => {
    const timer = setTimeout(() => setDebouncedSearch(search.trim()), 300);
    return () => clearTimeout(timer);
  }, [search]);

  // Only holders of movements.read.all can filter or see other operators;
  // everyone else only ever sees their own operations (the API enforces this).
  const canReadAllMovements = permissions.has("movements.read.all");
  const defaultUserId = canReadAllMovements ? ALL_FILTER_VALUE : user.id;
  const effectiveUserId = canReadAllMovements ? filter.userId : user.id;
  const effectiveFilter: ActivityFilter = {
    ...filter,
    userId: effectiveUserId,
  };

  const listQuery = activityListQuery({
    filter: effectiveFilter,
    dateRange,
    sort,
    today,
    query: debouncedSearch,
  });

  const {
    transactions,
    total,
    operationTotal,
    status,
    hasMore,
    isFetching,
    isFetchingMore,
    loadMore,
    retry,
    loadedRows,
    operatorNames,
  } = useActivityMovements(listQuery, true);
  // Names for the loaded rows only; the rows already carry operator names.
  const nameRefs = useMemo(
    () => transactionNameRefs(transactions),
    [transactions],
  );
  const names = useNames(nameRefs);
  const operatorLabel = (userId: string): string | undefined =>
    userId === user.id
      ? localizedName(user, locale)
      : operatorNames.get(userId);
  const loading = status === "loading";
  // A same-query refresh keeps the rows on screen; the spinner only appears
  // when it runs long enough to be worth showing. Filter changes are a new
  // query, so they start from an empty accumulator instead.
  const refreshing = useDelayedLoading(
    isFetching && !loading && !isFetchingMore,
    300,
  );

  const handleFilterPatch = (patch: Partial<ActivityFilter>) => {
    const { userId: _ignored, ...allowed } = patch;
    onFilterChange({ ...filter, ...(!canReadAllMovements ? allowed : patch) });
  };

  const filterFields = useActivityFilterFields({
    store,
    filter: effectiveFilter,
    onFilterChange: handleFilterPatch,
    dateRange,
    onDateRangeChange,
    today,
    showOperators: canReadAllMovements,
    selectedOperatorName: operatorLabel(effectiveUserId),
    allowAllOperators: canReadAllMovements,
    onOpenItemPicker: () => setItemPickerOpen(true),
    enabled: filtersOpen,
  });

  const handleResetAll = () => {
    onFilterChange({ ...defaultActivityFilter, userId: defaultUserId });
    onDateRangeChange({ from: "" });
    setSearch("");
  };

  // Labels for the active filter chips come from the server by id; a filter
  // whose name never resolves keeps its chip with a dash.
  const singleItem = useItem(
    filter.itemIds.length === 1 ? (filter.itemIds[0] ?? "") : "",
  );
  const categories = useCategories();
  const selectedCategory =
    filter.categoryId && filter.categoryId !== ALL_FILTER_VALUE
      ? categories.data?.find((c) => c.id === filter.categoryId)
      : undefined;
  const selectedLocationId =
    filter.locationId && filter.locationId !== ALL_FILTER_VALUE
      ? filter.locationId
      : "";
  const selectedLocation = useLocation(selectedLocationId);
  const selectedReason =
    filter.reasonId && filter.reasonId !== ALL_FILTER_VALUE
      ? store.reasons.find((r) => r.id === filter.reasonId)
      : null;

  const preset = activePreset(dateRange, today);
  const range = effectiveDateRange(dateRange, today);
  const dateIsDefault = preset === "today";

  const filterChips: EntityFilterChip[] = [];

  if (filter.types.length > 0) {
    filterChips.push({
      key: "type",
      label: `${t("filterByType")}: ${filter.types.map((type) => t(type)).join(t("listSeparator"))}`,
      onRemove: () => handleFilterPatch({ types: [] }),
    });
  }

  if (selectedCategory) {
    filterChips.push({
      key: "category",
      label: `${t("categories")}: ${localizedName(selectedCategory, locale)}`,
      onRemove: () => handleFilterPatch({ categoryId: ALL_FILTER_VALUE }),
    });
  }

  if (filter.itemIds.length > 0) {
    filterChips.push({
      key: "item",
      label:
        filter.itemIds.length === 1 && singleItem.data
          ? `${t("filterByItem")}: ${localizedName(singleItem.data, locale)}`
          : `${t("filterByItem")}: ${localizeDigits(String(filter.itemIds.length))} ${countLabel("item", filter.itemIds.length, t)}`,
      onRemove: () => handleFilterPatch({ itemIds: [] }),
    });
  }

  if (selectedLocationId) {
    filterChips.push({
      key: "location",
      label: `${t("filterByLocation")}: ${selectedLocation.data ? localizedName(selectedLocation.data, locale) : "—"}`,
      onRemove: () => handleFilterPatch({ locationId: ALL_FILTER_VALUE }),
    });
  }

  if (selectedReason) {
    filterChips.push({
      key: "reason",
      label: `${t("filterByReason")}: ${localizedName(selectedReason, locale)}`,
      onRemove: () => handleFilterPatch({ reasonId: ALL_FILTER_VALUE }),
    });
  }

  if (canReadAllMovements && effectiveUserId !== defaultUserId) {
    filterChips.push({
      key: "user",
      label: `${t("filterByUser")}: ${operatorLabel(effectiveUserId) ?? "—"}`,
      onRemove: () => handleFilterPatch({ userId: defaultUserId }),
    });
  }

  const showAllTime = () => onDateRangeChange(presetRange("all", today));

  // Only filters the viewer picked count toward the filter badge; the period
  // chip below is always shown so an empty result can be traced to it.
  const activeFilterCount = filterChips.length + (dateIsDefault ? 0 : 1);
  // The default period (no range in the URL means today) is labelled and
  // removed like "show all times", so the chip never hides what is applied.
  filterChips.push({
    key: "date",
    label: `${t("date")}: ${
      dateIsDefault ? t("datePresetToday") : dateRangeLabel(range, locale, t)
    }`,
    onRemove: dateIsDefault
      ? showAllTime
      : () => onDateRangeChange({ from: "" }),
  });

  // A failed request is not an empty ledger: until it succeeds, the header
  // shows a dash instead of counting zero operations.
  // The count lives in the search placeholder; a failed or loading list shows the plain label.
  const searchPlaceholder =
    status === "ready"
      ? t("searchOperationsCount").replace(
          "{n}",
          localizeDigits(String(operationTotal)),
        )
      : t("search");

  const labels: ListLabels = {
    previous: t("paginationPrevious"),
    next: t("paginationNext"),
    page: (page, of) =>
      t("pageOf")
        .replace("{page}", localizeDigits(String(page)))
        .replace("{total}", localizeDigits(String(of))),
    showing: (_from, to, total) =>
      `${t("showingRows")
        .replace("{to}", localizeDigits(String(to)))
        .replace(
          "{total}",
          localizeDigits(String(total)),
        )} ${countLabel("row", total, t)}`,
    loadMore: t("paginationLoadMore"),
  };

  return {
    search,
    setSearch,
    sort,
    setSort,
    setFiltersOpen,
    itemPickerOpen,
    setItemPickerOpen,
    handleFilterPatch,
    handleResetAll,
    showAllTime,
    filterChips,
    filterFields,
    activeFilterCount,
    searchPlaceholder,
    labels,
    listQuery,
    transactions,
    total,
    operationTotal,
    status,
    hasMore,
    loadMore,
    retry,
    loadedRows,
    names,
    operatorLabel,
    loading,
    refreshing,
  };
}
