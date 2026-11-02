import type { Locale } from "./i18n";

/** A bilingual name in the current locale; the shared display rule for rows. */
export function localized(
  entity: { name: Record<Locale, string> },
  locale: Locale,
) {
  return entity.name[locale];
}

/** Short date and time used by inventory detail rows. */
export function formatInventoryDate(date: string, locale: Locale) {
  return new Intl.DateTimeFormat(locale === "fa" ? "fa-IR" : "en-US", {
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  }).format(new Date(date));
}
