"use client";

import { useInfiniteQuery, useQuery } from "@tanstack/react-query";
import type { Item } from "../../../lib/store";
import { opsApi } from "../../../shared/api";
import {
  itemPickerQuery,
  nextPickerPage,
  uniqueItems,
} from "../model/activity-lookups";
import { inventoryKeys } from "./keys";

/**
 * The item picker's loaded rows: one server search at a time, appended page by
 * page. Changing `q` or the category starts a fresh accumulator.
 */
export function useItemPickerPages(
  q: string,
  categoryId: string | undefined,
  enabled = true,
): {
  items: Item[];
  total: number;
  status: "loading" | "error" | "ready";
  hasMore: boolean;
  isFetchingMore: boolean;
  loadMore: () => void;
  retry: () => void;
} {
  const baseQuery = itemPickerQuery({ q, categoryId, page: 1 });
  const query = useInfiniteQuery({
    queryKey: [...inventoryKeys.items, "picker", baseQuery],
    queryFn: ({ pageParam }) =>
      opsApi.listItems(itemPickerQuery({ q, categoryId, page: pageParam })),
    initialPageParam: 1,
    getNextPageParam: nextPickerPage,
    enabled,
  });

  const pages = query.data?.pages;

  return {
    items: uniqueItems(pages),
    total: pages?.[0]?.total ?? 0,
    status: query.data ? "ready" : query.isError ? "error" : "loading",
    hasMore: query.hasNextPage,
    isFetchingMore: query.isFetchingNextPage,
    loadMore: () => {
      if (!query.isFetchingNextPage) void query.fetchNextPage();
    },
    retry: () => {
      if (query.isFetchNextPageError) void query.fetchNextPage();
      else void query.refetch();
    },
  };
}

/**
 * Operator name of one transaction. Shares the ledger page query key that
 * `useLedgerPage` uses, so the detail view makes one request, not two.
 */
export function useTransactionOperatorName(
  transactionId: string,
  pageSize: number,
  enabled = true,
): string | undefined {
  const filter = { transaction_id: transactionId };
  const query = useQuery({
    queryKey: [...inventoryKeys.movements, "page", filter, pageSize],
    queryFn: () =>
      opsApi.listMovements({ ...filter, page: 1, page_size: pageSize }),
    enabled: enabled && transactionId !== "",
  });
  return query.data?.items[0]?.operator_name || undefined;
}
