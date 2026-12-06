"use client";

import type {
  ExpenseDraft as ApiExpenseDraft,
  AttachmentMultipartInput,
  AttachmentUpdateInput,
  ClosedPaymentMethod,
  EntryCreate,
  EntryCreateMultipartInput,
  EntryPage,
  EntryType,
  EntryUpdate,
  ExpenseCategory,
  ExpenseDraftInput,
  ExpenseDraftMultipartInput,
  ExpenseDraftPostInput,
  ExpensePage,
  ExpenseRevision,
  ExpenseRevisionPage,
  ExpenseUpdateInput,
  ListEntriesData,
  ManualValuationOverrideRequest,
  TransferCreate,
} from "@falak/core/api/generated";
import {
  keepPreviousData,
  type QueryClient,
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { useEffect, useMemo, useState } from "react";
import { opsApi } from "../../shared/api";
import { queryRoots } from "../../shared/query-keys";
import { usePermissions } from "../auth";
import { canReadEntries } from "../entry-rules";
import {
  asExpenseId,
  DEFAULT_PAGE_SIZE,
  type ExpenseId,
  type ListQuery,
  type ListStatus,
  type PageSize,
} from "../list";
import { toClosedPaymentMethod } from "../payment-rules";
import type {
  Expense,
  ExpenseDraft,
  ExpensePayment,
  PaymentMethod,
} from "../store";
import { useExpenseCategories } from "./expense-categories";
import {
  entryToUi,
  expenseDraftToBody,
  expenseToUi,
  paymentToUi,
} from "./expense-mappers";
import { moneyAccountKeys } from "./money-accounts";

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

/** Keep `list` as the prefix so `expenseKeys.list` invalidations refresh it. */
export const expenseKeys = {
  all: queryRoots.expenses,
  list: [...queryRoots.expenses, "list"] as const,
  listInfinite: (filters: ExpenseFilterParams) =>
    [...queryRoots.expenses, "list", "infinite", filters] as const,
  detail: (id: ExpenseId) => [...queryRoots.expenses, "detail", id] as const,
  file: (id: string) => [...queryRoots.expenses, "file", id] as const,
  attachmentFile: (entryId: string, attachmentId: string) =>
    [...queryRoots.expenses, "attachment-file", entryId, attachmentId] as const,
  drafts: [...queryRoots.expenses, "drafts"] as const,
  latestDraft: [...queryRoots.expenses, "drafts", "latest"] as const,
  draftFile: (id: string) =>
    [...queryRoots.expenses, "drafts", "file", id] as const,
  draftAttachmentFile: (draftId: string, attachmentId: string) =>
    [
      ...queryRoots.expenses,
      "drafts",
      "attachment-file",
      draftId,
      attachmentId,
    ] as const,
  /** Paged revision list of one expense. */
  revisions: (id: ExpenseId) =>
    [...queryRoots.expenses, "revisions", id] as const,
  /** Every loaded revision snapshot of one expense. */
  revisionsOf: (id: ExpenseId) =>
    [...queryRoots.expenses, "revision", id] as const,
  /** One revision with its snapshot. */
  revision: (id: ExpenseId, revision: number) =>
    [...queryRoots.expenses, "revision", id, revision] as const,
};

/** Revisions per history page. */
export const EXPENSE_REVISION_PAGE_SIZE = 20;

/**
 * Refreshes everything that shows one expense: the list, its detail with the
 * ledger, and its history. Every write that changes the expense calls this.
 */
function invalidateExpenseRecord(client: QueryClient, expenseId: string) {
  const id = asExpenseId(expenseId);
  void client.invalidateQueries({ queryKey: expenseKeys.list });
  void client.invalidateQueries({ queryKey: expenseKeys.detail(id) });
  void client.invalidateQueries({ queryKey: expenseKeys.revisions(id) });
  void client.invalidateQueries({ queryKey: expenseKeys.revisionsOf(id) });
}

export type ExpensesStatus = "disabled" | "loading" | "ready" | "error";

/** Next server page while the loaded rows are fewer than the server total. */
export function nextExpensePage(
  last: Pick<ExpensePage, "page" | "page_size" | "total">,
): number | undefined {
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

/**
 * Expenses loaded page by page for scroll-to-load. The query key holds search,
 * filters and sort, never the page. Previous rows stay mounted while a new
 * filter loads, so the list never flashes empty between requests.
 */
export function useExpensesInfiniteList(
  query: ExpenseListQuery,
  enabled = true,
): {
  items: Expense[];
  total: number;
  status: ListStatus;
  isFetching: boolean;
  isFetchingNextPage: boolean;
  hasMore: boolean;
  loadMore: () => void;
  refetch: () => void;
} {
  const categories = useExpenseCategories();
  const categorySlug = expenseCategoryOf(query);
  const categoryId = expenseCategoryIdOf(categorySlug, categories.data);
  // A category slug is requested only once it resolves to an id, so the server
  // never answers an unfiltered list under a category filter.
  const categoryReady = !categorySlug || Boolean(categoryId);
  const filters = expenseFilterParams(query, categories.data);
  const result = useInfiniteQuery({
    queryKey: categoryReady
      ? expenseKeys.listInfinite(filters)
      : ([...expenseKeys.list, "awaiting-category", categorySlug] as const),
    queryFn: ({ pageParam }) =>
      opsApi.listEntries({
        ...filters,
        page: pageParam,
        page_size: EXPENSE_LIST_PAGE_SIZE,
      }),
    initialPageParam: 1,
    getNextPageParam: nextExpensePage,
    placeholderData: keepPreviousData,
    enabled: enabled && categoryReady,
  });
  const pages = result.data?.pages;
  const items = useMemo(() => entryRowsFromPages(pages), [pages]);
  const total = pages?.at(-1)?.total ?? 0;
  // Placeholder pages belong to the previous filter: never page past them.
  const settled = !result.isPlaceholderData;
  const status = expenseListStatus({
    isError: result.isError || Boolean(categorySlug && categories.isError),
    hasData: Boolean(result.data),
    isPlaceholderData: result.isPlaceholderData,
    categoryReady,
  });
  return {
    items,
    total,
    status,
    isFetching: result.isFetching,
    isFetchingNextPage: result.isFetchingNextPage,
    hasMore: settled && categoryReady && result.hasNextPage,
    loadMore: () => {
      if (settled && result.hasNextPage && !result.isFetchingNextPage) {
        void result.fetchNextPage();
      }
    },
    refetch: () => void result.refetch(),
  };
}

/**
 * Unpaid expenses on the server, read as the total of a one-row page. It sits
 * under the list keys, so every expense write refreshes it. Zero until loaded.
 */
export function useUnpaidExpenseCount(enabled = true): number {
  const result = useQuery({
    queryKey: [...expenseKeys.list, "unpaid-count"] as const,
    queryFn: () =>
      opsApi.listEntries({ status: "unpaid", page: 1, page_size: 1 }),
    enabled,
  });
  return result.data?.total ?? 0;
}

/**
 * Query options of one entry detail. The detail view and the row prefetch
 * both use these, so the cache key and the fetcher cannot drift apart.
 */
export function expenseDetailQueryOptions(id: ExpenseId) {
  return {
    queryKey: expenseKeys.detail(id),
    queryFn: async () => entryToUi(await opsApi.getEntry(id)),
  };
}

export function useExpenseDetail(id: ExpenseId | undefined, enabled = true) {
  const permissions = usePermissions();
  const allowed = Boolean(id) && enabled && canReadEntries(permissions);
  const query = useQuery({
    // The fetcher only runs when `allowed`, which requires an id.
    ...expenseDetailQueryOptions(id ?? asExpenseId("")),
    enabled: allowed,
  });
  const status: ExpensesStatus = !allowed
    ? "disabled"
    : query.isError
      ? "error"
      : query.isSuccess
        ? "ready"
        : "loading";
  return { expense: query.data, status, refetch: query.refetch };
}

/** One ledger entry to record; the key makes retries idempotent server-side. */
export type PaymentInput = {
  /** Positive Toman amount. */
  amount: number;
  paidAt: string;
  method: PaymentMethod | ClosedPaymentMethod;
  moneyAccountId?: string;
  counterpartyPartyId?: string;
  direction?: "in" | "out";
  reference?: string;
  note?: string;
  idempotencyKey: string;
};

function toLegacyMethod(
  method: PaymentMethod | ClosedPaymentMethod,
): PaymentMethod {
  if (method === "card_on_pos" || method === "card_to_card") return "card";
  if (
    method === "bank_transfer" ||
    method === "online_gateway" ||
    method === "marketplace"
  ) {
    return "transfer";
  }
  if (method === "wallet") return "other";
  return method;
}

export function useExpenseActions() {
  const client = useQueryClient();
  // Payment writes refresh the list, this expense and its history, not the image blob.
  const invalidateLedger = (expenseId: string) => {
    invalidateExpenseRecord(client, expenseId);
    void client.invalidateQueries({ queryKey: queryRoots.financePayments });
    void client.invalidateQueries({ queryKey: moneyAccountKeys.all });
  };
  const create = useMutation({
    mutationFn: (draft: ExpenseDraft) =>
      opsApi.createExpense(expenseDraftToBody(draft)),
    onSuccess: () => client.invalidateQueries({ queryKey: expenseKeys.all }),
  });
  const record = useMutation({
    mutationFn: async ({
      expenseId,
      input,
    }: {
      expenseId: string;
      input: PaymentInput;
    }): Promise<ExpensePayment> => {
      if (input.moneyAccountId) {
        const payment = await opsApi.recordFinancePayment({
          direction: input.direction ?? "out",
          money_account_id: input.moneyAccountId,
          amount: String(input.amount),
          paid_at: input.paidAt,
          method: toClosedPaymentMethod(input.method),
          ...(input.counterpartyPartyId
            ? { counterparty_party_id: input.counterpartyPartyId }
            : {}),
          ...(input.reference ? { reference: input.reference } : {}),
          ...(input.note ? { note: input.note } : {}),
          idempotency_key: input.idempotencyKey,
          allocations: [{ entry_id: expenseId, amount: String(input.amount) }],
        });
        return {
          id: payment.id,
          amount: Math.round(Number(payment.amount_minor_units) / 10),
          paidAt: payment.paid_at,
          recordedAt: payment.recorded_at,
          method: toLegacyMethod(payment.method),
          reference: payment.reference ?? undefined,
          note: payment.note ?? undefined,
          recordedByName: payment.recorded_by_name,
          voidedAt: payment.voided_at ?? undefined,
          voidReason: payment.void_reason ?? undefined,
        };
      }
      const legacy = await opsApi.recordExpensePayment(expenseId, {
        amount: String(input.amount),
        method: toLegacyMethod(input.method),
        paid_at: input.paidAt,
        ...(input.reference ? { reference: input.reference } : {}),
        ...(input.note ? { note: input.note } : {}),
        idempotency_key: input.idempotencyKey,
      });
      return paymentToUi(legacy);
    },
    onSuccess: (_payment, { expenseId }) => invalidateLedger(expenseId),
    // A 409 means the expense moved on; refresh the ledger and the remaining
    // amount so the retry is based on the current balance.
    onError: (_error, { expenseId }) => invalidateLedger(expenseId),
  });
  const voidPaymentMutation = useMutation({
    mutationFn: ({
      expenseId,
      paymentId,
      reason,
    }: {
      expenseId: string;
      paymentId: string;
      reason: string;
    }) => opsApi.voidExpensePayment(expenseId, paymentId, { reason }),
    onSuccess: (_payment, { expenseId }) => invalidateLedger(expenseId),
    onError: (_error, { expenseId }) => invalidateLedger(expenseId),
  });
  return {
    createExpense: (draft: ExpenseDraft) =>
      create.mutateAsync(draft).then(expenseToUi),
    recordPayment: (
      expenseId: string,
      input: PaymentInput,
    ): Promise<ExpensePayment> => record.mutateAsync({ expenseId, input }),
    voidPayment: (
      expenseId: string,
      paymentId: string,
      reason: string,
    ): Promise<void> =>
      voidPaymentMutation
        .mutateAsync({ expenseId, paymentId, reason })
        .then(() => undefined),
  };
}

/**
 * Edits expense fields. The body names only the changed fields and the version
 * the edit started from; a stale version is refused with 409
 * `expense_version_conflict`, and the expense is refetched either way.
 */
export function useUpdateExpense() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ id, body }: { id: string; body: ExpenseUpdateInput }) =>
      opsApi.updateExpense(id, body),
    onSuccess: (_expense, { id }) => invalidateExpenseRecord(client, id),
    onError: (_error, { id }) => invalidateExpenseRecord(client, id),
  });
}

export type EntryCreateAttachment = {
  file: File;
  kind: "receipt" | "other";
  caption?: string;
  sha256?: string;
};

export type EntryCreateFormInput = {
  type: "in" | "out";
  categoryId: string;
  amount: string;
  title?: string;
  occurredAt: string;
  periodFrom?: string;
  periodTo?: string;
  dueOn?: string;
  moneyAccountId?: string;
  counterpartyPartyId?: string;
  personPartyId?: string;
  siteId?: string;
  notes?: string;
  payment?: {
    moneyAccountId: string;
    method: ClosedPaymentMethod;
    amount: string;
    paidAt: string;
  };
  attachment?: EntryCreateAttachment;
};

/**
 * Builds the entry create payload: multipart form input when a file is
 * attached, or the JSON `EntryCreate` body otherwise.
 */
export function buildCreateEntryBody(
  input: EntryCreateFormInput,
): EntryCreate | EntryCreateMultipartInput {
  const trimmedTitle = input.title?.trim();
  const trimmedNotes = input.notes?.trim();
  const payment = input.payment
    ? {
        money_account_id: input.payment.moneyAccountId,
        method: input.payment.method,
        amount: input.payment.amount,
        paid_at: input.payment.paidAt,
      }
    : undefined;
  const base = {
    type: input.type,
    category_id: input.categoryId,
    amount: input.amount,
    ...(trimmedTitle ? { title: trimmedTitle } : {}),
    occurred_at: input.occurredAt,
    ...(input.periodFrom ? { period_from: input.periodFrom } : {}),
    ...(input.periodTo ? { period_to: input.periodTo } : {}),
    ...(input.dueOn ? { due_on: input.dueOn } : {}),
    ...(input.moneyAccountId ? { money_account_id: input.moneyAccountId } : {}),
    ...(input.counterpartyPartyId
      ? { counterparty_party_id: input.counterpartyPartyId }
      : {}),
    ...(input.personPartyId ? { person_party_id: input.personPartyId } : {}),
    ...(input.siteId ? { site_id: input.siteId } : {}),
    ...(trimmedNotes ? { notes: trimmedNotes } : {}),
  };
  if (input.attachment?.file) {
    const caption = input.attachment.caption?.trim();
    return {
      ...base,
      ...(payment ? { payment: JSON.stringify(payment) } : {}),
      file: input.attachment.file,
      kind: input.attachment.kind,
      ...(caption ? { caption } : {}),
      ...(input.attachment.sha256 ? { sha256: input.attachment.sha256 } : {}),
    };
  }
  return {
    ...base,
    ...(payment ? { payment } : {}),
  };
}

/** Creates a posted M1 entry (`in` or `out`), with optional multipart file upload. */
export function useCreateEntry() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body: EntryCreate | EntryCreateMultipartInput) =>
      opsApi.createEntry(body).then(entryToUi),
    onSuccess: () => client.invalidateQueries({ queryKey: expenseKeys.all }),
  });
}

/** Records a transfer between two distinct active money accounts. */
export function useCreateTransfer() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body: TransferCreate) =>
      opsApi.createTransfer(body).then(entryToUi),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: expenseKeys.all });
      void client.invalidateQueries({ queryKey: queryRoots.moneyAccounts });
    },
  });
}

/** Edits an M1 entry (`in`, `out`, or `transfer`) under optimistic concurrency. */
export function useUpdateEntry() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ id, body }: { id: string; body: EntryUpdate }) =>
      opsApi.updateEntry(id, body).then(entryToUi),
    onSuccess: (_entry, { id }) => invalidateExpenseRecord(client, id),
    onError: (_error, { id }) => invalidateExpenseRecord(client, id),
  });
}

/** Voids a posted M1 entry (`in`, `out`, or `transfer`). */
export function useVoidEntry() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({
      id,
      expectedVersion,
      reason,
    }: {
      id: string;
      expectedVersion: number;
      reason: string;
    }) =>
      opsApi
        .voidEntry(id, { expected_version: expectedVersion, reason })
        .then(entryToUi),
    onSuccess: (_entry, { id }) => {
      invalidateExpenseRecord(client, id);
      void client.invalidateQueries({ queryKey: queryRoots.moneyAccounts });
    },
    onError: (_error, { id }) => invalidateExpenseRecord(client, id),
  });
}

/** Multi-file captioned attachment mutations on a posted entry. */
export function useEntryAttachmentActions() {
  const client = useQueryClient();
  const add = useMutation({
    mutationFn: ({
      entryId,
      body,
    }: {
      entryId: string;
      body: AttachmentMultipartInput;
    }) => opsApi.addEntryAttachment(entryId, body),
    onSuccess: (_att, { entryId }) => invalidateExpenseRecord(client, entryId),
  });
  const update = useMutation({
    mutationFn: ({
      entryId,
      attachmentId,
      body,
    }: {
      entryId: string;
      attachmentId: string;
      body: AttachmentUpdateInput;
    }) => opsApi.updateEntryAttachment(entryId, attachmentId, body),
    onSuccess: (_att, { entryId }) => invalidateExpenseRecord(client, entryId),
  });
  const remove = useMutation({
    mutationFn: ({
      entryId,
      attachmentId,
    }: {
      entryId: string;
      attachmentId: string;
    }) => opsApi.deleteEntryAttachment(entryId, attachmentId),
    onSuccess: (_res, { entryId }) => invalidateExpenseRecord(client, entryId),
  });
  return {
    addAttachment: (entryId: string, body: AttachmentMultipartInput) =>
      add.mutateAsync({ entryId, body }),
    updateAttachment: (
      entryId: string,
      attachmentId: string,
      body: AttachmentUpdateInput,
    ) => update.mutateAsync({ entryId, attachmentId, body }),
    deleteAttachment: (entryId: string, attachmentId: string) =>
      remove.mutateAsync({ entryId, attachmentId }),
    pending: add.isPending || update.isPending || remove.isPending,
  };
}

/** Multi-file captioned attachment mutations on an open expense draft. */
export function useDraftAttachmentActions() {
  const client = useQueryClient();
  const add = useMutation({
    mutationFn: ({
      draftId,
      body,
    }: {
      draftId: string;
      body: AttachmentMultipartInput;
    }) => opsApi.addExpenseDraftAttachment(draftId, body),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: expenseKeys.drafts });
    },
  });
  const update = useMutation({
    mutationFn: ({
      draftId,
      attachmentId,
      body,
    }: {
      draftId: string;
      attachmentId: string;
      body: AttachmentUpdateInput;
    }) => opsApi.updateExpenseDraftAttachment(draftId, attachmentId, body),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: expenseKeys.drafts });
    },
  });
  const remove = useMutation({
    mutationFn: ({
      draftId,
      attachmentId,
    }: {
      draftId: string;
      attachmentId: string;
    }) => opsApi.deleteExpenseDraftAttachment(draftId, attachmentId),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: expenseKeys.drafts });
    },
  });
  return {
    addAttachment: (draftId: string, body: AttachmentMultipartInput) =>
      add.mutateAsync({ draftId, body }),
    updateAttachment: (
      draftId: string,
      attachmentId: string,
      body: AttachmentUpdateInput,
    ) => update.mutateAsync({ draftId, attachmentId, body }),
    deleteAttachment: (draftId: string, attachmentId: string) =>
      remove.mutateAsync({ draftId, attachmentId }),
  };
}

/** Authenticated object URL for one entry attachment. */
export function useEntryAttachmentFile(
  entryId: string,
  attachmentId: string,
  enabled = true,
) {
  const query = useQuery({
    queryKey: expenseKeys.attachmentFile(entryId, attachmentId),
    queryFn: () => opsApi.downloadEntryAttachmentFile(entryId, attachmentId),
    staleTime: Number.POSITIVE_INFINITY,
    enabled: Boolean(entryId && attachmentId) && enabled,
  });
  const [url, setUrl] = useState<string>();
  useEffect(() => {
    if (!query.data) {
      setUrl(undefined);
      return;
    }
    const objectUrl = URL.createObjectURL(query.data);
    setUrl(objectUrl);
    return () => URL.revokeObjectURL(objectUrl);
  }, [query.data]);
  return {
    url,
    loading: query.isLoading,
    failed: query.isError,
    retry: () => void query.refetch(),
  };
}

/** Overrides an entry's valuation rate for one reference unit (`USD` / `GOLD_18K_GRAM`). */
export function useOverrideEntryValuation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({
      entryId,
      unit,
      body,
    }: {
      entryId: string;
      unit: string;
      body: ManualValuationOverrideRequest;
    }) => opsApi.overrideEntryValuation(entryId, unit, body),
    onSuccess: (_val, { entryId }) => invalidateExpenseRecord(client, entryId),
  });
}

/** Restores an entry to an earlier revision; the restore appends a new revision. */
export function useRestoreExpenseRevision() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({
      id,
      revision,
      expectedVersion,
    }: {
      id: string;
      revision: number;
      expectedVersion: number;
    }) =>
      opsApi.restoreEntryRevision(id, revision, {
        expected_version: expectedVersion,
      }),
    onSuccess: (_entry, { id }) => {
      invalidateExpenseRecord(client, id);
      void client.invalidateQueries({ queryKey: queryRoots.moneyAccounts });
    },
    onError: (_error, { id }) => invalidateExpenseRecord(client, id),
  });
}

/**
 * Newest-first revision history, loaded page by page. Only the summaries come
 * back; `useExpenseRevision` reads one revision's snapshot.
 */
export function useExpenseRevisions(id: ExpenseId | undefined, enabled = true) {
  return useInfiniteQuery({
    queryKey: expenseKeys.revisions(id ?? asExpenseId("")),
    queryFn: ({ pageParam }) => {
      if (!id) throw new Error("useExpenseRevisions requires a expense id");
      return opsApi.listEntryRevisions(id, {
        page: pageParam,
        page_size: EXPENSE_REVISION_PAGE_SIZE,
      });
    },
    initialPageParam: 1,
    getNextPageParam: (last: ExpenseRevisionPage) =>
      last.page * last.page_size < last.total ? last.page + 1 : undefined,
    enabled: Boolean(id) && enabled,
  });
}

/** One revision with its details and snapshot. */
export function useExpenseRevision(
  id: ExpenseId | undefined,
  revision: number,
  enabled = true,
) {
  return useQuery<ExpenseRevision>({
    queryKey: expenseKeys.revision(id ?? asExpenseId(""), revision),
    queryFn: () => {
      if (!id) throw new Error("useExpenseRevision requires a expense id");
      return opsApi.getEntryRevision(id, revision);
    },
    enabled: Boolean(id) && enabled,
  });
}

/** Object URL for a stored expense file, fetched with the bearer token and cached. */
export function useExpenseFile(id: string, enabled = true) {
  const query = useQuery({
    queryKey: expenseKeys.file(id),
    queryFn: () => opsApi.downloadExpenseFile(id),
    staleTime: Number.POSITIVE_INFINITY,
    enabled,
  });
  const [url, setUrl] = useState<string>();
  useEffect(() => {
    if (!query.data) {
      setUrl(undefined);
      return;
    }
    const objectUrl = URL.createObjectURL(query.data);
    setUrl(objectUrl);
    return () => URL.revokeObjectURL(objectUrl);
  }, [query.data]);
  const retry = () => {
    void query.refetch();
  };
  return { url, loading: query.isLoading, failed: query.isError, retry };
}

/** Author's latest open server draft, fetched fresh each time the wizard opens. */
export function useLatestExpenseDraft(enabled = true) {
  return useQuery<ApiExpenseDraft | null>({
    queryKey: expenseKeys.latestDraft,
    queryFn: async () => {
      const page = await opsApi.listExpenseDrafts({
        mine: true,
        page: 1,
        page_size: 1,
      });
      return page.items[0] ?? null;
    },
    enabled,
    staleTime: 0,
    gcTime: 0,
    refetchOnMount: "always",
    retry: false,
  });
}

/** Object URL for a stored draft attachment, fetched with the bearer token. */
export function useExpenseDraftFile(id: string | null, enabled = true) {
  const query = useQuery({
    queryKey: expenseKeys.draftFile(id ?? ""),
    queryFn: () => opsApi.downloadExpenseDraftFile(id ?? ""),
    staleTime: Number.POSITIVE_INFINITY,
    enabled: Boolean(id) && enabled,
    retry: false,
  });
  const [url, setUrl] = useState<string>();
  useEffect(() => {
    if (!query.data) {
      setUrl(undefined);
      return;
    }
    const objectUrl = URL.createObjectURL(query.data);
    setUrl(objectUrl);
    return () => URL.revokeObjectURL(objectUrl);
  }, [query.data]);
  return url;
}

/** Server-side expense draft mutations: save, update, post, and delete. */
export function useExpenseDraftActions() {
  const client = useQueryClient();
  const createDraft = useMutation({
    mutationFn: (body: ExpenseDraftInput | ExpenseDraftMultipartInput) =>
      opsApi.createExpenseDraft(body),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: expenseKeys.drafts });
    },
  });
  const updateDraft = useMutation({
    mutationFn: ({
      id,
      body,
    }: {
      id: string;
      body: ExpenseDraftInput | ExpenseDraftMultipartInput;
    }) => opsApi.updateExpenseDraft(id, body),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: expenseKeys.drafts });
    },
  });
  const postDraft = useMutation({
    mutationFn: ({ id, body }: { id: string; body?: ExpenseDraftPostInput }) =>
      opsApi.postExpenseDraft(id, body),
    onSuccess: () => client.invalidateQueries({ queryKey: expenseKeys.all }),
  });
  const deleteDraft = useMutation({
    mutationFn: (id: string) => opsApi.deleteExpenseDraft(id),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: expenseKeys.drafts });
    },
  });
  return {
    createDraft: (body: ExpenseDraftInput | ExpenseDraftMultipartInput) =>
      createDraft.mutateAsync(body),
    updateDraft: (
      id: string,
      body: ExpenseDraftInput | ExpenseDraftMultipartInput,
    ) => updateDraft.mutateAsync({ id, body }),
    postDraft: (id: string, body?: ExpenseDraftPostInput) =>
      postDraft.mutateAsync({ id, body }).then((posted) => {
        // The bill wizard only posts bill drafts; an asset sale answers an Entry.
        if ("type" in posted) {
          throw new Error("an asset-sale draft cannot be posted as a bill");
        }
        return expenseToUi(posted);
      }),
    deleteDraft: (id: string) => deleteDraft.mutateAsync(id),
    downloadFile: (id: string) => opsApi.downloadExpenseDraftFile(id),
  };
}
