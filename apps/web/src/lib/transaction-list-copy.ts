import { countLabel } from "./count-label";
import type { MessageKey } from "./i18n";
import type { ListLabels } from "./list";

/** Pager and range copy for the transactions directory. */
export function transactionListLabels(
  localizeDigits: (value: string) => string,
  t: (key: MessageKey) => string,
): ListLabels {
  return {
    previous: t("paginationPrevious"),
    next: t("paginationNext"),
    page: (page, of) =>
      t("transactionsPageOf")
        .replace("{page}", localizeDigits(String(page)))
        .replace("{of}", localizeDigits(String(of))),
    showing: (from, to, total) =>
      t("transactionsShowing")
        .replace("{from}", localizeDigits(String(from)))
        .replace("{to}", localizeDigits(String(to)))
        .replace("{total}", localizeDigits(String(total)))
        .replace("{count}", countLabel("transaction", total, t)),
    loadMore: t("paginationLoadMore"),
  };
}
