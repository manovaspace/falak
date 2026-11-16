"use client";

import { useMemo } from "react";
import { useBankAccounts } from "../../lib/data/bank-accounts";
import { useReceiptCategories } from "../../lib/data/receipt-categories";
import { useReceivers } from "../../lib/data/receivers";
import { useI18n } from "../../lib/i18n";
import type { Receipt } from "../../lib/store";
import {
  type HistoryCopyContext,
  receiptNameLookup,
} from "./receipt-history-copy";

/**
 * Copy context for the history and revision views: the translator, digits and
 * the id-to-name lists for this receipt's category, payer and receiver. The
 * receipt's own payer and receiver stay named even when no longer active.
 */
export function useReceiptHistoryContext(receipt: Receipt): HistoryCopyContext {
  const { locale, t, localizeDigits } = useI18n();
  const categories = useReceiptCategories();
  const payers = useBankAccounts("");
  const receivers = useReceivers("");

  return useMemo<HistoryCopyContext>(
    () => ({
      locale,
      t,
      localizeDigits,
      names: receiptNameLookup({
        categories: (categories.data ?? []).map((cat) => ({
          id: cat.id,
          label: locale === "fa" ? cat.name_fa : cat.name_en,
        })),
        payers: [
          ...(payers.data ?? []).map((a) => ({
            id: a.id,
            label: a.holderName,
          })),
          ...(receipt.payerAccountId && receipt.payerAccountName
            ? [{ id: receipt.payerAccountId, label: receipt.payerAccountName }]
            : []),
        ],
        receivers: [
          ...(receivers.data ?? []).map((r) => ({ id: r.id, label: r.name })),
          ...(receipt.receiverId && receipt.receiverName
            ? [{ id: receipt.receiverId, label: receipt.receiverName }]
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
      receipt,
    ],
  );
}
