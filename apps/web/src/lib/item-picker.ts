import type { Locale } from "./i18n";

export function normalizeSearchText(value: string): string {
  return value
    .trim()
    .toLowerCase()
    .replaceAll("ي", "ی")
    .replaceAll("ك", "ک")
    .replace(/\s+/g, " ");
}

export function matchesItemQuery(
  item: { name: Record<Locale, string> },
  query: string,
  locale: Locale,
): boolean {
  const needle = normalizeSearchText(query);
  if (!needle) return true;
  return normalizeSearchText(item.name[locale]).includes(needle);
}

export function toggleSelection(selected: string[], id: string): string[] {
  if (selected.includes(id)) return selected.filter((item) => item !== id);
  return [...selected, id];
}

export function addAllMatching(
  selected: string[],
  matchingIds: string[],
): string[] {
  const next = [...selected];
  for (const id of matchingIds) {
    if (!next.includes(id)) next.push(id);
  }
  return next;
}
