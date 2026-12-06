"use client";

import {
  Alert,
  AlertDescription,
  Badge,
  Button,
  cn,
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  Field,
  Input,
} from "@manovaspace/ui";
import Link from "next/link";
import { useState } from "react";
import Icon from "../../../components/Icon";
import { PriceValue } from "../../../components/PriceValue";
import { usePermissions } from "../../../lib/auth";
import { useExpenseCategories } from "../../../lib/data/expense-categories";
import { useVoidEntry } from "../../../lib/data/expenses";
import {
  accountRefEnding,
  financeAccountLabel,
  useFinanceAccounts,
} from "../../../lib/data/finance-accounts";
import { useSiteOptions } from "../../../lib/data/iam";
import { useMoneyAccounts } from "../../../lib/data/money-accounts";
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
import { formatFileSize } from "../../../lib/file-size";
import { type MessageKey, useI18n } from "../../../lib/i18n";
import type { Expense, ExpensePayment } from "../../../lib/store";
import { apiErrorMessageKey } from "../../../shared/errors";
import { formatDateTime } from "../../../shared/format-date";
import { EntryAttachmentsSection } from "./EntryAttachmentsSection";
import { EntryValuationsSection } from "./EntryValuationsSection";
import { ExpenseDownload, ExpenseFile } from "./ExpenseFile";
import { ExpenseLightbox } from "./ExpenseLightbox";
import { ExpensePaymentProgress } from "./ExpensePaymentProgress";
import { ExpensePaymentsTimeline } from "./ExpensePaymentsTimeline";
import { visibleExpenseSites } from "./ExpenseSiteField";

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
  const permissions = usePermissions();
  const voidEntryMutation = useVoidEntry();
  const [imageOpen, setImageOpen] = useState(false);
  const [voidOpen, setVoidOpen] = useState(false);
  const [voidReason, setVoidReason] = useState("");
  const [voidError, setVoidError] = useState<string | null>(null);
  const { data: categories = [] } = useExpenseCategories();
  const { data: accounts } = useFinanceAccounts({ includeInactive: true });
  const { data: moneyAccounts } = useMoneyAccounts({ includeInactive: true });
  const { sites } = useSiteOptions(permissions.has("structure.sites.read"));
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
  const canAttach = canAttachToEntry(permissions, expense, category);
  const canOverrideRate = canOverrideEntryRate(permissions, expense);
  const canVoidThisEntry = canVoidEntry(permissions, expense);
  const canVoidPayments = permissions.has("finance.payments.void");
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
        {!isTransfer &&
          (expense.attachments !== undefined ? (
            <EntryAttachmentsSection
              entryId={expense.id}
              attachments={expense.attachments}
              hasReceipt={Boolean(expense.hasReceipt)}
              canAttach={canAttach}
            />
          ) : expense.mediaType ? (
            <div className="flex items-center gap-3 p-2.5 rounded-xl border border-border bg-muted/40">
              <div className="size-16 rounded-lg overflow-hidden bg-muted border border-border shrink-0 flex items-center justify-center">
                <ExpenseFile
                  expense={expense}
                  alt={t("expenseDetails")}
                  className="size-full object-cover"
                  onOpen={() => setImageOpen(true)}
                />
              </div>
              <div className="min-w-0 flex-1 space-y-1">
                <p className="m-0 text-xs font-semibold text-foreground truncate">
                  {expense.originalFilename || t("expenseImage")}
                </p>
                <div className="flex items-center gap-2">
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    className="h-7 px-2 text-xs gap-1 text-primary hover:text-primary cursor-pointer"
                    onClick={() => setImageOpen(true)}
                  >
                    <Icon name="search" className="size-3.5" />
                    <span>{t("viewFullImage")}</span>
                  </Button>
                  <ExpenseDownload
                    expense={expense}
                    className="inline-flex items-center gap-1 text-xs text-muted-foreground hover:text-foreground h-7 px-2 rounded-md transition-colors"
                  >
                    <Icon name="arrowIn" className="size-3.5" />
                    <span>{t("downloadImage")}</span>
                  </ExpenseDownload>
                </div>
              </div>
            </div>
          ) : (
            <p className="m-0 flex items-center gap-2 rounded-xl bg-muted/40 px-3 py-2.5 text-xs text-muted-foreground">
              <Icon name="camera" className="size-4 shrink-0" />
              <span>{t("expenseNoPhoto")}</span>
            </p>
          ))}

        {/* Financial summary */}
        {isTransfer ? (
          <div className="space-y-3 p-3.5 rounded-xl bg-muted/30 border border-border">
            <div className="flex items-baseline justify-between gap-2">
              <span className="text-xs font-medium text-muted-foreground">
                {t("amount")}
              </span>
              <span className="text-base font-bold text-foreground tabular-nums">
                <PriceValue amount={expense.amount} locale={locale} />{" "}
                <span className="text-xs font-normal text-muted-foreground">
                  {t("toman")}
                </span>
              </span>
            </div>
            <div className="grid grid-cols-2 gap-2 pt-2 border-t border-border/50 text-xs">
              <div>
                <span className="text-xs text-muted-foreground block">
                  {t("entryFromAccount")}
                </span>
                <span className="text-sm font-semibold text-foreground block truncate">
                  {accountText || "—"}
                </span>
              </div>
              <div>
                <span className="text-xs text-muted-foreground block">
                  {t("entryToAccount")}
                </span>
                <span className="text-sm font-semibold text-foreground block truncate">
                  {toAccountText || "—"}
                </span>
              </div>
            </div>
          </div>
        ) : (
          <div className="space-y-3 p-3.5 rounded-xl bg-muted/30 border border-border">
            <div className="flex items-baseline justify-between gap-2">
              <span className="text-xs font-medium text-muted-foreground">
                {t("expenseTotal")}
              </span>
              <span className="text-base font-bold text-foreground tabular-nums">
                <PriceValue amount={expense.amount} locale={locale} />{" "}
                <span className="text-xs font-normal text-muted-foreground">
                  {t("toman")}
                </span>
              </span>
            </div>
            <div className="grid grid-cols-2 gap-2 pt-2 border-t border-border/50 text-xs">
              <div>
                <span className="text-xs text-muted-foreground block">
                  {t("paidAmount")}
                </span>
                <span className="text-sm font-bold text-success-ink tabular-nums">
                  <PriceValue amount={expense.paid} locale={locale} />{" "}
                  <span className="text-xs font-normal text-muted-foreground">
                    {t("toman")}
                  </span>
                </span>
              </div>
              <div>
                <span className="text-xs text-muted-foreground block">
                  {t("remainingAmount")}
                </span>
                <span
                  className={cn(
                    "text-sm font-bold tabular-nums",
                    expense.remaining > 0 ? "text-primary" : "text-success-ink",
                  )}
                >
                  <PriceValue amount={expense.remaining} locale={locale} />{" "}
                  <span className="text-xs font-normal text-muted-foreground">
                    {t("toman")}
                  </span>
                </span>
              </div>
            </div>
            <ExpensePaymentProgress
              paid={expense.paid}
              total={expense.amount}
              locale={locale}
              variant="compact"
              hint={false}
            />
          </div>
        )}

        {/* USD and 18k Gold Valuation Snapshots */}
        <EntryValuationsSection
          entryId={expense.id}
          valuations={expense.valuations ?? []}
          canOverride={canOverrideRate}
        />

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
        <div className="grid grid-cols-2 gap-3 text-xs">
          {!isTransfer && (
            <div className="p-2.5 rounded-lg bg-muted/40">
              <span className="text-muted-foreground block text-xs">
                {t("expenseCategory")}
              </span>
              <span className="font-semibold text-foreground mt-0.5 block">
                {categoryName || "—"}
              </span>
            </div>
          )}
          <div className="p-2.5 rounded-lg bg-muted/40">
            <span className="text-muted-foreground block text-xs">
              {t("expenseDate")}
            </span>
            <span className="font-semibold text-foreground mt-0.5 block tabular-nums">
              {formatDateTime(expense.purchaseAt, locale)}
            </span>
          </div>
          <div className="p-2.5 rounded-lg bg-muted/40">
            <span className="text-muted-foreground block text-xs">
              {t("uploadedBy")}
            </span>
            <span className="font-semibold text-foreground mt-0.5 block">
              {uploaderName}
            </span>
          </div>
          {!isTransfer && expense.fileSize !== undefined && (
            <div className="p-2.5 rounded-lg bg-muted/40">
              <span className="text-muted-foreground block text-xs">
                {t("expenseFileSize")}
              </span>
              <span className="font-semibold text-foreground mt-0.5 block truncate tabular-nums">
                {formatFileSize(expense.fileSize, locale, localizeDigits, t)}
              </span>
            </div>
          )}
          {siteLabel && (
            <div className="p-2.5 rounded-lg bg-muted/40">
              <span className="text-muted-foreground block text-xs">
                {t("expenseSite")}
              </span>
              <span className="font-semibold text-foreground mt-0.5 block truncate">
                {siteLabel}
              </span>
            </div>
          )}
          {expense.personName && (
            <div className="p-2.5 rounded-lg bg-muted/40">
              <span className="text-muted-foreground block text-xs">
                {t("entryPersonLabel")}
              </span>
              <span className="font-semibold text-foreground mt-0.5 block truncate">
                {expense.personName}
              </span>
            </div>
          )}
          {(expense.periodFrom || expense.periodTo) && (
            <div className="p-2.5 rounded-lg bg-muted/40">
              <span className="text-muted-foreground block text-xs">
                {t("entryPeriodLabel")}
              </span>
              <span className="font-semibold text-foreground mt-0.5 block tabular-nums">
                {expense.periodFrom
                  ? formatExpenseDueDate(expense.periodFrom, locale)
                  : "—"}{" "}
                –{" "}
                {expense.periodTo
                  ? formatExpenseDueDate(expense.periodTo, locale)
                  : "—"}
              </span>
            </div>
          )}
          {expense.accountId && accountText && (
            <Link
              href={`/finance/accounts?open=${encodeURIComponent(expense.accountId)}`}
              className="flex min-h-11 items-center justify-between gap-2 p-2.5 rounded-lg bg-muted/40"
            >
              <span className="min-w-0">
                <span className="text-muted-foreground block text-xs">
                  {isTransfer ? t("entryFromAccount") : t("expenseAccount")}
                </span>
                <span className="font-semibold text-foreground mt-0.5 block truncate">
                  {accountText}
                </span>
              </span>
              <Icon
                name="chevron"
                className="size-4 text-muted-foreground shrink-0 rtl:-scale-x-100"
              />
            </Link>
          )}
          {isTransfer && expense.toMoneyAccountId && toAccountText && (
            <Link
              href={`/finance/accounts?open=${encodeURIComponent(expense.toMoneyAccountId)}`}
              className="flex min-h-11 items-center justify-between gap-2 p-2.5 rounded-lg bg-muted/40"
            >
              <span className="min-w-0">
                <span className="text-muted-foreground block text-xs">
                  {t("entryToAccount")}
                </span>
                <span className="font-semibold text-foreground mt-0.5 block truncate">
                  {toAccountText}
                </span>
              </span>
              <Icon
                name="chevron"
                className="size-4 text-muted-foreground shrink-0 rtl:-scale-x-100"
              />
            </Link>
          )}
          {partyId && partyLabel && (
            <Link
              href={`/finance/providers?open=${encodeURIComponent(partyId)}`}
              className="flex min-h-11 items-center justify-between gap-2 p-2.5 rounded-lg bg-muted/40"
            >
              <span className="min-w-0">
                <span className="text-muted-foreground block text-xs">
                  {t("provider")}
                </span>
                <span className="font-semibold text-foreground mt-0.5 block truncate">
                  {partyLabel}
                </span>
              </span>
              <Icon
                name="chevron"
                className="size-4 text-muted-foreground shrink-0 rtl:-scale-x-100"
              />
            </Link>
          )}
        </div>

        {/* Title & Notes */}
        {expense.title && (
          <div>
            <span className="text-sm font-semibold text-foreground block mb-1">
              {t("expenseTitle")}
            </span>
            <p className="text-xs sm:text-sm text-foreground bg-muted/30 p-2.5 rounded-lg m-0">
              {expense.title}
            </p>
          </div>
        )}

        {expense.notes && (
          <div>
            <span className="text-sm font-semibold text-foreground block mb-1">
              {t("expenseNotes")}
            </span>
            <p className="text-xs text-foreground bg-muted/30 p-2.5 rounded-lg m-0 whitespace-pre-wrap">
              {expense.notes}
            </p>
          </div>
        )}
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

      <Dialog open={voidOpen} onOpenChange={setVoidOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{t("voidEntryTitle")}</DialogTitle>
            <DialogDescription>{t("voidEntrySubtitle")}</DialogDescription>
          </DialogHeader>
          <div className="space-y-3">
            {voidError && (
              <Alert variant="destructive" role="alert">
                <AlertDescription>{voidError}</AlertDescription>
              </Alert>
            )}
            <Field
              label={t("voidEntryReasonLabel")}
              htmlFor="void-entry-reason"
              required
            >
              <Input
                id="void-entry-reason"
                size="touch"
                value={voidReason}
                onChange={(e) => setVoidReason(e.target.value)}
              />
            </Field>
          </div>
          <DialogFooter>
            <Button
              type="button"
              variant="secondary"
              size="touch"
              disabled={voidEntryMutation.isPending}
              onClick={() => setVoidOpen(false)}
            >
              {t("cancel")}
            </Button>
            <Button
              type="button"
              variant="destructive"
              size="touch"
              disabled={
                !isValidVoidReason(voidReason) || voidEntryMutation.isPending
              }
              onClick={() => void confirmVoidEntry()}
            >
              {t("voidEntryConfirm")}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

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
