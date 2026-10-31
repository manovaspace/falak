import type { PageSize } from "./list";
import { listSearchParams, pageFromSearch, pageSizeFromSearch } from "./list";
import type { InventoryFilter } from "./store";

/**
 * Inventory list state lives in the URL so a reload, a shared link and the
 * alerts sheet all land on the same query. Page and size come from the shared
 * list contract; q, sort and the stock filter are inventory-specific.
 */
export type InventorySort = "nameAsc" | "nameDesc" | "stockLow" | "stockHigh";

/** Runtime mirror of `InventorySort` for URL validation. */
export const INVENTORY_SORTS: readonly InventorySort[] = Object.freeze([
  "nameAsc",
  "nameDesc",
  "stockLow",
  "stockHigh",
]);

/** Runtime mirror of the stock filter for URL validation. */
export const INVENTORY_FILTERS: readonly InventoryFilter[] = Object.freeze([
  "all",
  "low",
  "out",
]);

export interface InventoryListState {
  q: string;
  page: number;
  size: PageSize;
  sort: InventorySort;
  filter: InventoryFilter;
}

export const DEFAULT_INVENTORY_SORT: InventorySort = "nameAsc";
export const DEFAULT_INVENTORY_FILTER: InventoryFilter = "all";

export const defaultInventoryListState: InventoryListState = Object.freeze({
  q: "",
  page: 1,
  size: 20,
  sort: DEFAULT_INVENTORY_SORT,
  filter: DEFAULT_INVENTORY_FILTER,
});

export function isInventorySort(value: unknown): value is InventorySort {
  return INVENTORY_SORTS.some((sort) => sort === value);
}

export function isInventoryFilter(value: unknown): value is InventoryFilter {
  return INVENTORY_FILTERS.some((filter) => filter === value);
}

/** Read the list state from a search string or parsed params; bad values default. */
export function parseInventoryListState(
  search: string | URLSearchParams,
): InventoryListState {
  const params =
    typeof search === "string" ? new URLSearchParams(search) : search;
  const rawSort = params.get("sort");
  const rawFilter = params.get("filter");

  return {
    q: (params.get("q") ?? "").trim(),
    page: pageFromSearch(params.toString()),
    size: pageSizeFromSearch(params.toString()),
    sort: isInventorySort(rawSort) ? rawSort : DEFAULT_INVENTORY_SORT,
    filter: isInventoryFilter(rawFilter) ? rawFilter : DEFAULT_INVENTORY_FILTER,
  };
}

/**
 * Canonical query string. Page 1, the default size, the default sort and the
 * "all" filter are implied, so a fresh list has no noisy defaults.
 */
export function serializeInventoryListState(state: InventoryListState): string {
  const params = listSearchParams({ page: state.page, size: state.size });
  const q = state.q.trim();
  if (q) params.set("q", q);
  if (state.sort !== DEFAULT_INVENTORY_SORT) params.set("sort", state.sort);
  if (state.filter !== DEFAULT_INVENTORY_FILTER) {
    params.set("filter", state.filter);
  }
  return params.toString();
}

/**
 * Server params for `/items`. Sorting and the stock filter are not accepted by
 * that endpoint yet, so they stay display-side instead of being sent as
 * ignored (and misleading) query parameters.
 */
export function inventoryItemsQuery(state: InventoryListState): {
  page: number;
  page_size: PageSize;
  q?: string;
} {
  const q = state.q.trim();
  return {
    page: state.page,
    page_size: state.size,
    ...(q ? { q } : {}),
  };
}

/**
 * Server params for `/locations`. The endpoint has no `q` and no sort
 * parameter, so paging is the only thing the client can ask for.
 */
export function inventoryLocationsQuery(state: InventoryListState): {
  page: number;
  page_size: PageSize;
} {
  return { page: state.page, page_size: state.size };
}
