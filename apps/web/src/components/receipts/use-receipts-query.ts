"use client";

import { useSearchParams } from "next/navigation";
import { useCallback, useEffect, useState } from "react";
import { usePermissions } from "../../lib/auth";
import {
  RECEIPT_SEARCH_DEBOUNCE_MS,
  type ReceiptListQuery,
  type ReceiptSortKey,
  type ReceiptStatusFilter,
  receiptCategoryOf,
  receiptListQueryFromSearch,
  receiptListSearch,
  receiptStatusOf,
  useReceiptsInfiniteList,
} from "../../lib/data/receipts";
import { replaceListSearch } from "../../lib/list";

/**
 * URL-backed list state for the receipts directory: search, filters and sort
 * live in the query string, and every change replaces it. Rows load page by
 * page on scroll, so there is no page or size state.
 */
export function useReceiptsQuery() {
  const permissions = usePermissions();
  const searchParams = useSearchParams();
  const [query, setQuery] = useState<ReceiptListQuery>(() =>
    receiptListQueryFromSearch(searchParams.toString()),
  );
  const [searchInput, setSearchInput] = useState(query.q);

  // Wait for a pause in typing, then ask the server once for the new search.
  useEffect(() => {
    const next = searchInput.trim();
    const timer = setTimeout(() => {
      setQuery((current) =>
        current.q === next ? current : { ...current, q: next },
      );
    }, RECEIPT_SEARCH_DEBOUNCE_MS);
    return () => clearTimeout(timer);
  }, [searchInput]);

  // Search, filter and sort changes land in the URL with replace, never push,
  // so browser back does not replay every keystroke.
  useEffect(() => {
    replaceListSearch(receiptListSearch(query));
  }, [query]);

  const list = useReceiptsInfiniteList(query, permissions.has("receipts.read"));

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

  const setSort = useCallback((sort: ReceiptSortKey) => {
    setQuery((current) => ({ ...current, sort }));
  }, []);

  const setStatus = useCallback(
    (next: ReceiptStatusFilter) => {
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
    setQuery((current) => ({ ...current, q: "", filters: {} }));
  }, []);

  return {
    query,
    searchInput,
    setSearchInput,
    list,
    statusFilter: receiptStatusOf(query),
    categoryFilter: receiptCategoryOf(query),
    setSort,
    setStatus,
    setCategory,
    clearFilters,
  };
}
