import type { Locale } from "./i18n";

export function normalizeSearchText(value: string): string {
  return value
    .trim()
    .toLowerCase()
    .replaceAll("ي", "ی")
    .replaceAll("ك", "ک")
    .replace(/\s+/g, " ");
}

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

export function orderByStock<T>(
  items: readonly T[],
  balanceOf: (item: T) => number,
): T[] {
  const withStock: T[] = [];
  const empty: T[] = [];
  for (const item of items) {
    if (balanceOf(item) === 0) empty.push(item);
    else withStock.push(item);
  }
  return [...withStock, ...empty];
}

export type ItemSort = "nameAsc" | "stockFirst" | "stockHigh";
export type StockFilter = "all" | "inStock" | "outOfStock";
export type CountFilter = "all" | "counted" | "uncounted";

export type PickerRow = {
  id: string;
  name: Record<Locale, string>;
  categoryId: string;
  balance: number;
  counted: boolean;
};

export type ItemPickerState = {
  query: string;
  sort: ItemSort;
  categoryIds: string[];
  stock: StockFilter;
  count: CountFilter;
  page: number;
};

export const initialItemPickerState: ItemPickerState = {
  query: "",
  sort: "nameAsc",
  categoryIds: [],
  stock: "all",
  count: "all",
  page: 1,
};

/** Search, filter and sort in one pass. Ties keep the catalogue's name order. */
export function applyItemPicker<T extends PickerRow>(
  rows: readonly T[],
  state: ItemPickerState,
  locale: Locale,
): T[] {
  const matching = rows.filter((row) => {
    if (!matchesItemQuery(row, state.query, locale)) return false;
    if (
      state.categoryIds.length > 0 &&
      !state.categoryIds.includes(row.categoryId)
    )
      return false;
    const inStock = row.balance !== 0;
    if (state.stock === "inStock" && !inStock) return false;
    if (state.stock === "outOfStock" && inStock) return false;
    if (state.count === "counted" && !row.counted) return false;
    if (state.count === "uncounted" && row.counted) return false;
    return true;
  });
  const byName = [...matching].sort((a, b) =>
    a.name[locale].localeCompare(b.name[locale], locale),
  );
  if (state.sort === "stockHigh")
    return byName.sort((a, b) => b.balance - a.balance);
  if (state.sort === "stockFirst")
    return orderByStock(byName, (row) => row.balance);
  return byName;
}

export function pageOf<T>(
  rows: readonly T[],
  page: number,
  pageSize: number,
): { page: number; totalPages: number; rows: T[] } {
  const totalPages = Math.max(1, Math.ceil(rows.length / pageSize));
  const safePage = Math.min(Math.max(1, page), totalPages);
  const start = (safePage - 1) * pageSize;
  return {
    page: safePage,
    totalPages,
    rows: rows.slice(start, start + pageSize),
  };
}
