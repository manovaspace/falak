/**
 * Shared contract for server-driven lists.
 *
 * Every list screen uses the same two render modes, the same page sizes, and
 * the same typed domain ids. Modes and sizes are string/number unions, not
 * free-form strings, so a typo is a type error instead of a runtime fallback.
 */

export type PageMode = "pages" | "load-more";

/** Runtime mirror of `PageMode` for URL, storage and API validation. */
export const PAGE_MODES: readonly [PageMode, PageMode] = Object.freeze([
  "pages",
  "load-more",
]);

export type PageSize = 10 | 20;

/** Runtime mirror of `PageSize` for selectors and validation. */
export const PAGE_SIZES: readonly [PageSize, PageSize] = Object.freeze([
  10, 20,
]);

export const DEFAULT_PAGE_SIZE: PageSize = 20;

/** Maximum pages loaded in scroll-to-load lists to bound memory and DOM size. */
export const MAX_SCROLL_LOADS = 10;

export function isPageMode(value: unknown): value is PageMode {
  return value === "pages" || value === "load-more";
}

/**
 * Clamp an untrusted page size (localStorage, URL search, API echo) to an
 * allowed value. Anything that is not exactly 10 or 20 falls back to the
 * default instead of being rounded to a surprising size.
 */
export function toPageSize(value: unknown): PageSize {
  if (value === 10 || value === 20) return value;
  if (typeof value === "string") {
    const trimmed = value.trim();
    if (trimmed === "10") return 10;
    if (trimmed === "20") return 20;
  }
  return DEFAULT_PAGE_SIZE;
}

/**
 * Branded domain ids. Brands keep a component from accepting an arbitrary
 * string where a specific domain key is required.
 */
export type Brand<T, B extends string> = T & { readonly __brand: B };

export type ItemId = Brand<string, "ItemId">;
export type LocationId = Brand<string, "LocationId">;
export type TransactionId = Brand<string, "TransactionId">;
export type SubjectId = Brand<string, "SubjectId">;

/*
 * Boundary constructors. These are the only places allowed to cast a string
 * into a branded id; call them where server/URL data enters the app, never in
 * components or render code.
 */
export function asItemId(value: string): ItemId {
  return value as ItemId;
}

export function asLocationId(value: string): LocationId {
  return value as LocationId;
}

export function asTransactionId(value: string): TransactionId {
  return value as TransactionId;
}

export function asSubjectId(value: string): SubjectId {
  return value as SubjectId;
}

/** A filter value may be a single choice or a multi-select. */
export type ListFilterValue = string | readonly string[] | null | undefined;
export type ListFilters = Readonly<Record<string, ListFilterValue>>;

/**
 * Server list parameters shared by every list. Each screen supplies its own
 * `TSort` union (for example `"name" | "stock" | "updated"`) instead of a loose
 * `string`, so a render callback cannot navigate to a sort key the API lacks.
 */
export interface ListParams<TSort extends string> {
  page: number;
  size: PageSize;
  q: string;
  filters: ListFilters;
  sort: TSort;
}

/** Immutable read model handed to `ListResults`. */
export type ListQuery<TSort extends string> = Readonly<ListParams<TSort>>;

export type ListStatus = "loading" | "ready" | "error";

export type ListError =
  | { readonly kind: "offline"; readonly message?: string }
  | { readonly kind: "timeout"; readonly message?: string }
  | { readonly kind: "permission"; readonly message?: string }
  | {
      readonly kind: "other";
      readonly message?: string;
      readonly cause?: unknown;
    };
