"use client";

import { useMemo } from "react";
import { useI18n } from "../../../lib/i18n";
import type { Transaction } from "../../../lib/store";
import { useCan } from "../../../shared/capabilities";
import { useSiteOptions } from "../../org";
import { useTransactionCategories } from "../api/categories";
import { useFinanceAccounts } from "../api/finance-accounts";
import { useMoneyAccounts } from "../api/money-accounts";
import { useProviders } from "../api/providers";
import { financeAccountLabel } from "../model/finance-accounts";
import {
  type HistoryCopyContext,
  transactionNameLookup,
} from "./transaction-history-copy";

/**
 * Copy context for the history and revision views: the translator, digits and
 * the id-to-name lists for this transaction's category, account and provider. The
 * transaction's own account and provider stay named even when no longer active.
 */
export function useTransactionHistoryContext(
  transaction: Transaction,
): HistoryCopyContext {
  const { locale, t, localizeDigits } = useI18n();
  const can = useCan();
  const categories = useTransactionCategories();
  const accounts = useFinanceAccounts({ includeInactive: true });
  const moneyAccounts = useMoneyAccounts({ includeInactive: true });
  const providers = useProviders({ includeInactive: true });
  const { sites } = useSiteOptions(can("structure.sites.read"));

  return useMemo<HistoryCopyContext>(
    () => ({
      locale,
      t,
      localizeDigits,
      names: transactionNameLookup({
        categories: (categories.data ?? []).map((cat) => ({
          id: cat.id,
          label: locale === "fa" ? cat.name_fa : cat.name_en,
        })),
        accounts: [
          ...(moneyAccounts.data ?? []).map((row) => ({
            id: row.id,
            label: row.label,
          })),
          ...(accounts.data ?? []).map((row) => ({
            id: row.id,
            label: financeAccountLabel(row),
          })),
          ...(transaction.accountId &&
          (transaction.moneyAccountName ?? transaction.accountName)
            ? [
                {
                  id: transaction.accountId,
                  label:
                    transaction.moneyAccountName ??
                    transaction.accountName ??
                    "",
                },
              ]
            : []),
          ...(transaction.toMoneyAccountId && transaction.toMoneyAccountName
            ? [
                {
                  id: transaction.toMoneyAccountId,
                  label: transaction.toMoneyAccountName,
                },
              ]
            : []),
        ],
        providers: [
          ...(providers.data ?? []).map((row) => ({
            id: row.id,
            label: row.name,
          })),
          ...(transaction.providerId && transaction.providerName
            ? [{ id: transaction.providerId, label: transaction.providerName }]
            : []),
        ],
        sites: sites.map((site) => ({ id: site.id, label: site.name })),
      }),
    }),
    [
      locale,
      t,
      localizeDigits,
      categories.data,
      accounts.data,
      moneyAccounts.data,
      providers.data,
      sites,
      transaction,
    ],
  );
}
