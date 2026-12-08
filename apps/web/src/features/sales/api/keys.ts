import { queryRoots } from "../../../shared/query-keys";

/** Query keys of the sales area, built on the shared `sales` root. */
export const salesKeys = {
  dayCloseLists: () => [...queryRoots.sales, "day-closes", "list"] as const,
  dayCloseList: (filters: object) =>
    [...salesKeys.dayCloseLists(), filters] as const,
  dayClose: (id: string) => [...queryRoots.sales, "day-close", id] as const,
  revisions: (id: string) =>
    [...queryRoots.sales, "day-close", id, "revisions"] as const,
  summary: () => [...queryRoots.sales, "day-closes", "summary"] as const,
  channels: () => [...queryRoots.sales, "channels"] as const,
  paymentMethods: () => [...queryRoots.sales, "payment-methods"] as const,
  mappings: (siteId: string) =>
    [...queryRoots.sales, "mappings", siteId] as const,
  sites: () => [...queryRoots.sales, "sites"] as const,
  people: () => [...queryRoots.sales, "people"] as const,
};
