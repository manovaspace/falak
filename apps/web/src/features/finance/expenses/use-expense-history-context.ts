"use client";

import { useMemo } from "react";
import { usePermissions } from "../../../lib/auth";
import { useExpenseCategories } from "../../../lib/data/expense-categories";
import {
  financeAccountLabel,
  useFinanceAccounts,
} from "../../../lib/data/finance-accounts";
import { useSiteOptions } from "../../../lib/data/iam";
import { useMoneyAccounts } from "../../../lib/data/money-accounts";
import { useProviders } from "../../../lib/data/providers";
import { useI18n } from "../../../lib/i18n";
import type { Expense } from "../../../lib/store";
import {
  expenseNameLookup,
  type HistoryCopyContext,
} from "./expense-history-copy";

/**
 * Copy context for the history and revision views: the translator, digits and
 * the id-to-name lists for this expense's category, account and provider. The
 * expense's own account and provider stay named even when no longer active.
 */
export function useExpenseHistoryContext(expense: Expense): HistoryCopyContext {
  const { locale, t, localizeDigits } = useI18n();
  const permissions = usePermissions();
  const categories = useExpenseCategories();
  const accounts = useFinanceAccounts({ includeInactive: true });
  const moneyAccounts = useMoneyAccounts({ includeInactive: true });
  const providers = useProviders({ includeInactive: true });
  const { sites } = useSiteOptions(permissions.has("structure.sites.read"));

  return useMemo<HistoryCopyContext>(
    () => ({
      locale,
      t,
      localizeDigits,
      names: expenseNameLookup({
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
          ...(expense.accountId &&
          (expense.moneyAccountName ?? expense.accountName)
            ? [
                {
                  id: expense.accountId,
                  label: expense.moneyAccountName ?? expense.accountName ?? "",
                },
              ]
            : []),
          ...(expense.toMoneyAccountId && expense.toMoneyAccountName
            ? [
                {
                  id: expense.toMoneyAccountId,
                  label: expense.toMoneyAccountName,
                },
              ]
            : []),
        ],
        providers: [
          ...(providers.data ?? []).map((row) => ({
            id: row.id,
            label: row.name,
          })),
          ...(expense.providerId && expense.providerName
            ? [{ id: expense.providerId, label: expense.providerName }]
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
      expense,
    ],
  );
}
