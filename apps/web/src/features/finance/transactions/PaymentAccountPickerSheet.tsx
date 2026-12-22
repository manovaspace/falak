"use client";

import { EntityPickerSheet } from "../../../components/wizards/EntityPicker";
import { useI18n } from "../../../lib/i18n";
import {
  accountEndingDigits,
  type MoneyAccount,
} from "../model/money-accounts";
import { sortAccountsForPayment } from "../model/payment-account-defaults";

/** Account picker sheet opened from PaymentSheet. */
export function PaymentAccountPickerSheet({
  open,
  onClose,
  query,
  onQueryChange,
  accounts,
  preferredAccountId,
  recentAccountIds,
  selectedId,
  onSelect,
  isLoading,
  isError,
  onRetry,
}: {
  open: boolean;
  onClose: () => void;
  query: string;
  onQueryChange: (next: string) => void;
  accounts: readonly MoneyAccount[];
  preferredAccountId?: string;
  recentAccountIds?: readonly string[];
  selectedId: string;
  onSelect: (id: string) => void;
  isLoading: boolean;
  isError: boolean;
  onRetry: () => void;
}) {
  const { t, localizeDigits } = useI18n();
  const normalized = query.trim().toLowerCase();
  const sorted = sortAccountsForPayment(accounts, {
    preferredAccountId,
    recentIds: recentAccountIds,
  });
  const options = sorted
    .filter((acc) => {
      if (!normalized) return true;
      return `${acc.label} ${acc.bankName ?? ""}`
        .toLowerCase()
        .includes(normalized);
    })
    .map((acc) => {
      const ending = accountEndingDigits(acc);
      const description = [
        acc.bankName,
        ending ? `****${localizeDigits(ending)}` : "",
      ]
        .filter(Boolean)
        .join(" · ");
      return {
        id: acc.id,
        label: acc.label,
        description: description || undefined,
        icon: "wallet" as const,
      };
    });

  return (
    <EntityPickerSheet
      open={open}
      onClose={onClose}
      title={t("transactionAccount")}
      searchPlaceholder={t("searchFinanceAccounts")}
      query={query}
      onQueryChange={onQueryChange}
      options={options}
      selectedId={selectedId || null}
      onSelect={(id) => {
        onSelect(id ?? "");
        onClose();
      }}
      isLoading={isLoading}
      isError={isError}
      onRetry={onRetry}
    />
  );
}
