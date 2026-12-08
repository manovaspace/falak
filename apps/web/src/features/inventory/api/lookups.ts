"use client";

import type { MovementOperator } from "@falak/core/api/generated";
import { useQueries, useQuery, useQueryClient } from "@tanstack/react-query";
import type { Item, NamedEntity } from "../../../lib/store";
import { opsApi } from "../../../shared/api";
import {
  alertCounts,
  type BalanceStatus,
  balanceQuantity,
  balanceStatus,
  type CategoriesLookup,
  chunkIds,
  type EntityLookup,
  LOOKUP_PAGE_SIZE,
  type LookupStatus,
  lookupOutcome,
  NAME_CHUNK_SIZE,
  type NameLookup,
  type NameRefs,
  type OperatorsPageParams,
  type OperatorsPageResult,
  operatorsQuery,
  queryStatus,
  type StockAlerts,
  uniqueIds,
} from "../model/lookups";
import {
  categoryToUi,
  itemToUi,
  locationToUi,
  operatorsToUi,
} from "../model/mappers";
import { lookupKeys } from "./keys";
import { fetchAll } from "./lookups.fetchers";

/** One item by id, mapped to the UI shape. A 404 with `item_not_found` is `missing`. */
export function useItem(id: string, enabled = true): EntityLookup<Item> {
  const result = useQuery({
    queryKey: lookupKeys.item(id),
    queryFn: async () => itemToUi(await opsApi.getItem(id)),
    enabled: enabled && id !== "",
  });
  return {
    data: result.data,
    status: lookupOutcome(result, "item_not_found"),
    retry: () => void result.refetch(),
  };
}

/** One location by id, mapped to the UI shape. A 404 with `location_not_found` is `missing`. */
export function useLocation(
  id: string,
  enabled = true,
): EntityLookup<NamedEntity> {
  const result = useQuery({
    queryKey: lookupKeys.location(id),
    queryFn: async () => locationToUi(await opsApi.getLocation(id)),
    enabled: enabled && id !== "",
  });
  return {
    data: result.data,
    status: lookupOutcome(result, "location_not_found"),
    retry: () => void result.refetch(),
  };
}

/** Every category, paged to completion and mapped with `categoryToUi`. */
export function useCategories(enabled = true): CategoriesLookup {
  const result = useQuery({
    queryKey: lookupKeys.categories,
    queryFn: async () => {
      const all = await fetchAll((page) =>
        opsApi.listCategories({ page, page_size: LOOKUP_PAGE_SIZE }),
      );
      return { items: all.items.map(categoryToUi), complete: all.complete };
    },
    enabled,
  });
  return {
    data: result.data?.items,
    status: queryStatus(result),
    complete: result.data?.complete ?? false,
    retry: () => void result.refetch(),
  };
}

/**
 * Names for the ids on one page of rows. Ids already cached under their
 * by-id key are skipped; the rest load in `ids=` chunks of 100. Each returned
 * row is written to its by-id key, so `useItem` and `useLocation` reuse it.
 */
export function useNames(refs: NameRefs, enabled = true): NameLookup {
  const client = useQueryClient();
  const itemIds = uniqueIds(refs.itemIds);
  const locationIds = uniqueIds(refs.locationIds);
  const missingItems = enabled
    ? itemIds.filter(
        (id) => client.getQueryData(lookupKeys.item(id)) === undefined,
      )
    : [];
  const missingLocations = enabled
    ? locationIds.filter(
        (id) => client.getQueryData(lookupKeys.location(id)) === undefined,
      )
    : [];

  const itemResults = useQueries({
    queries: chunkIds(missingItems.sort(), NAME_CHUNK_SIZE).map((chunk) => ({
      queryKey: lookupKeys.itemNames(chunk),
      queryFn: async () => {
        const page = await opsApi.listItems({
          ids: chunk.join(","),
          page: 1,
          page_size: NAME_CHUNK_SIZE,
        });
        const rows = page.items.map(itemToUi);
        for (const row of rows) {
          client.setQueryData(lookupKeys.item(row.id), row);
        }
        return rows;
      },
    })),
  });

  const locationResults = useQueries({
    queries: chunkIds(missingLocations.sort(), NAME_CHUNK_SIZE).map(
      (chunk) => ({
        queryKey: lookupKeys.locationNames(chunk),
        queryFn: async () => {
          const page = await opsApi.listLocations({
            ids: chunk.join(","),
            page: 1,
            page_size: NAME_CHUNK_SIZE,
          });
          const rows = page.items.map(locationToUi);
          for (const row of rows) {
            client.setQueryData(lookupKeys.location(row.id), row);
          }
          return rows;
        },
      }),
    ),
  });

  const results = [...itemResults, ...locationResults];
  const status: LookupStatus = results.some((result) => result.isError)
    ? "error"
    : results.some((result) => result.isPending)
      ? "loading"
      : "ready";

  return {
    item: (id) => client.getQueryData<Item>(lookupKeys.item(id)),
    location: (id) => client.getQueryData<NamedEntity>(lookupKeys.location(id)),
    status,
  };
}

/**
 * Item counts by status from one `page_size=1` request. Counts are zero until
 * `status` is ready, so gate on it before reading them.
 */
export function useStockAlerts(enabled = true): StockAlerts {
  const result = useQuery({
    queryKey: lookupKeys.alerts,
    queryFn: () => opsApi.listItems({ page: 1, page_size: 1, is_active: true }),
    enabled,
  });
  return {
    ...alertCounts(result.data?.status_counts),
    status: queryStatus(result),
    retry: () => void result.refetch(),
  };
}

/**
 * Stock of one item at one location. No row means zero. Gate on `status`
 * before reading `quantity`: a failed read is `unavailable`, not zero.
 */
export function useBalanceAt(
  itemId: string,
  locationId: string,
  enabled = true,
): { quantity: number; status: BalanceStatus } {
  const result = useQuery({
    queryKey: lookupKeys.balanceAt(itemId, locationId),
    queryFn: async () => {
      const page = await opsApi.listBalances({
        item_id: itemId,
        location_id: locationId,
        page: 1,
        page_size: 1,
      });
      return balanceQuantity(page.items, itemId, locationId);
    },
    enabled: enabled && itemId !== "" && locationId !== "",
  });
  return {
    quantity: result.data ?? 0,
    status: balanceStatus(result),
  };
}

/** One server page of movement operators, searched by the API. */
export function useOperatorsPage(
  params: OperatorsPageParams,
  enabled = true,
): OperatorsPageResult {
  const query = operatorsQuery(params);
  const result = useQuery({
    queryKey: lookupKeys.operatorsPage(query),
    queryFn: () => opsApi.listMovementOperators(query),
    enabled,
    placeholderData: (previous) => previous,
  });
  const items: MovementOperator[] = result.data?.items ?? [];
  return {
    items,
    total: result.data?.total ?? 0,
    status: queryStatus(result),
    isFetching: result.isFetching,
    retry: () => void result.refetch(),
    toUsers: (users) => operatorsToUi(items, users),
  };
}
