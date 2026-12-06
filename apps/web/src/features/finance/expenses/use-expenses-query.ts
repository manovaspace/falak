"use client";

import { useSearchParams } from "next/navigation";
import { useCallback, useEffect, useState } from "react";
import { usePermissions } from "../../../lib/auth";
import { useExpenseCategories } from "../../../lib/data/expense-categories";
import {
  type EntryReceiptFilter,
  type EntryTypeFilter,
  EXPENSE_SEARCH_DEBOUNCE_MS,
  type ExpenseListQuery,
  type ExpenseSortKey,
  type ExpenseStatusFilter,
  entryHasReceiptOf,
  entryTypeOf,
  expenseAccountOf,
  expenseCategoryOf,
  expenseListQueryFromSearch,
  expenseListSearch,
  expenseProviderOf,
  expenseStatusOf,
  useExpensesInfiniteList,
} from "../../../lib/data/expenses";
import { useMoneyAccounts } from "../../../lib/data/money-accounts";
import { useProviders } from "../../../lib/data/providers";
import { canReadEntries } from "../../../lib/entry-rules";
import { replaceListSearch } from "../../../lib/list";

/**
 * URL-backed list state for the expenses directory: search, filters and sort
 * live in the query string, and every change replaces it. Rows load page by
 * page on scroll, so there is no page or size state.
 */
export function useExpensesQuery() {
  const permissions = usePermissions();
  const searchParams = useSearchParams();
  const [query, setQuery] = useState<ExpenseListQuery>(() =>
    expenseListQueryFromSearch(searchParams.toString()),
  );
  const [searchInput, setSearchInput] = useState(query.q);

  // Wait for a pause in typing, then ask the server once for the new search.
  useEffect(() => {
    const next = searchInput.trim();
    const timer = setTimeout(() => {
      setQuery((current) =>
        current.q === next ? current : { ...current, q: next },
      );
    }, EXPENSE_SEARCH_DEBOUNCE_MS);
    return () => clearTimeout(timer);
  }, [searchInput]);

  // Search, filter and sort changes land in the URL with replace, never push,
  // so browser back does not replay every keystroke.
  useEffect(() => {
    replaceListSearch(expenseListSearch(query));
  }, [query]);

  const list = useExpensesInfiniteList(query, canReadEntries(permissions));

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

  const setSort = useCallback((sort: ExpenseSortKey) => {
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
    (next: ExpenseStatusFilter) => {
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
  // and the chip never keep a filter the list cannot apply.
  const { data: categories } = useExpenseCategories();
  useEffect(() => {
    const slug = expenseCategoryOf(query);
    if (!slug || !categories) return;
    if (categories.some((cat) => cat.slug === slug)) return;
    setCategory("all");
  }, [query, categories, setCategory]);

  // Account and provider ids are checked against the lists with inactive rows,
  // so a filter on a deactivated party still resolves and is kept.
  const { data: accounts } = useMoneyAccounts({ includeInactive: true });
  useEffect(() => {
    const id = expenseAccountOf(query);
    if (!id || !accounts) return;
    if (accounts.some((row) => row.id === id)) return;
    setAccount("all");
  }, [query, accounts, setAccount]);

  const { data: providers } = useProviders({ includeInactive: true });
  useEffect(() => {
    const id = expenseProviderOf(query);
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
    statusFilter: expenseStatusOf(query),
    categoryFilter: expenseCategoryOf(query),
    accountFilter: expenseAccountOf(query),
    providerFilter: expenseProviderOf(query),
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
