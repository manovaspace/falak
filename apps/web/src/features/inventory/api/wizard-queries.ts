"use client";

import type { Item as ApiItem } from "@falak/core/api/generated";
import { useQueries, useQuery } from "@tanstack/react-query";
import { useMemo } from "react";
import {
  type InventoryItemsQuery,
  inventoryItemsQuery,
} from "../../../lib/inventory-list";
import type { ItemPickerRequest } from "../../../lib/item-picker";
import type { Item } from "../../../lib/store";
import { opsApi } from "../../../shared/api";
import { chunkIds, NAME_CHUNK_SIZE, uniqueIds } from "../model/lookups";
import { itemToUi } from "../model/mappers";
import { inventoryKeys } from "./keys";

/**
 * Item reads for the movement and adjust wizards. The item picker's list is
 * the server page for one request; the selected-items read gives the names
 * and the stock at the source for the items already chosen.
 */

export interface WizardItemsPage {
  items: Item[];
  /** Matching rows across every page, not the loaded page. */
  total: number;
  status: "loading" | "ready" | "error";
  isFetching: boolean;
  retry(): void;
}

/**
 * One server page of items for an item picker. Category and the active-only
 * flag are added here; the shared list params (search, paging, sort, stock,
 * location) come from `inventoryItemsQuery`.
 */
export function useWizardItemsPage(
  request: ItemPickerRequest,
  enabled = true,
): WizardItemsPage {
  const params: InventoryItemsQuery = {
    ...inventoryItemsQuery(request.state, request.inStock),
    ...(request.category ? { category_id: request.category } : {}),
    ...(request.activeOnly ? { is_active: true } : {}),
    ...(request.stockLocationId
      ? { stock_location_id: request.stockLocationId }
      : {}),
  };
  const result = useQuery({
    queryKey: [...inventoryKeys.items, "wizard", params],
    queryFn: () => opsApi.listItems(params),
    enabled,
    placeholderData: (previous) => previous,
  });
  const items = useMemo(
    () => ((result.data?.items ?? []) as ApiItem[]).map(itemToUi),
    [result.data],
  );
  const status = result.isError ? "error" : result.data ? "ready" : "loading";
  return {
    items,
    total: result.data?.total ?? 0,
    status,
    isFetching: result.isFetching,
    retry: () => void result.refetch(),
  };
}

export interface SelectedItems {
  /** The item by id, or undefined until its read lands. */
  item(id: string): Item | undefined;
  /**
   * Stock at the location the read was made for. Undefined when the server
   * omits it (no balance read); never read it as zero.
   */
  stock(id: string): number | undefined;
  status: "loading" | "ready" | "error";
  retry(): void;
}

/**
 * Names and stock at `locationId` for the items already chosen, read by id in
 * chunks of 100. Without a location the stock is the caller's readable total.
 */
export function useSelectedItemsAt(
  itemIds: readonly string[],
  locationId?: string,
): SelectedItems {
  const chunks = chunkIds(uniqueIds(itemIds).sort(), NAME_CHUNK_SIZE);
  const results = useQueries({
    queries: chunks.map((chunk) => ({
      queryKey: [
        ...inventoryKeys.items,
        "selected",
        locationId ?? "",
        chunk.join(","),
      ],
      queryFn: async () => {
        const page = await opsApi.listItems({
          ids: chunk.join(","),
          ...(locationId ? { location_id: locationId } : {}),
          page: 1,
          page_size: NAME_CHUNK_SIZE,
        });
        return ((page.items ?? []) as ApiItem[]).map(itemToUi);
      },
    })),
  });

  const byId = new Map<string, Item>();
  for (const result of results) {
    for (const item of result.data ?? []) byId.set(item.id, item);
  }
  const status = results.some((result) => result.isError)
    ? "error"
    : results.some((result) => result.isPending)
      ? "loading"
      : "ready";

  return {
    item: (id) => byId.get(id),
    stock: (id) => byId.get(id)?.stock,
    status,
    retry: () => {
      for (const result of results) void result.refetch();
    },
  };
}
