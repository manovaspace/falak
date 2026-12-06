"use client";

import { apiErrorCode } from "@falak/core";
import type { MoneyAccountKind } from "@falak/core/api/generated";
import { PriceValue } from "../../components/PriceValue";
import {
  type MoneyAccountKindFilter,
  minorUnitsToDisplayAmount,
} from "../../lib/data/money-accounts";
import { type Locale, type MessageKey, useI18n } from "../../lib/i18n";

/** Translation key for each of the 7 closed money account kinds. */
export const MONEY_ACCOUNT_KIND_LABEL_KEYS: Record<
  MoneyAccountKind,
  MessageKey
> = {
  cash_box: "accountKindCashBox",
  petty_cash: "accountKindPettyCash",
  bank_account: "accountKindBankAccount",
  bank_card: "accountKindBankCard",
  pos_terminal: "accountKindPosTerminal",
  marketplace: "accountKindMarketplace",
  personal: "accountKindPersonal",
};

const MONEY_ACCOUNT_ERROR_KEYS = new Map<string, MessageKey>([
  ["money_account_kind_locked", "moneyAccountKindLockedError"],
  ["money_account_currency_locked", "moneyAccountCurrencyLockedError"],
  ["money_account_tip_box_exists", "moneyAccountTipBoxExistsError"],
  ["money_account_site_required", "moneyAccountSiteRequiredError"],
  ["money_account_holder_party_required", "moneyAccountHolderRequiredError"],
]);

/** Maps an API error from creating or updating a money account to localized copy. */
export function moneyAccountErrorKey(error: unknown): MessageKey {
  const code = apiErrorCode(error);
  const mapped = code ? MONEY_ACCOUNT_ERROR_KEYS.get(code) : undefined;
  return mapped ?? "partySaveFailed";
}

/** Parses `?kind=` from search params; invalid values fall back to `"all"`. */
export function moneyAccountKindFromParam(
  value: string | null,
): MoneyAccountKindFilter {
  if (!value) return "all";
  return value in MONEY_ACCOUNT_KIND_LABEL_KEYS
    ? (value as MoneyAccountKind)
    : "all";
}

/**
 * Formats a derived money account balance (`balanceMinorUnits` + `currency`)
 * with proper negative sign handling and Toman/currency unit label.
 */
export function MoneyAccountBalance({
  balanceMinorUnits,
  currency,
  locale: explicitLocale,
}: {
  balanceMinorUnits: number;
  currency: string;
  locale?: Locale;
}) {
  const { locale: activeLocale, t } = useI18n();
  const locale = explicitLocale ?? activeLocale;
  const display = minorUnitsToDisplayAmount(balanceMinorUnits, currency);
  const negative = display.amount < 0;
  const absAmount = Math.abs(display.amount);
  const unit = display.isToman ? t("toman") : display.currency;

  return (
    <span className="inline-flex items-baseline gap-1 tabular-nums">
      {negative && <span aria-hidden="true">−</span>}
      <span className={negative ? "sr-only" : undefined}>
        {negative ? "-" : null}
      </span>
      <PriceValue amount={absAmount} locale={locale} />
      <span className="text-xs font-normal text-muted-foreground">{unit}</span>
    </span>
  );
}
