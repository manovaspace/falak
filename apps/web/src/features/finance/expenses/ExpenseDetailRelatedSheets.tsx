"use client";

import type { MessageKey } from "../../../lib/i18n";
import type { Expense } from "../../../lib/store";
import { useCan } from "../../../shared/capabilities";
import { useSiteOptions } from "../../org";
import { usePartyOptions } from "../api/parties";
import { FinanceAccountDetailSheet } from "../FinanceAccountDetailSheet";
import { FinancePaymentDetailSheet } from "../FinancePaymentDetailSheet";
import type { FinanceAccount } from "../model/finance-accounts";
import {
  accountRefEnding,
  financeAccountLabel,
} from "../model/finance-accounts";
import type { MoneyAccount } from "../model/money-accounts";
import { ProviderDetailSheet } from "../ProviderDetailSheet";

/** Resolve display labels for the entry's primary and transfer-destination accounts. */
export function resolveExpenseAccountLabels({
  expense,
  moneyAccounts,
  accounts,
  t,
  localizeDigits,
}: {
  expense: Expense;
  moneyAccounts: readonly MoneyAccount[] | undefined;
  accounts: readonly FinanceAccount[] | undefined;
  t: (key: MessageKey) => string;
  localizeDigits: (value: string) => string;
}): { accountText: string | undefined; toAccountText: string | undefined } {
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
  return { accountText, toAccountText };
}

/** Stacked account and provider detail sheets opened from transaction metadata cards. */
export function ExpenseDetailRelatedSheets({
  openAccountId,
  openProviderId,
  openPaymentId = null,
  moneyAccounts,
  onCloseAccount,
  onCloseProvider,
  onClosePayment,
}: {
  openAccountId: string | null;
  openProviderId: string | null;
  openPaymentId?: string | null;
  moneyAccounts: readonly MoneyAccount[] | undefined;
  onCloseAccount: () => void;
  onCloseProvider: () => void;
  onClosePayment?: () => void;
}) {
  const can = useCan();
  const canReadSites = can("structure.sites.read");
  const canReadParties = can("parties.read");
  const canWriteProviders = can("finance.entries.write");
  const { sites } = useSiteOptions(canReadSites);
  const { parties } = usePartyOptions({
    includeInactive: true,
    enabled: canReadParties && openAccountId !== null,
  });

  return (
    <>
      <FinanceAccountDetailSheet
        accountId={openAccountId}
        row={
          openAccountId
            ? moneyAccounts?.find((row) => row.id === openAccountId)
            : undefined
        }
        sites={sites}
        parties={parties}
        canReadSites={canReadSites}
        canReadParties={canReadParties}
        onClose={onCloseAccount}
        onMissing={onCloseAccount}
      />

      <ProviderDetailSheet
        providerId={openProviderId}
        row={undefined}
        canWrite={canWriteProviders}
        onClose={onCloseProvider}
        onMissing={onCloseProvider}
      />

      {onClosePayment && openPaymentId !== null && (
        <FinancePaymentDetailSheet
          paymentId={openPaymentId}
          row={undefined}
          onClose={onClosePayment}
          onMissing={onClosePayment}
        />
      )}
    </>
  );
}
