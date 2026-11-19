"use client";

import { useMemo, useState } from "react";
import {
  type BankAccount,
  useBankAccounts,
} from "../../lib/data/bank-accounts";
import { useExpenseCategories } from "../../lib/data/expense-categories";
import { type Receiver, useReceivers } from "../../lib/data/receivers";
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
  payer: EditPickerState;
  receiver: EditPickerState;
};

function payerOption(account: BankAccount): EntityPickerOption {
  return {
    id: account.id,
    label: account.holderName,
    description: account.bankName,
    icon: "user",
  };
}

function receiverOption(receiver: Receiver): EntityPickerOption {
  return { id: receiver.id, label: receiver.name, icon: "users" };
}

/**
 * Picker options for the edit form. Categories are the active ones plus the
 * expense's current one; payers and receivers are the active ones, and the
 * current one is added when it is no longer active. A typed search asks the
 * server for matching rows only, like the upload wizard does.
 */
export function useExpenseEditOptions(expense: Expense): ExpenseEditOptions {
  const { locale } = useI18n();
  const categories = useExpenseCategories();
  const payerAll = useBankAccounts("");
  const receiverAll = useReceivers("");

  const [categoryQuery, setCategoryQuery] = useState("");
  const [payerQuery, setPayerQuery] = useState("");
  const [receiverQuery, setReceiverQuery] = useState("");
  const payerSearch = useDebouncedValue(
    payerQuery,
    PICKER_SEARCH_DELAY_MS,
  ).trim();
  const receiverSearch = useDebouncedValue(
    receiverQuery,
    PICKER_SEARCH_DELAY_MS,
  ).trim();
  const payerSearched = useBankAccounts(payerSearch, payerSearch !== "");
  const receiverSearched = useReceivers(receiverSearch, receiverSearch !== "");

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

  const payerRows = useMemo<EntityPickerOption[]>(() => {
    const rows = (payerAll.data ?? []).map(payerOption);
    if (
      expense.payerAccountId &&
      expense.payerAccountName &&
      !rows.some((row) => row.id === expense.payerAccountId)
    ) {
      rows.unshift({
        id: expense.payerAccountId,
        label: expense.payerAccountName,
        icon: "user",
      });
    }
    return rows;
  }, [payerAll.data, expense]);

  const receiverRows = useMemo<EntityPickerOption[]>(() => {
    const rows = (receiverAll.data ?? []).map(receiverOption);
    if (
      expense.receiverId &&
      expense.receiverName &&
      !rows.some((row) => row.id === expense.receiverId)
    ) {
      rows.unshift({
        id: expense.receiverId,
        label: expense.receiverName,
        icon: "users",
      });
    }
    return rows;
  }, [receiverAll.data, expense]);

  const payerList = payerSearch ? payerSearched : payerAll;
  const receiverList = receiverSearch ? receiverSearched : receiverAll;
  const payerSearchRows = useMemo(
    () => (payerSearched.data ?? []).map(payerOption),
    [payerSearched.data],
  );
  const receiverSearchRows = useMemo(
    () => (receiverSearched.data ?? []).map(receiverOption),
    [receiverSearched.data],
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
    payer: {
      options: payerSearch ? payerSearchRows : payerRows,
      labelOf: (id) => payerRows.find((row) => row.id === id)?.label,
      query: payerQuery,
      setQuery: setPayerQuery,
      isLoading: payerList.isPending,
      isError: payerList.isError,
      retry: () => void payerList.refetch(),
    },
    receiver: {
      options: receiverSearch ? receiverSearchRows : receiverRows,
      labelOf: (id) => receiverRows.find((row) => row.id === id)?.label,
      query: receiverQuery,
      setQuery: setReceiverQuery,
      isLoading: receiverList.isPending,
      isError: receiverList.isError,
      retry: () => void receiverList.refetch(),
    },
  };
}
