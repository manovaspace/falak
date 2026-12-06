import { CATEGORY_ROW_CAP } from "../model/lookups";

/**
 * Reads pages in order until the server's `total` is reached. Stops early and
 * reports `complete: false` when a page comes back empty before the total, or
 * once `rowCap` rows are loaded while more remain. Never silently capped.
 */
export async function fetchAll<T>(
  fetchPage: (page: number) => Promise<{ items: T[]; total: number }>,
  rowCap = CATEGORY_ROW_CAP,
): Promise<{ items: T[]; complete: boolean }> {
  const items: T[] = [];
  for (let page = 1; ; page += 1) {
    const result = await fetchPage(page);
    items.push(...result.items);
    if (items.length >= result.total) return { items, complete: true };
    if (result.items.length === 0) return { items, complete: false };
    if (items.length >= rowCap) return { items, complete: false };
  }
}
