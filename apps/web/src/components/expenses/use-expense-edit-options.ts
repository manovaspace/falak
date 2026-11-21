"use client";

import { useMemo, useState } from "react";
import { useExpenseCategories } from "../../lib/data/expense-categories";
import {
  type FinanceAccount,
  useFinanceAccounts,
} from "../../lib/data/finance-accounts";
import { type Provider, useProviders } from "../../lib/data/providers";
import { useI18n } from "../../lib/i18n";
import type { Expense } from "../../lib/store";
import { useDebouncedValue } from "../../lib/use-debounced-value";
import type { EntityPickerOption } from "../wizards/EntityPicker";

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

export type ExpenseEditOptions = {
  category: EditPickerState;
  account: EditPickerState;
  provider: EditPickerState;
};

function accountOption(account: FinanceAccount): EntityPickerOption {
  return {
    id: account.id,
    label: account.holderName,
    description: account.bankName,
    icon: "user",
  };
}

function providerOption(provider: Provider): EntityPickerOption {
  return { id: provider.id, label: provider.name, icon: "users" };
}

/**
 * Picker options for the edit form. Categories are the active ones plus the
 * expense's current one; accounts and providers are the active ones, and the
 * current one is added when it is no longer active. A typed search asks the
 * server for matching rows only, like the upload wizard does.
 */
export function useExpenseEditOptions(expense: Expense): ExpenseEditOptions {
  const { locale } = useI18n();
  const categories = useExpenseCategories();
  const accountAll = useFinanceAccounts();
  const providerAll = useProviders();

  const [categoryQuery, setCategoryQuery] = useState("");
  const [accountQuery, setAccountQuery] = useState("");
  const [providerQuery, setProviderQuery] = useState("");
  const accountSearch = useDebouncedValue(
    accountQuery,
    PICKER_SEARCH_DELAY_MS,
  ).trim();
  const providerSearch = useDebouncedValue(
    providerQuery,
    PICKER_SEARCH_DELAY_MS,
  ).trim();
  const accountSearched = useFinanceAccounts({
    q: accountSearch,
    enabled: accountSearch !== "",
  });
  const providerSearched = useProviders({
    q: providerSearch,
    enabled: providerSearch !== "",
  });

  const categoryRows = useMemo<EntityPickerOption[]>(() => {
    const rows: EntityPickerOption[] = (categories.data ?? [])
      .filter((cat) => cat.is_active || cat.id === expense.categoryId)
      .map((cat) => ({
        id: cat.id,
        label: locale === "fa" ? cat.name_fa : cat.name_en,
        description: locale === "fa" ? cat.name_en : cat.name_fa,
        icon: "receipt",
      }));
    if (!rows.some((row) => row.id === expense.categoryId)) {
      const currentName =
        locale === "fa" ? expense.categoryNameFA : expense.categoryNameEN;
      if (currentName) {
        rows.unshift({
          id: expense.categoryId,
          label: currentName,
          icon: "receipt",
        });
      }
    }
    return rows;
  }, [categories.data, locale, expense]);

  const accountRows = useMemo<EntityPickerOption[]>(() => {
    const rows = (accountAll.data ?? []).map(accountOption);
    if (
      expense.accountId &&
      expense.accountName &&
      !rows.some((row) => row.id === expense.accountId)
    ) {
      rows.unshift({
        id: expense.accountId,
        label: expense.accountName,
        icon: "user",
      });
    }
    return rows;
  }, [accountAll.data, expense]);

  const providerRows = useMemo<EntityPickerOption[]>(() => {
    const rows = (providerAll.data ?? []).map(providerOption);
    if (
      expense.providerId &&
      expense.providerName &&
      !rows.some((row) => row.id === expense.providerId)
    ) {
      rows.unshift({
        id: expense.providerId,
        label: expense.providerName,
        icon: "users",
      });
    }
    return rows;
  }, [providerAll.data, expense]);

  const accountList = accountSearch ? accountSearched : accountAll;
  const providerList = providerSearch ? providerSearched : providerAll;
  const accountSearchRows = useMemo(
    () => (accountSearched.data ?? []).map(accountOption),
    [accountSearched.data],
  );
  const providerSearchRows = useMemo(
    () => (providerSearched.data ?? []).map(providerOption),
    [providerSearched.data],
  );

  const normalizedCategory = categoryQuery.trim().toLowerCase();
  const categoryOptions = normalizedCategory
    ? categoryRows.filter((row) =>
        `${row.label} ${row.description ?? ""}`
          .toLowerCase()
          .includes(normalizedCategory),
      )
    : categoryRows;

  return {
    category: {
      options: categoryOptions,
      labelOf: (id) => categoryRows.find((row) => row.id === id)?.label,
      query: categoryQuery,
      setQuery: setCategoryQuery,
      isLoading: categories.isPending,
      isError: categories.isError,
      retry: () => void categories.refetch(),
    },
    account: {
      options: accountSearch ? accountSearchRows : accountRows,
      labelOf: (id) => accountRows.find((row) => row.id === id)?.label,
      query: accountQuery,
      setQuery: setAccountQuery,
      isLoading: accountList.isPending,
      isError: accountList.isError,
      retry: () => void accountList.refetch(),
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
  };
}
