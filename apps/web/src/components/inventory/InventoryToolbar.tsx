"use client";

import type { ItemStatusCounts } from "@falak/core/api/generated";
import type { FilterPillGroup } from "@manovaspace/ui";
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
import type { NamedEntity } from "../../lib/store";
import ListToolbar, { type SortOption } from "../ListToolbar";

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

  // "all" is the status pill's allLabel (no value), so it is not an option.
  const statusOptions: { value: InventoryStatus; label: string }[] = [
    { value: "low", label: t("lowStock") },
    { value: "out", label: t("outOfStock") },
  ];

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

  const pillGroups: FilterPillGroup[] = [
    {
      kind: "toggle",
      id: "status",
      label: t("status"),
      options: statusOptions.map((entry) => ({
        value: entry.value,
        label: `${entry.label} (${localizeDigits(String(filterCounts[entry.value]))})`,
      })),
      allLabel: `${t("all")} (${localizeDigits(String(filterCounts.all))})`,
      value: list.status === "all" ? null : list.status,
      onChange: (value) => {
        const status =
          statusOptions.find((entry) => entry.value === value)?.value ??
          DEFAULT_INVENTORY_STATUS;
        handleFilterChange(status);
      },
    },
  ];
  if (locations && locations.length > 0) {
    pillGroups.push({
      kind: "menu",
      id: "location",
      label: t("location"),
      options: locations.map((loc) => ({
        value: loc.id,
        label: localized(loc, locale),
      })),
      value: list.location ?? null,
      onChange: (value) =>
        onListChange(withInventoryLocationFilter(list, value ?? undefined)),
      allLabel: t("all"),
      searchPlaceholder: t("search"),
    });
  }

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
          pills={
            stockVisible
              ? {
                  "aria-label": t("filters"),
                  groups: pillGroups,
                  onClearAll: () =>
                    onListChange({
                      ...list,
                      status: DEFAULT_INVENTORY_STATUS,
                      location: undefined,
                      page: 1,
                    }),
                }
              : undefined
          }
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
