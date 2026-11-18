"use client";

import { useSearchParams } from "next/navigation";
import { useCallback, useEffect, useState } from "react";
import { usePermissions } from "../../lib/auth";
import {
  EXPENSE_SEARCH_DEBOUNCE_MS,
  type ExpenseListQuery,
  type ExpenseSortKey,
  type ExpenseStatusFilter,
  expenseCategoryOf,
  expenseListQueryFromSearch,
  expenseListSearch,
  expenseStatusOf,
  useExpensesList,
} from "../../lib/data/expenses";
import {
  type PageSize,
  pageForSizeChange,
  replaceListSearch,
} from "../../lib/list";

/**
 * URL-backed list state for the expenses directory: search, filters, sort and
 * paging all live in the query string, and every change replaces it.
 */
export function useExpensesQuery() {
  const permissions = usePermissions();
  const searchParams = useSearchParams();
  // The URL owns page, size, search, filter and sort state. Reading it once is
  // enough: every change writes back through replaceListSearch below.
  const [query, setQuery] = useState<ExpenseListQuery>(() =>
    expenseListQueryFromSearch(searchParams.toString()),
  );
  const [searchInput, setSearchInput] = useState(query.q);

  // Wait for a pause in typing, then reset the page and ask the server once.
  useEffect(() => {
    const next = searchInput.trim();
    const timer = setTimeout(() => {
      setQuery((current) =>
        current.q === next ? current : { ...current, page: 1, q: next },
      );
    }, EXPENSE_SEARCH_DEBOUNCE_MS);
    return () => clearTimeout(timer);
  }, [searchInput]);

  // Filters, sort and page changes all land in the URL with replace, never
  // push, so browser back does not replay every keystroke or page.
  useEffect(() => {
    replaceListSearch(expenseListSearch(query));
  }, [query]);

  const list = useExpensesList(query, permissions.has("expenses.read"));

  const patchFilters = useCallback(
    (next: Record<string, string | undefined>) => {
      setQuery((current) => {
        const filters = { ...current.filters };
        for (const [key, value] of Object.entries(next)) {
          if (value) filters[key] = value;
          else delete filters[key];
        }
        return { ...current, page: 1, filters };
      });
    },
    [],
  );

  const changePage = useCallback((page: number) => {
    setQuery((current) => ({ ...current, page }));
  }, []);

  const changeSize = useCallback((size: PageSize) => {
    setQuery((current) => ({
      ...current,
      size,
      page: pageForSizeChange(current.page, current.size, size),
    }));
  }, []);

  const setSort = useCallback((sort: ExpenseSortKey) => {
    setQuery((current) => ({ ...current, page: 1, sort }));
  }, []);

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

  const clearFilters = useCallback(() => {
    setSearchInput("");
    setQuery((current) => ({ ...current, page: 1, q: "", filters: {} }));
  }, []);

  return {
    query,
    searchInput,
    setSearchInput,
    list,
    statusFilter: expenseStatusOf(query),
    categoryFilter: expenseCategoryOf(query),
    changePage,
    changeSize,
    setSort,
    setStatus,
    setCategory,
    clearFilters,
  };
}
