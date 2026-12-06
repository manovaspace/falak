import type { ItemStatus } from "@falak/core/api/generated";
import {
  defaultInventoryListState,
  type InventoryItemsQuery,
  inventoryItemsQuery,
} from "../../../lib/inventory-list";
import { MAX_SCROLL_LOADS, type PageSize } from "../../../lib/list";
import type { Item } from "../../../lib/store";

/** Rows per request in the alerts sheet; the sheet loads the next page on scroll. */
export const ALERT_PAGE_SIZE: PageSize = 20;

/** The two alert groups. "all" is not an alert. */
export type AlertStatus = Exclude<ItemStatus, "all">;

/** Server parameters for one page of one alert group: active items only. */
export function alertItemsQuery(
  status: AlertStatus,
  page: number,
): InventoryItemsQuery {
  return {
    ...inventoryItemsQuery({
      ...defaultInventoryListState,
      size: ALERT_PAGE_SIZE,
      page,
      status,
    }),
    is_active: true,
  };
}

/**
 * The page number to request after `pages`, or undefined when the loaded rows
 * already reach the last page's total or the last page came back empty.
 */
export function nextAlertPage(
  pages: readonly { items: readonly unknown[]; total: number }[],
): number | undefined {
  if (pages.length >= MAX_SCROLL_LOADS) return undefined;
  const last = pages.at(-1);
  if (!last || last.items.length === 0) return undefined;
  const loaded = pages.reduce((count, page) => count + page.items.length, 0);
  return loaded < last.total ? pages.length + 1 : undefined;
}

export interface StockAlertItems {
  /** Every page loaded so far, in server order. */
  items: Item[];
  /** Matching active items on the server across every page. */
  total: number;
  /** "error" only when the first page failed; later failures use `loadFailed`. */
  status: "loading" | "ready" | "error";
  hasMore: boolean;
  isLoadingMore: boolean;
  /** A page after the first one failed; `loadMore` retries it. */
  loadFailed: boolean;
  loadMore(): void;
  retry(): void;
}
