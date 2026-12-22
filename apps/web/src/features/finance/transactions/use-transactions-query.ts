"use client";

import { useSearchParams } from "next/navigation";
import { useCallback, useEffect, useState } from "react";
import { canReadEntries } from "../../../lib/entry-rules";
import { replaceListSearch } from "../../../lib/list";
import { useCan } from "../../../shared/capabilities";
import { useTransactionCategoriesAdmin } from "../api/categories";
import { useMoneyAccounts } from "../api/money-accounts";
import { useProviders } from "../api/providers";
import { useTransactionsInfiniteList } from "../api/transactions";
import {
  type EntryReceiptFilter,
  type EntryTypeFilter,
  entryHasReceiptOf,
  entryTypeOf,
  TRANSACTION_SEARCH_DEBOUNCE_MS,
  type TransactionListQuery,
  type TransactionSortKey,
  type TransactionStatusFilter,
  transactionAccountOf,
  transactionCategoryOf,
  transactionListQueryFromSearch,
  transactionListSearch,
  transactionProviderOf,
  transactionStatusOf,
} from "../model/transaction-list";

/**
 * URL-backed list state for the transactions directory: search, filters and sort
 * live in the query string, and every change replaces it. Rows load page by
 * page on scroll, so there is no page or size state.
 */
export function useTransactionsQuery() {
  const can = useCan();
  const searchParams = useSearchParams();
  const [query, setQuery] = useState<TransactionListQuery>(() =>
    transactionListQueryFromSearch(searchParams.toString()),
  );
  const [searchInput, setSearchInput] = useState(query.q);

  // Wait for a pause in typing, then ask the server once for the new search.
  useEffect(() => {
    const next = searchInput.trim();
    const timer = setTimeout(() => {
      setQuery((current) =>
        current.q === next ? current : { ...current, q: next },
      );
    }, TRANSACTION_SEARCH_DEBOUNCE_MS);
    return () => clearTimeout(timer);
  }, [searchInput]);

  // Search, filter and sort changes land in the URL with replace, never push,
  // so browser back does not replay every keystroke. Preserve an open
  // `?transaction=<id>` sheet parameter so filter updates do not drop it.
  useEffect(() => {
    const next = transactionListSearch(query);
    if (typeof window !== "undefined") {
      const openTransaction = new URLSearchParams(window.location.search).get(
        "transaction",
      );
      if (openTransaction) next.set("transaction", openTransaction);
    }
    replaceListSearch(next);
  }, [query]);

  const list = useTransactionsInfiniteList(query, canReadEntries(can));

  const patchFilters = useCallback(
    (next: Record<string, string | undefined>) => {
      setQuery((current) => {
        const filters = { ...current.filters };
        for (const [key, value] of Object.entries(next)) {
          if (value) filters[key] = value;
          else delete filters[key];
        }
        return { ...current, filters };
      });
    },
    [],
  );

  const setSort = useCallback((sort: TransactionSortKey) => {
    setQuery((current) => ({ ...current, sort }));
  }, []);

  const setType = useCallback(
    (next: EntryTypeFilter) => {
      patchFilters({ type: next === "all" ? undefined : next });
    },
    [patchFilters],
  );

  const setHasReceipt = useCallback(
    (next: EntryReceiptFilter) => {
      patchFilters({ has_receipt: next === "all" ? undefined : next });
    },
    [patchFilters],
  );

  const setStatus = useCallback(
    (next: TransactionStatusFilter) => {
      patchFilters({ status: next === "all" ? undefined : next });
    },
    [patchFilters],
  );

  const setCategory = useCallback(
    (next: string) => {
      patchFilters({ category: next === "all" ? undefined : next });
    },
    [patchFilters],
  );

  const setAccount = useCallback(
    (next: string) => {
      patchFilters({ account: next === "all" ? undefined : next });
    },
    [patchFilters],
  );

  const setProvider = useCallback(
    (next: string) => {
      patchFilters({ provider: next === "all" ? undefined : next });
    },
    [patchFilters],
  );

  const clearFilters = useCallback(() => {
    setSearchInput("");
    setQuery((current) => ({ ...current, q: "", filters: {} }));
  }, []);

  // A category slug that matches no loaded category is dropped, so the URL
  // and the chip never keep a filter the list cannot apply. Include inactive
  // categories so a URL targeting a deactivated category still resolves.
  const { data: categories } = useTransactionCategoriesAdmin();
  useEffect(() => {
    const slug = transactionCategoryOf(query);
    if (!slug || !categories) return;
    if (categories.some((cat) => cat.slug === slug)) return;
    setCategory("all");
  }, [query, categories, setCategory]);

  // Account and provider ids are checked against the lists with inactive rows,
  // so a filter on a deactivated party still resolves and is kept.
  const { data: accounts } = useMoneyAccounts({ includeInactive: true });
  useEffect(() => {
    const id = transactionAccountOf(query);
    if (!id || !accounts) return;
    if (accounts.some((row) => row.id === id)) return;
    setAccount("all");
  }, [query, accounts, setAccount]);

  const { data: providers } = useProviders({ includeInactive: true });
  useEffect(() => {
    const id = transactionProviderOf(query);
    if (!id || !providers) return;
    if (providers.some((row) => row.id === id)) return;
    setProvider("all");
  }, [query, providers, setProvider]);

  return {
    query,
    searchInput,
    setSearchInput,
    list,
    typeFilter: entryTypeOf(query),
    hasReceiptFilter: entryHasReceiptOf(query),
    statusFilter: transactionStatusOf(query),
    categoryFilter: transactionCategoryOf(query),
    accountFilter: transactionAccountOf(query),
    providerFilter: transactionProviderOf(query),
    setSort,
    setType,
    setHasReceipt,
    setStatus,
    setCategory,
    setAccount,
    setProvider,
    clearFilters,
  };
}
