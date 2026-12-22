import type {
  EntryPage,
  EntryType,
  ListEntriesData,
} from "@falak/core/api/generated";
import type { TransactionPage } from "../../../lib/api-types";
import {
  DEFAULT_PAGE_SIZE,
  type ListQuery,
  type ListStatus,
  MAX_SCROLL_LOADS,
  type PageSize,
} from "../../../lib/list";
import type { Transaction } from "../../../lib/store";
import type { TransactionCategory } from "./categories";
import { entryToUi, transactionToUi } from "./mappers";

/** Transactions per page in the transactions-in-category section. */
export const CATEGORY_TRANSACTION_PAGE_SIZE = 20;

/** Wait for a pause in typing before asking the server for a new page. */
export const TRANSACTION_SEARCH_DEBOUNCE_MS = 250;

/**
 * Server parameters for one entry/transaction page, taken from the generated client
 * so the web cannot drift from the OpenAPI contract.
 */
export type TransactionListRequest = NonNullable<ListEntriesData["query"]>;

/** Sort values the generated contract accepts. */
export type TransactionSortKey = NonNullable<TransactionListRequest["sort"]>;

/** Status values the generated contract accepts; "all" is a UI-only value. */
export type TransactionStatusParam = NonNullable<
  TransactionListRequest["payment_status"]
>;

export type TransactionStatusFilter = TransactionStatusParam | "all";

export type EntryTypeFilterValue = "out" | "in" | "transfer";

export type EntryTypeFilter = EntryTypeFilterValue | "all";

export type EntryReceiptFilter = "all" | "true" | "false";

/** Runtime mirror of the sort union for URL values. */
export const TRANSACTION_SORT_KEYS = [
  "newest",
  "oldest",
  "amount_desc",
  "amount_asc",
  "remaining_desc",
  "due_asc",
] as const satisfies readonly TransactionSortKey[];

/** Runtime mirror of the status union for URL values. */
export const TRANSACTION_STATUS_KEYS = [
  "unpaid",
  "partial",
  "paid",
  "overdue",
] as const satisfies readonly TransactionStatusParam[];

export const ENTRY_TYPE_FILTER_KEYS = [
  "out",
  "in",
  "transfer",
] as const satisfies readonly EntryTypeFilterValue[];

const sortKeys: readonly string[] = TRANSACTION_SORT_KEYS;

const statusKeys: readonly string[] = TRANSACTION_STATUS_KEYS;

const typeFilterKeys: readonly string[] = ENTRY_TYPE_FILTER_KEYS;

/**
 * Read model handed to `ListResults`; filters are URL-safe strings. Page and
 * size are not part of the URL or the state: the list is one infinite query,
 * so they are fixed here only to satisfy the shared `ListQuery` shape.
 */
export type TransactionListQuery = ListQuery<TransactionSortKey>;

/** Rows per server request; the list loads the next one on scroll. */
export const TRANSACTION_LIST_PAGE_SIZE: PageSize = DEFAULT_PAGE_SIZE;

/** Server filter parameters: everything except the page envelope. */
export type TransactionFilterParams = Omit<
  TransactionListRequest,
  "page" | "page_size"
>;

const STATUS_FILTER = "status";

const CATEGORY_FILTER = "category";

const ACCOUNT_FILTER = "account";

const PROVIDER_FILTER = "provider";

const TYPE_FILTER = "type";

const HAS_RECEIPT_FILTER = "has_receipt";

function filterValue(
  query: Pick<TransactionListQuery, "filters">,
  key: string,
): string | undefined {
  const value = query.filters[key];
  return typeof value === "string" && value.trim() ? value.trim() : undefined;
}

export function toTransactionSortKey(value: unknown): TransactionSortKey {
  return typeof value === "string" && sortKeys.includes(value)
    ? (value as TransactionSortKey)
    : "newest";
}

export function toTransactionStatusFilter(
  value: unknown,
): TransactionStatusFilter {
  return typeof value === "string" && statusKeys.includes(value)
    ? (value as TransactionStatusFilter)
    : "all";
}

export function toEntryTypeFilter(value: unknown): EntryTypeFilter {
  return typeof value === "string" && typeFilterKeys.includes(value)
    ? (value as EntryTypeFilter)
    : "all";
}

export function toEntryReceiptFilter(value: unknown): EntryReceiptFilter {
  return value === "true" || value === "false" ? value : "all";
}

/** Sort used when the URL has none or an unknown one; omitted from the URL. */
const DEFAULT_TRANSACTION_SORT: TransactionSortKey = toTransactionSortKey(null);

/** Status chip value from the shared query filters. */
export function transactionStatusOf(
  query: Pick<TransactionListQuery, "filters">,
): TransactionStatusFilter {
  return toTransactionStatusFilter(filterValue(query, STATUS_FILTER));
}

/** Optional entry type filter (`out`, `in`, `transfer`) from the shared query filters. */
export function entryTypeOf(
  query: Pick<TransactionListQuery, "filters">,
): EntryTypeFilter {
  return toEntryTypeFilter(filterValue(query, TYPE_FILTER));
}

/** Optional receipt presence filter (`true` / `false`) from the shared query filters. */
export function entryHasReceiptOf(
  query: Pick<TransactionListQuery, "filters">,
): EntryReceiptFilter {
  return toEntryReceiptFilter(filterValue(query, HAS_RECEIPT_FILTER));
}

/** Optional category filter (the category slug) from the shared query filters. */
export function transactionCategoryOf(
  query: Pick<TransactionListQuery, "filters">,
): string | undefined {
  return filterValue(query, CATEGORY_FILTER);
}

/** Optional finance account filter (the account id) from the shared query filters. */
export function transactionAccountOf(
  query: Pick<TransactionListQuery, "filters">,
): string | undefined {
  return filterValue(query, ACCOUNT_FILTER);
}

/** Optional provider filter (the provider id) from the shared query filters. */
export function transactionProviderOf(
  query: Pick<TransactionListQuery, "filters">,
): string | undefined {
  return filterValue(query, PROVIDER_FILTER);
}

/**
 * Category id for a category slug. Undefined while the categories are not
 * loaded or when no category has that slug.
 */
export function transactionCategoryIdOf(
  slug: string | undefined,
  categories: readonly TransactionCategory[] | undefined,
): string | undefined {
  if (!slug || !categories) return undefined;
  return categories.find((cat) => cat.slug === slug)?.id;
}

/**
 * Translate the list query into the server's filter and sort parameters. Blank
 * search text and "all" filters are omitted; trimming happens once here. The
 * category slug is resolved to `category_id` through `categories`.
 */
export function transactionFilterParams(
  query: Pick<TransactionListQuery, "q" | "filters" | "sort">,
  categories?: readonly TransactionCategory[],
): TransactionFilterParams {
  const params: TransactionFilterParams = { sort: query.sort };
  const q = query.q.trim();
  if (q) params.q = q;
  const typeFilter = entryTypeOf(query);
  if (typeFilter !== "all") params.type = typeFilter as EntryType;
  const hasReceipt = entryHasReceiptOf(query);
  if (hasReceipt !== "all") params.has_receipt = hasReceipt === "true";
  const status = transactionStatusOf(query);
  if (status !== "all") params.status = status;
  const categoryId = transactionCategoryIdOf(
    transactionCategoryOf(query),
    categories,
  );
  if (categoryId) params.category_id = categoryId;
  const accountId = transactionAccountOf(query);
  if (accountId) params.account_id = accountId;
  const providerId = transactionProviderOf(query);
  if (providerId) params.provider_id = providerId;
  return params;
}

/** Full server parameters for one page of the list query. */
export function transactionListParams(
  query: TransactionListQuery,
  categories?: readonly TransactionCategory[],
): TransactionListRequest {
  return {
    page: query.page,
    page_size: query.size,
    ...transactionFilterParams(query, categories),
  };
}

/**
 * Read the list state from a URL search string. Only search, filters and sort
 * are read; `page` and `size` from older links are ignored.
 */
export function transactionListQueryFromSearch(
  search: string,
): TransactionListQuery {
  const params = new URLSearchParams(search);
  const filters: Record<string, string> = {};
  const type = toEntryTypeFilter(params.get(TYPE_FILTER));
  if (type !== "all") filters[TYPE_FILTER] = type;
  const hasReceipt = toEntryReceiptFilter(params.get(HAS_RECEIPT_FILTER));
  if (hasReceipt !== "all") filters[HAS_RECEIPT_FILTER] = hasReceipt;
  const status = toTransactionStatusFilter(params.get(STATUS_FILTER));
  if (status !== "all") filters[STATUS_FILTER] = status;
  const category = params.get(CATEGORY_FILTER)?.trim();
  if (category) filters[CATEGORY_FILTER] = category;
  const account = params.get(ACCOUNT_FILTER)?.trim();
  if (account) filters[ACCOUNT_FILTER] = account;
  const provider = params.get(PROVIDER_FILTER)?.trim();
  if (provider) filters[PROVIDER_FILTER] = provider;
  return {
    page: 1,
    size: TRANSACTION_LIST_PAGE_SIZE,
    q: params.get("q") ?? "",
    filters,
    sort: toTransactionSortKey(params.get("sort")),
  };
}

/**
 * Canonical transaction URL: search, filter and sort only. Defaults are omitted, so
 * a fresh list has no query string. The category is written as its slug; the
 * account and provider are written as their ids.
 */
export function transactionListSearch(
  query: TransactionListQuery,
): URLSearchParams {
  const params = new URLSearchParams();
  const q = query.q.trim();
  if (q) params.set("q", q);
  const type = entryTypeOf(query);
  if (type !== "all") params.set(TYPE_FILTER, type);
  const hasReceipt = entryHasReceiptOf(query);
  if (hasReceipt !== "all") params.set(HAS_RECEIPT_FILTER, hasReceipt);
  const status = transactionStatusOf(query);
  if (status !== "all") params.set(STATUS_FILTER, status);
  const category = transactionCategoryOf(query);
  if (category) params.set(CATEGORY_FILTER, category);
  const account = transactionAccountOf(query);
  if (account) params.set(ACCOUNT_FILTER, account);
  const provider = transactionProviderOf(query);
  if (provider) params.set(PROVIDER_FILTER, provider);
  if (query.sort !== DEFAULT_TRANSACTION_SORT) params.set("sort", query.sort);
  return params;
}

/** One server page in the UI shape. The total is the server's, never a guess. */
export function transactionsPageToResult(page: TransactionPage): {
  items: Transaction[];
  total: number;
} {
  return {
    items: page.items.map(transactionToUi),
    total: page.total,
  };
}

/** One server Entry page in the UI shape. */
export function entriesPageToResult(page: EntryPage): {
  items: Transaction[];
  total: number;
} {
  return {
    items: page.items.map(entryToUi),
    total: page.total,
  };
}

/** Revisions per history page. */
export const TRANSACTION_REVISION_PAGE_SIZE = 20;

export type TransactionsStatus = "disabled" | "loading" | "ready" | "error";

/** Next server page while the loaded rows are fewer than the server total and under the scroll cap. */
export function nextTransactionPage(
  last: Pick<TransactionPage, "page" | "page_size" | "total">,
  pages?: readonly unknown[],
): number | undefined {
  const loadedPages = pages ? pages.length : last.page;
  if (loadedPages >= MAX_SCROLL_LOADS) return undefined;
  return last.page * last.page_size < last.total ? last.page + 1 : undefined;
}

/** Flatten loaded pages into UI rows; a row shifted across a page edge is kept once. */
export function transactionRowsFromPages(
  pages: readonly TransactionPage[] | undefined,
): Transaction[] {
  const seen = new Set<string>();
  const rows: Transaction[] = [];
  for (const page of pages ?? []) {
    for (const transaction of transactionsPageToResult(page).items) {
      if (seen.has(transaction.id)) continue;
      seen.add(transaction.id);
      rows.push(transaction);
    }
  }
  return rows;
}

/** Flatten loaded Entry pages into UI rows; a row shifted across a page edge is kept once. */
export function entryRowsFromPages(
  pages: readonly EntryPage[] | undefined,
): Transaction[] {
  const seen = new Set<string>();
  const rows: Transaction[] = [];
  for (const page of pages ?? []) {
    for (const entry of entriesPageToResult(page).items) {
      if (seen.has(entry.id)) continue;
      seen.add(entry.id);
      rows.push(entry);
    }
  }
  return rows;
}

/**
 * Status of the transaction list as the toolbar and the list read it. "loading"
 * only while nothing can be shown for the current query: no data yet, the
 * rows are the previous filter's placeholder, or the category is not resolved.
 * A next-page load or a background refetch keeps "ready", so the search
 * placeholder keeps its count; the list shows its own "loading more" state.
 */
export function transactionListStatus({
  isError,
  hasData,
  isPlaceholderData,
  categoryReady,
}: {
  isError: boolean;
  hasData: boolean;
  isPlaceholderData: boolean;
  categoryReady: boolean;
}): ListStatus {
  if (isError) return "error";
  if (!hasData || isPlaceholderData || !categoryReady) return "loading";
  return "ready";
}
