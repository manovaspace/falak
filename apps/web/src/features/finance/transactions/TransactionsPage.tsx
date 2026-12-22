"use client";

import { useSearchParams } from "next/navigation";
import { useCallback, useEffect, useMemo, useState } from "react";
import Icon from "../../../components/Icon";
import { AppListPage } from "../../../components/page/AppListPage";
import { displayName } from "../../../lib/display-name";
import {
  canEditEntry,
  canReadEntries,
  canReadEntryHistory,
  canRestoreEntryHistory,
  canWriteEntries,
} from "../../../lib/entry-rules";
import { useI18n } from "../../../lib/i18n";
import {
  asTransactionId,
  replaceListSearch,
  type TransactionId,
} from "../../../lib/list";
import type { Transaction, TransactionPayment } from "../../../lib/store";
import { transactionListLabels } from "../../../lib/transaction-list-copy";
import { useCan } from "../../../shared/capabilities";
import { usePrefetch } from "../../../shared/use-prefetch";
import { useTransactionCategories } from "../api/categories";
import {
  transactionDetailQueryOptions,
  useTransactionDetail,
} from "../api/transactions";
import type { PaymentInput } from "../model/entry-input";
import { PaymentSheet } from "./PaymentSheet";
import { TransactionDetailDialog } from "./TransactionDetailDialog";
import { TransactionDirectory } from "./TransactionDirectory";
import { useTransactionEmptyStates } from "./TransactionListEmpty";
import { useTransactionsListControls } from "./TransactionsToolbar";
import { useTransactionsQuery } from "./use-transactions-query";
import { VoidPaymentSheet } from "./VoidPaymentSheet";

export type TransactionsPageProps = {
  onOpenTransactionWizard: () => void;
  recordPayment: (
    transactionId: string,
    input: PaymentInput,
  ) => Promise<TransactionPayment>;
  voidPayment: (
    transactionId: string,
    paymentId: string,
    reason: string,
  ) => Promise<void>;
};

export default function TransactionsPage({
  onOpenTransactionWizard,
  recordPayment,
  voidPayment,
}: TransactionsPageProps) {
  const { locale, t, localizeDigits } = useI18n();
  const can = useCan();
  const prefetchQuery = usePrefetch();
  const { data: categories = [] } = useTransactionCategories();
  const transactionsQuery = useTransactionsQuery();
  const { query, list } = transactionsQuery;
  const transactions = list.items;
  const searchParams = useSearchParams();
  // Deep link from another page (e.g. a category's transactions): `?transaction=<id>` opens it.
  const [selectedTransactionId, setSelectedTransactionId] =
    useState<TransactionId | null>(() => {
      const raw = searchParams.get("transaction");
      return raw ? asTransactionId(raw) : null;
    });
  const [paymentOpen, setPaymentOpen] = useState(false);
  const [voidTarget, setVoidTarget] = useState<TransactionPayment | null>(null);

  // Keep `?transaction=<id>` in the URL while the detail sheet is open so users
  // can see, reload, and share the link, without dropping active list filters.
  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    if (selectedTransactionId) params.set("transaction", selectedTransactionId);
    else params.delete("transaction");
    replaceListSearch(params);
  }, [selectedTransactionId]);

  // The list row renders the dialog immediately; the detail query adds the ledger.
  const selectedRow = useMemo(
    () =>
      transactions.find(
        (transaction) => transaction.id === selectedTransactionId,
      ) ?? null,
    [transactions, selectedTransactionId],
  );
  const detail = useTransactionDetail(selectedTransactionId ?? undefined);
  const selectedTransaction = detail.transaction ?? selectedRow;
  // "New purchase" is an transaction write; a transfer-only grant opens no purchase.
  const canCreate = canWriteEntries(can);
  const canRecord = can("finance.payments.record");
  // Editing reads the fresh detail first, so it needs read as well as write.
  const canEdit = canReadEntries(can) && canEditEntry(can, selectedTransaction);
  const canReadHistory = canReadEntryHistory(can, selectedTransaction);
  const canRestore = canRestoreEntryHistory(can, selectedTransaction);
  const cat = selectedTransaction
    ? categories.find((c) => c.id === selectedTransaction.categoryId)
    : undefined;
  const historicName = selectedTransaction
    ? locale === "fa"
      ? selectedTransaction.categoryNameFA
      : selectedTransaction.categoryNameEN
    : undefined;
  const selectedCategoryName = selectedTransaction
    ? cat
      ? locale === "fa"
        ? cat.name_fa
        : cat.name_en
      : historicName || selectedTransaction.categoryId
    : undefined;

  const openTransaction = useCallback((transaction: Transaction) => {
    const id = asTransactionId(transaction.id);
    setSelectedTransactionId(id);
    setPaymentOpen(false);
    setVoidTarget(null);
  }, []);

  // Warms the detail the row is about to open, so the edit pen and the ledger
  // are ready from the first frame. Same options as useTransactionDetail.
  const canReadDetail = canReadEntries(can);
  const prefetchTransaction = useCallback(
    (transaction: Transaction) => {
      if (!canReadDetail) return;
      prefetchQuery(
        transactionDetailQueryOptions(asTransactionId(transaction.id)),
      );
    },
    [canReadDetail, prefetchQuery],
  );

  const closeTransaction = useCallback(() => {
    setSelectedTransactionId(null);
    setPaymentOpen(false);
    setVoidTarget(null);
  }, []);

  const labels = transactionListLabels(localizeDigits, t);
  const emptyState = useTransactionEmptyStates(
    transactionsQuery.clearFilters,
    list.refetch,
    canCreate,
  );
  const listControls = useTransactionsListControls({
    query,
    searchInput: transactionsQuery.searchInput,
    setSearchInput: transactionsQuery.setSearchInput,
    typeFilter: transactionsQuery.typeFilter,
    hasReceiptFilter: transactionsQuery.hasReceiptFilter,
    statusFilter: transactionsQuery.statusFilter,
    categoryFilter: transactionsQuery.categoryFilter,
    accountFilter: transactionsQuery.accountFilter,
    providerFilter: transactionsQuery.providerFilter,
    setSort: transactionsQuery.setSort,
    setType: transactionsQuery.setType,
    setHasReceipt: transactionsQuery.setHasReceipt,
    setStatus: transactionsQuery.setStatus,
    setCategory: transactionsQuery.setCategory,
    setAccount: transactionsQuery.setAccount,
    setProvider: transactionsQuery.setProvider,
    list: { total: list.total, status: list.status },
  });

  return (
    <>
      <AppListPage
        aria-label={t("transactionsTitle")}
        addAction={
          canCreate
            ? {
                label: t("addTransaction"),
                icon: <Icon name="plus" className="size-5 shrink-0" />,
                onClick: onOpenTransactionWizard,
              }
            : undefined
        }
        {...listControls}
      >
        <TransactionDirectory
          query={query}
          transactions={transactions}
          list={list}
          labels={labels}
          emptyState={emptyState}
          onOpen={openTransaction}
          onPrefetch={prefetchTransaction}
        />
      </AppListPage>

      <TransactionDetailDialog
        transaction={selectedTransaction}
        open={Boolean(selectedTransaction)}
        categoryName={selectedCategoryName}
        uploaderName={
          selectedTransaction
            ? displayName(selectedTransaction.uploaderName)[locale]
            : ""
        }
        canRecord={canRecord}
        canEdit={canEdit}
        canReadHistory={canReadHistory}
        canRestore={canRestore}
        detailStatus={detail.status}
        onClose={closeTransaction}
        onRetryDetail={() => {
          void detail.refetch();
        }}
        onRecordPayment={() => setPaymentOpen(true)}
        onVoid={setVoidTarget}
      />

      {/* Payment sheets open over the detail dialog */}
      {selectedTransaction && (
        <PaymentSheet
          transaction={selectedTransaction}
          open={paymentOpen}
          onOpenChange={setPaymentOpen}
          onSubmit={async (input) => {
            await recordPayment(selectedTransaction.id, input);
          }}
        />
      )}

      {selectedTransaction && voidTarget && (
        <VoidPaymentSheet
          key={voidTarget.id}
          payment={voidTarget}
          onClose={() => setVoidTarget(null)}
          onSubmit={async (reason) => {
            await voidPayment(selectedTransaction.id, voidTarget.id, reason);
          }}
        />
      )}
    </>
  );
}
