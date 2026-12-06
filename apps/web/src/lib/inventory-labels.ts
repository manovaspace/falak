import { formatNumber } from "../shared/format";
import { countLabel } from "./count-label";
import type { Locale, MessageKey } from "./i18n";
import type { InventoryTab } from "./inventory-list";
import type { ListLabels } from "./list";

/** Pager and range copy shared by both inventory directories. */
export function inventoryListLabels(
  t: (key: MessageKey) => string,
  localizeDigits: (value: string) => string,
): ListLabels {
  return {
    previous: t("paginationPrevious"),
    next: t("paginationNext"),
    page: (page, of) =>
      t("pageOf")
        .replace("{page}", localizeDigits(String(page)))
        .replace("{total}", localizeDigits(String(of))),
    showing: (from, to, total) =>
      t("showingRange")
        .replace("{from}", localizeDigits(String(from)))
        .replace("{to}", localizeDigits(String(to)))
        .replace("{total}", localizeDigits(String(total))),
    loadMore: t("showMore"),
  };
}

/**
 * Count line for the active inventory tab. A failed tab shows a dash instead
 * of a zero until that list succeeds; a ready list prints its real total,
 * including a true zero.
 */
export function inventoryTotalLabel(
  tab: InventoryTab,
  status: "loading" | "ready" | "error",
  itemsTotal: number,
  locationsTotal: number,
  locale: Locale,
  t: (key: MessageKey) => string,
): string {
  if (status === "error") return "—";
  if (tab === "items") {
    return `${formatNumber(itemsTotal, locale)} ${countLabel("item", itemsTotal, t)}`;
  }
  return `${formatNumber(locationsTotal, locale)} ${countLabel("location", locationsTotal, t)}`;
}
