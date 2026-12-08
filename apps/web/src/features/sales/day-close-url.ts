import type { DayCloseListFilters } from "./api/day-closes";

/** Readable list state in the URL: `?site=<id>&status=open&from=2026-12-01&open=<id>`. */
export type DayCloseUrlState = DayCloseListFilters & { open: string };

const STATUSES = ["open", "closed"] as const;
const DATE = /^\d{4}-\d{2}-\d{2}$/;

function readDate(value: string | null): string {
  return value && DATE.test(value) ? value : "";
}

/** Reads the list state; unknown or malformed values fall back to "no filter". */
export function dayCloseStateFromSearch(
  params: URLSearchParams,
): DayCloseUrlState {
  const status = params.get("status");
  const from = readDate(params.get("from"));
  const to = readDate(params.get("to"));
  return {
    siteId: params.get("site") ?? "",
    status: STATUSES.includes(status as (typeof STATUSES)[number])
      ? (status as "open" | "closed")
      : "",
    // A range that ends before it starts is read as empty, not as a query that can never match.
    from: from && to && from > to ? "" : from,
    to: from && to && from > to ? "" : to,
    search: (params.get("q") ?? "").slice(0, 200),
    open: params.get("open") ?? "",
  };
}

/** Writes only the set values; defaults stay out of the URL. */
export function dayCloseSearchFromState(state: DayCloseUrlState): string {
  const params = new URLSearchParams();
  if (state.siteId) params.set("site", state.siteId);
  if (state.status) params.set("status", state.status);
  if (state.from) params.set("from", state.from);
  if (state.to) params.set("to", state.to);
  if (state.search.trim()) params.set("q", state.search.trim());
  if (state.open) params.set("open", state.open);
  const text = params.toString();
  return text === "" ? "" : `?${text}`;
}

/** Count of filters the sheet holds (search is in the search field, not counted). */
export function activeFilterCount(state: DayCloseUrlState): number {
  return [state.siteId, state.status, state.from, state.to].filter(Boolean)
    .length;
}
