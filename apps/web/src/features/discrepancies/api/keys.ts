import type { InboxListQuery } from "../model/inbox-query";

/**
 * Query keys for the discrepancy inbox. The root is local to this feature; it
 * moves to `queryRoots` in shared/query-keys.ts when that file is next changed.
 */
const root = ["discrepancies"] as const;

export const discrepancyKeys = {
  all: root,
  /** Prefix of every list query, for list invalidation. */
  lists: () => [...root, "list"] as const,
  list: (query: InboxListQuery) => [...root, "list", query] as const,
  summary: () => [...root, "summary"] as const,
  detail: (id: string) => [...root, "detail", id] as const,
  history: (id: string) => [...root, "history", id] as const,
};
