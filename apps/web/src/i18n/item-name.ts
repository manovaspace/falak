import itemNames from "./item-names.json";

type Locale = "en" | "fa";
type ItemNameEntry = { en?: string; fa?: string };

const map = itemNames as Record<string, ItemNameEntry>;

/** Localized display name for an item. Falls back to stored `name`. */
export function displayItemName(
  item: { id: string; name: string },
  locale: Locale,
): string {
  const entry = map[item.id];
  if (!entry) return item.name;
  return entry[locale] ?? entry.en ?? item.name;
}
