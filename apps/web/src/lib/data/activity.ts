"use client";

import type {
  ListMovementsData,
  StockMovement,
} from "@fryto/ops-core/api/generated";
import { useInfiniteQuery } from "@tanstack/react-query";
import { useMemo } from "react";
import { opsApi } from "../api";
import type { DateRange } from "../date-filter";
import { effectiveDateRange } from "../date-presets";
import {
  type ActionType,
  type ActivityFilter,
  ALL_FILTER_VALUE,
  type Transaction,
} from "../store";
import { inventoryKeys } from "./inventory";
import { movementsToTransactions } from "./mappers";

export const ACTIVITY_PAGE_SIZE = 50;

export type ActivitySort = "newest" | "oldest";

export type ActivityQueryInput = {
  filter: ActivityFilter;
  dateRange: DateRange;
  sort: ActivitySort;
  /** Current business day (YYYY-MM-DD); the default range is "today". */
  today: string;
  /** Free-text search across the ledger; blank means no search. */
  query?: string;
};

type MovementQuery = NonNullable<ListMovementsData["query"]>;

// The UI speaks in actions; the API audits by operation type.
const API_TYPE: Record<ActionType, string> = {
  receive: "intake",
  transfer: "transfer",
  consume: "usage",
  waste: "waste",
  adjust: "adjust",
};

function selected(value: string | undefined): string | undefined {
  return value && value !== ALL_FILTER_VALUE ? value : undefined;
}

/** Translates the history filters into the ledger endpoint's query. */
export function activityQueryParams(
  input: ActivityQueryInput,
): Omit<MovementQuery, "page" | "page_size"> {
  const { filter, sort } = input;
  const range = effectiveDateRange(input.dateRange, input.today);
  const params: Omit<MovementQuery, "page" | "page_size"> = {
    sort,
  };
  const q = input.query?.trim();
  if (q) params.q = q;
  if (filter.types.length > 0) {
    params.movement_type = filter.types.map((type) => API_TYPE[type]).join(",");
  }
  if (filter.itemIds.length > 0) params.item_ids = filter.itemIds.join(",");
  const categoryId = selected(filter.categoryId);
  if (categoryId) params.category_id = categoryId;
  const locationId = selected(filter.locationId);
  if (locationId) params.location_id = locationId;
  const reasonId = selected(filter.reasonId);
  if (reasonId) params.reason_code = reasonId;
  const operatorId = selected(filter.userId);
  if (operatorId) params.operator_id = operatorId;
  if (!range.all && range.from) {
    params.from = range.from;
    if (range.to) params.to = range.to;
  }
  return params;
}

export type ActivityResult = {
  transactions: Transaction[];
  /** Matching ledger rows on the server, across every page. */
  total: number;
  /** Ledger rows loaded so far. */
  loadedRows: number;
  status: "loading" | "error" | "ready";
  isFetching: boolean;
  hasMore: boolean;
  isFetchingMore: boolean;
  loadMore: () => void;
  retry: () => void;
};

/**
 * The history list, filtered, sorted and paged by the API so it stays correct
 * beyond the first few hundred movements. Pages load on demand; operations
 * that span two pages merge once both are in.
 */
export function useActivityMovements(
  input: ActivityQueryInput,
  enabled: boolean,
): ActivityResult {
  const params = activityQueryParams(input);
  const query = useInfiniteQuery({
    queryKey: [...inventoryKeys.movements, "activity", params],
    queryFn: ({ pageParam }) =>
      opsApi.listMovements({
        ...params,
        page: pageParam,
        page_size: ACTIVITY_PAGE_SIZE,
      }),
    initialPageParam: 1,
    getNextPageParam: (last, pages) => {
      const loaded = pages.reduce((sum, page) => sum + page.items.length, 0);
      return last.items.length > 0 && loaded < last.total
        ? pages.length + 1
        : undefined;
    },
    enabled,
    placeholderData: (previous) => previous,
  });

  const pages = query.data?.pages;
  const transactions = useMemo(() => {
    const rows = (pages ?? []).flatMap((page) => page.items) as StockMovement[];
    const grouped = movementsToTransactions(rows);
    return input.sort === "oldest" ? grouped.reverse() : grouped;
  }, [pages, input.sort]);

  return {
    transactions,
    total: pages?.[0]?.total ?? 0,
    loadedRows: pages?.reduce((sum, page) => sum + page.items.length, 0) ?? 0,
    status: query.isError ? "error" : query.data ? "ready" : "loading",
    isFetching: query.isFetching,
    hasMore: query.hasNextPage,
    isFetchingMore: query.isFetchingNextPage,
    loadMore: () => void query.fetchNextPage(),
    retry: () => void query.refetch(),
  };
}
