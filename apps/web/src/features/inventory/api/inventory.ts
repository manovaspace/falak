"use client";

import type {
  Item as ApiItem,
  ListItemsData,
  MovementBatchInput,
} from "@falak/core/api/generated";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useCallback, useMemo } from "react";
import {
  type InventoryListState,
  inventoryItemsQuery,
  inventoryLocationsQuery,
  inventoryStatusCounts,
} from "../../../lib/inventory-list";
import { transactionToBatch } from "../../../lib/movements/batch";
import type {
  CatalogEntry,
  CatalogKind,
  InventoryTransaction,
  NamedEntity,
} from "../../../lib/store";
import { opsApi } from "../../../shared/api";
import {
  type InventoryItemsPageResult,
  type InventoryPageResult,
  pageStatus,
} from "../model/inventory";
import {
  categoryInputFromUi,
  itemInputFromUi,
  itemToUi,
  locationInputFromUi,
  locationToUi,
} from "../model/mappers";
import { inventoryKeys } from "./keys";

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
  categoryId?: string,
): InventoryItemsPageResult {
  const params = {
    ...inventoryItemsQuery(state, inStock),
    ...(isActive === undefined ? {} : { is_active: isActive }),
    ...(categoryId ? { category_id: categoryId } : {}),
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
/**
 * One page of the items linked to a category or location. The previous page
 * stays on screen while the next one loads.
 */
export function useLinkedItemsPage(
  params: NonNullable<ListItemsData["query"]>,
) {
  return useQuery({
    queryKey: inventoryKeys.linkedItems(params),
    queryFn: () => opsApi.listItems(params),
    placeholderData: (previous) => previous,
  });
}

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
          if (creating) {
            return opsApi.createCategory(categoryInputFromUi(entry.value));
          }
          const stored = await opsApi.getCategory(entry.value.id);
          return opsApi.updateCategory(
            entry.value.id,
            categoryInputFromUi(entry.value, stored),
          );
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
    (transaction: InventoryTransaction) =>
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
