import { countLabel } from "./count-label";
import type { MessageKey } from "./i18n";
import type { ListLabels } from "./list";

/** Pager and range copy for the expenses directory. */
export function expenseListLabels(
  localizeDigits: (value: string) => string,
  t: (key: MessageKey) => string,
): ListLabels {
  return {
    previous: t("paginationPrevious"),
    next: t("paginationNext"),
    page: (page, of) =>
      t("expensesPageOf")
        .replace("{page}", localizeDigits(String(page)))
        .replace("{of}", localizeDigits(String(of))),
    showing: (from, to, total) =>
      t("expensesShowing")
        .replace("{from}", localizeDigits(String(from)))
        .replace("{to}", localizeDigits(String(to)))
        .replace("{total}", localizeDigits(String(total)))
        .replace("{count}", countLabel("expense", total, t)),
    loadMore: t("paginationLoadMore"),
  };
}
