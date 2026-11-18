"use client";

import type { ExpensePage, ListExpensesData } from "@falak/core/api/generated";
import {
  keepPreviousData,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { useEffect, useMemo, useState } from "react";
import { opsApi } from "../api";
import { usePermissions } from "../auth";
import {
  asExpenseId,
  type ExpenseId,
  type ListQuery,
  type ListStatus,
  listSearchParams,
  pageFromSearch,
  pageSizeFromSearch,
} from "../list";
import type {
  Expense,
  ExpenseDraft,
  ExpensePayment,
  PaymentMethod,
} from "../store";
import { expenseDraftToBody, expenseToUi, paymentToUi } from "./mappers";

/** Wait for a pause in typing before asking the server for a new page. */
export const EXPENSE_SEARCH_DEBOUNCE_MS = 250;

/**
 * Server parameters for one expense page, taken from the generated client so
 * the web cannot drift from the OpenAPI contract.
 */
export type ExpenseListRequest = NonNullable<ListExpensesData["query"]>;

/** Sort values the generated contract accepts. */
export type ExpenseSortKey = NonNullable<ExpenseListRequest["sort"]>;

/** Status values the generated contract accepts; "all" is a UI-only value. */
export type ExpenseStatusParam = NonNullable<ExpenseListRequest["status"]>;
export type ExpenseStatusFilter = ExpenseStatusParam | "all";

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

const sortKeys: readonly string[] = EXPENSE_SORT_KEYS;
const statusKeys: readonly string[] = EXPENSE_STATUS_KEYS;

/** Read model handed to `ListResults`; filters are URL-safe strings. */
export type ExpenseListQuery = ListQuery<ExpenseSortKey>;

const STATUS_FILTER = "status";
const CATEGORY_FILTER = "category";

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

/** Status chip value from the shared query filters. */
export function expenseStatusOf(
  query: Pick<ExpenseListQuery, "filters">,
): ExpenseStatusFilter {
  return toExpenseStatusFilter(filterValue(query, STATUS_FILTER));
}

/** Optional category filter from the shared query filters. */
export function expenseCategoryOf(
  query: Pick<ExpenseListQuery, "filters">,
): string | undefined {
  return filterValue(query, CATEGORY_FILTER);
}

/**
 * Translate the typed list query into exactly the server's parameters. Blank
 * search text and "all" filters are omitted; trimming happens once here.
 */
export function expenseListParams(query: ExpenseListQuery): ExpenseListRequest {
  const params: ExpenseListRequest = {
    page: query.page,
    page_size: query.size,
    sort: query.sort,
  };
  const q = query.q.trim();
  if (q) params.q = q;
  const status = expenseStatusOf(query);
  if (status !== "all") params.status = status;
  const categoryId = expenseCategoryOf(query);
  if (categoryId) params.category_id = categoryId;
  return params;
}

/** Read the list state from a URL search string, ignoring stale values. */
export function expenseListQueryFromSearch(search: string): ExpenseListQuery {
  const params = new URLSearchParams(search);
  const filters: Record<string, string> = {};
  const status = toExpenseStatusFilter(params.get(STATUS_FILTER));
  if (status !== "all") filters[STATUS_FILTER] = status;
  const category = params.get(CATEGORY_FILTER)?.trim();
  if (category) filters[CATEGORY_FILTER] = category;
  return {
    page: pageFromSearch(search),
    size: pageSizeFromSearch(search),
    q: params.get("q") ?? "",
    filters,
    sort: toExpenseSortKey(params.get("sort")),
  };
}

/**
 * Canonical expense URL. Page 1 and the default size are implied by the shared
 * contract; search, filter and sort stay explicit so the URL is the state.
 */
export function expenseListSearch(query: ExpenseListQuery): URLSearchParams {
  const params = listSearchParams({ page: query.page, size: query.size });
  const q = query.q.trim();
  if (q) params.set("q", q);
  const status = expenseStatusOf(query);
  if (status !== "all") params.set(STATUS_FILTER, status);
  const categoryId = expenseCategoryOf(query);
  if (categoryId) params.set(CATEGORY_FILTER, categoryId);
  params.set("sort", query.sort);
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

export const expenseKeys = {
  all: ["expenses"] as const,
  list: ["expenses", "list"] as const,
  listQuery: (params: ExpenseListRequest) =>
    ["expenses", "list", params] as const,
  detail: (id: ExpenseId) => ["expenses", "detail", id] as const,
  file: (id: string) => ["expenses", "file", id] as const,
};

export type ExpensesStatus = "disabled" | "loading" | "ready" | "error";

/**
 * One server page per query. Previous rows stay mounted while the next page or
 * a new filter loads, so the list never flashes empty between requests.
 */
export function useExpensesList(
  query: ExpenseListQuery,
  enabled = true,
): {
  items: Expense[];
  total: number;
  status: ListStatus;
  isFetching: boolean;
  refetch: () => void;
} {
  const params = expenseListParams(query);
  const result = useQuery({
    queryKey: expenseKeys.listQuery(params),
    queryFn: async () =>
      expensesPageToResult(await opsApi.listExpenses(params)),
    enabled,
    placeholderData: keepPreviousData,
  });
  const status: ListStatus = result.isError
    ? "error"
    : result.isFetching || !result.data
      ? "loading"
      : "ready";
  const items = useMemo(() => result.data?.items ?? [], [result.data]);
  return {
    items,
    total: result.data?.total ?? 0,
    status,
    isFetching: result.isFetching,
    refetch: () => void result.refetch(),
  };
}

/**
 * One expense with its payment ledger. List rows omit the ledger, so the
 * timeline reads from here; roles without `expenses.read` never fire it.
 */
export function useExpenseDetail(id: ExpenseId | undefined, enabled = true) {
  const permissions = usePermissions();
  const allowed = Boolean(id) && enabled && permissions.has("expenses.read");
  const query = useQuery({
    queryKey: expenseKeys.detail(id ?? asExpenseId("")),
    queryFn: async () => {
      if (!id) throw new Error("useExpenseDetail requires a expense id");
      return expenseToUi(await opsApi.getExpense(id));
    },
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
  method: PaymentMethod;
  reference?: string;
  note?: string;
  idempotencyKey: string;
};

export function useExpenseActions() {
  const client = useQueryClient();
  // Payment writes refresh the list and this expense, not the image blob.
  const invalidateLedger = (expenseId: string) => {
    void client.invalidateQueries({ queryKey: expenseKeys.list });
    void client.invalidateQueries({
      queryKey: expenseKeys.detail(asExpenseId(expenseId)),
    });
  };
  const create = useMutation({
    mutationFn: (draft: ExpenseDraft) =>
      opsApi.createExpense(expenseDraftToBody(draft)),
    onSuccess: () => client.invalidateQueries({ queryKey: expenseKeys.all }),
  });
  const record = useMutation({
    mutationFn: ({
      expenseId,
      input,
    }: {
      expenseId: string;
      input: PaymentInput;
    }) =>
      opsApi.recordExpensePayment(expenseId, {
        amount: String(input.amount),
        method: input.method,
        paid_at: input.paidAt,
        ...(input.reference ? { reference: input.reference } : {}),
        ...(input.note ? { note: input.note } : {}),
        idempotency_key: input.idempotencyKey,
      }),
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
    ): Promise<ExpensePayment> =>
      record.mutateAsync({ expenseId, input }).then(paymentToUi),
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
  return { url, loading: query.isLoading, failed: query.isError };
}
