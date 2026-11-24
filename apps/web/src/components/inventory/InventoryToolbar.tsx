"use client";

import type { ItemStatusCounts } from "@falak/core/api/generated";
import { useI18n } from "../../lib/i18n";
import {
  DEFAULT_INVENTORY_STATUS,
  type InventoryItemSort,
  type InventoryListState,
  type InventoryLocationSort,
  type InventoryStatus,
  type InventoryTab,
  withInventoryItemSort,
  withInventoryLocationFilter,
  withInventoryLocationSort,
  withInventoryStatus,
} from "../../lib/inventory-list";
import { localized } from "../../lib/inventory-view";
import { type FieldOption, singleField } from "../../lib/list/filter-fields";
import type { NamedEntity } from "../../lib/store";
import ListToolbar, {
  type ListToolbarChip,
  type SortOption,
} from "../ListToolbar";

/** Location filter value for every location (the sheet's no-value row). */
const ALL_LOCATIONS = "all";

export function InventoryToolbar({
  tab,
  stockVisible,
  searchInput,
  onSearchChange,
  list,
  onListChange,
  filterCounts,
  locations,
  total,
}: {
  tab: InventoryTab;
  stockVisible: boolean;
  searchInput: string;
  onSearchChange: (value: string) => void;
  list: InventoryListState;
  onListChange: (next: InventoryListState) => void;
  filterCounts: ItemStatusCounts;
  locations?: readonly NamedEntity[];
  /** Filtered total of the active tab; undefined while loading or failed. */
  total?: number;
}) {
  const { t, locale, localizeDigits } = useI18n();
  // The count lives in the search placeholder; loading and failed fall back to the plain label.
  const countOf = (countKey: "searchItemsCount" | "searchLocationsCount") =>
    total === undefined
      ? undefined
      : t(countKey).replace("{n}", localizeDigits(String(total)));
  const itemPlaceholder = countOf("searchItemsCount") ?? t("searchItems");
  const locationPlaceholder =
    countOf("searchLocationsCount") ?? t("searchLocations");

  const handleFilterChange = (status: InventoryStatus) => {
    onListChange(withInventoryStatus(list, status));
  };
  const handleItemSortChange = (sort: InventoryItemSort) => {
    onListChange(withInventoryItemSort(list, sort));
  };
  const handleLocationSortChange = (sort: InventoryLocationSort) => {
    onListChange(withInventoryLocationSort(list, sort));
  };

  // Sort keys are the generated API values, so the control sends exactly what
  // the server expects without a translation table.
  const itemSortOptions: SortOption<InventoryItemSort>[] = [
    { value: "name_asc", label: t("sortNameAsc") },
    { value: "name_desc", label: t("sortNameDesc") },
  ];
  if (stockVisible) {
    itemSortOptions.push(
      { value: "stock_asc", label: t("sortStockLow") },
      { value: "stock_desc", label: t("sortStockHigh") },
    );
  }
  const locationSortOptions: SortOption<InventoryLocationSort>[] = [
    { value: "name_asc", label: t("sortNameAsc") },
    { value: "name_desc", label: t("sortNameDesc") },
    { value: "items_asc", label: t("sortItemsLow") },
    { value: "items_desc", label: t("sortItemsHigh") },
  ];

  // The status field: "all" is its no-value row, the counts ride on the labels.
  const statusFilterOptions: FieldOption<InventoryStatus>[] = [
    {
      value: DEFAULT_INVENTORY_STATUS,
      label: `${t("all")} (${localizeDigits(String(filterCounts.all))})`,
    },
    {
      value: "low",
      label: `${t("lowStock")} (${localizeDigits(String(filterCounts.low))})`,
    },
    {
      value: "out",
      label: `${t("outOfStock")} (${localizeDigits(String(filterCounts.out))})`,
    },
  ];
  const locationFilterOptions: FieldOption<string>[] = [
    { value: ALL_LOCATIONS, label: t("all") },
    ...(locations ?? []).map((loc) => ({
      value: loc.id,
      label: localized(loc, locale),
    })),
  ];
  // Chips carry the plain label, without the count.
  const statusLabel = list.status === "low" ? t("lowStock") : t("outOfStock");
  const locationLabel = list.location
    ? (locations ?? []).find((loc) => loc.id === list.location)
    : undefined;

  const activeCount =
    (list.status === DEFAULT_INVENTORY_STATUS ? 0 : 1) +
    (list.location ? 1 : 0);
  // One chip per active filter; a chip removes only its own filter.
  const chips: ListToolbarChip[] = [];
  if (list.status !== DEFAULT_INVENTORY_STATUS) {
    chips.push({
      id: "status",
      label: statusLabel,
      onRemove: () => handleFilterChange(DEFAULT_INVENTORY_STATUS),
    });
  }
  if (list.location) {
    chips.push({
      id: "location",
      label: locationLabel ? localized(locationLabel, locale) : t("location"),
      onRemove: () =>
        onListChange(withInventoryLocationFilter(list, undefined)),
    });
  }

  const itemFilter = {
    activeCount,
    onReset: () =>
      onListChange({
        ...list,
        status: DEFAULT_INVENTORY_STATUS,
        location: undefined,
        page: 1,
      }),
    resultCount: total,
    fields: [
      singleField<InventoryStatus>({
        id: "status",
        label: t("status"),
        options: statusFilterOptions,
        value: list.status,
        allValue: DEFAULT_INVENTORY_STATUS,
        onChange: handleFilterChange,
      }),
      // The location row is shown only when the org has locations.
      ...(locations && locations.length > 0
        ? [
            singleField<string>({
              id: "location",
              label: t("location"),
              options: locationFilterOptions,
              value: list.location ?? ALL_LOCATIONS,
              allValue: ALL_LOCATIONS,
              search: { placeholder: t("search") },
              onChange: (location) =>
                onListChange(
                  withInventoryLocationFilter(
                    list,
                    location === ALL_LOCATIONS ? undefined : location,
                  ),
                ),
            }),
          ]
        : []),
    ],
  };

  return (
    <div>
      {/* touch-target-tabs: removed in module navigation redesign; Locations is now a top-level section */}
      {tab === "items" ? (
        <ListToolbar<InventoryItemSort>
          id="inventory"
          search={{
            value: searchInput,
            onChange: onSearchChange,
            placeholder: itemPlaceholder,
          }}
          sort={{
            options: itemSortOptions,
            value: list.itemSort,
            onChange: handleItemSortChange,
          }}
          filter={stockVisible ? itemFilter : undefined}
          chips={stockVisible ? chips : undefined}
          variant="framed"
        />
      ) : (
        <ListToolbar<InventoryLocationSort>
          id="inventory"
          search={{
            value: searchInput,
            onChange: onSearchChange,
            placeholder: locationPlaceholder,
          }}
          sort={{
            options: locationSortOptions,
            value: list.locationSort,
            onChange: handleLocationSortChange,
          }}
        />
      )}
    </div>
  );
}
