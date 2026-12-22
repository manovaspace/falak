"use client";

import { RowList } from "@manovaspace/ui";
import { useDelayedLoading } from "@manovaspace/ui/loading";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { SKELETON_DELAY_MS } from "../../../components/loading/min-skeleton";
import { useI18n } from "../../../lib/i18n";
import {
  type ListEmptyState,
  type ListLabels,
  ListResults,
  type ListStatus,
} from "../../../lib/list";
import { queryViewState } from "../../../lib/query-state";
import type { Transaction } from "../../../lib/store";
import type { TransactionListQuery } from "../model/transaction-list";
import { TransactionRow } from "./TransactionRow";
import { TransactionRowsSkeleton } from "./TransactionRowsSkeleton";

/** Scroll-to-load transaction list: rows accumulate as the next pages arrive. */
export function TransactionDirectory({
  query,
  transactions,
  list,
  labels,
  emptyState,
  onOpen,
  onPrefetch,
}: {
  query: TransactionListQuery;
  transactions: Transaction[];
  list: {
    total: number;
    status: ListStatus;
    hasMore: boolean;
    /** A next page is loading; the list shows its spinner, rows stay. */
    isFetchingNextPage?: boolean;
    loadMore: () => void;
    refetch: () => void;
  };
  labels: ListLabels;
  emptyState: ListEmptyState;
  onOpen: (transaction: Transaction) => void;
  /** Called when a row is about to be opened, to warm its detail. */
  onPrefetch?: (transaction: Transaction) => void;
}) {
  const { t } = useI18n();
  const listStatus = list.status;
  const listView = queryViewState({
    isError: listStatus === "error",
    isPending: listStatus === "loading",
    isEmpty: list.total === 0 && transactions.length === 0,
  });
  const initialLoading = listView === "loading" && transactions.length === 0;
  // Delayed skeleton avoids flash on fast responses; during the quiet window
  // return null so rows and the empty state never flash before data arrives.
  const showSkeleton = useDelayedLoading(initialLoading, SKELETON_DELAY_MS);

  if (showSkeleton) return <TransactionRowsSkeleton />;
  if (initialLoading) return null;

  return (
    <ListResults
      mode="load-more"
      storageKey="transactions"
      query={query}
      total={list.total}
      status={listStatus}
      items={transactions}
      onPageChange={() => undefined}
      onSizeChange={() => undefined}
      onLoadMore={list.loadMore}
      hasMore={list.hasMore}
      loadingMore={list.isFetchingNextPage}
      renderItems={(items) => (
        <RowList variant="flush">
          {items.map((transaction) => (
            <TransactionRow
              key={transaction.id}
              transaction={transaction}
              onOpen={onOpen}
              onPrefetch={onPrefetch}
            />
          ))}
        </RowList>
      )}
      emptyState={emptyState}
      errorState={
        <InlineLoadError
          message={t("transactionsLoadFailed")}
          onRetry={list.refetch}
        />
      }
      labels={labels}
    />
  );
}
