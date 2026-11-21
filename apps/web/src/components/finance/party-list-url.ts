/** Status filter of the finance account and provider lists. "all" keeps inactive rows findable. */
export const PARTY_STATUS_FILTERS = ["all", "active", "inactive"] as const;
export type PartyStatusFilter = (typeof PARTY_STATUS_FILTERS)[number];

/** URL-backed list state shared by the accounts and providers pages. */
export type PartyListUrlState = {
  /** Server search text, trimmed. */
  q: string;
  status: PartyStatusFilter;
  /** Id of the row whose detail sheet is open, or null. */
  open: string | null;
};

export function partyStatusFromParam(value: string | null): PartyStatusFilter {
  return value === "active" || value === "inactive" ? value : "all";
}

/** Reads `q`, `status` and `open` from a query string; anything unknown falls back to the default. */
export function partyListStateFromSearch(search: string): PartyListUrlState {
  const params = new URLSearchParams(search);
  return {
    q: (params.get("q") ?? "").trim(),
    status: partyStatusFromParam(params.get("status")),
    open: params.get("open")?.trim() || null,
  };
}

/**
 * Writes the state into `current` and returns the result. Defaults are removed
 * from the URL, and params this page does not own are kept.
 */
export function partyListSearch(
  state: PartyListUrlState,
  current: URLSearchParams = new URLSearchParams(),
): URLSearchParams {
  const params = new URLSearchParams(current);
  setOrDelete(params, "q", state.q.trim());
  setOrDelete(params, "status", state.status === "all" ? "" : state.status);
  setOrDelete(params, "open", state.open ?? "");
  return params;
}

function setOrDelete(params: URLSearchParams, key: string, value: string) {
  if (value) params.set(key, value);
  else params.delete(key);
}

/**
 * Client-side status filter. The list is always requested with inactive rows,
 * so "inactive" and "active" are applied here, not on the server.
 */
export function filterPartyRowsByStatus<T extends { isActive: boolean }>(
  rows: readonly T[],
  status: PartyStatusFilter,
): T[] {
  if (status === "active") return rows.filter((row) => row.isActive);
  if (status === "inactive") return rows.filter((row) => !row.isActive);
  return [...rows];
}
