"use client";

import { Alert, AlertDescription, Badge, Button, cn } from "@manovaspace/ui";
import { useState } from "react";
import Icon from "../../../components/Icon";
import {
  canAttachToEntry,
  canOverrideEntryRate,
  canVoidEntry,
  isValidVoidReason,
} from "../../../lib/entry-rules";
import { formatExpenseDueDate } from "../../../lib/expense-payments";
import {
  EXPENSE_DETAIL_STATUS_CLASSES,
  expenseDetailStatus,
} from "../../../lib/expense-status";
import { type MessageKey, useI18n } from "../../../lib/i18n";
import type { Expense, ExpensePayment } from "../../../lib/store";
import { useCan } from "../../../shared/capabilities";
import { apiErrorMessageKey } from "../../../shared/errors";
import { useSiteOptions } from "../../org";
import { useExpenseCategories } from "../api/categories";
import { useVoidEntry } from "../api/entries";
import { useFinanceAccounts } from "../api/finance-accounts";
import { useMoneyAccounts } from "../api/money-accounts";
import {
  accountRefEnding,
  financeAccountLabel,
} from "../model/finance-accounts";
import { EntryPurchaseLinesSection } from "./EntryPurchaseLinesSection";
import { EntryValuationsSection } from "./EntryValuationsSection";
import { ExpenseDetailAttachment } from "./ExpenseDetailAttachment";
import { ExpenseDetailMeta } from "./ExpenseDetailMeta";
import { ExpenseDetailSummary } from "./ExpenseDetailSummary";
import { ExpenseLightbox } from "./ExpenseLightbox";
import { ExpensePaymentsTimeline } from "./ExpensePaymentsTimeline";
import { visibleExpenseSites } from "./ExpenseSiteField";
import { ExpenseVoidDialog } from "./ExpenseVoidDialog";

const ENTRY_TYPE_BADGE_KEYS: Record<
  NonNullable<Expense["type"]>,
  MessageKey
> = {
  out: "entryTypeOut",
  in: "entryTypeIn",
  transfer: "entryTypeTransfer",
  opening: "entryTypeOpening",
  adjustment: "entryTypeAdjustment",
  reversal: "entryTypeReversal",
};

export type ExpenseDetailViewProps = {
  expense: Expense;
  categoryName: string | undefined;
  uploaderName: string;
  canRecord: boolean;
  detailStatus: "disabled" | "loading" | "ready" | "error";
  /** Inline confirmation of the last save or restore; null when none is showing. */
  notice: string | null;
  onRetryDetail: () => void;
  onRecordPayment: () => void;
  onVoid: (payment: ExpensePayment) => void;
};

/** Read-only expense: status, photo, money, ledger, metadata and notes, with the payment action. */
export function ExpenseDetailView({
  expense,
  categoryName,
  uploaderName,
  canRecord,
  detailStatus,
  notice,
  onRetryDetail,
  onRecordPayment,
  onVoid,
}: ExpenseDetailViewProps) {
  const { locale, t, localizeDigits } = useI18n();
  const can = useCan();
  const voidEntryMutation = useVoidEntry();
  const [imageOpen, setImageOpen] = useState(false);
  const [voidOpen, setVoidOpen] = useState(false);
  const [voidReason, setVoidReason] = useState("");
  const [voidError, setVoidError] = useState<string | null>(null);
  const { data: categories = [] } = useExpenseCategories();
  const { data: accounts } = useFinanceAccounts({ includeInactive: true });
  const { data: moneyAccounts } = useMoneyAccounts({ includeInactive: true });
  const { sites } = useSiteOptions(can("structure.sites.read"));
  const isTransfer = expense.type === "transfer";
  const category = categories.find((c) => c.id === expense.categoryId);
  const multiSiteOptions = visibleExpenseSites(sites, expense.siteId);
  const siteLabel =
    multiSiteOptions.length > 0
      ? expense.siteId
        ? (multiSiteOptions.find((site) => site.id === expense.siteId)?.name ??
          "—")
        : t("expenseSiteWholeOrg")
      : undefined;
  // Prefer M1 money account label when available; fall back to legacy account or snapshot name.
  const moneyAcc = expense.accountId
    ? moneyAccounts?.find((row) => row.id === expense.accountId)
    : undefined;
  const legacyAccount = expense.accountId
    ? accounts?.find((row) => row.id === expense.accountId)
    : undefined;
  const accountText = moneyAcc
    ? moneyAcc.label
    : legacyAccount
      ? [
          financeAccountLabel(legacyAccount),
          legacyAccount.accountRef
            ? `${t("accountEndingIn")} ${localizeDigits(accountRefEnding(legacyAccount.accountRef))}`
            : undefined,
        ]
          .filter(Boolean)
          .join(" · ")
      : (expense.moneyAccountName ?? expense.accountName);
  const toAccountText = expense.toMoneyAccountId
    ? (moneyAccounts?.find((row) => row.id === expense.toMoneyAccountId)
        ?.label ?? expense.toMoneyAccountName)
    : expense.toMoneyAccountName;
  const status = expenseDetailStatus(expense);
  const canAttach = canAttachToEntry(can, expense, category);
  const canOverrideRate = canOverrideEntryRate(can, expense);
  const canVoidThisEntry = canVoidEntry(can, expense);
  const canVoidPayments = can("finance.payments.void");
  const partyId = expense.counterpartyPartyId ?? expense.providerId;
  const partyLabel = expense.counterpartyName ?? expense.providerName;

  async function confirmVoidEntry() {
    if (!isValidVoidReason(voidReason)) {
      setVoidError(t("voidReasonTooShort"));
      return;
    }
    setVoidError(null);
    try {
      await voidEntryMutation.mutateAsync({
        id: expense.id,
        expectedVersion: expense.version,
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
      <div className="flex-1 overflow-y-auto overscroll-contain p-4 space-y-4">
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
          {expense.type && (
            <Badge variant="secondary">
              {t(ENTRY_TYPE_BADGE_KEYS[expense.type])}
            </Badge>
          )}
          {expense.recordStatus === "void" && (
            <Badge variant="destructive">{t("voidedBadge")}</Badge>
          )}
          {!isTransfer && (
            <Badge
              variant="secondary"
              className={cn(
                "text-xs font-semibold",
                EXPENSE_DETAIL_STATUS_CLASSES[status.tone],
              )}
            >
              {t(status.labelKey)}
            </Badge>
          )}
          {!isTransfer && expense.dueOn && (
            <span className="text-xs text-muted-foreground">
              {t("dueDate")}:{" "}
              <span className="font-semibold text-foreground tabular-nums">
                {formatExpenseDueDate(expense.dueOn, locale)}
              </span>
            </span>
          )}
          {!isTransfer && expense.isOverdue && (
            <Badge variant="destructive" className="text-xs font-semibold">
              {t("overdue")}
            </Badge>
          )}
        </div>

        {expense.recordStatus === "void" && expense.voidReason && (
          <Alert variant="destructive">
            <AlertDescription>
              {t("voidEntryReasonLabel")}: {expense.voidReason}
            </AlertDescription>
          </Alert>
        )}

        {/* Attachments (multi-file for M1 entries, legacy fallback when attachments is undefined) */}
        <ExpenseDetailAttachment
          expense={expense}
          isTransfer={isTransfer}
          canAttach={canAttach}
          setImageOpen={setImageOpen}
        />

        {/* Financial summary */}
        <ExpenseDetailSummary
          expense={expense}
          isTransfer={isTransfer}
          accountText={accountText}
          toAccountText={toAccountText}
        />

        {/* USD and 18k Gold Valuation Snapshots */}
        <EntryValuationsSection
          entryId={expense.id}
          valuations={expense.valuations ?? []}
          canOverride={canOverrideRate}
        />

        {/* Bill lines: bill-first receive allocations and receive-first receipt links */}
        <EntryPurchaseLinesSection expense={expense} />

        {/* Payment ledger */}
        {!isTransfer && (
          <ExpensePaymentsTimeline
            expense={expense}
            canVoid={canVoidPayments}
            onVoid={onVoid}
            loading={detailStatus === "loading"}
            error={detailStatus === "error"}
            onRetry={onRetryDetail}
          />
        )}

        {/* Metadata Key-Value Grid */}
        <ExpenseDetailMeta
          expense={expense}
          isTransfer={isTransfer}
          categoryName={categoryName}
          uploaderName={uploaderName}
          siteLabel={siteLabel}
          accountText={accountText}
          toAccountText={toAccountText}
          partyId={partyId}
          partyLabel={partyLabel}
        />
      </div>

      {/* Footer holds only the entry's primary/void actions */}
      {((canRecord &&
        !isTransfer &&
        expense.recordStatus !== "void" &&
        expense.remaining > 0) ||
        canVoidThisEntry) && (
        <div className="shrink-0 p-3 pb-[max(0.75rem,env(safe-area-inset-bottom))] border-t border-border bg-card flex items-center justify-end gap-2">
          {canVoidThisEntry && (
            <Button
              type="button"
              variant="destructive"
              size="touch"
              onClick={() => {
                setVoidError(null);
                setVoidReason("");
                setVoidOpen(true);
              }}
            >
              {t("voidEntryAction")}
            </Button>
          )}
          {canRecord &&
            !isTransfer &&
            expense.recordStatus !== "void" &&
            expense.remaining > 0 && (
              <Button
                type="button"
                size="touch"
                onClick={onRecordPayment}
                className="gap-1.5"
              >
                <Icon name="plus" />
                <span>{t("recordPayment")}</span>
              </Button>
            )}
        </div>
      )}

      <ExpenseVoidDialog
        voidOpen={voidOpen}
        setVoidOpen={setVoidOpen}
        voidReason={voidReason}
        setVoidReason={setVoidReason}
        voidError={voidError}
        isPending={voidEntryMutation.isPending}
        onConfirm={confirmVoidEntry}
      />

      {expense.attachments === undefined &&
        expense.mediaType?.startsWith("image/") && (
          <ExpenseLightbox
            expense={expense}
            open={imageOpen}
            onOpenChange={setImageOpen}
          />
        )}
    </>
  );
}
