import type {
  ItemPage,
  ItemSort,
  ItemStatus,
  ItemStatusCounts,
  ListItemsData,
  ListLocationsData,
  LocationSort,
} from "@falak/core/api/generated";
import type { PageSize } from "./list";
import { listSearchParams, pageFromSearch, pageSizeFromSearch } from "./list";

/**
 * Inventory list state lives in the URL so a reload, a shared link and the
 * alerts sheet all land on the same query. Page and size come from the shared
 * list contract; q, the per-tab sort keys and the item status are typed from
 * the generated API contract so the screen cannot send a value the server
 * rejects.
 */

/** Item sort values the generated `/items` contract accepts. */
export type InventoryItemSort = ItemSort;

/** Location sort values the generated `/locations` contract accepts. */
export type InventoryLocationSort = LocationSort;

/** Item-level stock filter the generated `/items` contract accepts. */
export type InventoryStatus = ItemStatus;

/** Runtime mirror of the item sort union for URL validation. */
export const INVENTORY_ITEM_SORTS = [
  "name_asc",
  "name_desc",
  "stock_asc",
  "stock_desc",
] as const satisfies readonly InventoryItemSort[];

/** Runtime mirror of the location sort union for URL validation. */
export const INVENTORY_LOCATION_SORTS = [
  "name_asc",
  "name_desc",
  "items_asc",
  "items_desc",
] as const satisfies readonly InventoryLocationSort[];

/** Runtime mirror of the status union for URL validation. */
export const INVENTORY_STATUSES = [
  "all",
  "low",
  "out",
] as const satisfies readonly InventoryStatus[];

/** The inventory screen's two directories. */
export type InventoryTab = "items" | "locations";

/** The list, or one row's full-page detail view. */
export type InventoryView =
  | { kind: "list" }
  | { kind: "item"; itemId: string }
  | { kind: "location"; locationId: string };

export interface InventoryListState {
  q: string;
  page: number;
  size: PageSize;
  itemSort: InventoryItemSort;
  locationSort: InventoryLocationSort;
  status: InventoryStatus;
  location?: string;
}

export const DEFAULT_INVENTORY_ITEM_SORT: InventoryItemSort = "name_asc";
export const DEFAULT_INVENTORY_LOCATION_SORT: InventoryLocationSort =
  "name_asc";
export const DEFAULT_INVENTORY_STATUS: InventoryStatus = "all";

export const defaultInventoryListState: InventoryListState = Object.freeze({
  q: "",
  page: 1,
  size: 20,
  itemSort: DEFAULT_INVENTORY_ITEM_SORT,
  locationSort: DEFAULT_INVENTORY_LOCATION_SORT,
  status: DEFAULT_INVENTORY_STATUS,
});

export function isInventoryItemSort(
  value: unknown,
): value is InventoryItemSort {
  return INVENTORY_ITEM_SORTS.some((sort) => sort === value);
}

export function isInventoryLocationSort(
  value: unknown,
): value is InventoryLocationSort {
  return INVENTORY_LOCATION_SORTS.some((sort) => sort === value);
}

export function isInventoryStatus(value: unknown): value is InventoryStatus {
  return INVENTORY_STATUSES.some((status) => status === value);
}

/**
 * Read the list state from a search string or parsed params; bad values
 * default. `filter` is the legacy deep-link key used by the alerts sheet, so
 * it is read as a `status` alias when `status` is absent or invalid.
 */
export function parseInventoryListState(
  search: string | URLSearchParams,
): InventoryListState {
  const params =
    typeof search === "string" ? new URLSearchParams(search) : search;
  const rawItemSort = params.get("sort");
  const rawLocationSort = params.get("location_sort");
  const rawStatus = params.get("status");
  const rawFilter = params.get("filter");
  const rawLocation = params.get("location");
  const trimmedLocation = rawLocation?.trim();

  return {
    q: (params.get("q") ?? "").trim(),
    page: pageFromSearch(params.toString()),
    size: pageSizeFromSearch(params.toString()),
    itemSort: isInventoryItemSort(rawItemSort)
      ? rawItemSort
      : DEFAULT_INVENTORY_ITEM_SORT,
    locationSort: isInventoryLocationSort(rawLocationSort)
      ? rawLocationSort
      : DEFAULT_INVENTORY_LOCATION_SORT,
    status: isInventoryStatus(rawStatus)
      ? rawStatus
      : isInventoryStatus(rawFilter)
        ? rawFilter
        : DEFAULT_INVENTORY_STATUS,
    ...(trimmedLocation ? { location: trimmedLocation } : {}),
  };
}

/**
 * Canonical query string. Page 1, the default size, the default sorts and the
 * "all" status are implied, so a fresh list has no noisy defaults.
 */
export function serializeInventoryListState(state: InventoryListState): string {
  const params = listSearchParams({ page: state.page, size: state.size });
  const q = state.q.trim();
  if (q) params.set("q", q);
  if (state.itemSort !== DEFAULT_INVENTORY_ITEM_SORT) {
    params.set("sort", state.itemSort);
  }
  if (state.locationSort !== DEFAULT_INVENTORY_LOCATION_SORT) {
    params.set("location_sort", state.locationSort);
  }
  if (state.status !== DEFAULT_INVENTORY_STATUS) {
    params.set("status", state.status);
  }
  if (state.location?.trim()) {
    params.set("location", state.location.trim());
  }
  return params.toString();
}

/** A new search always restarts at page 1. */
export function withInventorySearch(
  state: InventoryListState,
  q: string,
): InventoryListState {
  return { ...state, q: q.trim(), page: 1 };
}

/** A new status chip always restarts at page 1. */
export function withInventoryStatus(
  state: InventoryListState,
  status: InventoryStatus,
): InventoryListState {
  return { ...state, status, page: 1 };
}

/** A new item sort always restarts at page 1. */
export function withInventoryItemSort(
  state: InventoryListState,
  itemSort: InventoryItemSort,
): InventoryListState {
  return { ...state, itemSort, page: 1 };
}

/** A new location sort always restarts at page 1. */
export function withInventoryLocationSort(
  state: InventoryListState,
  locationSort: InventoryLocationSort,
): InventoryListState {
  return { ...state, locationSort, page: 1 };
}

/** A new location filter always restarts at page 1. */
export function withInventoryLocationFilter(
  state: InventoryListState,
  location?: string,
): InventoryListState {
  const trimmed = location?.trim();
  if (!trimmed) {
    const { location: _removed, ...rest } = state;
    return { ...rest, page: 1 };
  }
  return { ...state, location: trimmed, page: 1 };
}

/** Server parameters for `/items`, taken from the generated contract. */
export type InventoryItemsQuery = NonNullable<ListItemsData["query"]>;

/**
 * Server parameters for `/items`: page, size, search, status and sort all map
 * to exactly one API parameter. Blank search and the "all" status are omitted
 * instead of being sent as empty filters. `inStock` adds `in_stock=true` only
 * when set.
 */
export function inventoryItemsQuery(
  state: InventoryListState,
  inStock = false,
): InventoryItemsQuery {
  const q = state.q.trim();
  return {
    page: state.page,
    page_size: state.size,
    sort: state.itemSort,
    ...(q ? { q } : {}),
    ...(state.status !== DEFAULT_INVENTORY_STATUS
      ? { status: state.status }
      : {}),
    ...(state.location ? { location_id: state.location } : {}),
    ...(inStock ? { in_stock: true } : {}),
  };
}

/** Server parameters for `/locations`, taken from the generated contract. */
export type InventoryLocationsQuery = NonNullable<ListLocationsData["query"]>;

/** Server parameters for `/locations`: page, size, search and sort. */
export function inventoryLocationsQuery(
  state: InventoryListState,
): InventoryLocationsQuery {
  const q = state.q.trim();
  return {
    page: state.page,
    page_size: state.size,
    sort: state.locationSort,
    ...(q ? { q } : {}),
  };
}

export const EMPTY_ITEM_STATUS_COUNTS: ItemStatusCounts = Object.freeze({
  all: 0,
  low: 0,
  out: 0,
});

/**
 * Chip totals always come from the server's `status_counts`, which it computes
 * before applying the status filter and page bounds. Counting the returned
 * rows would make every chip collapse to the current page.
 */
export function inventoryStatusCounts(
  page: Pick<ItemPage, "status_counts"> | undefined,
): ItemStatusCounts {
  return page?.status_counts ?? EMPTY_ITEM_STATUS_COUNTS;
}
