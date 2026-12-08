import type { Locale } from "../../../../lib/i18n";

/**
 * A calendar date (`YYYY-MM-DD`) for display. Persian shows the Jalali
 * calendar; English keeps the Gregorian style, as the other finance lists do.
 * The date is read at UTC midnight so the day never moves with the viewer.
 */
export function formatChequeDate(isoDate: string, locale: Locale): string {
  const instant = new Date(`${isoDate}T00:00:00.000Z`);
  if (Number.isNaN(instant.getTime())) return isoDate;
  return new Intl.DateTimeFormat(
    locale === "fa" ? "fa-IR-u-ca-persian" : "en-US",
    { year: "numeric", month: "short", day: "numeric", timeZone: "UTC" },
  ).format(instant);
}
