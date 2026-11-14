import type { Locale } from "./i18n";

/** The entity's bilingual name in the active locale. */
export function localizedName(
  entity: { name: Record<Locale, string> },
  locale: Locale,
): string {
  return entity.name[locale];
}
