import { queryRoots } from "../../../shared/query-keys";
import type { InboxListQuery } from "../model/inbox-query";

/** Query keys for the discrepancy inbox, rooted under `queryRoots.discrepancies`. */
const root = queryRoots.discrepancies;

export const discrepancyKeys = {
  all: root,
  /** Prefix of every list query, for list invalidation. */
  lists: () => [...root, "list"] as const,
  list: (query: InboxListQuery) => [...root, "list", query] as const,
  summary: () => [...root, "summary"] as const,
  members: () => [...root, "members"] as const,
  detail: (id: string) => [...root, "detail", id] as const,
  history: (id: string) => [...root, "history", id] as const,
};
