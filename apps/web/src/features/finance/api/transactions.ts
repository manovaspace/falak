"use client";

import {
  keepPreviousData,
  type QueryClient,
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { useMemo } from "react";
import type { TransactionUpdateInput } from "../../../lib/api-types";
import { canReadEntries } from "../../../lib/entry-rules";
import {
  asTransactionId,
  type ListStatus,
  type TransactionId,
} from "../../../lib/list";
import { toClosedPaymentMethod } from "../../../lib/payment-rules";
import type {
  Transaction,
  TransactionDraft,
  TransactionPayment,
} from "../../../lib/store";
import { opsApi } from "../../../shared/api";
import { useCan } from "../../../shared/capabilities";
import { queryRoots } from "../../../shared/query-keys";
import { type PaymentInput, toLegacyMethod } from "../model/entry-input";
import {
  entryToUi,
  paymentToUi,
  transactionDraftToBody,
  transactionToUi,
} from "../model/mappers";
import {
  CATEGORY_TRANSACTION_PAGE_SIZE,
  entryRowsFromPages,
  nextTransactionPage,
  TRANSACTION_LIST_PAGE_SIZE,
  type TransactionListQuery,
  type TransactionsStatus,
  toTransactionSortKey,
  transactionCategoryIdOf,
  transactionCategoryOf,
  transactionFilterParams,
  transactionListStatus,
  transactionsPageToResult,
} from "../model/transaction-list";
import { useTransactionCategories } from "./categories";
import { moneyAccountKeys, transactionKeys } from "./keys";

/**
 * Refreshes everything that shows one transaction: the list, its detail with the
 * ledger, and its history. Every write that changes the transaction calls this.
 */
export function invalidateTransactionRecord(
  client: QueryClient,
  transactionId: string,
) {
  const id = asTransactionId(transactionId);
  void client.invalidateQueries({ queryKey: transactionKeys.list });
  void client.invalidateQueries({ queryKey: transactionKeys.detail(id) });
  void client.invalidateQueries({ queryKey: transactionKeys.revisions(id) });
  void client.invalidateQueries({ queryKey: transactionKeys.revisionsOf(id) });
  void client.invalidateQueries({ queryKey: queryRoots.planStatus });
}

/**
 * Transactions loaded page by page for scroll-to-load. The query key holds search,
 * filters and sort, never the page. Previous rows stay mounted while a new
 * filter loads, so the list never flashes empty between requests.
 */
export function useTransactionsInfiniteList(
  query: TransactionListQuery,
  enabled = true,
): {
  items: Transaction[];
  total: number;
  status: ListStatus;
  isFetching: boolean;
  isFetchingNextPage: boolean;
  hasMore: boolean;
  loadMore: () => void;
  refetch: () => void;
} {
  const categories = useTransactionCategories();
  const categorySlug = transactionCategoryOf(query);
  const categoryId = transactionCategoryIdOf(categorySlug, categories.data);
  // A category slug is requested only once it resolves to an id, so the server
  // never answers an unfiltered list under a category filter.
  const categoryReady = !categorySlug || Boolean(categoryId);
  const filters = transactionFilterParams(query, categories.data);
  const result = useInfiniteQuery({
    queryKey: categoryReady
      ? transactionKeys.listInfinite(filters)
      : ([...transactionKeys.list, "awaiting-category", categorySlug] as const),
    queryFn: ({ pageParam }) =>
      opsApi.listEntries({
        ...filters,
        page: pageParam,
        page_size: TRANSACTION_LIST_PAGE_SIZE,
      }),
    initialPageParam: 1,
    getNextPageParam: nextTransactionPage,
    placeholderData: keepPreviousData,
    enabled: enabled && categoryReady,
  });
  const pages = result.data?.pages;
  const items = useMemo(() => entryRowsFromPages(pages), [pages]);
  const total = pages?.at(-1)?.total ?? 0;
  // Placeholder pages belong to the previous filter: never page past them.
  const settled = !result.isPlaceholderData;
  const status = transactionListStatus({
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
 * Unpaid transactions on the server, read as the total of a one-row page. It sits
 * under the list keys, so every transaction write refreshes it. Zero until loaded.
 */
/**
 * One page of a category's transactions in the default sort. The previous page
 * stays on screen while the next one loads.
 */
export function useCategoryTransactionsPage(categoryId: string, page: number) {
  return useQuery({
    queryKey: transactionKeys.byCategory(categoryId, page),
    queryFn: () =>
      opsApi.listTransactions({
        category_id: categoryId,
        page,
        page_size: CATEGORY_TRANSACTION_PAGE_SIZE,
        sort: toTransactionSortKey(null),
      }),
    placeholderData: (previous) => previous,
  });
}

/**
 * Infinite-scroll list of a category's transactions in the default sort.
 */
export function useCategoryTransactionsInfinite(categoryId: string) {
  const result = useInfiniteQuery({
    queryKey: transactionKeys.byCategoryInfinite(categoryId),
    queryFn: ({ pageParam }) =>
      opsApi.listTransactions({
        category_id: categoryId,
        page: pageParam,
        page_size: CATEGORY_TRANSACTION_PAGE_SIZE,
        sort: toTransactionSortKey(null),
      }),
    initialPageParam: 1,
    getNextPageParam: (lastPage) =>
      lastPage.page * lastPage.page_size < lastPage.total
        ? lastPage.page + 1
        : undefined,
  });
  const pages = result.data?.pages;
  const items = useMemo(
    () => (pages ?? []).flatMap((p) => transactionsPageToResult(p).items),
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

/** Unpaid transaction count query; `data.total` is the count, and the query reports failures. */
export function useUnpaidTransactionQuery(enabled = true) {
  return useQuery({
    queryKey: [...transactionKeys.list, "unpaid-count"] as const,
    queryFn: () =>
      opsApi.listEntries({ status: "unpaid", page: 1, page_size: 1 }),
    enabled,
  });
}

export function useUnpaidTransactionCount(enabled = true): number {
  return useUnpaidTransactionQuery(enabled).data?.total ?? 0;
}

/**
 * Query options of one entry detail. The detail view and the row prefetch
 * both use these, so the cache key and the fetcher cannot drift apart.
 */
export function transactionDetailQueryOptions(id: TransactionId) {
  return {
    queryKey: transactionKeys.detail(id),
    queryFn: async () => entryToUi(await opsApi.getEntry(id)),
  };
}

export function useTransactionDetail(
  id: TransactionId | undefined,
  enabled = true,
) {
  const can = useCan();
  const allowed = Boolean(id) && enabled && canReadEntries(can);
  const query = useQuery({
    // The fetcher only runs when `allowed`, which requires an id.
    ...transactionDetailQueryOptions(id ?? asTransactionId("")),
    enabled: allowed,
  });
  const status: TransactionsStatus = !allowed
    ? "disabled"
    : query.isError
      ? "error"
      : query.isSuccess
        ? "ready"
        : "loading";
  return { transaction: query.data, status, refetch: query.refetch };
}

export function useTransactionActions() {
  const client = useQueryClient();
  // Payment writes refresh the list, this transaction and its history, not the image blob.
  const invalidateLedger = (transactionId: string) => {
    invalidateTransactionRecord(client, transactionId);
    void client.invalidateQueries({ queryKey: queryRoots.financePayments });
    void client.invalidateQueries({ queryKey: queryRoots.cheques });
    void client.invalidateQueries({ queryKey: moneyAccountKeys.all });
  };
  const create = useMutation({
    mutationFn: (draft: TransactionDraft) =>
      opsApi.createTransaction(transactionDraftToBody(draft)),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: queryRoots.planStatus });
      return client.invalidateQueries({ queryKey: transactionKeys.all });
    },
  });
  const record = useMutation({
    mutationFn: async ({
      transactionId,
      input,
    }: {
      transactionId: string;
      input: PaymentInput;
    }): Promise<TransactionPayment> => {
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
          allocations: [
            { entry_id: transactionId, amount: String(input.amount) },
          ],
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
      const legacy = await opsApi.recordTransactionPayment(transactionId, {
        amount: String(input.amount),
        method: toLegacyMethod(input.method),
        paid_at: input.paidAt,
        ...(input.reference ? { reference: input.reference } : {}),
        ...(input.note ? { note: input.note } : {}),
        idempotency_key: input.idempotencyKey,
      });
      return paymentToUi(legacy);
    },
    onSuccess: (_payment, { transactionId }) => invalidateLedger(transactionId),
    // A 409 means the transaction moved on; refresh the ledger and the remaining
    // amount so the retry is based on the current balance.
    onError: (_error, { transactionId }) => invalidateLedger(transactionId),
  });
  const voidPaymentMutation = useMutation({
    mutationFn: ({
      transactionId,
      paymentId,
      reason,
    }: {
      transactionId: string;
      paymentId: string;
      reason: string;
    }) => opsApi.voidTransactionPayment(transactionId, paymentId, { reason }),
    onSuccess: (_payment, { transactionId }) => invalidateLedger(transactionId),
    onError: (_error, { transactionId }) => invalidateLedger(transactionId),
  });
  return {
    createTransaction: (draft: TransactionDraft) =>
      create.mutateAsync(draft).then(transactionToUi),
    recordPayment: (
      transactionId: string,
      input: PaymentInput,
    ): Promise<TransactionPayment> =>
      record.mutateAsync({ transactionId, input }),
    voidPayment: (
      transactionId: string,
      paymentId: string,
      reason: string,
    ): Promise<void> =>
      voidPaymentMutation
        .mutateAsync({ transactionId, paymentId, reason })
        .then(() => undefined),
  };
}

/**
 * Edits transaction fields. The body names only the changed fields and the version
 * the edit started from; a stale version is refused with 409
 * `transaction_version_conflict`, and the transaction is refetched either way.
 */
export function useUpdateTransaction() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ id, body }: { id: string; body: TransactionUpdateInput }) =>
      opsApi.updateTransaction(id, body),
    onSuccess: (_transaction, { id }) =>
      invalidateTransactionRecord(client, id),
    onError: (_error, { id }) => invalidateTransactionRecord(client, id),
  });
}
