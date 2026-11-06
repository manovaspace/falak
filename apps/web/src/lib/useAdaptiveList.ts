import { useCallback, useMemo, useState } from "react";

export interface UseAdaptiveListOptions<T> {
  filter: (item: T, query: string) => boolean;
  chunkSize?: number;
  pageSize?: number;
  initialQuery?: string;
}

export interface UseAdaptiveListResult<T> {
  query: string;
  setQuery: (q: string) => void;
  clearQuery: () => void;
  visibleItems: T[];
  hasMore: boolean;
  loadMore: () => void;
  remainingCount: number;
  page: number;
  totalPages: number;
  setPage: (page: number) => void;
  paginatedItems: T[];
  totalCount: number;
  totalMatching: number;
}

export function calculateAdaptiveList<T>(
  items: T[],
  options: UseAdaptiveListOptions<T>,
  state: { query: string; chunkMultiplier: number; page: number },
): Omit<
  UseAdaptiveListResult<T>,
  "setQuery" | "clearQuery" | "loadMore" | "setPage"
> {
  const { filter, chunkSize = 12, pageSize = 15 } = options;
  const { query, chunkMultiplier, page } = state;

  const totalCount = items.length;

  const trimmed = query.trim();
  const filteredItems = trimmed
    ? items.filter((item) => filter(item, trimmed))
    : items;

  const totalMatching = filteredItems.length;

  // Progressive chunking
  const maxVisibleCount = chunkMultiplier * chunkSize;
  const visibleItems = filteredItems.slice(0, maxVisibleCount);
  const hasMore = visibleItems.length < totalMatching;
  const remainingCount = Math.max(0, totalMatching - visibleItems.length);

  // Discrete pagination
  const totalPages = Math.max(1, Math.ceil(totalMatching / pageSize));
  const safePage = Math.min(Math.max(1, page), totalPages);
  const start = (safePage - 1) * pageSize;
  const paginatedItems = filteredItems.slice(start, start + pageSize);

  return {
    query,
    visibleItems,
    hasMore,
    remainingCount,
    page: safePage,
    totalPages,
    paginatedItems,
    totalCount,
    totalMatching,
  };
}

export function useAdaptiveList<T>(
  items: T[],
  options: UseAdaptiveListOptions<T>,
): UseAdaptiveListResult<T> {
  const { filter, chunkSize = 12, pageSize = 15 } = options;
  const [query, setQueryState] = useState(options.initialQuery || "");
  const [chunkMultiplier, setChunkMultiplier] = useState(1);
  const [page, setPageState] = useState(1);

  const calculated = useMemo(
    () =>
      calculateAdaptiveList(
        items,
        { filter, chunkSize, pageSize },
        {
          query,
          chunkMultiplier,
          page,
        },
      ),
    [items, filter, chunkSize, pageSize, query, chunkMultiplier, page],
  );

  const setQuery = useCallback((newQuery: string) => {
    setQueryState(newQuery);
    setChunkMultiplier(1);
    setPageState(1);
  }, []);

  const clearQuery = useCallback(() => {
    setQueryState("");
    setChunkMultiplier(1);
    setPageState(1);
  }, []);

  const loadMore = useCallback(() => {
    setChunkMultiplier((prev) => prev + 1);
  }, []);

  const setPage = useCallback(
    (newPage: number) => {
      setPageState(Math.min(Math.max(1, newPage), calculated.totalPages));
    },
    [calculated.totalPages],
  );

  return {
    ...calculated,
    setQuery,
    clearQuery,
    loadMore,
    setPage,
  };
}
