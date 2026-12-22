"use client";

import { Button } from "@manovaspace/ui";
import { formatFileSize } from "../../../lib/file-size";
import { useI18n } from "../../../lib/i18n";
import type { Transaction } from "../../../lib/store";
import { formatTransactionDueDate } from "../../../lib/transaction-payments";
import { formatDateTime } from "../../../shared/format-date";

export type TransactionDetailMetaProps = {
  transaction: Transaction;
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
export function TransactionDetailMeta({
  transaction,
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
}: TransactionDetailMetaProps) {
  const { locale, t, localizeDigits } = useI18n();
  return (
    <>
      <div className="grid grid-cols-1 gap-3 text-xs">
        {!isTransfer && (
          <div className="p-2.5 rounded-lg bg-muted/40">
            <span className="text-muted-foreground block text-xs">
              {t("transactionCategory")}
            </span>
            <span className="font-semibold text-foreground mt-0.5 block">
              {categoryName || "—"}
            </span>
          </div>
        )}
        <div className="p-2.5 rounded-lg bg-muted/40">
          <span className="text-muted-foreground block text-xs">
            {t("transactionDate")}
          </span>
          <span className="font-semibold text-foreground mt-0.5 block tabular-nums">
            {formatDateTime(transaction.purchaseAt, locale)}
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
        {!isTransfer && transaction.fileSize !== undefined && (
          <div className="p-2.5 rounded-lg bg-muted/40">
            <span className="text-muted-foreground block text-xs">
              {t("transactionFileSize")}
            </span>
            <span className="font-semibold text-foreground mt-0.5 block break-words tabular-nums">
              {formatFileSize(transaction.fileSize, locale, localizeDigits, t)}
            </span>
          </div>
        )}
        {siteLabel && (
          <div className="p-2.5 rounded-lg bg-muted/40">
            <span className="text-muted-foreground block text-xs">
              {t("transactionSite")}
            </span>
            <span className="font-semibold text-foreground mt-0.5 block break-words">
              {siteLabel}
            </span>
          </div>
        )}
        {transaction.referenceNo && (
          <div className="p-2.5 rounded-lg bg-muted/40">
            <span className="text-muted-foreground block text-xs">
              {t("referenceNo")}
            </span>
            <span className="font-semibold text-foreground mt-0.5 block break-words tabular-nums">
              {transaction.referenceNo}
            </span>
          </div>
        )}
        {transaction.personName && (
          <div className="p-2.5 rounded-lg bg-muted/40">
            <span className="text-muted-foreground block text-xs">
              {t("entryPersonLabel")}
            </span>
            <span className="font-semibold text-foreground mt-0.5 block break-words">
              {transaction.personName}
            </span>
          </div>
        )}
        {(transaction.periodFrom || transaction.periodTo) && (
          <div className="p-2.5 rounded-lg bg-muted/40">
            <span className="text-muted-foreground block text-xs">
              {t("entryPeriodLabel")}
            </span>
            <span className="font-semibold text-foreground mt-0.5 block tabular-nums">
              {transaction.periodFrom
                ? formatTransactionDueDate(transaction.periodFrom, locale)
                : "—"}{" "}
              –{" "}
              {transaction.periodTo
                ? formatTransactionDueDate(transaction.periodTo, locale)
                : "—"}
            </span>
          </div>
        )}
        {transaction.accountId && accountText && (
          <MetaCardButton
            label={isTransfer ? t("entryFromAccount") : t("transactionAccount")}
            value={accountText}
            onClick={() => {
              if (transaction.accountId) onOpenAccount(transaction.accountId);
            }}
          />
        )}
        {isTransfer && transaction.toMoneyAccountId && toAccountText && (
          <MetaCardButton
            label={t("entryToAccount")}
            value={toAccountText}
            onClick={() => {
              if (transaction.toMoneyAccountId) {
                onOpenAccount(transaction.toMoneyAccountId);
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
      {transaction.title && (
        <div>
          <span className="text-sm font-semibold text-foreground block mb-1">
            {t("transactionTitle")}
          </span>
          <p className="text-xs sm:text-sm text-foreground bg-muted/30 p-2.5 rounded-lg m-0">
            {transaction.title}
          </p>
        </div>
      )}

      {transaction.notes && (
        <div>
          <span className="text-sm font-semibold text-foreground block mb-1">
            {t("transactionNotes")}
          </span>
          <p className="text-xs text-foreground bg-muted/30 p-2.5 rounded-lg m-0 whitespace-pre-wrap">
            {transaction.notes}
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
      </Button>
    </div>
  );
}
