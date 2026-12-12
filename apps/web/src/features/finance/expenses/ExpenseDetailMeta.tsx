"use client";

import { Button } from "@manovaspace/ui";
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
  onOpenAccount: (accountId: string) => void;
  onOpenProvider: (providerId: string) => void;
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
  onOpenAccount,
  onOpenProvider,
}: ExpenseDetailMetaProps) {
  const { locale, t, localizeDigits } = useI18n();
  return (
    <>
      <div className="grid grid-cols-1 gap-3 text-xs">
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
            <span className="font-semibold text-foreground mt-0.5 block break-words tabular-nums">
              {formatFileSize(expense.fileSize, locale, localizeDigits, t)}
            </span>
          </div>
        )}
        {siteLabel && (
          <div className="p-2.5 rounded-lg bg-muted/40">
            <span className="text-muted-foreground block text-xs">
              {t("expenseSite")}
            </span>
            <span className="font-semibold text-foreground mt-0.5 block break-words">
              {siteLabel}
            </span>
          </div>
        )}
        {expense.referenceNo && (
          <div className="p-2.5 rounded-lg bg-muted/40">
            <span className="text-muted-foreground block text-xs">
              {t("referenceNo")}
            </span>
            <span className="font-semibold text-foreground mt-0.5 block break-words tabular-nums">
              {expense.referenceNo}
            </span>
          </div>
        )}
        {expense.personName && (
          <div className="p-2.5 rounded-lg bg-muted/40">
            <span className="text-muted-foreground block text-xs">
              {t("entryPersonLabel")}
            </span>
            <span className="font-semibold text-foreground mt-0.5 block break-words">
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
          <MetaCardButton
            label={isTransfer ? t("entryFromAccount") : t("expenseAccount")}
            value={accountText}
            onClick={() => {
              if (expense.accountId) onOpenAccount(expense.accountId);
            }}
          />
        )}
        {isTransfer && expense.toMoneyAccountId && toAccountText && (
          <MetaCardButton
            label={t("entryToAccount")}
            value={toAccountText}
            onClick={() => {
              if (expense.toMoneyAccountId) {
                onOpenAccount(expense.toMoneyAccountId);
              }
            }}
          />
        )}
        {partyId && partyLabel && (
          <MetaCardButton
            label={t("provider")}
            value={partyLabel}
            onClick={() => onOpenProvider(partyId)}
          />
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

function MetaCardButton({
  label,
  value,
  onClick,
}: {
  label: string;
  value: string;
  onClick: () => void;
}) {
  return (
    <div className="rounded-lg bg-muted/40 [&>button]:h-auto [&>button]:min-h-11 [&>button]:whitespace-normal [&>button]:p-2.5">
      <Button
        type="button"
        variant="ghost"
        size="touch"
        onClick={onClick}
        className="w-full justify-between gap-2"
      >
        <span className="min-w-0 text-start">
          <span className="text-muted-foreground block text-xs font-normal">
            {label}
          </span>
          <span className="font-semibold text-foreground mt-0.5 block break-words">
            {value}
          </span>
        </span>
        <Icon
          name="chevron"
          className="size-4 text-muted-foreground shrink-0 rtl:-scale-x-100"
        />
      </Button>
    </div>
  );
}
