import type { DateRange } from "../../../lib/date-filter";
import type { Locale, MessageKey } from "../../../lib/i18n";

/** A day as the history shows it: medium date, Jalali on `fa`. */
function formatDay(date: string, locale: Locale) {
  return new Intl.DateTimeFormat(
    locale === "fa" ? "fa-IR-u-ca-persian" : "en-US",
    { dateStyle: "medium", timeZone: "UTC" },
  ).format(new Date(`${date}T00:00:00Z`));
}

/**
 * Text of an effective date range, shared by the date chip and the date row
 * of the filter sheet. Callers pass the range from `effectiveDateRange`.
 */
export function dateRangeLabel(
  range: DateRange,
  locale: Locale,
  t: (key: MessageKey) => string,
): string {
  if (range.all) return t("datePresetAll");
  if (range.to && range.to !== range.from) {
    return `${formatDay(range.from, locale)} ${t("rangeTo")} ${formatDay(range.to, locale)}`;
  }
  return formatDay(range.from, locale);
}
