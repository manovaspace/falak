"use client";

import type { ExpenseUpdateInput } from "@falak/core/api/generated";
import {
  keepPreviousData,
  type QueryClient,
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { useMemo } from "react";
import { canReadEntries } from "../../../lib/entry-rules";
import {
  asExpenseId,
  type ExpenseId,
  type ListStatus,
} from "../../../lib/list";
import { toClosedPaymentMethod } from "../../../lib/payment-rules";
import type { Expense, ExpenseDraft, ExpensePayment } from "../../../lib/store";
import { opsApi } from "../../../shared/api";
import { useCan } from "../../../shared/capabilities";
import { queryRoots } from "../../../shared/query-keys";
import { type PaymentInput, toLegacyMethod } from "../model/entry-input";
import {
  CATEGORY_EXPENSE_PAGE_SIZE,
  EXPENSE_LIST_PAGE_SIZE,
  type ExpenseListQuery,
  type ExpensesStatus,
  entryRowsFromPages,
  expenseCategoryIdOf,
  expenseCategoryOf,
  expenseFilterParams,
  expenseListStatus,
  expensesPageToResult,
  nextExpensePage,
  toExpenseSortKey,
} from "../model/expense-list";
import {
  entryToUi,
  expenseDraftToBody,
  expenseToUi,
  paymentToUi,
} from "../model/mappers";
import { useExpenseCategories } from "./categories";
import { expenseKeys, moneyAccountKeys } from "./keys";

/**
 * Refreshes everything that shows one expense: the list, its detail with the
 * ledger, and its history. Every write that changes the expense calls this.
 */
export function invalidateExpenseRecord(
  client: QueryClient,
  expenseId: string,
) {
  const id = asExpenseId(expenseId);
  void client.invalidateQueries({ queryKey: expenseKeys.list });
  void client.invalidateQueries({ queryKey: expenseKeys.detail(id) });
  void client.invalidateQueries({ queryKey: expenseKeys.revisions(id) });
  void client.invalidateQueries({ queryKey: expenseKeys.revisionsOf(id) });
  void client.invalidateQueries({ queryKey: queryRoots.planStatus });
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
/**
 * One page of a category's expenses in the default sort. The previous page
 * stays on screen while the next one loads.
 */
export function useCategoryExpensesPage(categoryId: string, page: number) {
  return useQuery({
    queryKey: expenseKeys.byCategory(categoryId, page),
    queryFn: () =>
      opsApi.listExpenses({
        category_id: categoryId,
        page,
        page_size: CATEGORY_EXPENSE_PAGE_SIZE,
        sort: toExpenseSortKey(null),
      }),
    placeholderData: (previous) => previous,
  });
}

/**
 * Infinite-scroll list of a category's expenses in the default sort.
 */
export function useCategoryExpensesInfinite(categoryId: string) {
  const result = useInfiniteQuery({
    queryKey: expenseKeys.byCategoryInfinite(categoryId),
    queryFn: ({ pageParam }) =>
      opsApi.listExpenses({
        category_id: categoryId,
        page: pageParam,
        page_size: CATEGORY_EXPENSE_PAGE_SIZE,
        sort: toExpenseSortKey(null),
      }),
    initialPageParam: 1,
    getNextPageParam: (lastPage) =>
      lastPage.page * lastPage.page_size < lastPage.total
        ? lastPage.page + 1
        : undefined,
  });
  const pages = result.data?.pages;
  const items = useMemo(
    () => (pages ?? []).flatMap((p) => expensesPageToResult(p).items),
    [pages],
  );
  const total = pages?.at(-1)?.total ?? 0;
  return {
    items,
    total,
    isError: result.isError,
    isPending: result.isPending,
    isFetchingNextPage: result.isFetchingNextPage,
    hasMore: Boolean(result.hasNextPage),
    loadMore: () => {
      if (result.hasNextPage && !result.isFetchingNextPage) {
        void result.fetchNextPage();
      }
    },
    refetch: () => void result.refetch(),
  };
}

/** Unpaid expense count query; `data.total` is the count, and the query reports failures. */
export function useUnpaidExpenseQuery(enabled = true) {
  return useQuery({
    queryKey: [...expenseKeys.list, "unpaid-count"] as const,
    queryFn: () =>
      opsApi.listEntries({ status: "unpaid", page: 1, page_size: 1 }),
    enabled,
  });
}

export function useUnpaidExpenseCount(enabled = true): number {
  return useUnpaidExpenseQuery(enabled).data?.total ?? 0;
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
  const can = useCan();
  const allowed = Boolean(id) && enabled && canReadEntries(can);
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

export function useExpenseActions() {
  const client = useQueryClient();
  // Payment writes refresh the list, this expense and its history, not the image blob.
  const invalidateLedger = (expenseId: string) => {
    invalidateExpenseRecord(client, expenseId);
    void client.invalidateQueries({ queryKey: queryRoots.financePayments });
    void client.invalidateQueries({ queryKey: queryRoots.cheques });
    void client.invalidateQueries({ queryKey: moneyAccountKeys.all });
  };
  const create = useMutation({
    mutationFn: (draft: ExpenseDraft) =>
      opsApi.createExpense(expenseDraftToBody(draft)),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: queryRoots.planStatus });
      return client.invalidateQueries({ queryKey: expenseKeys.all });
    },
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
          ...(input.chequeId ? { cheque_id: input.chequeId } : {}),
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
