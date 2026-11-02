import { countLabel } from "./count-label";
import type { Locale, MessageKey } from "./i18n";
import type { ListLabels } from "./list";

/** Pager and range copy for the receipts directory. */
export function receiptListLabels(
  locale: Locale,
  localizeDigits: (value: string) => string,
  t: (key: MessageKey) => string,
): ListLabels {
  return {
    previous: locale === "fa" ? "قبلی" : "Previous",
    next: locale === "fa" ? "بعدی" : "Next",
    page: (page, of) =>
      locale === "fa"
        ? `صفحه ${localizeDigits(String(page))} از ${localizeDigits(String(of))}`
        : `Page ${page} of ${of}`,
    showing: (from, to, total) =>
      locale === "fa"
        ? `${localizeDigits(String(from))}–${localizeDigits(String(to))} از ${localizeDigits(String(total))} ${countLabel("receipt", total, t)}`
        : `${from}–${to} of ${total} ${countLabel("receipt", total, t)}`,
    loadMore: locale === "fa" ? "بیشتر" : "Load more",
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
