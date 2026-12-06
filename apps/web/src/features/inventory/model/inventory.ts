import type { ItemStatusCounts } from "@falak/core/api/generated";
import type { Item } from "../../../lib/store";

export type InventoryPageStatus = "loading" | "ready" | "error";

export interface InventoryPageResult<T> {
  items: T[];
  /** Matching rows on the server across every page, not the loaded slice. */
  total: number;
  status: InventoryPageStatus;
  isFetching: boolean;
  retry(): void;
}

export interface InventoryItemsPageResult extends InventoryPageResult<Item> {
  /**
   * Server chip totals for the current search and category filters. They
   * ignore the status filter and page bounds, so they never collapse to the
   * loaded rows.
   */
  statusCounts: ItemStatusCounts;
}

export function pageStatus(
  isError: boolean,
  hasData: boolean,
): InventoryPageStatus {
  if (isError) return "error";
  return hasData ? "ready" : "loading";
}
