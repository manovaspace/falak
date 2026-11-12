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
import type { NamedEntity } from "../../lib/store";
import ListToolbar, {
  FilterGroup,
  type ListToolbarChip,
  type SortOption,
} from "../ListToolbar";

export function InventoryToolbar({
  tab,
  stockVisible,
  searchInput,
  onSearchChange,
  list,
  onListChange,
  filterCounts,
  locations,
}: {
  tab: InventoryTab;
  stockVisible: boolean;
  searchInput: string;
  onSearchChange: (value: string) => void;
  list: InventoryListState;
  onListChange: (next: InventoryListState) => void;
  filterCounts: ItemStatusCounts;
  locations?: readonly NamedEntity[];
}) {
  const { t, locale, localizeDigits } = useI18n();

  const handleFilterChange = (status: InventoryStatus) => {
    onListChange(withInventoryStatus(list, status));
  };
  const handleItemSortChange = (sort: InventoryItemSort) => {
    onListChange(withInventoryItemSort(list, sort));
  };
  const handleLocationSortChange = (sort: InventoryLocationSort) => {
    onListChange(withInventoryLocationSort(list, sort));
  };

  const filters: { id: InventoryStatus; label: string }[] = [
    { id: "all", label: t("all") },
    { id: "low", label: t("lowStock") },
    { id: "out", label: t("outOfStock") },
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

  const chips: ListToolbarChip[] = [];
  if (list.status !== "all") {
    chips.push({
      id: "status",
      label:
        list.status === "low"
          ? t("lowStock")
          : list.status === "out"
            ? t("outOfStock")
            : list.status,
      onRemove: () => onListChange({ ...list, status: "all", page: 1 }),
    });
  }
  if (list.location) {
    const loc = locations?.find((l) => l.id === list.location);
    chips.push({
      id: "location",
      label: loc ? localized(loc, locale) : list.location,
      onRemove: () =>
        onListChange(withInventoryLocationFilter(list, undefined)),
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
            placeholder: t("searchItems"),
          }}
          sort={{
            options: itemSortOptions,
            value: list.itemSort,
            onChange: handleItemSortChange,
          }}
          filter={
            stockVisible
              ? {
                  activeCount:
                    (list.status !== "all" ? 1 : 0) + (list.location ? 1 : 0),
                  onReset: () =>
                    onListChange({
                      ...list,
                      status: DEFAULT_INVENTORY_STATUS,
                      location: undefined,
                      page: 1,
                    }),
                  children: (
                    <>
                      <FilterGroup
                        label={t("status")}
                        options={filters.map((entry) => ({
                          value: entry.id,
                          label: `${entry.label} (${localizeDigits(String(filterCounts[entry.id]))})`,
                        }))}
                        value={list.status}
                        onChange={handleFilterChange}
                      />
                      {locations && locations.length > 0 && (
                        <FilterGroup
                          label={t("location")}
                          options={[
                            { value: "", label: t("all") },
                            ...locations.map((loc) => ({
                              value: loc.id,
                              label: localized(loc, locale),
                            })),
                          ]}
                          value={list.location ?? ""}
                          onChange={(locId) =>
                            onListChange(
                              withInventoryLocationFilter(
                                list,
                                locId || undefined,
                              ),
                            )
                          }
                        />
                      )}
                    </>
                  ),
                }
              : undefined
          }
          chips={chips.length > 0 ? chips : undefined}
          onClearChips={
            chips.length > 1
              ? () =>
                  onListChange({
                    ...list,
                    status: "all",
                    location: undefined,
                    page: 1,
                  })
              : undefined
          }
        />
      ) : (
        <ListToolbar<InventoryLocationSort>
          id="inventory"
          search={{
            value: searchInput,
            onChange: onSearchChange,
            placeholder: t("searchLocations"),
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
