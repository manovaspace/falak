import type { Locale } from "./i18n";
import {
  DEFAULT_INVENTORY_STATUS,
  defaultInventoryListState,
  type InventoryListState,
} from "./inventory-list";
import type { PageSize } from "./list";
import { normalizeSearchText } from "./search-text";

export { normalizeSearchText } from "./search-text";

export function matchesItemQuery(
  item: { name: Record<Locale, string> },
  query: string,
  locale: Locale,
): boolean {
  const needle = normalizeSearchText(query);
  if (!needle) return true;
  return normalizeSearchText(item.name[locale]).includes(needle);
}

export function toggleSelection(selected: string[], id: string): string[] {
  if (selected.includes(id)) return selected.filter((item) => item !== id);
  return [...selected, id];
}

export function addAllMatching(
  selected: string[],
  matchingIds: string[],
): string[] {
  const next = [...selected];
  for (const id of matchingIds) {
    if (!next.includes(id)) next.push(id);
  }
  return next;
}

export type ItemSort = "nameAsc" | "stockFirst" | "stockHigh";
export type StockFilter = "all" | "inStock" | "outOfStock";

/** What the operator chose in an item picker. The server applies all of it. */
export type ItemPickerState = {
  query: string;
  sort: ItemSort;
  /** One category UUID; empty for every category. */
  categoryId: string;
  stock: StockFilter;
  page: number;
};

export const initialItemPickerState: ItemPickerState = {
  query: "",
  sort: "nameAsc",
  categoryId: "",
  stock: "all",
  page: 1,
};

/** Rows per page of every item picker. */
export const PICKER_PAGE_SIZE: PageSize = 10;

/** Server request for one item picker page. */
export interface ItemPickerRequest {
  state: InventoryListState;
  /** Category UUID, or empty for every category. */
  category: string;
  /** Only items with stock above zero, at the location when one is given. */
  inStock: boolean;
  /** Only active items. */
  activeOnly: boolean;
  /**
   * Stock-only location: every item is listed and its stock, in_stock and stock
   * sorts read this location. Omitted when no stock-only location applies.
   */
  stockLocationId?: string;
}

export interface ItemPickerRequestOptions {
  /** Location whose stock the rows carry. Omitted when the movement has no source. */
  locationId?: string;
  /**
   * Location whose stock the rows carry, without filtering rows to items with
   * stock there. Dropped without canReadStock, as every stock parameter is.
   */
  stockLocationId?: string;
  /**
   * False when the role cannot read stock. Stock sorts and stock filters need
   * inventory.balance.read and would be refused, so they are not sent.
   */
  canReadStock: boolean;
  /** Movement sources list only items with stock there. Needs canReadStock. */
  inStockOnly?: boolean;
  activeOnly?: boolean;
}

/**
 * Maps the picker's choices to the server's item list parameters. Stock sorts
 * share one server order (stock_desc), so "stock first" and "highest stock"
 * both send it; the name sort is name_asc.
 */
export function itemPickerRequest(
  picker: ItemPickerState,
  options: ItemPickerRequestOptions,
): ItemPickerRequest {
  const stockSort = options.canReadStock && picker.sort !== "nameAsc";
  const stock = options.canReadStock ? picker.stock : "all";
  return {
    state: {
      ...defaultInventoryListState,
      q: picker.query.trim(),
      page: picker.page,
      size: PICKER_PAGE_SIZE,
      itemSort: stockSort ? "stock_desc" : "name_asc",
      status: stock === "outOfStock" ? "out" : DEFAULT_INVENTORY_STATUS,
      ...(options.locationId ? { location: options.locationId } : {}),
    },
    category: picker.categoryId,
    inStock:
      stock === "inStock" ||
      Boolean(options.canReadStock && options.inStockOnly),
    activeOnly: Boolean(options.activeOnly),
    ...(options.canReadStock && options.stockLocationId
      ? { stockLocationId: options.stockLocationId }
      : {}),
  };
}

/** Category filter options: "all" first, then each category in the given order. */
export function categoryFilterOptions(
  categories: readonly { id: string; name: Record<Locale, string> }[],
  locale: Locale,
  allLabel: string,
): { value: string; label: string }[] {
  return [
    { value: "", label: allLabel },
    ...categories.map((category) => ({
      value: category.id,
      label: category.name[locale],
    })),
  ];
}
