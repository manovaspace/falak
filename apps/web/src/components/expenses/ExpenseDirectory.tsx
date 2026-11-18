"use client";

import type { ExpenseListQuery } from "../../lib/data/expenses";
import { useI18n } from "../../lib/i18n";
import {
  type ListEmptyState,
  type ListLabels,
  ListResults,
  type ListStatus,
  type PageSize,
} from "../../lib/list";
import { queryViewState } from "../../lib/query-state";
import type { Expense } from "../../lib/store";
import { InlineLoadError } from "../InlineLoadError";
import { MobileRowsSkeleton, TableRowsSkeleton } from "../loading/Skeletons";
import { ExpenseRow } from "./ExpenseRow";

export function ExpenseDirectory({
  query,
  expenses,
  list,
  labels,
  emptyState,
  canRecord,
  selectedExpenseId,
  onOpen,
  onQuickPayment,
  onPageChange,
  onSizeChange,
}: {
  query: ExpenseListQuery;
  expenses: Expense[];
  list: {
    total: number;
    status: ListStatus;
    refetch: () => void;
  };
  labels: ListLabels;
  emptyState: ListEmptyState;
  canRecord: boolean;
  selectedExpenseId: string | null;
  onOpen: (expense: Expense) => void;
  onQuickPayment: (expense: Expense) => void;
  onPageChange: (page: number) => void;
  onSizeChange: (size: PageSize) => void;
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
        mode="pages"
        compactPager
        storageKey="expenses"
        pageSize={query.size}
        query={query}
        total={list.total}
        status={listStatus}
        items={expenses}
        onPageChange={onPageChange}
        onSizeChange={onSizeChange}
        onLoadMore={() => undefined}
        hasMore={false}
        renderItems={(items) => (
          <ul className="m-0 grid list-none gap-3 p-0 sm:grid-cols-2 xl:grid-cols-3">
            {items.map((expense) => (
              <li key={expense.id}>
                <ExpenseRow
                  expense={expense}
                  selected={selectedExpenseId === expense.id}
                  canRecord={canRecord}
                  onOpen={onOpen}
                  onQuickPayment={onQuickPayment}
                />
              </li>
            ))}
          </ul>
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
