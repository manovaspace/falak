import type {
  DiscrepancyKind,
  ListDiscrepanciesData,
} from "@falak/core/api/generated";
import { BUSINESS_TIME_ZONE } from "../../../shared/format-date";
import { isDiscrepancyKind } from "./kinds";

/** Query parameters the discrepancy list endpoint accepts. */
export type InboxListQuery = NonNullable<ListDiscrepanciesData["query"]>;

export const inboxStatuses = ["open", "resolved", "dismissed", "all"] as const;
export type InboxStatus = (typeof inboxStatuses)[number];

export const inboxSorts = [
  "oldest",
  "newest",
  "due_asc",
  "difference_desc",
] as const;
export type InboxSort = (typeof inboxSorts)[number];

/** Due presets the API understands; a `YYYY-MM-DD` civil date is also allowed. */
export const inboxDuePresets = [
  "overdue",
  "due_today",
  "upcoming",
  "all",
] as const;
export type InboxDuePreset = (typeof inboxDuePresets)[number];
export type InboxDue = InboxDuePreset | `${number}-${number}-${number}`;

/** Longest search text the list accepts. */
export const INBOX_SEARCH_MAX_LENGTH = 200;

/**
 * The inbox filter state. Field names are camelCase; URL names are readable
 * slugs (`site`, not `site_id`). `open` is the id of the record whose detail
 * sheet is open (`?open=<id>`).
 */
export type InboxState = {
  status: InboxStatus;
  sort: InboxSort;
  kind: DiscrepancyKind | null;
  siteId: string | null;
  module: string | null;
  assignee: string | null;
  due: InboxDue;
  q: string;
  open: string | null;
};

/** The inbox with no filters: open items, oldest first. */
export const defaultInboxState: InboxState = {
  status: "open",
  sort: "oldest",
  kind: null,
  siteId: null,
  module: null,
  assignee: null,
  due: "all",
  q: "",
  open: null,
};

const UUID_PATTERN =
  /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;
const MODULE_PATTERN = /^[a-z][a-z_]{0,63}$/;
const ASSIGNEE_MAX_LENGTH = 200;

function oneOf<T extends string>(
  options: readonly T[],
  value: string,
  fallback: T,
): T {
  return (options as readonly string[]).includes(value)
    ? (value as T)
    : fallback;
}

/** True for a real calendar date written as `YYYY-MM-DD`. */
export function isIsoDate(
  value: string,
): value is `${number}-${number}-${number}` {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(value)) return false;
  const parsed = new Date(`${value}T00:00:00Z`);
  return (
    !Number.isNaN(parsed.getTime()) &&
    parsed.toISOString().slice(0, 10) === value
  );
}

/**
 * Reads the inbox state from URL search params. Unknown or malformed values
 * fall back to the default for that field, so a stale link still loads.
 */
export function parseInboxState(
  params: Pick<URLSearchParams, "get">,
): InboxState {
  const read = (key: string) => params.get(key)?.trim() ?? "";
  const siteValue = read("site");
  const dueValue = read("due");
  const openValue = read("open");
  const kindValue = read("kind");
  const moduleValue = read("module");
  const assigneeValue = read("assignee");
  return {
    status: oneOf(inboxStatuses, read("status"), defaultInboxState.status),
    sort: oneOf(inboxSorts, read("sort"), defaultInboxState.sort),
    kind: isDiscrepancyKind(kindValue) ? kindValue : null,
    siteId: UUID_PATTERN.test(siteValue) ? siteValue : null,
    module: MODULE_PATTERN.test(moduleValue) ? moduleValue : null,
    assignee: assigneeValue
      ? assigneeValue.slice(0, ASSIGNEE_MAX_LENGTH)
      : null,
    due:
      (inboxDuePresets as readonly string[]).includes(dueValue) ||
      isIsoDate(dueValue)
        ? (dueValue as InboxDue)
        : defaultInboxState.due,
    q: read("q").slice(0, INBOX_SEARCH_MAX_LENGTH),
    open: UUID_PATTERN.test(openValue) ? openValue : null,
  };
}

/**
 * Writes the inbox state as URL search params. A value equal to its default
 * is left out, so the default inbox has no params at all.
 */
export function buildInboxSearchParams(state: InboxState): URLSearchParams {
  const params = new URLSearchParams();
  if (state.status !== defaultInboxState.status) {
    params.set("status", state.status);
  }
  if (state.sort !== defaultInboxState.sort) params.set("sort", state.sort);
  if (state.kind) params.set("kind", state.kind);
  if (state.siteId) params.set("site", state.siteId);
  if (state.module) params.set("module", state.module);
  if (state.assignee) params.set("assignee", state.assignee);
  if (state.due !== defaultInboxState.due) params.set("due", state.due);
  if (state.q) params.set("q", state.q);
  if (state.open) params.set("open", state.open);
  return params;
}

/**
 * The list request for a filter state. `status` and `sort` are always sent;
 * other filters only when set. `page` is sent from 2 on and `page_size` only
 * when given, so the server defaults apply otherwise.
 */
export function toListQuery(
  state: InboxState,
  paging: { page?: number; pageSize?: number } = {},
): InboxListQuery {
  const query: InboxListQuery = { status: state.status, sort: state.sort };
  if (state.kind) query.kind = state.kind;
  if (state.siteId) query.site_id = state.siteId;
  if (state.module) query.module = state.module;
  if (state.assignee) query.assignee = state.assignee;
  if (state.due !== "all") query.due = state.due;
  if (state.q) query.q = state.q;
  if (paging.page !== undefined && paging.page > 1) query.page = paging.page;
  if (paging.pageSize !== undefined) query.page_size = paging.pageSize;
  return query;
}

const businessDayFormat = new Intl.DateTimeFormat("en-CA", {
  timeZone: BUSINESS_TIME_ZONE,
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
});

/** Today's civil date (`YYYY-MM-DD`) in the business time zone (Asia/Tehran). */
export function businessToday(now: Date = new Date()): string {
  return businessDayFormat.format(now);
}

/**
 * True when a due date is before `today`. Both are `YYYY-MM-DD`, so a string
 * comparison is a date comparison. A due date equal to today is not overdue.
 */
export function isOverdue(
  dueOn: string | null | undefined,
  today: string,
): boolean {
  return typeof dueOn === "string" && dueOn !== "" && dueOn < today;
}
