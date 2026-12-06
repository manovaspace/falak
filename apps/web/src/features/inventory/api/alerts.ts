"use client";

import { useInfiniteQuery } from "@tanstack/react-query";
import { useMemo } from "react";
import { opsApi } from "../../../shared/api";
import {
  type AlertStatus,
  alertItemsQuery,
  nextAlertPage,
  type StockAlertItems,
} from "../model/alerts";
import { itemToUi } from "../model/mappers";
import { inventoryKeys } from "./keys";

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
