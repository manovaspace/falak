"use client";

import type { ItemStatus } from "@falak/core/api/generated";
import { useInfiniteQuery } from "@tanstack/react-query";
import { useMemo } from "react";
import { opsApi } from "../../shared/api";
import {
  defaultInventoryListState,
  type InventoryItemsQuery,
  inventoryItemsQuery,
} from "../inventory-list";
import type { PageSize } from "../list";
import type { Item } from "../store";
import { inventoryKeys } from "./inventory";
import { itemToUi } from "./mappers";

/** Rows per request in the alerts sheet; the sheet loads the next page on scroll. */
export const ALERT_PAGE_SIZE: PageSize = 20;

/** The two alert groups. "all" is not an alert. */
export type AlertStatus = Exclude<ItemStatus, "all">;

/** Server parameters for one page of one alert group: active items only. */
export function alertItemsQuery(
  status: AlertStatus,
  page: number,
): InventoryItemsQuery {
  return {
    ...inventoryItemsQuery({
      ...defaultInventoryListState,
      size: ALERT_PAGE_SIZE,
      page,
      status,
    }),
    is_active: true,
  };
}

/**
 * The page number to request after `pages`, or undefined when the loaded rows
 * already reach the last page's total or the last page came back empty.
 */
export function nextAlertPage(
  pages: readonly { items: readonly unknown[]; total: number }[],
): number | undefined {
  const last = pages.at(-1);
  if (!last || last.items.length === 0) return undefined;
  const loaded = pages.reduce((count, page) => count + page.items.length, 0);
  return loaded < last.total ? pages.length + 1 : undefined;
}

export interface StockAlertItems {
  /** Every page loaded so far, in server order. */
  items: Item[];
  /** Matching active items on the server across every page. */
  total: number;
  /** "error" only when the first page failed; later failures use `loadFailed`. */
  status: "loading" | "ready" | "error";
  hasMore: boolean;
  isLoadingMore: boolean;
  /** A page after the first one failed; `loadMore` retries it. */
  loadFailed: boolean;
  loadMore(): void;
  retry(): void;
}

/**
 * Active items in one alert group, loaded page by page so the sheet never
 * holds the whole catalog. Keys start with "inventory", so every inventory
 * write refreshes them.
 */
export function useStockAlertItems(
  status: AlertStatus,
  enabled = true,
): StockAlertItems {
  const result = useInfiniteQuery({
    queryKey: [...inventoryKeys.all, "alert-items", status],
    queryFn: ({ pageParam }) =>
      opsApi.listItems(alertItemsQuery(status, pageParam)),
    initialPageParam: 1,
    getNextPageParam: (_last, pages) => nextAlertPage(pages),
    enabled,
  });

  const pages = result.data?.pages;
  const items = useMemo(
    () => (pages ?? []).flatMap((page) => page.items).map(itemToUi),
    [pages],
  );
  const hasData = pages !== undefined;

  return {
    items,
    total: pages?.[0]?.total ?? 0,
    status: hasData ? "ready" : result.isError ? "error" : "loading",
    hasMore: result.hasNextPage,
    isLoadingMore: result.isFetchingNextPage,
    loadFailed: hasData && result.isError,
    loadMore: () => void result.fetchNextPage(),
    retry: () => void result.refetch(),
  };
}
