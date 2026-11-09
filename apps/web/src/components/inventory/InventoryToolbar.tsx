"use client";

import type { ItemStatusCounts } from "@falak/core/api/generated";
import { cn } from "@manovaspace/ui";
import { useI18n } from "../../lib/i18n";
import {
  DEFAULT_INVENTORY_STATUS,
  type InventoryItemSort,
  type InventoryListState,
  type InventoryLocationSort,
  type InventoryStatus,
  type InventoryTab,
  withInventoryItemSort,
  withInventoryLocationSort,
  withInventoryStatus,
} from "../../lib/inventory-list";
import Icon from "../Icon";
import ListToolbar, { FilterGroup, type SortOption } from "../ListToolbar";

export function InventoryToolbar({
  tab,
  onTabChange,
  stockVisible,
  searchInput,
  onSearchChange,
  list,
  onListChange,
  filterCounts,
}: {
  tab: InventoryTab;
  onTabChange: (value: string) => void;
  stockVisible: boolean;
  searchInput: string;
  onSearchChange: (value: string) => void;
  list: InventoryListState;
  onListChange: (next: InventoryListState) => void;
  filterCounts: ItemStatusCounts;
}) {
  const { t, localizeDigits } = useI18n();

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

  return (
    <div className="space-y-3">
      {stockVisible && (
        <div className="flex items-center justify-between gap-2">
          <fieldset
            aria-label={t("inventory")}
            className="touch-target-tabs inline-flex items-center rounded-lg border border-border/60 bg-muted/40 p-0.5 text-xs m-0"
          >
            <button
              type="button"
              aria-controls={undefined}
              onClick={() => onTabChange("items")}
              className={cn(
                "inline-flex items-center gap-1.5 rounded-md px-3 py-1.5 font-medium transition-colors cursor-pointer min-h-9",
                tab === "items"
                  ? "bg-background text-foreground font-semibold shadow-xs"
                  : "hover:text-foreground",
              )}
            >
              <Icon name="box" className="size-3.5" />
              <span className="text-xs text-muted-foreground">
                {t("items")}
              </span>
            </button>
            <button
              type="button"
              aria-controls={undefined}
              onClick={() => onTabChange("locations")}
              className={cn(
                "inline-flex items-center gap-1.5 rounded-md px-3 py-1.5 font-medium transition-colors cursor-pointer min-h-9",
                tab === "locations"
                  ? "bg-background text-foreground font-semibold shadow-xs"
                  : "hover:text-foreground",
              )}
            >
              <Icon name="location" className="size-3.5" />
              <span className="text-xs text-muted-foreground">
                {t("locations")}
              </span>
            </button>
          </fieldset>
        </div>
      )}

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
                  activeCount: list.status !== "all" ? 1 : 0,
                  onReset: () => handleFilterChange(DEFAULT_INVENTORY_STATUS),
                  children: (
                    <FilterGroup
                      label={t("status")}
                      options={filters.map((entry) => ({
                        value: entry.id,
                        label: `${entry.label} (${localizeDigits(String(filterCounts[entry.id]))})`,
                      }))}
                      value={list.status}
                      onChange={handleFilterChange}
                    />
                  ),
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
