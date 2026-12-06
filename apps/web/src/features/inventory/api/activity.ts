"use client";

import { useInfiniteQuery } from "@tanstack/react-query";
import { useMemo } from "react";
import { opsApi } from "../../../shared/api";
import {
  ACTIVITY_PAGE_SIZE,
  type ActivityListQuery,
  type ActivityResult,
  activityListParams,
  activityOperatorNames,
  activityTotals,
  activityTransactions,
  nextActivityPage,
} from "../model/activity";
import { activityQueryKey } from "./keys";

/**
 * The history list, filtered, sorted and paged by the API so it stays correct
 * beyond the first few hundred movements. Pages load on demand; operations
 * that span two pages merge once both are in. The shared query is part of the
 * key, so changing a filter starts a fresh accumulator instead of appending to
 * the old pages.
 */
export function useActivityMovements(
  listQuery: ActivityListQuery,
  enabled: boolean,
): ActivityResult {
  const params = activityListParams(listQuery);
  const query = useInfiniteQuery({
    queryKey: activityQueryKey(params),
    queryFn: ({ pageParam }) =>
      opsApi.listMovements({
        ...params,
        page: pageParam,
        page_size: ACTIVITY_PAGE_SIZE,
      }),
    initialPageParam: 1,
    getNextPageParam: nextActivityPage,
    enabled,
  });

  const pages = query.data?.pages;
  const transactions = useMemo(
    () => activityTransactions(pages, listQuery.sort),
    [pages, listQuery.sort],
  );
  const totals = activityTotals(pages);
  const operatorNames = useMemo(() => activityOperatorNames(pages), [pages]);

  return {
    transactions,
    operatorNames,
    total: totals.total,
    operationTotal: totals.operationTotal,
    loadedRows: totals.loadedRows,
    status: query.isError ? "error" : query.data ? "ready" : "loading",
    isFetching: query.isFetching,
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
