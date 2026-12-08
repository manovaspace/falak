import { queryRoots } from "../../../../shared/query-keys";
import type { RegisterFilters } from "../model/register-query";

/**
 * Cheque query keys. Every key starts with the `cheques` root, so a later
 * cheque screen invalidates the whole area after a write.
 */
export const chequeKeys = {
  lists: () => [...queryRoots.cheques, "list"] as const,
  list: (filters: RegisterFilters) =>
    [...queryRoots.cheques, "list", filters] as const,
  picker: (direction: string, status: string) =>
    [...queryRoots.cheques, "picker", direction, status] as const,
  detail: (id: string) => [...queryRoots.cheques, "detail", id] as const,
  events: (id: string) => [...queryRoots.cheques, "events", id] as const,
  booksLists: () => [...queryRoots.cheques, "books", "list"] as const,
  booksList: (filters: { moneyAccountId?: string; status?: string }) =>
    [...queryRoots.cheques, "books", "list", filters] as const,
  bookDetail: (id: string) =>
    [...queryRoots.cheques, "books", "detail", id] as const,
  calendar: (query: Record<string, string | undefined>) =>
    [...queryRoots.cheques, "calendar", query] as const,
  reminders: (siteId?: string) =>
    [...queryRoots.cheques, "reminders", siteId ?? ""] as const,
  sites: () => [...queryRoots.cheques, "sites"] as const,
};
