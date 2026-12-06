"use client";

import type {
  ListMovementsData,
  ListMovementsResponse,
  StockMovement,
} from "@falak/core/api/generated";
import { useInfiniteQuery } from "@tanstack/react-query";
import { useMemo } from "react";
import { opsApi } from "../../shared/api";
import type { DateRange } from "../date-filter";
import { effectiveDateRange } from "../date-presets";
import type { ListFilters, ListQuery, PageSize } from "../list";
import {
  type ActionType,
  type ActivityFilter,
  ALL_FILTER_VALUE,
  type Transaction,
} from "../store";
import { inventoryKeys } from "./inventory";
import { movementsToTransactions } from "./mappers";

/** One API batch of ledger rows; the counter reports loaded rows, not batches. */
export const ACTIVITY_PAGE_SIZE = 50;

/** Shared list page size; load-more mode never exposes the selector. */
export const ACTIVITY_LIST_SIZE: PageSize = 20;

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

/** Server parameters for one activity page, without the page envelope. */
export type ActivityServerParams = Omit<MovementQuery, "page" | "page_size">;

/** Shared read model: one key per filter, plus search and sort. */
export type ActivityListQuery = ListQuery<ActivitySort>;

// The UI speaks in actions; the API audits by operation type.
const API_TYPE: Record<ActionType, string> = {
  receive: "intake",
  transfer: "transfer",
  consume: "usage",
  waste: "waste",
  adjust: "adjust",
};

/** Filter keys are also the URL keys owned by `activity-filter-url`. */
const FILTER = {
  type: "type",
  category: "cat",
  items: "items",
  user: "user",
  location: "loc",
  reason: "reason",
  from: "from",
  to: "to",
} as const;

function selected(value: string | undefined): string | undefined {
  return value && value !== ALL_FILTER_VALUE ? value : undefined;
}

function isActionType(value: string): value is ActionType {
  return Object.hasOwn(API_TYPE, value);
}

function stringFilter(filters: ListFilters, key: string): string | undefined {
  const value = filters[key];
  return typeof value === "string" && value.trim() ? value.trim() : undefined;
}

function listFilter(filters: ListFilters, key: string): string[] {
  const value = filters[key];
  if (!Array.isArray(value)) return [];
  return value.filter((entry): entry is string => Boolean(entry));
}

/**
 * Translate the history filters into the shared list query. Every UI filter
 * owns exactly one key, so the URL, the query key and the server params agree.
 */
export function activityListQuery(
  input: ActivityQueryInput,
): ActivityListQuery {
  const { filter } = input;
  const range = effectiveDateRange(input.dateRange, input.today);
  const filters: Record<string, string | readonly string[]> = {};

  if (filter.types.length > 0) filters[FILTER.type] = filter.types;
  const categoryId = selected(filter.categoryId);
  if (categoryId) filters[FILTER.category] = categoryId;
  if (filter.itemIds.length > 0) filters[FILTER.items] = filter.itemIds;
  const operatorId = selected(filter.userId);
  if (operatorId) filters[FILTER.user] = operatorId;
  const locationId = selected(filter.locationId);
  if (locationId) filters[FILTER.location] = locationId;
  const reasonId = selected(filter.reasonId);
  if (reasonId) filters[FILTER.reason] = reasonId;
  if (!range.all && range.from) {
    filters[FILTER.from] = range.from;
    if (range.to) filters[FILTER.to] = range.to;
  }

  return {
    page: 1,
    size: ACTIVITY_LIST_SIZE,
    q: input.query?.trim() ?? "",
    filters,
    sort: input.sort,
  };
}

/**
 * Translate the shared query into exactly the ledger endpoint's parameters.
 * Blank search text and "all" values are omitted; trimming happens once here.
 */
export function activityListParams(
  query: ActivityListQuery,
): ActivityServerParams {
  const params: ActivityServerParams = { sort: query.sort };
  const q = query.q.trim();
  if (q) params.q = q;

  const types = listFilter(query.filters, FILTER.type).filter(isActionType);
  if (types.length > 0) {
    params.movement_type = types.map((type) => API_TYPE[type]).join(",");
  }
  const itemIds = listFilter(query.filters, FILTER.items);
  if (itemIds.length > 0) params.item_ids = itemIds.join(",");
  const categoryId = stringFilter(query.filters, FILTER.category);
  if (categoryId) params.category_id = categoryId;
  const locationId = stringFilter(query.filters, FILTER.location);
  if (locationId) params.location_id = locationId;
  const reasonId = stringFilter(query.filters, FILTER.reason);
  if (reasonId) params.reason_code = reasonId;
  const operatorId = stringFilter(query.filters, FILTER.user);
  if (operatorId) params.operator_id = operatorId;
  const from = stringFilter(query.filters, FILTER.from);
  if (from) {
    params.from = from;
    const to = stringFilter(query.filters, FILTER.to);
    if (to) params.to = to;
  }
  return params;
}

/** Compatibility builder for callers that still hold the UI filter input. */
export function activityQueryParams(
  input: ActivityQueryInput,
): ActivityServerParams {
  return activityListParams(activityListQuery(input));
}

/** One infinite-query key per server parameter set; a filter change is a new key. */
export function activityQueryKey(
  params: ActivityServerParams,
): readonly unknown[] {
  return [...inventoryKeys.movements, "activity", params];
}

/**
 * Operator display names keyed by operator id, read from the loaded ledger
 * rows. The rows carry the name, so the list never needs the operator
 * directory to label who did each operation.
 */
export function activityOperatorNames(
  pages: ActivityMovementPage[] | undefined,
): ReadonlyMap<string, string> {
  const names = new Map<string, string>();
  for (const row of activityRows(pages)) {
    if (row.operator_name && !names.has(row.operator_id)) {
      names.set(row.operator_id, row.operator_name);
    }
  }
  return names;
}

export type ActivityResult = {
  transactions: Transaction[];
  /** Operator display name per operator id, from the loaded rows. */
  operatorNames: ReadonlyMap<string, string>;
  /** Matching ledger rows on the server, across every page. */
  total: number;
  /** Matching whole operations on the server; a batch counts once. */
  operationTotal: number;
  /** Unique ledger rows loaded so far. */
  loadedRows: number;
  status: "loading" | "error" | "ready";
  isFetching: boolean;
  hasMore: boolean;
  isFetchingMore: boolean;
  loadMore: () => void;
  retry: () => void;
};

export type ActivityMovementPage = ListMovementsResponse;

/**
 * Identity for one ledger row across pages. Row ids are stable, so a row that
 * shifts into the next page (because a newer movement arrived between
 * requests) is kept once. Legacy rows without an id fall back to their batch
 * and movement identity.
 */
export function activityRowKey(
  row: Pick<
    StockMovement,
    "id" | "batch_id" | "movement_type" | "item_id" | "created_at"
  >,
): string {
  if (row.id) return row.id;
  return [
    row.batch_id ?? "",
    row.movement_type,
    row.item_id,
    row.created_at,
  ].join(":");
}

/** Flatten loaded pages, keeping the first copy of each ledger row. */
export function activityRows(
  pages: ActivityMovementPage[] | undefined,
): StockMovement[] {
  const seen = new Set<string>();
  const rows: StockMovement[] = [];
  for (const page of pages ?? []) {
    for (const row of page.items) {
      const key = activityRowKey(row);
      if (seen.has(key)) continue;
      seen.add(key);
      rows.push(row);
    }
  }
  return rows;
}

/**
 * One card per operation. Rows are deduped first, then grouped by batch, so a
 * batch that spans two page responses still renders as one operation.
 */
export function activityTransactions(
  pages: ActivityMovementPage[] | undefined,
  sort: ActivitySort,
): Transaction[] {
  const grouped = movementsToTransactions(activityRows(pages));
  return sort === "oldest" ? grouped.reverse() : grouped;
}

/** Counts the loaded pages: rows drive paging, operations drive the header. */
export function activityTotals(pages: ActivityMovementPage[] | undefined): {
  total: number;
  operationTotal: number;
  loadedRows: number;
} {
  const total = pages?.[0]?.total ?? 0;
  return {
    total,
    // Older API builds only return the row total; never show 0 operations then.
    operationTotal: pages?.[0]?.op_total ?? total,
    loadedRows: activityRows(pages).length,
  };
}

/** Paging follows ledger rows, never the operation count. */
export function nextActivityPage(
  last: ActivityMovementPage,
  pages: ActivityMovementPage[],
): number | undefined {
  const loaded = activityRows(pages).length;
  return last.items.length > 0 && loaded < last.total
    ? pages.length + 1
    : undefined;
}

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
