"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useSearchParams } from "next/navigation";
import { useCallback, useMemo, useState } from "react";
import Icon from "../../../components/Icon";
import { AppListPage } from "../../../components/page/AppListPage";
import { usePermissions } from "../../../lib/auth";
import { displayName } from "../../../lib/display-name";
import {
  canEditEntry,
  canReadEntries,
  canReadEntryHistory,
  canRestoreEntryHistory,
  canWriteEntries,
} from "../../../lib/entry-rules";
import { expenseListLabels } from "../../../lib/expense-list-copy";
import { useI18n } from "../../../lib/i18n";
import { asExpenseId, type ExpenseId } from "../../../lib/list";
import type { Expense, ExpensePayment } from "../../../lib/store";
import { useExpenseCategories } from "../api/categories";
import { expenseDetailQueryOptions, useExpenseDetail } from "../api/expenses";
import type { PaymentInput } from "../model/entry-input";
import { ExpenseDetailDialog } from "./ExpenseDetailDialog";
import { ExpenseDirectory } from "./ExpenseDirectory";
import { useExpenseEmptyStates } from "./ExpenseListEmpty";
import { useExpensesListControls } from "./ExpensesToolbar";
import { PaymentSheet } from "./PaymentSheet";
import { useExpensesQuery } from "./use-expenses-query";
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
  const queryClient = useQueryClient();
  const { data: categories = [] } = useExpenseCategories();
  const expensesQuery = useExpensesQuery();
  const { query, list } = expensesQuery;
  const expenses = list.items;
  const searchParams = useSearchParams();
  // Deep link from another page (e.g. a category's expenses): `?expense=<id>` opens it.
  const [selectedExpenseId, setSelectedExpenseId] = useState<ExpenseId | null>(
    () => {
      const raw = searchParams.get("expense");
      return raw ? asExpenseId(raw) : null;
    },
  );
  const [paymentOpen, setPaymentOpen] = useState(false);
  const [voidTarget, setVoidTarget] = useState<ExpensePayment | null>(null);

  // The list row renders the dialog immediately; the detail query adds the ledger.
  const selectedRow = useMemo(
    () => expenses.find((expense) => expense.id === selectedExpenseId) ?? null,
    [expenses, selectedExpenseId],
  );
  const detail = useExpenseDetail(selectedExpenseId ?? undefined);
  const selectedExpense = detail.expense ?? selectedRow;
  // "New purchase" is an expense write; a transfer-only grant opens no purchase.
  const canCreate = canWriteEntries(permissions);
  const canRecord = permissions.has("finance.payments.record");
  // Editing reads the fresh detail first, so it needs read as well as write.
  const canEdit =
    canReadEntries(permissions) && canEditEntry(permissions, selectedExpense);
  const canReadHistory = canReadEntryHistory(permissions, selectedExpense);
  const canRestore = canRestoreEntryHistory(permissions, selectedExpense);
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
    setSelectedExpenseId(id);
    setPaymentOpen(false);
    setVoidTarget(null);
  }, []);

  // Warms the detail the row is about to open, so the edit pen and the ledger
  // are ready from the first frame. Same options as useExpenseDetail.
  const canReadDetail = canReadEntries(permissions);
  const prefetchExpense = useCallback(
    (expense: Expense) => {
      if (!canReadDetail) return;
      void queryClient.prefetchQuery(
        expenseDetailQueryOptions(asExpenseId(expense.id)),
      );
    },
    [canReadDetail, queryClient],
  );

  const closeExpense = useCallback(() => {
    setSelectedExpenseId(null);
    setPaymentOpen(false);
    setVoidTarget(null);
  }, []);

  const labels = expenseListLabels(localizeDigits, t);
  const emptyState = useExpenseEmptyStates(
    expensesQuery.clearFilters,
    list.refetch,
    canCreate,
  );
  const listControls = useExpensesListControls({
    query,
    searchInput: expensesQuery.searchInput,
    setSearchInput: expensesQuery.setSearchInput,
    typeFilter: expensesQuery.typeFilter,
    hasReceiptFilter: expensesQuery.hasReceiptFilter,
    statusFilter: expensesQuery.statusFilter,
    categoryFilter: expensesQuery.categoryFilter,
    accountFilter: expensesQuery.accountFilter,
    providerFilter: expensesQuery.providerFilter,
    setSort: expensesQuery.setSort,
    setType: expensesQuery.setType,
    setHasReceipt: expensesQuery.setHasReceipt,
    setStatus: expensesQuery.setStatus,
    setCategory: expensesQuery.setCategory,
    setAccount: expensesQuery.setAccount,
    setProvider: expensesQuery.setProvider,
    list: { total: list.total, status: list.status },
  });

  return (
    <>
      <AppListPage
        aria-label={t("expensesTitle")}
        addAction={
          canCreate
            ? {
                label: t("addExpense"),
                icon: <Icon name="plus" className="size-5 shrink-0" />,
                onClick: onOpenExpenseWizard,
              }
            : undefined
        }
        {...listControls}
      >
        <ExpenseDirectory
          query={query}
          expenses={expenses}
          list={list}
          labels={labels}
          emptyState={emptyState}
          selectedExpenseId={selectedExpenseId}
          onOpen={openExpense}
          onPrefetch={prefetchExpense}
        />
      </AppListPage>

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
    </>
  );
}
