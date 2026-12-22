"use client";

import type { EntryInstallment } from "@falak/core/api/generated";
import {
  Alert,
  AlertDescription,
  Badge,
  Button,
  Row,
  RowList,
} from "@manovaspace/ui";
import { useState } from "react";
import Icon from "../../../components/Icon";
import { PriceValue } from "../../../components/PriceValue";
import {
  canAttachToEntry,
  canOverrideEntryRate,
  canVoidEntry,
  isValidVoidReason,
} from "../../../lib/entry-rules";
import { type MessageKey, useI18n } from "../../../lib/i18n";
import { minorUnitsToToman } from "../../../lib/payment-rules";
import type { Transaction, TransactionPayment } from "../../../lib/store";
import { formatTransactionDueDate } from "../../../lib/transaction-payments";
import { useCan } from "../../../shared/capabilities";
import { apiErrorMessageKey } from "../../../shared/errors";
import { formatDateTime } from "../../../shared/format-date";
import { useSiteOptions } from "../../org";
import { useTransactionCategories } from "../api/categories";
import {
  useEntryCreditAllocations,
  useEntryInstallments,
} from "../api/credit-allocations";
import { useVoidEntry } from "../api/entries";
import { useFinanceAccounts } from "../api/finance-accounts";
import { useMoneyAccounts } from "../api/money-accounts";
import {
  CreditAllocationSheet,
  EntryInstallmentsSection,
} from "../CreditAllocationSheet";
import { entryRowStatus } from "../model/entry-row";
import { EntryPurchaseLinesSection } from "./EntryPurchaseLinesSection";
import { EntryValuationsSection } from "./EntryValuationsSection";
import { StatusPill } from "./StatusPill";
import { TransactionDetailAttachment } from "./TransactionDetailAttachment";
import { TransactionDetailMeta } from "./TransactionDetailMeta";
import {
  resolveTransactionAccountLabels,
  TransactionDetailRelatedSheets,
} from "./TransactionDetailRelatedSheets";
import { TransactionDetailSummary } from "./TransactionDetailSummary";
import { TransactionLightbox } from "./TransactionLightbox";
import { TransactionPaymentsTimeline } from "./TransactionPaymentsTimeline";
import { visibleTransactionSites } from "./TransactionSiteField";
import { TransactionVoidDialog } from "./TransactionVoidDialog";

const ENTRY_TYPE_BADGE_KEYS: Record<
  NonNullable<Transaction["type"]>,
  MessageKey
> = {
  out: "entryTypeOut",
  in: "entryTypeIn",
  transfer: "entryTypeTransfer",
  opening: "entryTypeOpening",
  adjustment: "entryTypeAdjustment",
  reversal: "entryTypeReversal",
};

export type TransactionDetailViewProps = {
  transaction: Transaction;
  categoryName: string | undefined;
  uploaderName: string;
  canRecord: boolean;
  detailStatus: "disabled" | "loading" | "ready" | "error";
  /** Inline confirmation of the last save or restore; null when none is showing. */
  notice: string | null;
  onRetryDetail: () => void;
  onRecordPayment: () => void;
  onVoid: (payment: TransactionPayment) => void;
};

/** Read-only transaction: status, photo, money, ledger, metadata and notes, with the payment action. */
export function TransactionDetailView({
  transaction,
  categoryName,
  uploaderName,
  canRecord,
  detailStatus,
  notice,
  onRetryDetail,
  onRecordPayment,
  onVoid,
}: TransactionDetailViewProps) {
  const { locale, t, localizeDigits } = useI18n();
  const can = useCan();
  const voidEntryMutation = useVoidEntry();
  const [imageOpen, setImageOpen] = useState(false);
  const [voidOpen, setVoidOpen] = useState(false);
  const [voidReason, setVoidReason] = useState("");
  const [voidError, setVoidError] = useState<string | null>(null);
  const [creditAllocOpen, setCreditAllocOpen] = useState(false);
  const [openAccountId, setOpenAccountId] = useState<string | null>(null);
  const [openProviderId, setOpenProviderId] = useState<string | null>(null);
  const [openPaymentId, setOpenPaymentId] = useState<string | null>(null);
  const { data: categories = [] } = useTransactionCategories();
  const { data: accounts } = useFinanceAccounts({ includeInactive: true });
  const { data: moneyAccounts } = useMoneyAccounts({ includeInactive: true });
  const { sites } = useSiteOptions(can("structure.sites.read"));
  const isTransfer = transaction.type === "transfer";
  const category = categories.find((c) => c.id === transaction.categoryId);
  const multiSiteOptions = visibleTransactionSites(sites, transaction.siteId);
  const siteLabel =
    multiSiteOptions.length > 0
      ? transaction.siteId
        ? (multiSiteOptions.find((site) => site.id === transaction.siteId)
            ?.name ?? "—")
        : t("transactionSiteWholeOrg")
      : undefined;
  const { accountText, toAccountText } = resolveTransactionAccountLabels({
    transaction,
    moneyAccounts,
    accounts,
    t,
    localizeDigits,
  });
  const pillStatus = entryRowStatus(transaction);
  const canAttach = canAttachToEntry(can, transaction, category);
  const canOverrideRate = canOverrideEntryRate(can, transaction);
  const canVoidThisEntry = canVoidEntry(can, transaction);
  const canVoidPayments = can("finance.payments.void");
  const partyId = transaction.counterpartyPartyId ?? transaction.providerId;
  const partyLabel = transaction.counterpartyName ?? transaction.providerName;

  const directInstallments = (
    transaction as Transaction & { installments?: EntryInstallment[] }
  ).installments;
  const installmentsQuery = useEntryInstallments(
    transaction.id,
    directInstallments === undefined && detailStatus === "ready" && !isTransfer,
  );
  const installments = directInstallments ?? installmentsQuery.data ?? [];
  const creditAllocationsQuery = useEntryCreditAllocations(
    transaction.id,
    !isTransfer && detailStatus !== "disabled",
  );
  const creditAllocations = creditAllocationsQuery.data?.items ?? [];
  const canAllocateCredit =
    transaction.type === "in" &&
    transaction.recordStatus !== "void" &&
    Boolean(transaction.counterpartyPartyId) &&
    transaction.remaining > 0 &&
    (can("finance.entries.write") || can("finance.payments.record"));

  async function confirmVoidEntry() {
    if (!isValidVoidReason(voidReason)) {
      setVoidError(t("voidReasonTooShort"));
      return;
    }
    setVoidError(null);
    try {
      await voidEntryMutation.mutateAsync({
        id: transaction.id,
        expectedVersion: transaction.version,
        reason: voidReason.trim(),
      });
      setVoidOpen(false);
      setVoidReason("");
    } catch (failure) {
      setVoidError(t(apiErrorMessageKey(failure)));
    }
  }

  return (
    <>
      <div className="space-y-4">
        {notice && (
          <p
            role="status"
            aria-live="polite"
            className="m-0 text-xs font-medium text-success-ink"
          >
            <span className="inline-flex items-center gap-1.5">
              <Icon name="check" className="size-4" />
              {notice}
            </span>
          </p>
        )}

        {/* Entry type, payment status, due date and overdue/void flags */}
        <div className="flex flex-wrap items-center gap-2">
          {transaction.type && (
            <Badge variant="secondary">
              {t(ENTRY_TYPE_BADGE_KEYS[transaction.type])}
            </Badge>
          )}
          {pillStatus && <StatusPill status={pillStatus} />}
          {!isTransfer && transaction.dueOn && (
            <span className="text-xs text-muted-foreground">
              {t("dueDate")}:{" "}
              <span className="font-semibold text-foreground tabular-nums">
                {formatTransactionDueDate(transaction.dueOn, locale)}
              </span>
            </span>
          )}
        </div>

        {transaction.recordStatus === "void" && transaction.voidReason && (
          <Alert variant="destructive">
            <AlertDescription>
              {t("voidEntryReasonLabel")}: {transaction.voidReason}
            </AlertDescription>
          </Alert>
        )}

        {/* Attachments (multi-file for M1 entries, legacy fallback when attachments is undefined) */}
        <TransactionDetailAttachment
          transaction={transaction}
          isTransfer={isTransfer}
          canAttach={canAttach}
          setImageOpen={setImageOpen}
        />

        {/* Financial summary */}
        <TransactionDetailSummary
          transaction={transaction}
          isTransfer={isTransfer}
          accountText={accountText}
          toAccountText={toAccountText}
          canRecordPayment={
            canRecord &&
            !isTransfer &&
            transaction.recordStatus !== "void" &&
            transaction.remaining > 0
          }
          onRecordPayment={onRecordPayment}
        />

        {/* USD and 18k Gold Valuation Snapshots */}
        <EntryValuationsSection
          entryId={transaction.id}
          valuations={transaction.valuations ?? []}
          canOverride={canOverrideRate}
        />

        {/* Bill lines: bill-first receive allocations and receive-first receipt links */}
        <EntryPurchaseLinesSection transaction={transaction} />

        {/* Payment ledger */}
        {!isTransfer && (
          <TransactionPaymentsTimeline
            transaction={transaction}
            canVoid={canVoidPayments}
            onVoid={onVoid}
            onOpenPayment={(payment) => setOpenPaymentId(payment.id)}
            loading={detailStatus === "loading"}
            error={detailStatus === "error"}
            onRetry={onRetryDetail}
          />
        )}

        {/* Installment schedule */}
        <EntryInstallmentsSection installments={installments} />

        {/* Credit allocations */}
        {(creditAllocations.length > 0 || canAllocateCredit) && (
          <section className="space-y-2">
            <div className="flex items-center justify-between gap-2">
              <h3 className="m-0 text-xs font-semibold text-muted-foreground">
                {t("creditAllocationsTitle")}
              </h3>
              {canAllocateCredit && (
                <Button
                  type="button"
                  variant="outline"
                  size="touch"
                  onClick={() => setCreditAllocOpen(true)}
                >
                  {t("allocateCreditToBill")}
                </Button>
              )}
            </div>
            {creditAllocations.length > 0 && (
              <RowList variant="inset">
                {creditAllocations.map((alloc) => (
                  <Row
                    key={alloc.id}
                    trailing={
                      <span className="shrink-0 text-xs font-bold tabular-nums text-foreground">
                        <PriceValue
                          amount={minorUnitsToToman(alloc.amount_minor_units)}
                          locale={locale}
                        />{" "}
                        {t("toman")}
                      </span>
                    }
                  >
                    <div className="min-w-0 space-y-0.5">
                      <p className="m-0 text-xs font-semibold text-foreground">
                        {alloc.credit_entry_id === transaction.id
                          ? t("creditAllocatedToBill")
                          : t("creditAllocatedFromEntry")}
                      </p>
                      <p className="m-0 text-xs text-muted-foreground tabular-nums">
                        {formatDateTime(alloc.created_at, locale)}
                      </p>
                    </div>
                  </Row>
                ))}
              </RowList>
            )}
          </section>
        )}

        {/* Metadata Key-Value Grid */}
        <TransactionDetailMeta
          transaction={transaction}
          isTransfer={isTransfer}
          categoryName={categoryName}
          uploaderName={uploaderName}
          siteLabel={siteLabel}
          accountText={accountText}
          toAccountText={toAccountText}
          partyId={partyId}
          partyLabel={partyLabel}
          onOpenAccount={setOpenAccountId}
          onOpenProvider={setOpenProviderId}
        />

        {canVoidThisEntry && (
          <div className="border-t border-border pt-2">
            <Button
              type="button"
              variant="destructive"
              size="touch"
              className="w-full"
              onClick={() => {
                setVoidError(null);
                setVoidReason("");
                setVoidOpen(true);
              }}
            >
              {t("voidEntryAction")}
            </Button>
          </div>
        )}
      </div>

      <TransactionVoidDialog
        voidOpen={voidOpen}
        setVoidOpen={setVoidOpen}
        voidReason={voidReason}
        setVoidReason={setVoidReason}
        voidError={voidError}
        isPending={voidEntryMutation.isPending}
        onConfirm={confirmVoidEntry}
      />

      {canAllocateCredit && (
        <CreditAllocationSheet
          open={creditAllocOpen}
          onClose={() => setCreditAllocOpen(false)}
          creditEntry={transaction}
        />
      )}

      {transaction.attachments === undefined &&
        transaction.mediaType?.startsWith("image/") && (
          <TransactionLightbox
            transaction={transaction}
            open={imageOpen}
            onOpenChange={setImageOpen}
          />
        )}

      <TransactionDetailRelatedSheets
        openAccountId={openAccountId}
        openProviderId={openProviderId}
        openPaymentId={openPaymentId}
        moneyAccounts={moneyAccounts}
        onCloseAccount={() => setOpenAccountId(null)}
        onCloseProvider={() => setOpenProviderId(null)}
        onClosePayment={() => setOpenPaymentId(null)}
      />
    </>
  );
}
