"use client";

import Link from "next/link";
import Icon from "../../../components/Icon";
import { formatExpenseDueDate } from "../../../lib/expense-payments";
import { formatFileSize } from "../../../lib/file-size";
import { useI18n } from "../../../lib/i18n";
import type { Expense } from "../../../lib/store";
import { formatDateTime } from "../../../shared/format-date";

export type ExpenseDetailMetaProps = {
  expense: Expense;
  isTransfer: boolean;
  categoryName: string | undefined;
  uploaderName: string;
  siteLabel: string | undefined;
  accountText: string | undefined;
  toAccountText: string | undefined;
  partyId: string | undefined;
  partyLabel: string | undefined;
};

/** Metadata grid, title and notes of the detail view. */
export function ExpenseDetailMeta({
  expense,
  isTransfer,
  categoryName,
  uploaderName,
  siteLabel,
  accountText,
  toAccountText,
  partyId,
  partyLabel,
}: ExpenseDetailMetaProps) {
  const { locale, t, localizeDigits } = useI18n();
  return (
    <>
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
        {expense.referenceNo && (
          <div className="p-2.5 rounded-lg bg-muted/40">
            <span className="text-muted-foreground block text-xs">
              {t("referenceNo")}
            </span>
            <span className="font-semibold text-foreground mt-0.5 block truncate tabular-nums">
              {expense.referenceNo}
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
    </>
  );
}
