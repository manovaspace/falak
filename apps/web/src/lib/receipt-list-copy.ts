import { countLabel } from "./count-label";
import type { MessageKey } from "./i18n";
import type { ListLabels } from "./list";

/** Pager and range copy for the receipts directory. */
export function receiptListLabels(
  localizeDigits: (value: string) => string,
  t: (key: MessageKey) => string,
): ListLabels {
  return {
    previous: t("paginationPrevious"),
    next: t("paginationNext"),
    page: (page, of) =>
      t("receiptsPageOf")
        .replace("{page}", localizeDigits(String(page)))
        .replace("{of}", localizeDigits(String(of))),
    showing: (from, to, total) =>
      t("receiptsShowing")
        .replace("{from}", localizeDigits(String(from)))
        .replace("{to}", localizeDigits(String(to)))
        .replace("{total}", localizeDigits(String(total)))
        .replace("{count}", countLabel("receipt", total, t)),
    loadMore: t("paginationLoadMore"),
  };
}

/**
 * The receipt total under the title. A failed list shows a dash instead of a
 * misleading zero; a ready list prints its real total.
 */
export function receiptCountText(
  status: "loading" | "ready" | "error",
  total: number,
  localizeDigits: (value: string) => string,
  t: (key: MessageKey) => string,
): string {
  if (status === "error") return "—";
  return `${localizeDigits(String(total))} ${countLabel("receipt", total, t)}`;
}
