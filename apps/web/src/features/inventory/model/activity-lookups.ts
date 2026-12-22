import type { Item as ApiItem, ListItemsData } from "@falak/core/api/generated";
import {
  ALL_FILTER_VALUE,
  type InventoryTransaction,
  type Item,
} from "../../../lib/store";
import type { NameRefs } from "./lookups";
import { itemToUi } from "./mappers";

/**
 * Lookups for the history screens: server-searched item picker pages, the
 * operator name on a transaction, and the id sets the name lookup needs for
 * the rows on screen. Pure helpers sit beside the hooks so they can be tested
 * without a query client.
 */

/** Items per picker request; the API caps page_size at 100. */
export const PICKER_PAGE_SIZE = 20;

/** Inline placeholder shown where a name is still loading (same skeleton as the lists). */
export const NAME_PLACEHOLDER_CLASS =
  "inline-block h-3 w-20 rounded-md align-middle";

type ItemsQuery = NonNullable<ListItemsData["query"]>;

/** Wire query for one page of the history item picker. Blank search and "all" category are omitted. */
export function itemPickerQuery(input: {
  q: string;
  categoryId?: string;
  page: number;
}): ItemsQuery {
  const q = input.q.trim();
  const categoryId =
    input.categoryId && input.categoryId !== ALL_FILTER_VALUE
      ? input.categoryId
      : "";
  return {
    page: input.page,
    page_size: PICKER_PAGE_SIZE,
    sort: "name_asc",
    ...(q ? { q } : {}),
    ...(categoryId ? { category_id: categoryId } : {}),
  };
}

/** Next picker page while loaded rows are short of the server total; undefined when done. */
export function nextPickerPage(
  last: { items: readonly unknown[]; total: number },
  pages: readonly { items: readonly unknown[] }[],
): number | undefined {
  const loaded = pages.reduce((sum, page) => sum + page.items.length, 0);
  return last.items.length > 0 && loaded < last.total
    ? pages.length + 1
    : undefined;
}

/**
 * Adds a selected value to a server-paged option list when the page does not
 * carry it, so a selection stays visible and labelled while the user pages or
 * searches. "all" and an empty selection add nothing.
 */
export function withSelectedOption(
  options: readonly { value: string; label: string }[],
  selected: string | undefined,
  selectedLabel: string,
): { value: string; label: string }[] {
  if (!selected || selected === ALL_FILTER_VALUE) return [...options];
  if (options.some((option) => option.value === selected)) return [...options];
  return [{ value: selected, label: selectedLabel }, ...options];
}

/** Ids of every item and location a transaction's lines reference. */
export function transactionNameRefs(
  transactions: readonly InventoryTransaction[],
): NameRefs {
  const itemIds: (string | undefined)[] = [];
  const locationIds: (string | undefined)[] = [];
  for (const transaction of transactions) {
    for (const line of transaction.lines) {
      itemIds.push(line.itemId);
      locationIds.push(line.from, line.to);
    }
  }
  return { itemIds, locationIds };
}

/** Loaded picker rows, first copy of each id kept, mapped to the UI shape. */
export function uniqueItems(
  pages: readonly { items: readonly ApiItem[] }[] | undefined,
): Item[] {
  const seen = new Map<string, Item>();
  for (const page of pages ?? []) {
    for (const row of page.items) {
      if (!seen.has(row.id)) seen.set(row.id, itemToUi(row));
    }
  }
  return [...seen.values()];
}
