"use client";

import type {
  InventoryBalance,
  ItemStatusCounts,
  ListMovementOperatorsData,
  MovementOperator,
} from "@falak/core/api/generated";
import { useQueries, useQuery, useQueryClient } from "@tanstack/react-query";
import { OpsApiError, opsApi } from "../../shared/api";
import { queryRoots } from "../../shared/query-keys";
import type { Item, NamedEntity, User } from "../store";
import { categoryToUi, itemToUi, locationToUi, operatorsToUi } from "./mappers";

/**
 * Lookups by id, names for one page of rows, the category reference list,
 * stock alert counts, one item-location balance and the movement operator
 * directory. Every query key starts with "inventory", so the write
 * invalidation in useInventoryActions (inventoryKeys.all) refreshes all of
 * them.
 */

/** Page size for every lookup request; the API caps page_size at 100. */
export const LOOKUP_PAGE_SIZE = 100;
/** Most categories `useCategories` loads before it stops and reports incomplete. */
export const CATEGORY_ROW_CAP = 2000;
/** Ids per `ids=` request. The API accepts at most 100 distinct ids. */
export const NAME_CHUNK_SIZE = 100;

export type OperatorsQuery = NonNullable<ListMovementOperatorsData["query"]>;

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

export type LookupStatus = "loading" | "ready" | "error";
/** A by-id read also reports `missing` when the API answers 404 for that id. */
export type LookupOutcome = LookupStatus | "missing";
export type BalanceStatus = "loading" | "ready" | "unavailable";

export interface EntityLookup<T> {
  data: T | undefined;
  status: LookupOutcome;
  retry(): void;
}

export interface CategoriesLookup {
  data: NamedEntity[] | undefined;
  status: LookupStatus;
  /** False when the list stopped at the row cap or failed before the total was reached. */
  complete: boolean;
  retry(): void;
}

export interface NameRefs {
  itemIds: readonly (string | null | undefined)[];
  locationIds: readonly (string | null | undefined)[];
}

export interface NameLookup {
  item(id: string): Item | undefined;
  location(id: string): NamedEntity | undefined;
  status: LookupStatus;
}

export interface StockAlerts {
  low: number;
  out: number;
  total: number;
  status: LookupStatus;
}

export interface OperatorsPageParams {
  q: string;
  page: number;
  pageSize: number;
}

export interface OperatorsPageResult {
  items: MovementOperator[];
  total: number;
  status: LookupStatus;
  isFetching: boolean;
  retry(): void;
  /** Maps the operators not already in `users` to UI users. */
  toUsers(users: User[]): User[];
}

/** Minimal query state the pure status helpers read from a TanStack result. */
export type QueryState = {
  isError: boolean;
  error: unknown;
  data: unknown;
};

/** Distinct, non-empty ids in first-seen order. */
export function uniqueIds(
  ids: readonly (string | null | undefined)[],
): string[] {
  const seen = new Set<string>();
  for (const id of ids) {
    if (id) seen.add(id);
  }
  return [...seen];
}

/** Splits ids into consecutive chunks of at most `size`. */
export function chunkIds(ids: readonly string[], size: number): string[][] {
  if (!Number.isInteger(size) || size < 1) {
    throw new RangeError(`chunk size must be a positive integer, got ${size}`);
  }
  const chunks: string[][] = [];
  for (let start = 0; start < ids.length; start += size) {
    chunks.push(ids.slice(start, start + size));
  }
  return chunks;
}

/**
 * Reads pages in order until the server's `total` is reached. Stops early and
 * reports `complete: false` when a page comes back empty before the total, or
 * once `rowCap` rows are loaded while more remain. Never silently capped.
 */
export async function fetchAll<T>(
  fetchPage: (page: number) => Promise<{ items: T[]; total: number }>,
  rowCap = CATEGORY_ROW_CAP,
): Promise<{ items: T[]; complete: boolean }> {
  const items: T[] = [];
  for (let page = 1; ; page += 1) {
    const result = await fetchPage(page);
    items.push(...result.items);
    if (items.length >= result.total) return { items, complete: true };
    if (result.items.length === 0) return { items, complete: false };
    if (items.length >= rowCap) return { items, complete: false };
  }
}

/** Status of a query with no special error handling. */
export function queryStatus(state: QueryState): LookupStatus {
  if (state.isError) return "error";
  return state.data === undefined ? "loading" : "ready";
}

/**
 * Status of a by-id read. A 404 whose envelope code is `missingCode` is
 * `missing`; every other failure is `error`.
 */
export function lookupOutcome(
  state: QueryState,
  missingCode?: string,
): LookupOutcome {
  if (
    state.isError &&
    missingCode !== undefined &&
    isMissingError(state.error, missingCode)
  ) {
    return "missing";
  }
  return queryStatus(state);
}

function isMissingError(error: unknown, code: string): boolean {
  return (
    error instanceof OpsApiError && error.status === 404 && error.code === code
  );
}

/** Balance read status. Any failure, including 403, is `unavailable`, never zero. */
export function balanceStatus(state: QueryState): BalanceStatus {
  if (state.isError) return "unavailable";
  return state.data === undefined ? "loading" : "ready";
}

/** Quantity for one item-location pair; a missing row is zero stock. */
export function balanceQuantity(
  rows: readonly InventoryBalance[],
  itemId: string,
  locationId: string,
): number {
  const row = rows.find(
    (candidate) =>
      candidate.item_id === itemId && candidate.location_id === locationId,
  );
  return row?.current_stock ?? 0;
}

/** Low, out and their total from the server's status counts. */
export function alertCounts(
  statusCounts: Pick<ItemStatusCounts, "low" | "out"> | undefined,
): { low: number; out: number; total: number } {
  const low = statusCounts?.low ?? 0;
  const out = statusCounts?.out ?? 0;
  return { low, out, total: low + out };
}

/** Wire query for one operators page; a blank search is omitted. */
export function operatorsQuery(params: OperatorsPageParams): OperatorsQuery {
  const q = params.q.trim();
  return {
    page: params.page,
    page_size: params.pageSize,
    ...(q ? { q } : {}),
  };
}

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
