"use client";

import type {
  Item as ApiItem,
  ItemStatusCounts,
  MovementBatchInput,
} from "@falak/core/api/generated";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useCallback, useMemo } from "react";
import { opsApi } from "../../shared/api";
import { queryRoots } from "../../shared/query-keys";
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
  Transaction,
} from "../store";
import {
  categoryInputFromUi,
  itemInputFromUi,
  itemToUi,
  locationInputFromUi,
  locationToUi,
} from "./mappers";

export const inventoryKeys = {
  all: queryRoots.inventory,
  categories: [...queryRoots.inventory, "categories"] as const,
  locations: [...queryRoots.inventory, "locations"] as const,
  items: [...queryRoots.inventory, "items"] as const,
  balances: [...queryRoots.inventory, "balances"] as const,
  operators: [...queryRoots.inventory, "operators"] as const,
  movements: [...queryRoots.inventory, "movements"] as const,
};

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
 *
 * `isActive` adds `is_active` to the query when it is set. When it is
 * undefined the parameter is omitted, so the server returns both states.
 */
export function useInventoryItemsPage(
  state: InventoryListState,
  enabled: boolean,
  inStock = false,
  isActive?: boolean,
): InventoryItemsPageResult {
  const params = {
    ...inventoryItemsQuery(state, inStock),
    ...(isActive === undefined ? {} : { is_active: isActive }),
  };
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

/**
 * One server page of locations, searched and ordered by the API. `isActive`
 * adds `is_active` only when it is set; when undefined both states come back.
 */
export function useInventoryLocationsPage(
  state: InventoryListState,
  enabled: boolean,
  isActive?: boolean,
): InventoryPageResult<NamedEntity> {
  const params = {
    ...inventoryLocationsQuery(state),
    ...(isActive === undefined ? {} : { is_active: isActive }),
  };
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
 * An item update fetches the stored item by id first, so fields the form does
 * not edit (sku, warn_threshold) are never taken from a list that may be stale.
 */
export function useInventoryActions() {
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
          let siteId = entry.value.siteId;
          if (!siteId && !creating) {
            siteId = (await opsApi.getLocation(entry.value.id)).site_id;
          }
          if (!siteId) {
            const sites = await opsApi.listSites();
            siteId = sites[0]?.id;
          }
          const input = locationInputFromUi(
            entry.value,
            undefined,
            siteId ?? "",
          );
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
