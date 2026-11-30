"use client";

import { Badge, Button, cn } from "@manovaspace/ui";
import Link from "next/link";
import { useState } from "react";
import { usePermissions } from "../../lib/auth";
import {
  accountRefEnding,
  financeAccountLabel,
  useFinanceAccounts,
} from "../../lib/data/finance-accounts";
import { useSiteOptions } from "../../lib/data/iam";
import { formatExpenseDueDate } from "../../lib/expense-payments";
import {
  EXPENSE_DETAIL_STATUS_CLASSES,
  expenseDetailStatus,
} from "../../lib/expense-status";
import { formatFileSize } from "../../lib/file-size";
import { formatDateTime } from "../../lib/format-date";
import { useI18n } from "../../lib/i18n";
import type { Expense, ExpensePayment } from "../../lib/store";
import { ExpenseDownload, ExpenseFile } from "../ExpenseFile";
import { ExpenseLightbox } from "../ExpenseLightbox";
import { ExpensePaymentProgress } from "../ExpensePaymentProgress";
import { ExpensePaymentsTimeline } from "../ExpensePaymentsTimeline";
import Icon from "../Icon";
import { PriceValue } from "../PriceValue";
import { visibleExpenseSites } from "./ExpenseSiteField";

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
  const [imageOpen, setImageOpen] = useState(false);
  const { data: accounts } = useFinanceAccounts({ includeInactive: true });
  const { sites } = useSiteOptions(permissions.has("structure.sites.read"));
  const multiSiteOptions = visibleExpenseSites(sites, expense.siteId);
  const siteLabel =
    multiSiteOptions.length > 0
      ? expense.siteId
        ? (multiSiteOptions.find((site) => site.id === expense.siteId)?.name ??
          "—")
        : t("expenseSiteWholeOrg")
      : undefined;
  // The expense names its account by holder and bank; the card ending comes
  // from the account row, and the saved name stays when that row is not loaded.
  const account = expense.accountId
    ? accounts?.find((row) => row.id === expense.accountId)
    : undefined;
  const accountText = account
    ? [
        financeAccountLabel(account),
        account.accountRef
          ? `${t("accountEndingIn")} ${localizeDigits(accountRefEnding(account.accountRef))}`
          : undefined,
      ]
        .filter(Boolean)
        .join(" · ")
    : expense.accountName;
  const status = expenseDetailStatus(expense);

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

        {/* Status, due date and overdue flag */}
        <div className="flex flex-wrap items-center gap-2">
          <Badge
            variant="secondary"
            className={cn(
              "text-xs font-semibold",
              EXPENSE_DETAIL_STATUS_CLASSES[status.tone],
            )}
          >
            {t(status.labelKey)}
          </Badge>
          {expense.dueOn && (
            <span className="text-xs text-muted-foreground">
              {t("dueDate")}:{" "}
              <span className="font-semibold text-foreground tabular-nums">
                {formatExpenseDueDate(expense.dueOn, locale)}
              </span>
            </span>
          )}
          {expense.isOverdue && (
            <Badge variant="destructive" className="text-xs font-semibold">
              {t("overdue")}
            </Badge>
          )}
        </div>

        {/* Compact Document Preview Tile */}
        {expense.mediaType ? (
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
        )}

        {/* Financial summary: total, paid and remaining side by side, compact progress bar */}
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

        {/* Payment ledger */}
        <ExpensePaymentsTimeline
          expense={expense}
          canVoid={canRecord}
          onVoid={onVoid}
          loading={detailStatus === "loading"}
          error={detailStatus === "error"}
          onRetry={onRetryDetail}
        />

        {/* Metadata Key-Value Grid */}
        <div className="grid grid-cols-2 gap-3 text-xs">
          <div className="p-2.5 rounded-lg bg-muted/40">
            <span className="text-muted-foreground block text-xs">
              {t("expenseCategory")}
            </span>
            <span className="font-semibold text-foreground mt-0.5 block">
              {categoryName || "—"}
            </span>
          </div>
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
          <div className="p-2.5 rounded-lg bg-muted/40">
            <span className="text-muted-foreground block text-xs">
              {t("expenseFileSize")}
            </span>
            <span className="font-semibold text-foreground mt-0.5 block truncate tabular-nums">
              {expense.fileSize === undefined
                ? "—"
                : formatFileSize(expense.fileSize, locale, localizeDigits, t)}
            </span>
          </div>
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
          {expense.accountId && accountText && (
            <Link
              href={`/finance/accounts?open=${encodeURIComponent(expense.accountId)}`}
              className="flex min-h-11 items-center justify-between gap-2 p-2.5 rounded-lg bg-muted/40"
            >
              <span className="min-w-0">
                <span className="text-muted-foreground block text-xs">
                  {t("expenseAccount")}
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
          {expense.providerId && expense.providerName && (
            <Link
              href={`/finance/providers?open=${encodeURIComponent(expense.providerId)}`}
              className="flex min-h-11 items-center justify-between gap-2 p-2.5 rounded-lg bg-muted/40"
            >
              <span className="min-w-0">
                <span className="text-muted-foreground block text-xs">
                  {t("provider")}
                </span>
                <span className="font-semibold text-foreground mt-0.5 block truncate">
                  {expense.providerName}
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

      {/* Footer holds only the expense's action; with nothing to do there is no footer */}
      {canRecord && expense.remaining > 0 && (
        <div className="shrink-0 p-3 pb-[max(0.75rem,env(safe-area-inset-bottom))] border-t border-border bg-card flex items-center justify-end gap-2">
          <Button
            type="button"
            onClick={onRecordPayment}
            className="min-h-11 gap-1.5 text-xs px-4"
          >
            <Icon name="plus" />
            <span>{t("recordPayment")}</span>
          </Button>
        </div>
      )}

      {expense.mediaType?.startsWith("image/") && (
        <ExpenseLightbox
          expense={expense}
          open={imageOpen}
          onOpenChange={setImageOpen}
        />
      )}
    </>
  );
}
