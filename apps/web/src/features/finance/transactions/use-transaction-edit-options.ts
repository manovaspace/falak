"use client";

import { useMemo, useState } from "react";
import type { EntityPickerOption } from "../../../components/wizards/EntityPicker";
import { useI18n } from "../../../lib/i18n";
import type { Transaction } from "../../../lib/store";
import { useDebouncedValue } from "../../../lib/use-debounced-value";
import { useCan } from "../../../shared/capabilities";
import { useTransactionCategories } from "../api/categories";
import { useMoneyAccounts } from "../api/money-accounts";
import { usePartyLookup } from "../api/parties";
import { useProviders } from "../api/providers";
import type { TransactionCategory } from "../model/categories";
import type { MoneyAccount } from "../model/money-accounts";
import type { Provider } from "../model/providers";

/** Pause before a typed picker search is sent to the server. */
const PICKER_SEARCH_DELAY_MS = 250;

export type EditPickerState = {
  options: EntityPickerOption[];
  /** Label of the option with this id; undefined when it is not offered. */
  labelOf: (id: string) => string | undefined;
  query: string;
  setQuery: (query: string) => void;
  isLoading: boolean;
  isError: boolean;
  /** Refetches the list behind this picker (the error state's Retry). */
  retry: () => void;
};

export type TransactionEditOptions = {
  category: EditPickerState;
  account: EditPickerState;
  toAccount: EditPickerState;
  provider: EditPickerState;
  person: EditPickerState;
  selectedCategory: TransactionCategory | undefined;
};

function moneyAccountOption(account: MoneyAccount): EntityPickerOption {
  return {
    id: account.id,
    label: account.label,
    description: account.bankName,
    icon: "user",
  };
}

function providerOption(provider: Provider): EntityPickerOption {
  return { id: provider.id, label: provider.name, icon: "users" };
}

/**
 * Picker options for the edit form. Categories are active ones matching the
 * entry direction (or current category); money accounts, counterparties and
 * people are active ones plus the entry's current selection if inactive.
 */
export function useTransactionEditOptions(
  transaction: Transaction,
  selectedCategoryId?: string,
): TransactionEditOptions {
  const { locale } = useI18n();
  const can = useCan();
  const canReadParties = can("parties.names.read") || can("parties.read");
  const categories = useTransactionCategories();
  const accountAll = useMoneyAccounts({ includeInactive: false });
  const providerAll = useProviders();
  const partiesQuery = usePartyLookup({
    enabled: canReadParties,
  });

  const [categoryQuery, setCategoryQuery] = useState("");
  const [accountQuery, setAccountQuery] = useState("");
  const [toAccountQuery, setToAccountQuery] = useState("");
  const [providerQuery, setProviderQuery] = useState("");
  const [personQuery, setPersonQuery] = useState("");

  const providerSearch = useDebouncedValue(
    providerQuery,
    PICKER_SEARCH_DELAY_MS,
  ).trim();
  const providerSearched = useProviders({
    q: providerSearch,
    enabled: providerSearch !== "",
  });

  const activeCategoryId = selectedCategoryId ?? transaction.categoryId;
  const selectedCategory = useMemo(
    () => (categories.data ?? []).find((cat) => cat.id === activeCategoryId),
    [categories.data, activeCategoryId],
  );

  const categoryRows = useMemo<EntityPickerOption[]>(() => {
    const rows: EntityPickerOption[] = (categories.data ?? [])
      .filter((cat) => cat.is_active || cat.id === transaction.categoryId)
      .map((cat) => ({
        id: cat.id,
        label: locale === "fa" ? cat.name_fa : cat.name_en,
        description: locale === "fa" ? cat.name_en : cat.name_fa,
        icon: "receipt",
      }));
    if (!rows.some((row) => row.id === transaction.categoryId)) {
      const currentName =
        locale === "fa"
          ? transaction.categoryNameFA
          : transaction.categoryNameEN;
      if (currentName) {
        rows.unshift({
          id: transaction.categoryId,
          label: currentName,
          icon: "receipt",
        });
      }
    }
    return rows;
  }, [categories.data, locale, transaction]);

  const accountRows = useMemo<EntityPickerOption[]>(() => {
    const rows = (accountAll.data ?? []).map(moneyAccountOption);
    const currentId = transaction.moneyAccountId ?? transaction.accountId;
    const currentLabel =
      transaction.moneyAccountName ?? transaction.accountName;
    if (currentId && currentLabel && !rows.some((r) => r.id === currentId)) {
      rows.unshift({ id: currentId, label: currentLabel, icon: "user" });
    }
    if (
      transaction.toMoneyAccountId &&
      transaction.toMoneyAccountName &&
      !rows.some((r) => r.id === transaction.toMoneyAccountId)
    ) {
      rows.unshift({
        id: transaction.toMoneyAccountId,
        label: transaction.toMoneyAccountName,
        icon: "user",
      });
    }
    return rows;
  }, [accountAll.data, transaction]);

  const providerRows = useMemo<EntityPickerOption[]>(() => {
    const map = new Map<string, EntityPickerOption>();
    for (const provider of providerAll.data ?? []) {
      map.set(provider.id, providerOption(provider));
    }
    for (const party of partiesQuery.parties) {
      if (!map.has(party.id)) {
        map.set(party.id, {
          id: party.id,
          label: party.displayName,
          icon: "users",
        });
      }
    }
    const rows = Array.from(map.values());
    const currentId = transaction.counterpartyPartyId ?? transaction.providerId;
    const currentLabel =
      transaction.counterpartyName ?? transaction.providerName;
    if (
      currentId &&
      currentLabel &&
      !rows.some((row) => row.id === currentId)
    ) {
      rows.unshift({ id: currentId, label: currentLabel, icon: "users" });
    }
    return rows;
  }, [providerAll.data, partiesQuery.parties, transaction]);

  const personRows = useMemo<EntityPickerOption[]>(() => {
    const rows: EntityPickerOption[] = partiesQuery.parties.map((party) => ({
      id: party.id,
      label: party.displayName,
      icon: "user",
    }));
    if (
      transaction.personPartyId &&
      transaction.personName &&
      !rows.some((row) => row.id === transaction.personPartyId)
    ) {
      rows.unshift({
        id: transaction.personPartyId,
        label: transaction.personName,
        icon: "user",
      });
    }
    return rows;
  }, [partiesQuery.parties, transaction]);

  const providerList = providerSearch ? providerSearched : providerAll;
  const providerSearchRows = useMemo(() => {
    const base = (providerSearched.data ?? []).map(providerOption);
    if (!providerSearch) return base;
    const q = providerSearch.toLowerCase();
    const extra = partiesQuery.parties
      .filter(
        (p) =>
          p.displayName.toLowerCase().includes(q) &&
          !base.some((b) => b.id === p.id),
      )
      .map((p) => ({ id: p.id, label: p.displayName, icon: "users" as const }));
    return [...base, ...extra];
  }, [providerSearched.data, providerSearch, partiesQuery.parties]);

  const filterByQuery = (rows: EntityPickerOption[], q: string) => {
    const normalized = q.trim().toLowerCase();
    if (!normalized) return rows;
    return rows.filter((row) =>
      `${row.label} ${row.description ?? ""}`
        .toLowerCase()
        .includes(normalized),
    );
  };

  return {
    selectedCategory,
    category: {
      options: filterByQuery(categoryRows, categoryQuery),
      labelOf: (id) => categoryRows.find((row) => row.id === id)?.label,
      query: categoryQuery,
      setQuery: setCategoryQuery,
      isLoading: categories.isPending,
      isError: categories.isError,
      retry: () => void categories.refetch(),
    },
    account: {
      options: filterByQuery(accountRows, accountQuery),
      labelOf: (id) => accountRows.find((row) => row.id === id)?.label,
      query: accountQuery,
      setQuery: setAccountQuery,
      isLoading: accountAll.isPending,
      isError: accountAll.isError,
      retry: () => void accountAll.refetch(),
    },
    toAccount: {
      options: filterByQuery(accountRows, toAccountQuery),
      labelOf: (id) => accountRows.find((row) => row.id === id)?.label,
      query: toAccountQuery,
      setQuery: setToAccountQuery,
      isLoading: accountAll.isPending,
      isError: accountAll.isError,
      retry: () => void accountAll.refetch(),
    },
    provider: {
      options: providerSearch ? providerSearchRows : providerRows,
      labelOf: (id) => providerRows.find((row) => row.id === id)?.label,
      query: providerQuery,
      setQuery: setProviderQuery,
      isLoading: providerList.isPending,
      isError: providerList.isError,
      retry: () => void providerList.refetch(),
    },
    person: {
      options: filterByQuery(personRows, personQuery),
      labelOf: (id) => personRows.find((row) => row.id === id)?.label,
      query: personQuery,
      setQuery: setPersonQuery,
      isLoading: canReadParties ? partiesQuery.isPending : false,
      isError: canReadParties ? partiesQuery.isError : false,
      retry: () => void partiesQuery.refetch(),
    },
  };
}
