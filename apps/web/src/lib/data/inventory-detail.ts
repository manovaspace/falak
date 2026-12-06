"use client";

import type { InventoryBalance } from "@falak/core/api/generated";
import { useQuery } from "@tanstack/react-query";
import { opsApi } from "../../shared/api";
import { queryRoots } from "../../shared/query-keys";
import type { PageSize } from "../list";
import type { Item, NamedEntity, StockStatus } from "../store";
import { LOOKUP_PAGE_SIZE } from "./inventory-lookups";
import { locationToUi } from "./mappers";

/**
 * Stock reads for the inventory list and detail screens. Every query key
 * starts with "inventory", so the write invalidation in useInventoryActions
 * refreshes them.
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

/**
 * Maps the API stock status to the badge vocabulary. Undefined stays
 * undefined: the caller shows no badge, never a default.
 */
export function stockBadgeStatus(
  status: Item["stockStatus"],
): StockStatus | undefined {
  switch (status) {
    case "OUT_OF_STOCK":
    case "NEGATIVE_STOCK":
      return "out";
    case "LOW_STOCK":
      return "low";
    case "NORMAL":
      return "ok";
    default:
      return undefined;
  }
}

export interface ItemBalancesPage {
  items: InventoryBalance[];
  /** Item-location pairs on the server, across every page. */
  total: number;
  status: "loading" | "ready" | "error";
  isFetching: boolean;
  retry(): void;
}

/**
 * One server page of an item's stock per location, from `GET /balances`.
 * Rows carry item names but not location names; the screen resolves those
 * with `useNames`.
 */
export function useItemBalancesPage(
  itemId: string,
  page: number,
  size: PageSize,
  enabled: boolean,
): ItemBalancesPage {
  const result = useQuery({
    queryKey: detailKeys.itemBalances(itemId, page, size),
    queryFn: () =>
      // Only locations the item ever moved through; the rest are all zero.
      opsApi.listBalances({
        item_id: itemId,
        has_movements: true,
        page,
        page_size: size,
      }),
    enabled: enabled && itemId !== "",
    placeholderData: (previous) => previous,
  });
  return {
    items: result.data?.items ?? [],
    total: result.data?.total ?? 0,
    status: result.isError
      ? "error"
      : result.data === undefined
        ? "loading"
        : "ready",
    isFetching: result.isFetching,
    retry: () => void result.refetch(),
  };
}

export interface LocationOptionsLookup {
  items: NamedEntity[];
  /** Locations on the server; `items` holds only the first page, in name order. */
  total: number;
  status: "loading" | "ready" | "error";
  retry(): void;
}

/**
 * The first page of locations in name order, for the location filter. The
 * filter menu searches only this page; see the screen notes.
 */
export function useLocationOptions(enabled: boolean): LocationOptionsLookup {
  const result = useQuery({
    queryKey: detailKeys.locationOptions,
    queryFn: () =>
      opsApi.listLocations({
        page: 1,
        page_size: LOOKUP_PAGE_SIZE,
        sort: "name_asc",
      }),
    enabled,
  });
  return {
    items: (result.data?.items ?? []).map(locationToUi),
    total: result.data?.total ?? 0,
    status: result.isError
      ? "error"
      : result.data === undefined
        ? "loading"
        : "ready",
    retry: () => void result.refetch(),
  };
}
