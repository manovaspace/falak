import { formatDateTime } from "../shared/format-date";
import type { Locale } from "./i18n";
import { localizedName } from "./localized-name";

/** A bilingual name in the current locale; the shared display rule for rows. */
export const localized = localizedName;

/** Short date and time used by inventory detail rows, in the business time zone. */
export function formatInventoryDate(date: string, locale: Locale) {
  return formatDateTime(date, locale);
}
