"use client";

import { useMemo, useState } from "react";
import {
  type BankAccount,
  useBankAccounts,
} from "../../lib/data/bank-accounts";
import { useReceiptCategories } from "../../lib/data/receipt-categories";
import { type Receiver, useReceivers } from "../../lib/data/receivers";
import { useI18n } from "../../lib/i18n";
import type { Receipt } from "../../lib/store";
import { useDebouncedValue } from "../../lib/use-debounced-value";
import type { EntityPickerOption } from "../wizards/EntityPickerPage";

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
};

export type ReceiptEditOptions = {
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
 * receipt's current one; payers and receivers are the active ones, and the
 * current one is added when it is no longer active. A typed search asks the
 * server for matching rows only, like the upload wizard does.
 */
export function useReceiptEditOptions(receipt: Receipt): ReceiptEditOptions {
  const { locale } = useI18n();
  const categories = useReceiptCategories();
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
      .filter((cat) => cat.is_active || cat.id === receipt.categoryId)
      .map((cat) => ({
        id: cat.id,
        label: locale === "fa" ? cat.name_fa : cat.name_en,
        description: locale === "fa" ? cat.name_en : cat.name_fa,
        icon: "receipt",
      }));
    if (!rows.some((row) => row.id === receipt.categoryId)) {
      const currentName =
        locale === "fa" ? receipt.categoryNameFA : receipt.categoryNameEN;
      if (currentName) {
        rows.unshift({
          id: receipt.categoryId,
          label: currentName,
          icon: "receipt",
        });
      }
    }
    return rows;
  }, [categories.data, locale, receipt]);

  const payerRows = useMemo<EntityPickerOption[]>(() => {
    const rows = (payerAll.data ?? []).map(payerOption);
    if (
      receipt.payerAccountId &&
      receipt.payerAccountName &&
      !rows.some((row) => row.id === receipt.payerAccountId)
    ) {
      rows.unshift({
        id: receipt.payerAccountId,
        label: receipt.payerAccountName,
        icon: "user",
      });
    }
    return rows;
  }, [payerAll.data, receipt]);

  const receiverRows = useMemo<EntityPickerOption[]>(() => {
    const rows = (receiverAll.data ?? []).map(receiverOption);
    if (
      receipt.receiverId &&
      receipt.receiverName &&
      !rows.some((row) => row.id === receipt.receiverId)
    ) {
      rows.unshift({
        id: receipt.receiverId,
        label: receipt.receiverName,
        icon: "users",
      });
    }
    return rows;
  }, [receiverAll.data, receipt]);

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
    },
    payer: {
      options: payerSearch ? payerSearchRows : payerRows,
      labelOf: (id) => payerRows.find((row) => row.id === id)?.label,
      query: payerQuery,
      setQuery: setPayerQuery,
      isLoading: payerList.isPending,
      isError: payerList.isError,
    },
    receiver: {
      options: receiverSearch ? receiverSearchRows : receiverRows,
      labelOf: (id) => receiverRows.find((row) => row.id === id)?.label,
      query: receiverQuery,
      setQuery: setReceiverQuery,
      isLoading: receiverList.isPending,
      isError: receiverList.isError,
    },
  };
}
