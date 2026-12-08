import {
  type InboxListQuery,
  type InboxState,
  toListQuery,
} from "./inbox-query";

/** Rows per page. The API caps `page_size` at 100. */
export const PAGE_SIZE = 50;

/**
 * The list queries for the first `pageCount` pages of a filter. Page 1 has no
 * `page` param, so its query is the same one the inbox sent before paging.
 */
export function pageQueries(
  state: InboxState,
  pageCount: number,
): InboxListQuery[] {
  return Array.from({ length: pageCount }, (_, index) =>
    toListQuery(state, { page: index + 1, pageSize: PAGE_SIZE }),
  );
}

/**
 * Keeps the first occurrence of each id. Rows can move between pages while
 * the list changes, so a row must never render twice.
 */
export function uniqueById<T extends { id: string }>(
  records: readonly T[],
): T[] {
  const seen = new Set<string>();
  return records.filter((record) => {
    if (seen.has(record.id)) return false;
    seen.add(record.id);
    return true;
  });
}
