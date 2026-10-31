import {
  DEFAULT_PAGE_SIZE,
  type ListFilters,
  type ListFilterValue,
  type PageSize,
  toPageSize,
} from "./types";

const PAGE_SIZE_SUFFIX = ":page-size";

/** Parse a URL/storage page number. Invalid and legacy values start at 1. */
export function parsePage(value: string | null): number {
  if (value === null) return 1;
  const trimmed = value.trim();
  if (!/^\d+$/.test(trimmed)) return 1;
  const page = Number(trimmed);
  return Number.isSafeInteger(page) && page >= 1 ? page : 1;
}

function lastPageFor(total: number, size: PageSize): number {
  const safeTotal = Number.isFinite(total) ? Math.max(0, Math.floor(total)) : 0;
  return Math.max(1, Math.ceil(safeTotal / size));
}

/** Keep a page inside `1..lastPage`. Empty datasets still have page 1. */
export function clampPage(page: number, total: number, size: PageSize): number {
  const lastPage = lastPageFor(total, size);
  if (Number.isNaN(page)) return 1;
  if (page === Number.POSITIVE_INFINITY) return lastPage;
  return Math.min(Math.max(1, Math.floor(page)), lastPage);
}

/**
 * Keep the first visible item visible when the page size changes:
 * page 3 at size 10 (first item 21) becomes page 2 at size 20.
 */
export function pageForSizeChange(
  currentPage: number,
  currentSize: PageSize,
  nextSize: PageSize,
): number {
  if (!Number.isFinite(currentPage)) return 1;
  const safePage = Math.max(1, Math.floor(currentPage));
  const firstItemIndex = (safePage - 1) * currentSize;
  return Math.floor(firstItemIndex / nextSize) + 1;
}

/**
 * Inclusive 1-based window for the count line. `from`/`to` are 0 when the
 * dataset is empty, and a page beyond the last one is clamped so the caller
 * never shows an impossible range.
 */
export function pageSlice(
  page: number,
  size: PageSize,
  total: number,
): { from: number; to: number; lastPage: number } {
  const safeTotal = Number.isFinite(total) ? Math.max(0, Math.floor(total)) : 0;
  const lastPage = lastPageFor(safeTotal, size);
  const safePage = clampPage(page, safeTotal, size);
  if (safeTotal === 0) return { from: 0, to: 0, lastPage };
  const from = (safePage - 1) * size + 1;
  return { from, to: Math.min(from + size - 1, safeTotal), lastPage };
}

export function pageSizeStorageKey(storageKey: string): string {
  return `${storageKey}${PAGE_SIZE_SUFFIX}`;
}

function getLocalStorage(): Storage | null {
  try {
    if (typeof globalThis.localStorage === "undefined") return null;
    return globalThis.localStorage;
  } catch {
    return null;
  }
}

/** Stored preference, or `null` when absent/unreadable. */
export function readStoredPageSize(storageKey: string): PageSize | null {
  try {
    const storage = getLocalStorage();
    if (!storage) return null;
    const raw = storage.getItem(pageSizeStorageKey(storageKey));
    if (raw === null) return null;
    return toPageSize(raw);
  } catch {
    return null;
  }
}

/** Stored preference clamped to an allowed size; defaults to 20. */
export function readPageSize(storageKey: string): PageSize {
  return readStoredPageSize(storageKey) ?? DEFAULT_PAGE_SIZE;
}

/** Persist a size preference. Storage failures never break the list. */
export function writePageSize(storageKey: string, size: PageSize): void {
  try {
    getLocalStorage()?.setItem(pageSizeStorageKey(storageKey), String(size));
  } catch {
    // Private mode, quota, or a blocked storage API: keep the in-memory choice.
  }
}

export interface ListSearchInput {
  page: number;
  size: PageSize;
}

/**
 * Canonical list query string. Page 1 and the default size are implied, so a
 * fresh list has no noisy `page=1&size=20`.
 */
export function listSearchParams({
  page,
  size,
}: ListSearchInput): URLSearchParams {
  const params = new URLSearchParams();
  const safePage = Number.isFinite(page) ? Math.max(1, Math.floor(page)) : 1;
  if (safePage > 1) params.set("page", String(safePage));
  if (size !== DEFAULT_PAGE_SIZE) params.set("size", String(size));
  return params;
}

export function pageFromSearch(search: string): number {
  return parsePage(new URLSearchParams(search).get("page"));
}

export function pageSizeFromSearch(search: string): PageSize {
  return toPageSize(new URLSearchParams(search).get("size"));
}

/**
 * Rule for filter, search and sort changes: they restart the list at page 1
 * and remove the page parameter. Size stays because it is a display preference.
 */
export function resetListPage(params: URLSearchParams): URLSearchParams {
  const next = new URLSearchParams(params);
  next.delete("page");
  return next;
}

/**
 * Write list state with `history.replaceState` (never push) so back/forward
 * navigation does not replay every page. No-op during SSR or when blocked.
 */
export function replaceListSearch(params: URLSearchParams): void {
  if (typeof window === "undefined") return;
  try {
    const url = new URL(window.location.href);
    url.search = params.toString();
    window.history.replaceState(window.history.state, "", url);
  } catch {
    // Sandboxed iframes and locked-down browsers can reject history writes.
  }
}

function hasActiveFilterValue(value: ListFilterValue): boolean {
  if (value === null || value === undefined) return false;
  if (typeof value === "string") return value.trim().length > 0;
  return value.length > 0;
}

export function hasActiveFilters(filters: ListFilters): boolean {
  return Object.values(filters).some(hasActiveFilterValue);
}

export function hasActiveListQuery(query: {
  readonly q: string;
  readonly filters: ListFilters;
}): boolean {
  return query.q.trim().length > 0 || hasActiveFilters(query.filters);
}

export type ListEmptyVariant = "none" | "noMatch" | "pageEmpty";

/**
 * Three distinct empty states:
 * - `none`: the list has never had rows;
 * - `noMatch`: a search/filter returned nothing;
 * - `pageEmpty`: rows exist in total but this page has none (deleted rows or a
 *   stale page param).
 */
export function listEmptyVariant(input: {
  total: number;
  itemCount: number;
  hasQuery: boolean;
}): ListEmptyVariant | null {
  const total = Number.isFinite(input.total)
    ? Math.max(0, Math.floor(input.total))
    : 0;
  const itemCount = Number.isFinite(input.itemCount)
    ? Math.max(0, Math.floor(input.itemCount))
    : 0;

  if (total === 0) return input.hasQuery ? "noMatch" : "none";
  if (itemCount === 0) return "pageEmpty";
  return null;
}
