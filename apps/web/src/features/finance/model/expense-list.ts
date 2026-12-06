import type {
  EntryPage,
  EntryType,
  ExpensePage,
  ListEntriesData,
} from "@falak/core/api/generated";
import {
  DEFAULT_PAGE_SIZE,
  type ListQuery,
  type ListStatus,
  MAX_SCROLL_LOADS,
  type PageSize,
} from "../../../lib/list";
import type { Expense } from "../../../lib/store";
import type { ExpenseCategory } from "./categories";
import { entryToUi, expenseToUi } from "./mappers";

/** Expenses per page in the expenses-in-category section. */
export const CATEGORY_EXPENSE_PAGE_SIZE = 20;

/** Wait for a pause in typing before asking the server for a new page. */
export const EXPENSE_SEARCH_DEBOUNCE_MS = 250;

/**
 * Server parameters for one entry/expense page, taken from the generated client
 * so the web cannot drift from the OpenAPI contract.
 */
export type ExpenseListRequest = NonNullable<ListEntriesData["query"]>;

/** Sort values the generated contract accepts. */
export type ExpenseSortKey = NonNullable<ExpenseListRequest["sort"]>;

/** Status values the generated contract accepts; "all" is a UI-only value. */
export type ExpenseStatusParam = NonNullable<
  ExpenseListRequest["payment_status"]
>;

export type ExpenseStatusFilter = ExpenseStatusParam | "all";

export type EntryTypeFilterValue = "out" | "in" | "transfer";

export type EntryTypeFilter = EntryTypeFilterValue | "all";

export type EntryReceiptFilter = "all" | "true" | "false";

/** Runtime mirror of the sort union for URL values. */
export const EXPENSE_SORT_KEYS = [
  "newest",
  "oldest",
  "amount_desc",
  "amount_asc",
  "remaining_desc",
  "due_asc",
] as const satisfies readonly ExpenseSortKey[];

/** Runtime mirror of the status union for URL values. */
export const EXPENSE_STATUS_KEYS = [
  "unpaid",
  "partial",
  "paid",
  "overdue",
] as const satisfies readonly ExpenseStatusParam[];

export const ENTRY_TYPE_FILTER_KEYS = [
  "out",
  "in",
  "transfer",
] as const satisfies readonly EntryTypeFilterValue[];

const sortKeys: readonly string[] = EXPENSE_SORT_KEYS;

const statusKeys: readonly string[] = EXPENSE_STATUS_KEYS;

const typeFilterKeys: readonly string[] = ENTRY_TYPE_FILTER_KEYS;

/**
 * Read model handed to `ListResults`; filters are URL-safe strings. Page and
 * size are not part of the URL or the state: the list is one infinite query,
 * so they are fixed here only to satisfy the shared `ListQuery` shape.
 */
export type ExpenseListQuery = ListQuery<ExpenseSortKey>;

/** Rows per server request; the list loads the next one on scroll. */
export const EXPENSE_LIST_PAGE_SIZE: PageSize = DEFAULT_PAGE_SIZE;

/** Server filter parameters: everything except the page envelope. */
export type ExpenseFilterParams = Omit<
  ExpenseListRequest,
  "page" | "page_size"
>;

const STATUS_FILTER = "status";

const CATEGORY_FILTER = "category";

const ACCOUNT_FILTER = "account";

const PROVIDER_FILTER = "provider";

const TYPE_FILTER = "type";

const HAS_RECEIPT_FILTER = "has_receipt";

function filterValue(
  query: Pick<ExpenseListQuery, "filters">,
  key: string,
): string | undefined {
  const value = query.filters[key];
  return typeof value === "string" && value.trim() ? value.trim() : undefined;
}

export function toExpenseSortKey(value: unknown): ExpenseSortKey {
  return typeof value === "string" && sortKeys.includes(value)
    ? (value as ExpenseSortKey)
    : "newest";
}

export function toExpenseStatusFilter(value: unknown): ExpenseStatusFilter {
  return typeof value === "string" && statusKeys.includes(value)
    ? (value as ExpenseStatusFilter)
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
const DEFAULT_EXPENSE_SORT: ExpenseSortKey = toExpenseSortKey(null);

/** Status chip value from the shared query filters. */
export function expenseStatusOf(
  query: Pick<ExpenseListQuery, "filters">,
): ExpenseStatusFilter {
  return toExpenseStatusFilter(filterValue(query, STATUS_FILTER));
}

/** Optional entry type filter (`out`, `in`, `transfer`) from the shared query filters. */
export function entryTypeOf(
  query: Pick<ExpenseListQuery, "filters">,
): EntryTypeFilter {
  return toEntryTypeFilter(filterValue(query, TYPE_FILTER));
}

/** Optional receipt presence filter (`true` / `false`) from the shared query filters. */
export function entryHasReceiptOf(
  query: Pick<ExpenseListQuery, "filters">,
): EntryReceiptFilter {
  return toEntryReceiptFilter(filterValue(query, HAS_RECEIPT_FILTER));
}

/** Optional category filter (the category slug) from the shared query filters. */
export function expenseCategoryOf(
  query: Pick<ExpenseListQuery, "filters">,
): string | undefined {
  return filterValue(query, CATEGORY_FILTER);
}

/** Optional finance account filter (the account id) from the shared query filters. */
export function expenseAccountOf(
  query: Pick<ExpenseListQuery, "filters">,
): string | undefined {
  return filterValue(query, ACCOUNT_FILTER);
}

/** Optional provider filter (the provider id) from the shared query filters. */
export function expenseProviderOf(
  query: Pick<ExpenseListQuery, "filters">,
): string | undefined {
  return filterValue(query, PROVIDER_FILTER);
}

/**
 * Category id for a category slug. Undefined while the categories are not
 * loaded or when no category has that slug.
 */
export function expenseCategoryIdOf(
  slug: string | undefined,
  categories: readonly ExpenseCategory[] | undefined,
): string | undefined {
  if (!slug || !categories) return undefined;
  return categories.find((cat) => cat.slug === slug)?.id;
}

/**
 * Translate the list query into the server's filter and sort parameters. Blank
 * search text and "all" filters are omitted; trimming happens once here. The
 * category slug is resolved to `category_id` through `categories`.
 */
export function expenseFilterParams(
  query: Pick<ExpenseListQuery, "q" | "filters" | "sort">,
  categories?: readonly ExpenseCategory[],
): ExpenseFilterParams {
  const params: ExpenseFilterParams = { sort: query.sort };
  const q = query.q.trim();
  if (q) params.q = q;
  const typeFilter = entryTypeOf(query);
  if (typeFilter !== "all") params.type = typeFilter as EntryType;
  const hasReceipt = entryHasReceiptOf(query);
  if (hasReceipt !== "all") params.has_receipt = hasReceipt === "true";
  const status = expenseStatusOf(query);
  if (status !== "all") params.status = status;
  const categoryId = expenseCategoryIdOf(expenseCategoryOf(query), categories);
  if (categoryId) params.category_id = categoryId;
  const accountId = expenseAccountOf(query);
  if (accountId) params.account_id = accountId;
  const providerId = expenseProviderOf(query);
  if (providerId) params.provider_id = providerId;
  return params;
}

/** Full server parameters for one page of the list query. */
export function expenseListParams(
  query: ExpenseListQuery,
  categories?: readonly ExpenseCategory[],
): ExpenseListRequest {
  return {
    page: query.page,
    page_size: query.size,
    ...expenseFilterParams(query, categories),
  };
}

/**
 * Read the list state from a URL search string. Only search, filters and sort
 * are read; `page` and `size` from older links are ignored.
 */
export function expenseListQueryFromSearch(search: string): ExpenseListQuery {
  const params = new URLSearchParams(search);
  const filters: Record<string, string> = {};
  const type = toEntryTypeFilter(params.get(TYPE_FILTER));
  if (type !== "all") filters[TYPE_FILTER] = type;
  const hasReceipt = toEntryReceiptFilter(params.get(HAS_RECEIPT_FILTER));
  if (hasReceipt !== "all") filters[HAS_RECEIPT_FILTER] = hasReceipt;
  const status = toExpenseStatusFilter(params.get(STATUS_FILTER));
  if (status !== "all") filters[STATUS_FILTER] = status;
  const category = params.get(CATEGORY_FILTER)?.trim();
  if (category) filters[CATEGORY_FILTER] = category;
  const account = params.get(ACCOUNT_FILTER)?.trim();
  if (account) filters[ACCOUNT_FILTER] = account;
  const provider = params.get(PROVIDER_FILTER)?.trim();
  if (provider) filters[PROVIDER_FILTER] = provider;
  return {
    page: 1,
    size: EXPENSE_LIST_PAGE_SIZE,
    q: params.get("q") ?? "",
    filters,
    sort: toExpenseSortKey(params.get("sort")),
  };
}

/**
 * Canonical expense URL: search, filter and sort only. Defaults are omitted, so
 * a fresh list has no query string. The category is written as its slug; the
 * account and provider are written as their ids.
 */
export function expenseListSearch(query: ExpenseListQuery): URLSearchParams {
  const params = new URLSearchParams();
  const q = query.q.trim();
  if (q) params.set("q", q);
  const type = entryTypeOf(query);
  if (type !== "all") params.set(TYPE_FILTER, type);
  const hasReceipt = entryHasReceiptOf(query);
  if (hasReceipt !== "all") params.set(HAS_RECEIPT_FILTER, hasReceipt);
  const status = expenseStatusOf(query);
  if (status !== "all") params.set(STATUS_FILTER, status);
  const category = expenseCategoryOf(query);
  if (category) params.set(CATEGORY_FILTER, category);
  const account = expenseAccountOf(query);
  if (account) params.set(ACCOUNT_FILTER, account);
  const provider = expenseProviderOf(query);
  if (provider) params.set(PROVIDER_FILTER, provider);
  if (query.sort !== DEFAULT_EXPENSE_SORT) params.set("sort", query.sort);
  return params;
}

/** One server page in the UI shape. The total is the server's, never a guess. */
export function expensesPageToResult(page: ExpensePage): {
  items: Expense[];
  total: number;
} {
  return {
    items: page.items.map(expenseToUi),
    total: page.total,
  };
}

/** One server Entry page in the UI shape. */
export function entriesPageToResult(page: EntryPage): {
  items: Expense[];
  total: number;
} {
  return {
    items: page.items.map(entryToUi),
    total: page.total,
  };
}

/** Revisions per history page. */
export const EXPENSE_REVISION_PAGE_SIZE = 20;

export type ExpensesStatus = "disabled" | "loading" | "ready" | "error";

/** Next server page while the loaded rows are fewer than the server total and under the scroll cap. */
export function nextExpensePage(
  last: Pick<ExpensePage, "page" | "page_size" | "total">,
  pages?: readonly unknown[],
): number | undefined {
  const loadedPages = pages ? pages.length : last.page;
  if (loadedPages >= MAX_SCROLL_LOADS) return undefined;
  return last.page * last.page_size < last.total ? last.page + 1 : undefined;
}

/** Flatten loaded pages into UI rows; a row shifted across a page edge is kept once. */
export function expenseRowsFromPages(
  pages: readonly ExpensePage[] | undefined,
): Expense[] {
  const seen = new Set<string>();
  const rows: Expense[] = [];
  for (const page of pages ?? []) {
    for (const expense of expensesPageToResult(page).items) {
      if (seen.has(expense.id)) continue;
      seen.add(expense.id);
      rows.push(expense);
    }
  }
  return rows;
}

/** Flatten loaded Entry pages into UI rows; a row shifted across a page edge is kept once. */
export function entryRowsFromPages(
  pages: readonly EntryPage[] | undefined,
): Expense[] {
  const seen = new Set<string>();
  const rows: Expense[] = [];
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
 * Status of the expense list as the toolbar and the list read it. "loading"
 * only while nothing can be shown for the current query: no data yet, the
 * rows are the previous filter's placeholder, or the category is not resolved.
 * A next-page load or a background refetch keeps "ready", so the search
 * placeholder keeps its count; the list shows its own "loading more" state.
 */
export function expenseListStatus({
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
