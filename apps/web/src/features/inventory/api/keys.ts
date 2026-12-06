import type { ListItemsData } from "@falak/core/api/generated";
import type { PageSize } from "../../../lib/list";
import { queryRoots } from "../../../shared/query-keys";
import type { ActivityServerParams } from "../model/activity";
import type { OperatorsQuery } from "../model/lookups";

export const inventoryKeys = {
  all: queryRoots.inventory,
  categories: [...queryRoots.inventory, "categories"] as const,
  locations: [...queryRoots.inventory, "locations"] as const,
  items: [...queryRoots.inventory, "items"] as const,
  balances: [...queryRoots.inventory, "balances"] as const,
  operators: [...queryRoots.inventory, "operators"] as const,
  movements: [...queryRoots.inventory, "movements"] as const,
  /** One page of the items linked to a category or location. */
  linkedItems: (params: NonNullable<ListItemsData["query"]>) =>
    [...queryRoots.inventory, "items", "linked", params] as const,
};

/**
 * Stock reads for the detail screens. Every key starts with the inventory
 * root, so the write invalidation in useInventoryActions refreshes them.
 */
export const detailKeys = {
  itemBalances: (itemId: string, page: number, size: PageSize) =>
    [
      ...queryRoots.inventory,
      "detail",
      "item-balances",
      itemId,
      page,
      size,
    ] as const,
  locationOptions: [
    ...queryRoots.inventory,
    "detail",
    "location-options",
  ] as const,
};

export const lookupKeys = {
  item: (id: string) =>
    [...queryRoots.inventory, "lookup", "item", id] as const,
  location: (id: string) =>
    [...queryRoots.inventory, "lookup", "location", id] as const,
  category: (id: string) =>
    [...queryRoots.inventory, "lookup", "category", id] as const,
  categories: [...queryRoots.inventory, "lookup", "categories"] as const,
  alerts: [...queryRoots.inventory, "lookup", "alerts"] as const,
  balanceAt: (itemId: string, locationId: string) =>
    [...queryRoots.inventory, "lookup", "balance", itemId, locationId] as const,
  operatorsPage: (params: OperatorsQuery) =>
    [...queryRoots.inventory, "lookup", "operators", params] as const,
  itemNames: (ids: readonly string[]) =>
    [
      ...queryRoots.inventory,
      "lookup",
      "names",
      "items",
      ids.join(","),
    ] as const,
  locationNames: (ids: readonly string[]) =>
    [
      ...queryRoots.inventory,
      "lookup",
      "names",
      "locations",
      ids.join(","),
    ] as const,
};

/** One infinite-query key per server parameter set; a filter change is a new key. */
export function activityQueryKey(
  params: ActivityServerParams,
): readonly unknown[] {
  return [...inventoryKeys.movements, "activity", params];
}
