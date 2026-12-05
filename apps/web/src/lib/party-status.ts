/** Status filter of the finance account and provider lists. "all" keeps inactive rows findable. */
export const PARTY_STATUS_FILTERS = ["all", "active", "inactive"] as const;
export type PartyStatusFilter = (typeof PARTY_STATUS_FILTERS)[number];
