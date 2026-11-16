"use client";

import { Button, EntityBrowser, FloatingActionButton } from "@manovaspace/ui";
import { useCallback, useMemo, useRef, useState } from "react";
import { usePermissions } from "../lib/auth";
import { useReceiptCategories } from "../lib/data/receipt-categories";
import { type PaymentInput, useReceiptDetail } from "../lib/data/receipts";
import { displayName } from "../lib/display-name";
import { focusRow } from "../lib/focus-row";
import { useI18n } from "../lib/i18n";
import { asReceiptId, type ReceiptId } from "../lib/list";
import { receiptListLabels } from "../lib/receipt-list-copy";
import type { Receipt, ReceiptPayment } from "../lib/store";
import Icon from "./Icon";
import { PaymentSheet } from "./PaymentSheet";
import { ReceiptDetailDialog } from "./receipts/ReceiptDetailDialog";
import { ReceiptDirectory } from "./receipts/ReceiptDirectory";
import { useReceiptEmptyStates } from "./receipts/ReceiptListEmpty";
import { ReceiptsToolbar } from "./receipts/ReceiptsToolbar";
import { useReceiptsQuery } from "./receipts/use-receipts-query";
import { VoidPaymentSheet } from "./VoidPaymentSheet";

export type ReceiptsPageProps = {
  onOpenReceiptWizard: () => void;
  recordPayment: (
    receiptId: string,
    input: PaymentInput,
  ) => Promise<ReceiptPayment>;
  voidPayment: (
    receiptId: string,
    paymentId: string,
    reason: string,
  ) => Promise<void>;
};

export default function ReceiptsPage({
  onOpenReceiptWizard,
  recordPayment,
  voidPayment,
}: ReceiptsPageProps) {
  const { locale, t, localizeDigits } = useI18n();
  const permissions = usePermissions();
  const { data: categories = [] } = useReceiptCategories();
  const receiptsQuery = useReceiptsQuery();
  const { query, list } = receiptsQuery;
  const receipts = list.items;
  const [selectedReceiptId, setSelectedReceiptId] = useState<ReceiptId | null>(
    null,
  );
  const [paymentOpen, setPaymentOpen] = useState(false);
  const [voidTarget, setVoidTarget] = useState<ReceiptPayment | null>(null);
  const lastOpenedRowId = useRef<ReceiptId | null>(null);

  // The list row renders the dialog immediately; the detail query adds the ledger.
  const selectedRow = useMemo(
    () => receipts.find((receipt) => receipt.id === selectedReceiptId) ?? null,
    [receipts, selectedReceiptId],
  );
  const detail = useReceiptDetail(selectedReceiptId ?? undefined);
  const selectedReceipt = detail.receipt ?? selectedRow;
  const canRecord = permissions.has("receipts.payments.record");
  const canEdit = permissions.has("receipts.write");
  const canReadHistory = permissions.has("receipts.history.read");
  const canRestore = permissions.has("receipts.history.restore");
  const cat = selectedReceipt
    ? categories.find((c) => c.id === selectedReceipt.categoryId)
    : undefined;
  const historicName = selectedReceipt
    ? locale === "fa"
      ? selectedReceipt.categoryNameFA
      : selectedReceipt.categoryNameEN
    : undefined;
  const selectedCategoryName = selectedReceipt
    ? cat
      ? locale === "fa"
        ? cat.name_fa
        : cat.name_en
      : historicName || selectedReceipt.categoryId
    : undefined;

  const openReceipt = useCallback((receipt: Receipt) => {
    const id = asReceiptId(receipt.id);
    lastOpenedRowId.current = id;
    setSelectedReceiptId(id);
    setPaymentOpen(false);
    setVoidTarget(null);
  }, []);

  const closeReceipt = useCallback(() => {
    setSelectedReceiptId(null);
    setPaymentOpen(false);
    setVoidTarget(null);
  }, []);

  const labels = receiptListLabels(localizeDigits, t);
  const emptyState = useReceiptEmptyStates(
    receiptsQuery.clearFilters,
    list.refetch,
  );

  return (
    <div className="space-y-6 pb-28 lg:pb-6">
      {/* Entity Browser Standard (Title, Toolbar, Data Table, Detail Drawer) */}
      <div className="page !pt-1 !pb-4">
        <EntityBrowser
          className="space-y-3 !py-0 sm:!py-1 max-w-6xl [&>div:first-child]:flex-row [&>div:first-child]:items-center [&>div:first-child]:justify-between [&>div:last-child]:rounded-none [&>div:last-child]:border-0 [&>div:last-child]:shadow-none"
          aria-label={t("receiptsTitle")}
          stickyToolbar
          primaryAction={
            <Button
              type="button"
              className="hidden lg:inline-flex min-h-11 size-11 rounded-full sm:size-auto sm:rounded-lg p-0 sm:px-3 sm:py-2 text-xs font-semibold touch-target gap-1.5 cursor-pointer shrink-0 bg-primary text-primary-foreground shadow-xs hover:bg-primary/90"
              onClick={onOpenReceiptWizard}
              aria-label={t("addReceipt")}
            >
              <Icon name="plus" className="size-5 shrink-0" />
              <span className="sr-only sm:not-sr-only">{t("addReceipt")}</span>
            </Button>
          }
          toolbar={
            <ReceiptsToolbar
              query={query}
              searchInput={receiptsQuery.searchInput}
              setSearchInput={receiptsQuery.setSearchInput}
              statusFilter={receiptsQuery.statusFilter}
              categoryFilter={receiptsQuery.categoryFilter}
              setSort={receiptsQuery.setSort}
              setStatus={receiptsQuery.setStatus}
              setCategory={receiptsQuery.setCategory}
              list={{ total: list.total, status: list.status }}
            />
          }
        >
          <ReceiptDirectory
            query={query}
            receipts={receipts}
            list={list}
            labels={labels}
            emptyState={emptyState}
            selectedReceiptId={selectedReceiptId}
            onOpen={openReceipt}
          />
        </EntityBrowser>
      </div>

      <FloatingActionButton
        className="lg:hidden"
        label={t("addReceipt")}
        icon={<Icon name="plus" className="size-6" />}
        onClick={onOpenReceiptWizard}
      />

      <ReceiptDetailDialog
        receipt={selectedReceipt}
        open={Boolean(selectedReceipt)}
        categoryName={selectedCategoryName}
        uploaderName={
          selectedReceipt
            ? displayName(selectedReceipt.uploaderName)[locale]
            : ""
        }
        canRecord={canRecord}
        canEdit={canEdit}
        canReadHistory={canReadHistory}
        canRestore={canRestore}
        detailStatus={detail.status}
        onClose={closeReceipt}
        onClosed={() => focusRow(lastOpenedRowId.current)}
        onRetryDetail={() => {
          void detail.refetch();
        }}
        onRecordPayment={() => setPaymentOpen(true)}
        onVoid={setVoidTarget}
      />

      {/* Payment sheets open over the detail dialog */}
      {selectedReceipt && (
        <PaymentSheet
          receipt={selectedReceipt}
          open={paymentOpen}
          onOpenChange={setPaymentOpen}
          onSubmit={async (input) => {
            await recordPayment(selectedReceipt.id, input);
          }}
        />
      )}

      {selectedReceipt && voidTarget && (
        <VoidPaymentSheet
          key={voidTarget.id}
          payment={voidTarget}
          onClose={() => setVoidTarget(null)}
          onSubmit={async (reason) => {
            await voidPayment(selectedReceipt.id, voidTarget.id, reason);
          }}
        />
      )}
    </div>
  );
}
