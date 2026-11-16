"use client";

import type {
  Item as ApiItem,
  InventoryBalance,
  ItemStatusCounts,
  MovementBatchInput,
  MovementOperator,
} from "@falak/core/api/generated";
import {
  useMutation,
  useQueries,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { useCallback, useMemo } from "react";
import { opsApi } from "../api";
import {
  type InventoryListState,
  inventoryItemsQuery,
  inventoryLocationsQuery,
  inventoryStatusCounts,
} from "../inventory-list";
import { transactionToBatch } from "../movements/batch";
import type {
  CatalogEntry,
  CatalogKind,
  Item,
  NamedEntity,
  Store,
  Transaction,
  User,
} from "../store";
import {
  balancesToUi,
  categoryInputFromUi,
  categoryToUi,
  itemInputFromUi,
  itemToUi,
  locationInputFromUi,
  locationToUi,
  operatorsToUi,
  wasteReasons,
} from "./mappers";

const PAGE_SIZE = 100;
// Balances are capped for now; server-side filtering is a follow-up.
const MAX_PAGES = { catalog: 10, balances: 30, operators: 10 };

type Page<T> = { items: T[]; total: number };

export type CollectedRows<T> = { items: T[]; truncated: boolean };

/**
 * Loads pages in order until the server's total is reached, an empty page
 * comes back, or `maxPages` is spent. `truncated` is true only when the cap
 * stopped the loop while the last page reported more rows than were loaded.
 */
export async function collectPages<T>(
  fetchPage: (page: number) => Promise<Page<T>>,
  maxPages: number,
): Promise<CollectedRows<T>> {
  const items: T[] = [];
  let total = 0;
  for (let page = 1; page <= maxPages; page += 1) {
    const result = await fetchPage(page);
    total = result.total;
    items.push(...result.items);
    if (items.length >= total || result.items.length === 0) {
      return { items, truncated: false };
    }
  }
  return { items, truncated: items.length < total };
}

const query = (page: number) => ({ page, page_size: PAGE_SIZE });

export const inventoryKeys = {
  all: ["inventory"] as const,
  categories: ["inventory", "categories"] as const,
  locations: ["inventory", "locations"] as const,
  items: ["inventory", "items"] as const,
  balances: ["inventory", "balances"] as const,
  sourceBalances: (locationId: string) =>
    ["inventory", "balances", "source", locationId] as const,
  operators: ["inventory", "operators"] as const,
  movements: ["inventory", "movements"] as const,
};

export type InventoryData = Pick<
  Store,
  "items" | "categories" | "locations" | "reasons" | "balances"
> & { operators: (users: User[]) => User[] };

export type InventoryStatus = "disabled" | "loading" | "ready" | "error";

/**
 * Reads the catalog, balances and operator directory. History is not loaded
 * here; each screen reads the ledger rows it shows. Every list refreshes after
 * a write.
 */
export function useInventoryData(
  enabled: boolean,
  permissions: ReadonlySet<string>,
) {
  // Balances are a separate permission; roles without it still work with the
  // catalog and their own movements, and the server enforces stock limits.
  const canReadBalances = permissions.has("inventory.balance.read");
  const results = useQueries({
    queries: [
      {
        queryKey: inventoryKeys.categories,
        queryFn: () =>
          collectPages(
            (page) => opsApi.listCategories(query(page)),
            MAX_PAGES.catalog,
          ),
        enabled,
      },
      {
        queryKey: inventoryKeys.locations,
        queryFn: () =>
          collectPages(
            (page) => opsApi.listLocations(query(page)),
            MAX_PAGES.catalog,
          ),
        enabled,
      },
      {
        queryKey: inventoryKeys.items,
        queryFn: () =>
          collectPages(
            (page) => opsApi.listItems(query(page)),
            MAX_PAGES.catalog,
          ),
        enabled,
      },
      {
        queryKey: inventoryKeys.balances,
        // Pairs without ledger rows have zero stock, and balancesToUi reads a
        // missing key as zero, so only pairs that have movements are fetched.
        queryFn: () =>
          collectPages(
            (page) =>
              opsApi.listBalances({ ...query(page), has_movements: true }),
            MAX_PAGES.balances,
          ),
        enabled: enabled && canReadBalances,
      },
      {
        queryKey: inventoryKeys.operators,
        queryFn: () =>
          collectPages(
            (page) => opsApi.listMovementOperators(query(page)),
            MAX_PAGES.operators,
          ),
        enabled,
      },
    ],
  });
  const [categories, locations, items, balances, operators] = results;

  const required = results.filter((_, index) => index !== 3 || canReadBalances);
  const status: InventoryStatus = !enabled
    ? "disabled"
    : required.some((result) => result.isError)
      ? "error"
      : required.every((result) => result.isSuccess)
        ? "ready"
        : "loading";

  const data = useMemo<InventoryData>(() => {
    const operatorRows = (operators?.data?.items ?? []) as MovementOperator[];
    return {
      categories: (categories?.data?.items ?? []).map(categoryToUi),
      locations: (locations?.data?.items ?? []).map(locationToUi),
      items: ((items?.data?.items ?? []) as ApiItem[]).map(itemToUi),
      balances: balancesToUi(
        (balances?.data?.items ?? []) as InventoryBalance[],
      ),
      reasons: wasteReasons(),
      operators: (users) => operatorsToUi(operatorRows, users),
    };
  }, [
    categories?.data,
    locations?.data,
    items?.data,
    balances?.data,
    operators?.data,
  ]);

  // Any capped query means the stock, alerts or pickers miss rows.
  const truncated = results.some((result) => result.data?.truncated === true);

  const refetch = useCallback(() => {
    for (const result of results) void result.refetch();
  }, [results]);

  return {
    data,
    status,
    refetch,
    truncated,
    canReadBalances,
    apiItems: items?.data?.items as ApiItem[] | undefined,
  };
}

/** Whether the balances a screen needs are known, absent, or still loading. */
export type SourceBalancesStatus = "ready" | "loading" | "unavailable";
/**
 * Balances for one location. Roles without inventory.balance.read may read the
 * location a movement leaves from, which is the only stock their flow needs;
 * the store's own balance map stays empty for them.
 */
export function useSourceBalances(locationId: string, enabled: boolean) {
  const result = useQuery({
    queryKey: inventoryKeys.sourceBalances(locationId),
    queryFn: () =>
      collectPages(
        (page) =>
          opsApi.listBalances({
            ...query(page),
            location_id: locationId,
            has_movements: true,
          }),
        MAX_PAGES.balances,
      ),
    enabled: enabled && Boolean(locationId),
  });

  const status: SourceBalancesStatus =
    !enabled || !locationId
      ? "ready"
      : result.isError
        ? "unavailable"
        : result.isSuccess
          ? "ready"
          : "loading";

  const balances = useMemo(
    () => balancesToUi((result.data?.items ?? []) as InventoryBalance[]),
    [result.data],
  );

  return { balances, status };
}

export type InventoryPageStatus = "loading" | "ready" | "error";

export interface InventoryPageResult<T> {
  items: T[];
  /** Matching rows on the server across every page, not the loaded slice. */
  total: number;
  status: InventoryPageStatus;
  isFetching: boolean;
  retry(): void;
}

export interface InventoryItemsPageResult extends InventoryPageResult<Item> {
  /**
   * Server chip totals for the current search and category filters. They
   * ignore the status filter and page bounds, so they never collapse to the
   * loaded rows.
   */
  statusCounts: ItemStatusCounts;
}

function pageStatus(isError: boolean, hasData: boolean): InventoryPageStatus {
  if (isError) return "error";
  return hasData ? "ready" : "loading";
}

/**
 * One server page of the item catalog. Search, status, sort and paging happen
 * in SQL so the count stays true past the first page; balances are joined by
 * the screen for these rows only, never fetched as a dump here.
 */
export function useInventoryItemsPage(
  state: InventoryListState,
  enabled: boolean,
  inStock = false,
): InventoryItemsPageResult {
  const params = inventoryItemsQuery(state, inStock);
  const result = useQuery({
    queryKey: [...inventoryKeys.items, "page", params],
    queryFn: () => opsApi.listItems(params),
    enabled,
    placeholderData: (previous) => previous,
  });
  const items = useMemo(
    () => ((result.data?.items ?? []) as ApiItem[]).map(itemToUi),
    [result.data],
  );

  return {
    items,
    total: result.data?.total ?? 0,
    statusCounts: inventoryStatusCounts(result.data),
    status: pageStatus(result.isError, Boolean(result.data)),
    isFetching: result.isFetching,
    retry: () => void result.refetch(),
  };
}

/** One server page of locations, searched and ordered by the API. */
export function useInventoryLocationsPage(
  state: InventoryListState,
  enabled: boolean,
): InventoryPageResult<NamedEntity> {
  const params = inventoryLocationsQuery(state);
  const result = useQuery({
    queryKey: [...inventoryKeys.locations, "page", params],
    queryFn: () => opsApi.listLocations(params),
    enabled,
    placeholderData: (previous) => previous,
  });
  const items = useMemo(
    () => (result.data?.items ?? []).map(locationToUi),
    [result.data],
  );

  return {
    items,
    total: result.data?.total ?? 0,
    status: pageStatus(result.isError, Boolean(result.data)),
    isFetching: result.isFetching,
    retry: () => void result.refetch(),
  };
}

/**
 * Writes that change inventory; each refreshes the read model on success.
 * `_apiItems` is accepted for the store's existing call and is not read: an
 * item update fetches the stored item by id first, so fields the form does not
 * edit (sku, warn_threshold) never come from a truncated or stale preload.
 */
export function useInventoryActions(_apiItems?: ApiItem[] | undefined) {
  const client = useQueryClient();
  const refresh = () =>
    client.invalidateQueries({ queryKey: inventoryKeys.all });

  const record = useMutation({
    mutationFn: (batch: MovementBatchInput) =>
      opsApi.recordMovementBatch(batch),
    onSuccess: refresh,
  });

  const saveEntry = useMutation({
    mutationFn: async ({
      entry,
      creating,
    }: {
      entry: CatalogEntry;
      creating: boolean;
    }) => {
      switch (entry.kind) {
        case "items": {
          if (creating) {
            return opsApi.createItem(itemInputFromUi(entry.value));
          }
          const stored = await opsApi.getItem(entry.value.id);
          return opsApi.updateItem(
            entry.value.id,
            itemInputFromUi(entry.value, stored),
          );
        }
        case "categories": {
          const input = categoryInputFromUi(entry.value);
          return creating
            ? opsApi.createCategory(input)
            : opsApi.updateCategory(entry.value.id, input);
        }
        case "locations": {
          const input = locationInputFromUi(entry.value);
          return creating
            ? opsApi.createLocation(input)
            : opsApi.updateLocation(entry.value.id, input);
        }
        case "reasons":
          throw new Error("waste reasons are fixed and cannot be edited");
      }
    },
    onSuccess: refresh,
  });

  const setActive = useMutation({
    mutationFn: async ({
      kind,
      id,
      active,
    }: {
      kind: CatalogKind;
      id: string;
      active: boolean;
    }) => {
      switch (kind) {
        case "items":
          return opsApi.setItemActive(id, active);
        case "categories":
          return opsApi.setCategoryActive(id, active);
        case "locations":
          return opsApi.setLocationActive(id, active);
        case "reasons":
          throw new Error("waste reasons are fixed and cannot be changed");
      }
    },
    onSuccess: refresh,
  });

  const recordTransaction = useCallback(
    (transaction: Transaction) =>
      record.mutateAsync(transactionToBatch(transaction)).then(() => undefined),
    [record],
  );

  const adjustBalance = useCallback(
    (requestId: string, itemId: string, locationId: string, actual: number) =>
      record
        .mutateAsync({
          request_id: requestId,
          action: "adjust",
          entries: [
            {
              item_id: itemId,
              location_id: locationId,
              physical_count: actual,
            },
          ],
        })
        .then(() => undefined),
    [record],
  );

  return {
    recordTransaction,
    adjustBalance,
    saveEntry: (entry: CatalogEntry, creating: boolean) =>
      saveEntry.mutateAsync({ entry, creating }).then(() => undefined),
    setActive: (kind: CatalogKind, id: string, active: boolean) =>
      setActive.mutateAsync({ kind, id, active }).then(() => undefined),
  };
}

export type { Item, NamedEntity };
