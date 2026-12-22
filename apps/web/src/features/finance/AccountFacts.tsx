"use client";

import { Skeleton, Stat } from "@manovaspace/ui";
import type { ReactNode } from "react";
import { InlineLoadError } from "../../components/InlineLoadError";
import { useI18n } from "../../lib/i18n";
import { formatDateTime } from "../../shared/format-date";
import type { MoneyAccount } from "./model/money-accounts";
import {
  MONEY_ACCOUNT_KIND_LABEL_KEYS,
  MoneyAccountBalance,
} from "./money-account-helpers";
import { PartyFact } from "./PartyFact";

/** Kind, status, site, holder and masked identifiers of one money account. */
export function AccountFacts({
  account,
  siteLabel,
  holderLabel,
  maskedAccountNumber,
  maskedCardNumber,
  maskedIban,
  statusField,
}: {
  account: MoneyAccount;
  siteLabel: string | undefined;
  holderLabel: string | undefined;
  maskedAccountNumber: string | undefined;
  maskedCardNumber: string | undefined;
  maskedIban: string | undefined;
  statusField?: ReactNode;
}) {
  const { t, localizeDigits } = useI18n();
  return (
    <div className="grid grid-cols-2 gap-3 text-xs">
      <PartyFact label={t("accountKind")}>
        {t(MONEY_ACCOUNT_KIND_LABEL_KEYS[account.kind])}
        {account.isTipBox ? ` · ${t("accountTipBox")}` : ""}
      </PartyFact>
      {statusField ?? (
        <PartyFact label={t("status")}>
          {account.isActive ? t("active") : t("inactive")}
        </PartyFact>
      )}
      <PartyFact label={t("accountSite")}>{siteLabel ?? "—"}</PartyFact>
      <PartyFact label={t("accountHolderParty")}>
        {holderLabel ?? "—"}
      </PartyFact>
      {account.bankName && (
        <PartyFact label={t("bankLabel")}>{account.bankName}</PartyFact>
      )}
      {account.bankCode && (
        <PartyFact label={t("accountBankCodeLabel")} ltr>
          {localizeDigits(account.bankCode)}
        </PartyFact>
      )}
      {maskedAccountNumber && (
        <PartyFact label={t("accountNumberLabel")} ltr className="col-span-2">
          {localizeDigits(maskedAccountNumber)}
        </PartyFact>
      )}
      {maskedCardNumber && (
        <PartyFact label={t("cardNumberLabel")} ltr className="col-span-2">
          {localizeDigits(maskedCardNumber)}
        </PartyFact>
      )}
      {maskedIban && (
        <PartyFact label={t("ibanLabel")} ltr className="col-span-2">
          {localizeDigits(maskedIban)}
        </PartyFact>
      )}
      {account.notes && (
        <PartyFact label={t("accountNotesLabel")} className="col-span-2">
          {account.notes}
        </PartyFact>
      )}
    </div>
  );
}

/** Derived balance and last reconciliation, the two cards at the top of the detail view. */
export function AccountBalanceStats({
  account,
  showSkeleton,
  loadFailed,
  onRetry,
}: {
  account: MoneyAccount | undefined;
  showSkeleton: boolean;
  loadFailed: boolean;
  onRetry: () => void;
}) {
  const { t, locale } = useI18n();
  if (showSkeleton) {
    return (
      <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
        <div className="flex h-24 items-start rounded-xl bg-muted/40 p-3">
          <div className="flex h-4 w-1/2">
            <Skeleton className="w-full" />
          </div>
        </div>
        <div className="flex h-24 items-start rounded-xl bg-muted/40 p-3">
          <div className="flex h-4 w-1/2">
            <Skeleton className="w-full" />
          </div>
        </div>
      </div>
    );
  }
  if (!account) {
    return loadFailed ? (
      <InlineLoadError message={t("partySummaryFailed")} onRetry={onRetry} />
    ) : null;
  }
  return (
    <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
      <Stat
        label={t("accountBalance")}
        value={
          <MoneyAccountBalance
            balanceMinorUnits={account.balanceMinorUnits}
            currency={account.currency}
            locale={locale}
          />
        }
        description={t("moneyAccountReadOnlySummaryNote")}
      />
      <Stat
        label={t("lastReconciled")}
        value={
          account.lastReconciledAt
            ? formatDateTime(account.lastReconciledAt, locale, {
                time: false,
                short: true,
              })
            : t("notReconciledYet")
        }
        description={
          account.lastReconciledDiffMinor !== undefined &&
          account.lastReconciledDiffMinor !== 0 ? (
            <span className="inline-flex items-center gap-1">
              <span>{t("reconciledDiff")}:</span>
              <MoneyAccountBalance
                balanceMinorUnits={account.lastReconciledDiffMinor}
                currency={account.currency}
                locale={locale}
              />
            </span>
          ) : undefined
        }
      />
    </div>
  );
}
