const PERSIAN_CHAR_MAP: Record<string, string> = {
  "\u064a": "\u06cc",
  "\u0649": "\u06cc",
  "\u0643": "\u06a9",
};

export function normalizeSearchText(value: string): string {
  return value
    .normalize("NFKC")
    .replace(/[\u064a\u0649\u0643]/g, (char) => PERSIAN_CHAR_MAP[char] ?? char)
    .replace(/[\u200c\u200f\u200e]/g, " ")
    .replace(/\s+/g, " ")
    .trim()
    .toLowerCase();
}

export function includesNormalizedText(
  haystack: string,
  query: string,
): boolean {
  const normalizedQuery = normalizeSearchText(query);
  if (!normalizedQuery) return true;
  return normalizeSearchText(haystack).includes(normalizedQuery);
}
