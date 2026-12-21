"use client";

import { EntityPickerSheet } from "../../../components/wizards/EntityPicker";
import { useI18n } from "../../../lib/i18n";
import type { MoneyAccount } from "../model/money-accounts";

/** Account picker sheet opened from PaymentSheet. */
export function PaymentAccountPickerSheet({
  open,
  onClose,
  query,
  onQueryChange,
  accounts,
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
  selectedId: string;
  onSelect: (id: string) => void;
  isLoading: boolean;
  isError: boolean;
  onRetry: () => void;
}) {
  const { t } = useI18n();
  const normalized = query.trim().toLowerCase();
  const options = accounts
    .filter((acc) => {
      if (!normalized) return true;
      return `${acc.label} ${acc.bankName ?? ""}`
        .toLowerCase()
        .includes(normalized);
    })
    .map((acc) => ({
      id: acc.id,
      label: acc.label,
      description: acc.bankName,
      icon: "wallet" as const,
    }));

  return (
    <EntityPickerSheet
      open={open}
      onClose={onClose}
      title={t("expenseAccount")}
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
