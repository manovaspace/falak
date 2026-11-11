"use client";

import type { ItemStatusCounts } from "@falak/core/api/generated";
import { Button } from "@manovaspace/ui";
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
import Icon from "../Icon";
import ListToolbar, { FilterGroup, type SortOption } from "../ListToolbar";

export function InventoryToolbar({
  tab,
  stockVisible,
  searchInput,
  onSearchChange,
  list,
  onListChange,
  filterCounts,
  locations,
  canManageCatalog,
  onAddItem,
}: {
  tab: InventoryTab;
  stockVisible: boolean;
  searchInput: string;
  onSearchChange: (value: string) => void;
  list: InventoryListState;
  onListChange: (next: InventoryListState) => void;
  filterCounts: ItemStatusCounts;
  locations?: readonly NamedEntity[];
  canManageCatalog?: boolean;
  onAddItem?: () => void;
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

  return (
    <div className="space-y-2">
      {/* touch-target-tabs: removed in module navigation redesign; Locations is now a top-level section */}
      <div className="flex items-center gap-2">
        <div className="min-w-0 flex-1">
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
                        (list.status !== "all" ? 1 : 0) +
                        (list.location ? 1 : 0),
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

        {tab === "items" && canManageCatalog && onAddItem && (
          <Button
            size="sm"
            className="hidden sm:inline-flex touch-target gap-1.5 cursor-pointer text-xs font-semibold shrink-0"
            onClick={onAddItem}
          >
            <Icon name="plus" />
            <span>{t("addItem")}</span>
          </Button>
        )}
      </div>

      {(list.status !== "all" || list.location) && (
        <div className="flex flex-wrap items-center gap-1.5 pt-0.5">
          {list.status !== "all" && (
            <span className="inline-flex items-center gap-1 rounded-full border border-border bg-card px-2.5 py-1 text-xs font-medium text-foreground">
              <span>
                {list.status === "low"
                  ? t("lowStock")
                  : list.status === "out"
                    ? t("outOfStock")
                    : list.status}
              </span>
              <button
                type="button"
                aria-label={t("clearFilter")}
                className="cursor-pointer rounded-full p-0.5 hover:bg-muted focus-visible:outline-2 focus-visible:outline-primary"
                onClick={() =>
                  onListChange({ ...list, status: "all", page: 1 })
                }
              >
                <Icon
                  name="close"
                  className="size-3 text-muted-foreground hover:text-foreground"
                />
              </button>
            </span>
          )}
          {list.location && (
            <span className="inline-flex items-center gap-1 rounded-full border border-border bg-card px-2.5 py-1 text-xs font-medium text-foreground">
              <span>
                {locations?.find((l) => l.id === list.location)
                  ? localized(
                      locations.find((l) => l.id === list.location)!,
                      locale,
                    )
                  : list.location}
              </span>
              <button
                type="button"
                aria-label={t("clearFilter")}
                className="cursor-pointer rounded-full p-0.5 hover:bg-muted focus-visible:outline-2 focus-visible:outline-primary"
                onClick={() =>
                  onListChange(withInventoryLocationFilter(list, undefined))
                }
              >
                <Icon
                  name="close"
                  className="size-3 text-muted-foreground hover:text-foreground"
                />
              </button>
            </span>
          )}
        </div>
      )}
    </div>
  );
}
