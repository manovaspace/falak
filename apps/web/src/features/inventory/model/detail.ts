import type { InventoryBalance } from "@falak/core/api/generated";
import type { Item, NamedEntity, StockStatus } from "../../../lib/store";

/**
 * Maps the API stock status to the badge vocabulary. Undefined stays
 * undefined: the caller shows no badge, never a default.
 */
export function stockBadgeStatus(
  status: Item["stockStatus"],
): StockStatus | undefined {
  switch (status) {
    case "OUT_OF_STOCK":
    case "NEGATIVE_STOCK":
      return "out";
    case "LOW_STOCK":
      return "low";
    case "NORMAL":
      return "ok";
    default:
      return undefined;
  }
}

export interface ItemBalancesPage {
  items: InventoryBalance[];
  /** Item-location pairs on the server, across every page. */
  total: number;
  status: "loading" | "ready" | "error";
  isFetching: boolean;
  retry(): void;
}

export interface LocationOptionsLookup {
  items: NamedEntity[];
  /** Locations on the server; `items` holds only the first page, in name order. */
  total: number;
  status: "loading" | "ready" | "error";
  retry(): void;
}
