import { normalizeSearchText } from "../../../lib/search-text";

/** Providers per page in the transactions provider filter. */
export const PROVIDER_FILTER_PAGE_SIZE = 20;

/** The provider fields the filter reads. */
export type ProviderFilterRow = {
  id: string;
  name: string;
  isActive: boolean;
};

export type ProviderFilterInput = {
  rows: readonly ProviderFilterRow[];
  /** The provider the list is filtered by; it stays listed even when inactive. */
  selectedId: string | undefined;
  search: string;
  page: number;
  pageSize?: number;
};

export type ProviderFilterPage = {
  items: ProviderFilterRow[];
  /** Matching providers across all pages. */
  total: number;
  /** The page shown, clamped to the last page of the matches. */
  page: number;
  pageCount: number;
};

/**
 * One page of the provider filter: the active providers plus the selected one,
 * narrowed by the normalized search. The rows come from the list the page
 * already holds, so search and paging never wait on the network.
 */
export function providerFilterPage({
  rows,
  selectedId,
  search,
  page,
  pageSize = PROVIDER_FILTER_PAGE_SIZE,
}: ProviderFilterInput): ProviderFilterPage {
  const needle = normalizeSearchText(search);
  const matches = rows.filter(
    (row) =>
      (row.isActive || row.id === selectedId) &&
      (needle === "" || normalizeSearchText(row.name).includes(needle)),
  );
  const total = matches.length;
  const pageCount = Math.max(1, Math.ceil(total / pageSize));
  const current = Math.min(Math.max(1, page), pageCount);
  const start = (current - 1) * pageSize;
  return {
    items: matches.slice(start, start + pageSize),
    total,
    page: current,
    pageCount,
  };
}
