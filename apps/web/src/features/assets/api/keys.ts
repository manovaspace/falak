import { queryRoots } from "../../../shared/query-keys";

export type AssetListKeyFilters = {
  siteId?: string;
  classId?: string;
  status?: string;
};

export const assetKeys = {
  all: queryRoots.assets,
  list: (filters: AssetListKeyFilters) =>
    [...queryRoots.assets, "list", filters] as const,
  detail: (id: string) => [...queryRoots.assets, "detail", id] as const,
  links: (id: string) => [...queryRoots.assets, "links", id] as const,
  events: (id: string) => [...queryRoots.assets, "events", id] as const,
  revisions: (id: string) => [...queryRoots.assets, "revisions", id] as const,
  classes: (includeInactive: boolean) =>
    [...queryRoots.assets, "classes", includeInactive] as const,
  drafts: () => [...queryRoots.assets, "drafts"] as const,
  reminders: (withinDays: number) =>
    [...queryRoots.assets, "reminders", withinDays] as const,
  counts: (siteId?: string) =>
    [...queryRoots.assets, "counts", siteId ?? ""] as const,
  countDetail: (id: string) => [...queryRoots.assets, "count", id] as const,
};
