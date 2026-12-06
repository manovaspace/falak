/** Longest expense title shown on the list card, counted in characters. */
const TITLE_DISPLAY_MAX_CHARS = 30;

/**
 * Shortens a title for display: keeps the first 30 characters and appends "…"
 * when the title is longer. Counts by code point (Array.from), so Persian
 * letters and emoji count as one character each. Titles of 30 or fewer
 * characters are returned unchanged.
 */
export function truncateExpenseTitle(title: string): string {
  const chars = Array.from(title);
  if (chars.length <= TITLE_DISPLAY_MAX_CHARS) return title;
  return `${chars.slice(0, TITLE_DISPLAY_MAX_CHARS).join("")}…`;
}
