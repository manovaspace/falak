"use client";

import { RowList } from "@manovaspace/ui";
import type { ExpenseListQuery } from "../../lib/data/expenses";
import { useI18n } from "../../lib/i18n";
import {
  type ListEmptyState,
  type ListLabels,
  ListResults,
  type ListStatus,
} from "../../lib/list";
import { queryViewState } from "../../lib/query-state";
import type { Expense } from "../../lib/store";
import { InlineLoadError } from "../InlineLoadError";
import { MobileRowsSkeleton, TableRowsSkeleton } from "../loading/Skeletons";
import { ExpenseRow } from "./ExpenseRow";

/** Scroll-to-load expense list: rows accumulate as the next pages arrive. */
export function ExpenseDirectory({
  query,
  expenses,
  list,
  labels,
  emptyState,
  selectedExpenseId,
  onOpen,
}: {
  query: ExpenseListQuery;
  expenses: Expense[];
  list: {
    total: number;
    status: ListStatus;
    hasMore: boolean;
    loadMore: () => void;
    refetch: () => void;
  };
  labels: ListLabels;
  emptyState: ListEmptyState;
  selectedExpenseId: string | null;
  onOpen: (expense: Expense) => void;
}) {
  const { t } = useI18n();
  const listStatus = list.status;
  const listView = queryViewState({
    isError: listStatus === "error",
    isPending: listStatus === "loading",
    isEmpty: list.total === 0 && expenses.length === 0,
  });
  const initialLoading = listView === "loading" && expenses.length === 0;

  return (
    <>
      {initialLoading ? (
        <div className="overflow-hidden rounded-xl border border-border bg-card max-md:border-0 max-md:rounded-none">
          <div className="hidden md:block">
            <table role="presentation" className="w-full">
              <tbody>
                <TableRowsSkeleton
                  widths={[
                    "w-10",
                    "w-3/5",
                    "w-20",
                    "w-24",
                    "w-20",
                    "w-28",
                    "w-6",
                  ]}
                />
              </tbody>
            </table>
          </div>
          <div className="md:hidden">
            <MobileRowsSkeleton />
          </div>
        </div>
      ) : null}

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
        renderItems={(items) => (
          <RowList variant="flush">
            {items.map((expense) => (
              <ExpenseRow
                key={expense.id}
                expense={expense}
                selected={selectedExpenseId === expense.id}
                onOpen={onOpen}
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
    </>
  );
}
