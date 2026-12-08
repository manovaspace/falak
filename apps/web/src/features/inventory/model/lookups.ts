import type {
  InventoryBalance,
  ItemStatusCounts,
  ListMovementOperatorsData,
  MovementOperator,
} from "@falak/core/api/generated";
import type { Item, NamedEntity, User } from "../../../lib/store";
import { OpsApiError } from "../../../shared/api";

/**
 * Lookups by id, names for one page of rows, the category reference list,
 * stock alert counts, one item-location balance and the movement operator
 * directory. Every query key starts with "inventory", so the write
 * invalidation in useInventoryActions (inventoryKeys.all) refreshes all of
 * them.
 */

/** Page size for every lookup request; the API caps page_size at 100. */
export const LOOKUP_PAGE_SIZE = 100;

/** Most categories `useCategories` loads before it stops and reports incomplete. */
export const CATEGORY_ROW_CAP = 2000;

/** Ids per `ids=` request. The API accepts at most 100 distinct ids. */
export const NAME_CHUNK_SIZE = 100;

export type OperatorsQuery = NonNullable<ListMovementOperatorsData["query"]>;

export type LookupStatus = "loading" | "ready" | "error";

/** A by-id read also reports `missing` when the API answers 404 for that id. */
export type LookupOutcome = LookupStatus | "missing";

export type BalanceStatus = "loading" | "ready" | "unavailable";

export interface EntityLookup<T> {
  data: T | undefined;
  status: LookupOutcome;
  retry(): void;
}

export interface CategoriesLookup {
  data: NamedEntity[] | undefined;
  status: LookupStatus;
  /** False when the list stopped at the row cap or failed before the total was reached. */
  complete: boolean;
  retry(): void;
}

export interface NameRefs {
  itemIds: readonly (string | null | undefined)[];
  locationIds: readonly (string | null | undefined)[];
}

export interface NameLookup {
  item(id: string): Item | undefined;
  location(id: string): NamedEntity | undefined;
  status: LookupStatus;
}

export interface StockAlerts {
  low: number;
  out: number;
  total: number;
  status: LookupStatus;
  retry: () => void;
}

export interface OperatorsPageParams {
  q: string;
  page: number;
  pageSize: number;
}

export interface OperatorsPageResult {
  items: MovementOperator[];
  total: number;
  status: LookupStatus;
  isFetching: boolean;
  retry(): void;
  /** Maps the operators not already in `users` to UI users. */
  toUsers(users: User[]): User[];
}

/** Minimal query state the pure status helpers read from a TanStack result. */
export type QueryState = {
  isError: boolean;
  error: unknown;
  data: unknown;
};

/** Distinct, non-empty ids in first-seen order. */
export function uniqueIds(
  ids: readonly (string | null | undefined)[],
): string[] {
  const seen = new Set<string>();
  for (const id of ids) {
    if (id) seen.add(id);
  }
  return [...seen];
}

/** Splits ids into consecutive chunks of at most `size`. */
export function chunkIds(ids: readonly string[], size: number): string[][] {
  if (!Number.isInteger(size) || size < 1) {
    throw new RangeError(`chunk size must be a positive integer, got ${size}`);
  }
  const chunks: string[][] = [];
  for (let start = 0; start < ids.length; start += size) {
    chunks.push(ids.slice(start, start + size));
  }
  return chunks;
}

/** Status of a query with no special error handling. */
export function queryStatus(state: QueryState): LookupStatus {
  if (state.isError) return "error";
  return state.data === undefined ? "loading" : "ready";
}

/**
 * Status of a by-id read. A 404 whose envelope code is `missingCode` is
 * `missing`; every other failure is `error`.
 */
export function lookupOutcome(
  state: QueryState,
  missingCode?: string,
): LookupOutcome {
  if (
    state.isError &&
    missingCode !== undefined &&
    isMissingError(state.error, missingCode)
  ) {
    return "missing";
  }
  return queryStatus(state);
}

function isMissingError(error: unknown, code: string): boolean {
  return (
    error instanceof OpsApiError && error.status === 404 && error.code === code
  );
}

/** Balance read status. Any failure, including 403, is `unavailable`, never zero. */
export function balanceStatus(state: QueryState): BalanceStatus {
  if (state.isError) return "unavailable";
  return state.data === undefined ? "loading" : "ready";
}

/** Quantity for one item-location pair; a missing row is zero stock. */
export function balanceQuantity(
  rows: readonly InventoryBalance[],
  itemId: string,
  locationId: string,
): number {
  const row = rows.find(
    (candidate) =>
      candidate.item_id === itemId && candidate.location_id === locationId,
  );
  return row?.current_stock ?? 0;
}

/** Low, out and their total from the server's status counts. */
export function alertCounts(
  statusCounts: Pick<ItemStatusCounts, "low" | "out"> | undefined,
): { low: number; out: number; total: number } {
  const low = statusCounts?.low ?? 0;
  const out = statusCounts?.out ?? 0;
  return { low, out, total: low + out };
}

/** Wire query for one operators page; a blank search is omitted. */
export function operatorsQuery(params: OperatorsPageParams): OperatorsQuery {
  const q = params.q.trim();
  return {
    page: params.page,
    page_size: params.pageSize,
    ...(q ? { q } : {}),
  };
}
