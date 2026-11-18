"use client";

import { useMemo } from "react";
import { useBankAccounts } from "../../lib/data/bank-accounts";
import { useExpenseCategories } from "../../lib/data/expense-categories";
import { useReceivers } from "../../lib/data/receivers";
import { useI18n } from "../../lib/i18n";
import type { Expense } from "../../lib/store";
import {
  expenseNameLookup,
  type HistoryCopyContext,
} from "./expense-history-copy";

/**
 * Copy context for the history and revision views: the translator, digits and
 * the id-to-name lists for this expense's category, payer and receiver. The
 * expense's own payer and receiver stay named even when no longer active.
 */
export function useExpenseHistoryContext(expense: Expense): HistoryCopyContext {
  const { locale, t, localizeDigits } = useI18n();
  const categories = useExpenseCategories();
  const payers = useBankAccounts("");
  const receivers = useReceivers("");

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
        payers: [
          ...(payers.data ?? []).map((a) => ({
            id: a.id,
            label: a.holderName,
          })),
          ...(expense.payerAccountId && expense.payerAccountName
            ? [{ id: expense.payerAccountId, label: expense.payerAccountName }]
            : []),
        ],
        receivers: [
          ...(receivers.data ?? []).map((r) => ({ id: r.id, label: r.name })),
          ...(expense.receiverId && expense.receiverName
            ? [{ id: expense.receiverId, label: expense.receiverName }]
            : []),
        ],
      }),
    }),
    [
      locale,
      t,
      localizeDigits,
      categories.data,
      payers.data,
      receivers.data,
      expense,
    ],
  );
}
