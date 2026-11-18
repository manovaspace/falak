"use client";

import { Button, EntityBrowser, FloatingActionButton } from "@manovaspace/ui";
import { useCallback, useMemo, useRef, useState } from "react";
import { usePermissions } from "../lib/auth";
import { useExpenseCategories } from "../lib/data/expense-categories";
import { type PaymentInput, useExpenseDetail } from "../lib/data/expenses";
import { displayName } from "../lib/display-name";
import { expenseListLabels } from "../lib/expense-list-copy";
import { focusRow } from "../lib/focus-row";
import { useI18n } from "../lib/i18n";
import { asExpenseId, type ExpenseId } from "../lib/list";
import type { Expense, ExpensePayment } from "../lib/store";
import { ExpenseDetailDialog } from "./expenses/ExpenseDetailDialog";
import { ExpenseDirectory } from "./expenses/ExpenseDirectory";
import { useExpenseEmptyStates } from "./expenses/ExpenseListEmpty";
import { ExpensesToolbar } from "./expenses/ExpensesToolbar";
import { useExpensesQuery } from "./expenses/use-expenses-query";
import Icon from "./Icon";
import { PaymentSheet } from "./PaymentSheet";
import { VoidPaymentSheet } from "./VoidPaymentSheet";

export type ExpensesPageProps = {
  onOpenExpenseWizard: () => void;
  recordPayment: (
    expenseId: string,
    input: PaymentInput,
  ) => Promise<ExpensePayment>;
  voidPayment: (
    expenseId: string,
    paymentId: string,
    reason: string,
  ) => Promise<void>;
};

export default function ExpensesPage({
  onOpenExpenseWizard,
  recordPayment,
  voidPayment,
}: ExpensesPageProps) {
  const { locale, t, localizeDigits } = useI18n();
  const permissions = usePermissions();
  const { data: categories = [] } = useExpenseCategories();
  const expensesQuery = useExpensesQuery();
  const { query, list } = expensesQuery;
  const expenses = list.items;
  const [selectedExpenseId, setSelectedExpenseId] = useState<ExpenseId | null>(
    null,
  );
  const [paymentOpen, setPaymentOpen] = useState(false);
  const [voidTarget, setVoidTarget] = useState<ExpensePayment | null>(null);
  const lastOpenedRowId = useRef<ExpenseId | null>(null);

  // The list row renders the dialog immediately; the detail query adds the ledger.
  const selectedRow = useMemo(
    () => expenses.find((expense) => expense.id === selectedExpenseId) ?? null,
    [expenses, selectedExpenseId],
  );
  const detail = useExpenseDetail(selectedExpenseId ?? undefined);
  const selectedExpense = detail.expense ?? selectedRow;
  const canRecord = permissions.has("expenses.payments.record");
  const canEdit = permissions.has("expenses.write");
  const canReadHistory = permissions.has("expenses.history.read");
  const canRestore = permissions.has("expenses.history.restore");
  const cat = selectedExpense
    ? categories.find((c) => c.id === selectedExpense.categoryId)
    : undefined;
  const historicName = selectedExpense
    ? locale === "fa"
      ? selectedExpense.categoryNameFA
      : selectedExpense.categoryNameEN
    : undefined;
  const selectedCategoryName = selectedExpense
    ? cat
      ? locale === "fa"
        ? cat.name_fa
        : cat.name_en
      : historicName || selectedExpense.categoryId
    : undefined;

  const openExpense = useCallback((expense: Expense) => {
    const id = asExpenseId(expense.id);
    lastOpenedRowId.current = id;
    setSelectedExpenseId(id);
    setPaymentOpen(false);
    setVoidTarget(null);
  }, []);

  const closeExpense = useCallback(() => {
    setSelectedExpenseId(null);
    setPaymentOpen(false);
    setVoidTarget(null);
  }, []);

  const labels = expenseListLabels(localizeDigits, t);
  const emptyState = useExpenseEmptyStates(
    expensesQuery.clearFilters,
    list.refetch,
  );

  return (
    <div className="space-y-6 pb-28 lg:pb-6">
      {/* Entity Browser Standard (Title, Toolbar, Data Table, Detail Drawer) */}
      <div className="page !pt-1 !pb-4">
        <EntityBrowser
          className="space-y-2 !py-0 sm:!py-1 max-w-6xl [&>div:first-child]:flex-row [&>div:first-child]:items-center [&>div:first-child]:justify-between [&>div:last-child]:rounded-none [&>div:last-child]:border-0 [&>div:last-child]:shadow-none"
          aria-label={t("expensesTitle")}
          stickyToolbar
          primaryAction={
            <Button
              type="button"
              className="hidden lg:inline-flex min-h-11 size-11 rounded-full sm:size-auto sm:rounded-lg p-0 sm:px-3 sm:py-2 text-xs font-semibold gap-1.5 cursor-pointer shrink-0 bg-primary text-primary-foreground shadow-xs hover:bg-primary/90"
              onClick={onOpenExpenseWizard}
              aria-label={t("addExpense")}
            >
              <Icon name="plus" className="size-5 shrink-0" />
              <span className="sr-only sm:not-sr-only">{t("addExpense")}</span>
            </Button>
          }
          toolbar={
            <div className="border-b border-border pb-2">
              <ExpensesToolbar
                query={query}
                searchInput={expensesQuery.searchInput}
                setSearchInput={expensesQuery.setSearchInput}
                statusFilter={expensesQuery.statusFilter}
                categoryFilter={expensesQuery.categoryFilter}
                setSort={expensesQuery.setSort}
                setStatus={expensesQuery.setStatus}
                setCategory={expensesQuery.setCategory}
                list={{ total: list.total, status: list.status }}
              />
            </div>
          }
        >
          <ExpenseDirectory
            query={query}
            expenses={expenses}
            list={list}
            labels={labels}
            emptyState={emptyState}
            selectedExpenseId={selectedExpenseId}
            onOpen={openExpense}
          />
        </EntityBrowser>
      </div>

      <FloatingActionButton
        className="lg:hidden"
        label={t("addExpense")}
        icon={<Icon name="plus" className="size-6" />}
        onClick={onOpenExpenseWizard}
      />

      <ExpenseDetailDialog
        expense={selectedExpense}
        open={Boolean(selectedExpense)}
        categoryName={selectedCategoryName}
        uploaderName={
          selectedExpense
            ? displayName(selectedExpense.uploaderName)[locale]
            : ""
        }
        canRecord={canRecord}
        canEdit={canEdit}
        canReadHistory={canReadHistory}
        canRestore={canRestore}
        detailStatus={detail.status}
        onClose={closeExpense}
        onClosed={() => focusRow(lastOpenedRowId.current)}
        onRetryDetail={() => {
          void detail.refetch();
        }}
        onRecordPayment={() => setPaymentOpen(true)}
        onVoid={setVoidTarget}
      />

      {/* Payment sheets open over the detail dialog */}
      {selectedExpense && (
        <PaymentSheet
          expense={selectedExpense}
          open={paymentOpen}
          onOpenChange={setPaymentOpen}
          onSubmit={async (input) => {
            await recordPayment(selectedExpense.id, input);
          }}
        />
      )}

      {selectedExpense && voidTarget && (
        <VoidPaymentSheet
          key={voidTarget.id}
          payment={voidTarget}
          onClose={() => setVoidTarget(null)}
          onSubmit={async (reason) => {
            await voidPayment(selectedExpense.id, voidTarget.id, reason);
          }}
        />
      )}
    </div>
  );
}
