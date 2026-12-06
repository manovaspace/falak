import type { Locale } from "../../../lib/i18n";
import { localizedName } from "../../../lib/localized-name";
import { normalizeSearchText } from "../../../lib/search-text";
import type { CatalogKind, Item, NamedEntity } from "../../../lib/store";

const KINDS: CatalogKind[] = ["items", "locations", "categories", "reasons"];
/** Search placeholder copy per tab: the filtered total goes in the placeholder. */
export const SEARCH_COUNT_KEYS = {
  items: "searchItemsCount",
  locations: "searchLocationsCount",
  categories: "searchCategoriesCount",
  reasons: "searchReasonsCount",
} as const;
export type StatusFilter = "all" | "active" | "inactive";
export const STATUSES: StatusFilter[] = ["active", "inactive", "all"];
export type NameSort = "nameAsc" | "nameDesc";
export type LoadStatus = "loading" | "ready" | "error";
export type CatalogRow = Item | NamedEntity;
export const STATUS_LABEL_KEY = {
  all: "allStatuses",
  active: "activeOnly",
  inactive: "inactiveOnly",
} as const;

/** Rows per page. Items and locations use the same size as the server page. */
export const PAGE_SIZE = 20;
/** Debounce for typing in the search box before the server query runs. */
export const SEARCH_DEBOUNCE_MS = 300;

export const CATALOG_KINDS: readonly CatalogKind[] = KINDS;

export interface CatalogPageParams {
  q: string;
  page: number;
  status: StatusFilter;
  sort: NameSort;
}

/**
 * The query both `/items` and `/locations` accept for a catalog page: the
 * sort values they share, and `is_active` for the status pill.
 */
export interface CatalogQuery {
  page: number;
  page_size: number;
  sort: "name_asc" | "name_desc";
  q?: string;
  is_active?: boolean;
}

/**
 * Wire query for one page of `/items` or `/locations`. Search, status and name
 * order are sent to the server; a blank search and the "all" status are omitted.
 */
export function catalogPageQuery(params: CatalogPageParams): CatalogQuery {
  const q = params.q.trim();
  return {
    page: params.page,
    page_size: PAGE_SIZE,
    sort: params.sort === "nameAsc" ? "name_asc" : "name_desc",
    ...(q ? { q } : {}),
    ...(params.status === "all"
      ? {}
      : { is_active: params.status === "active" }),
  };
}

/**
 * Search, status and name order for the small in-memory lists (categories and
 * waste reasons). Never used for items or locations, which page on the server.
 */
export function smallCatalogRows<
  T extends { name: Record<Locale, string>; active?: boolean },
>(
  entries: readonly T[],
  params: { q: string; status: StatusFilter; sort: NameSort; locale: Locale },
): T[] {
  const needle = normalizeSearchText(params.q);
  return entries
    .filter((entry) => {
      if (
        needle &&
        !normalizeSearchText(localizedName(entry, params.locale)).includes(
          needle,
        )
      ) {
        return false;
      }
      if (params.status === "all") return true;
      const isActive = entry.active !== false;
      return params.status === "active" ? isActive : !isActive;
    })
    .sort(
      (a, b) =>
        localizedName(a, params.locale).localeCompare(
          localizedName(b, params.locale),
          params.locale,
        ) * (params.sort === "nameAsc" ? 1 : -1),
    );
}
