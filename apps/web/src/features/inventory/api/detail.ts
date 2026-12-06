"use client";

import { useQuery } from "@tanstack/react-query";
import type { PageSize } from "../../../lib/list";
import { opsApi } from "../../../shared/api";
import type { ItemBalancesPage, LocationOptionsLookup } from "../model/detail";
import { LOOKUP_PAGE_SIZE } from "../model/lookups";
import { locationToUi } from "../model/mappers";
import { detailKeys } from "./keys";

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
