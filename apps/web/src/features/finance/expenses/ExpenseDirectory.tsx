"use client";

import { RowList } from "@manovaspace/ui";
import { useMinimumVisible } from "@manovaspace/ui/loading";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { MIN_SKELETON_MS } from "../../../components/loading/min-skeleton";
import type { ExpenseListQuery } from "../../../lib/data/expenses";
import { useI18n } from "../../../lib/i18n";
import {
  type ListEmptyState,
  type ListLabels,
  ListResults,
  type ListStatus,
} from "../../../lib/list";
import { queryViewState } from "../../../lib/query-state";
import type { Expense } from "../../../lib/store";
import { ExpenseRow } from "./ExpenseRow";
import { ExpenseRowsSkeleton } from "./ExpenseRowsSkeleton";

/** Scroll-to-load expense list: rows accumulate as the next pages arrive. */
export function ExpenseDirectory({
  query,
  expenses,
  list,
  labels,
  emptyState,
  selectedExpenseId,
  onOpen,
  onPrefetch,
}: {
  query: ExpenseListQuery;
  expenses: Expense[];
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
  selectedExpenseId: string | null;
  onOpen: (expense: Expense) => void;
  /** Called when a row is about to be opened, to warm its detail. */
  onPrefetch?: (expense: Expense) => void;
}) {
  const { t } = useI18n();
  const listStatus = list.status;
  const listView = queryViewState({
    isError: listStatus === "error",
    isPending: listStatus === "loading",
    isEmpty: list.total === 0 && expenses.length === 0,
  });
  const initialLoading = listView === "loading" && expenses.length === 0;
  // The skeleton is the only content while it is held: rows and the empty
  // state wait until it goes, so they never render beside it.
  const showSkeleton = useMinimumVisible(initialLoading, MIN_SKELETON_MS);

  if (showSkeleton) return <ExpenseRowsSkeleton />;

  return (
    <ListResults
      mode="load-more"
      storageKey="expenses"
      query={query}
      total={list.total}
      status={listStatus}
      items={expenses}
      onPageChange={() => undefined}
      onSizeChange={() => undefined}
      onLoadMore={list.loadMore}
      hasMore={list.hasMore}
      loadingMore={list.isFetchingNextPage}
      renderItems={(items) => (
        <RowList variant="flush">
          {items.map((expense) => (
            <ExpenseRow
              key={expense.id}
              expense={expense}
              selected={selectedExpenseId === expense.id}
              onOpen={onOpen}
              onPrefetch={onPrefetch}
            />
          ))}
        </RowList>
      )}
      emptyState={emptyState}
      errorState={
        <InlineLoadError
          message={t("expensesLoadFailed")}
          onRetry={list.refetch}
        />
      }
      labels={labels}
    />
  );
}
