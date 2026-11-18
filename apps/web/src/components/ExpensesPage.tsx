"use client";

import { Button, EntityBrowser } from "@manovaspace/ui";
import { useCallback, useMemo, useRef, useState } from "react";
import { usePermissions } from "../lib/auth";
import { type PaymentInput, useExpenseDetail } from "../lib/data/expenses";
import { displayName } from "../lib/display-name";
import { expenseCountText, expenseListLabels } from "../lib/expense-list-copy";
import { useI18n } from "../lib/i18n";
import { asExpenseId, type ExpenseId } from "../lib/list";
import {
  EXPENSE_CATEGORIES,
  type Expense,
  type ExpensePayment,
} from "../lib/store";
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
  const expensesQuery = useExpensesQuery();
  const { query, list } = expensesQuery;
  const expenses = list.items;
  const [selectedExpenseId, setSelectedExpenseId] = useState<ExpenseId | null>(
    null,
  );
  const [paymentOpen, setPaymentOpen] = useState(false);
  const [quickPaymentId, setQuickPaymentId] = useState<ExpenseId | null>(null);
  const [voidTarget, setVoidTarget] = useState<ExpensePayment | null>(null);
  const lastOpenedRowId = useRef<ExpenseId | null>(null);

  const focusRow = useCallback((rowId: string | null) => {
    if (!rowId) return;
    const candidates = Array.from(
      document.querySelectorAll<HTMLElement>("[data-row-id]"),
    ).filter((row) => row.dataset.rowId === rowId);
    const target =
      candidates.find((row) => row.offsetParent !== null) ?? candidates[0];
    target?.focus();
  }, []);

  // The row-level quick action opens the sheet without the detail dialog.
  const quickPaymentExpense = useMemo(
    () => expenses.find((expense) => expense.id === quickPaymentId) ?? null,
    [expenses, quickPaymentId],
  );

  // The list row renders the dialog immediately; the detail query adds the ledger.
  const selectedRow = useMemo(
    () => expenses.find((expense) => expense.id === selectedExpenseId) ?? null,
    [expenses, selectedExpenseId],
  );
  const detail = useExpenseDetail(selectedExpenseId ?? undefined);
  const selectedExpense = detail.expense ?? selectedRow;
  const canRecord = permissions.has("expenses.payments.record");
  const selectedCategory = selectedExpense
    ? EXPENSE_CATEGORIES.find(
        (category) => category.id === selectedExpense.categoryId,
      )
    : undefined;

  const openExpense = useCallback((expense: Expense) => {
    const id = asExpenseId(expense.id);
    lastOpenedRowId.current = id;
    setSelectedExpenseId(id);
    setQuickPaymentId(null);
    setPaymentOpen(false);
    setVoidTarget(null);
  }, []);

  const closeExpense = useCallback(() => {
    setSelectedExpenseId(null);
    setPaymentOpen(false);
    setVoidTarget(null);
  }, []);

  const labels = expenseListLabels(locale, localizeDigits, t);
  const emptyState = useExpenseEmptyStates(expensesQuery.clearFilters, () =>
    expensesQuery.changePage(1),
  );
  const expenseCount = expenseCountText(
    list.status,
    list.total,
    localizeDigits,
    t,
  );

  return (
    <div className="space-y-6 pb-20 md:pb-6">
      {/* Entity Browser Standard (Title, Toolbar, Data Table, Detail Drawer) */}
      <div className="page !pt-1 !pb-4">
        <EntityBrowser
          className="space-y-2 !py-0 sm:!py-1 max-w-6xl [&>div:first-child]:flex-row [&>div:first-child]:items-center [&>div:first-child]:justify-between [&>div:last-child]:rounded-none [&>div:last-child]:border-0 [&>div:last-child]:shadow-none"
          title={t("expensesTitle")}
          description={expenseCount}
          resultMeta={
            <span className="text-xs text-muted-foreground font-medium tabular-nums">
              {expenseCount}
            </span>
          }
          primaryAction={
            <Button
              type="button"
              className="min-h-11 size-11 rounded-full sm:size-auto sm:rounded-lg p-0 sm:px-3 sm:py-2 text-xs font-semibold touch-target gap-1.5 cursor-pointer shrink-0 bg-primary text-primary-foreground shadow-xs hover:bg-primary/90"
              onClick={onOpenExpenseWizard}
              aria-label={t("addExpense")}
            >
              <Icon name="plus" className="size-5 shrink-0" />
              <span className="sr-only sm:not-sr-only">{t("addExpense")}</span>
            </Button>
          }
          toolbar={
            <div className="border-b border-border pb-2">
              <ExpensesToolbar {...expensesQuery} />
            </div>
          }
        >
          <ExpenseDirectory
            query={query}
            expenses={expenses}
            list={list}
            labels={labels}
            emptyState={emptyState}
            canRecord={canRecord}
            selectedExpenseId={selectedExpenseId}
            onOpen={openExpense}
            onQuickPayment={(expense) =>
              setQuickPaymentId(asExpenseId(expense.id))
            }
            onPageChange={expensesQuery.changePage}
            onSizeChange={expensesQuery.changeSize}
          />
        </EntityBrowser>
      </div>

      <ExpenseDetailDialog
        expense={selectedExpense}
        open={Boolean(selectedExpense)}
        categoryName={selectedCategory?.name[locale]}
        uploaderName={
          selectedExpense
            ? displayName(selectedExpense.uploaderName)[locale]
            : ""
        }
        canRecord={canRecord}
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

      {quickPaymentExpense && (
        <PaymentSheet
          expense={quickPaymentExpense}
          open
          onOpenChange={(open) => {
            if (!open) setQuickPaymentId(null);
          }}
          onSubmit={async (input) => {
            await recordPayment(quickPaymentExpense.id, input);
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
