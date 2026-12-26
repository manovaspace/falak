import type {
  ChequeDirection,
  ChequeStatus,
  ListChequesData,
} from "@falak/core/api/generated";

/** Status values of an issued cheque (flow spec: finance/cheques-register). */
export const ISSUED_STATUSES = [
  "drafted",
  "registered",
  "delivered",
  "cleared",
  "bounced",
  "cancelled",
  "returned",
] as const satisfies readonly ChequeStatus[];

/** Status values of a received cheque (flow spec: finance/cheques-register). */
export const RECEIVED_STATUSES = [
  "received",
  "confirmed",
  "deposited",
  "cleared",
  "bounced",
  "transferred",
  "returned",
] as const satisfies readonly ChequeStatus[];

/** Owner decision 2026-12-08, question 1: the Issued tab opens first. */
export const DEFAULT_DIRECTION: ChequeDirection = "issued";

/** Owner decision 2026-12-08, question 2: the status filter starts at All. */
export const ALL_STATUSES = "all" as const;
export type StatusFilter = ChequeStatus | typeof ALL_STATUSES;

export const CHEQUE_PAGE_SIZE = 50;

export type ChequeSort = NonNullable<ListChequesData["query"]>["sort"];
export const DEFAULT_CHEQUE_SORT: NonNullable<ChequeSort> = "due_asc";

export const CHEQUE_SORT_OPTIONS = [
  "due_asc",
  "due_desc",
  "amount_desc",
  "amount_asc",
  "newest",
  "oldest",
] as const satisfies readonly NonNullable<ChequeSort>[];

export type RegisterFilters = {
  direction: ChequeDirection;
  status: StatusFilter;
  moneyAccountId: string | null;
  dueFrom: string | null;
  dueTo: string | null;
  /** Set by a deep link `?book=<id>` from a cheque book sheet. */
  bookId: string | null;
  search: string;
  sort: NonNullable<ChequeSort>;
  /** When false (default), unused blank cheque-book leaves are hidden from the issued list. */
  showBlankLeaves: boolean;
};

export const DEFAULT_FILTERS: RegisterFilters = {
  direction: DEFAULT_DIRECTION,
  status: ALL_STATUSES,
  moneyAccountId: null,
  dueFrom: null,
  dueTo: null,
  bookId: null,
  search: "",
  sort: DEFAULT_CHEQUE_SORT,
  showBlankLeaves: false,
};

/** Whether the blank-leaf visibility toggle applies to the current register view. */
export function blankLeavesToggleApplies(
  filters: Pick<RegisterFilters, "direction" | "status" | "bookId">,
): boolean {
  return (
    filters.direction === "issued" &&
    filters.status !== "drafted" &&
    filters.bookId === null
  );
}

/** The statuses the filter offers for one direction. */
export function statusesFor(
  direction: ChequeDirection,
): readonly ChequeStatus[] {
  return direction === "received" ? RECEIVED_STATUSES : ISSUED_STATUSES;
}

/**
 * Switches the tab. A status filter that the new direction does not have
 * falls back to All statuses; a valid one stays.
 */
export function switchDirection(
  filters: RegisterFilters,
  direction: ChequeDirection,
): RegisterFilters {
  if (direction === filters.direction) return filters;
  const keepStatus =
    filters.status !== ALL_STATUSES &&
    statusesFor(direction).includes(filters.status);
  return {
    ...filters,
    direction,
    status: keepStatus ? filters.status : ALL_STATUSES,
  };
}

/**
 * Query parameters for one page. An All statuses filter sends no `status`
 * parameter at all; the API then returns every status of the direction.
 */
export function listQuery(
  filters: RegisterFilters,
  page: number,
  pageSize: number = CHEQUE_PAGE_SIZE,
): NonNullable<ListChequesData["query"]> {
  const trimmedSearch = filters.search.trim();
  return {
    page,
    page_size: pageSize,
    direction: filters.direction,
    ...(filters.status !== ALL_STATUSES ? { status: filters.status } : {}),
    ...(filters.moneyAccountId
      ? { money_account_id: filters.moneyAccountId }
      : {}),
    ...(filters.bookId ? { cheque_book_id: filters.bookId } : {}),
    ...(filters.dueFrom ? { due_from: filters.dueFrom } : {}),
    ...(filters.dueTo ? { due_to: filters.dueTo } : {}),
    ...(trimmedSearch ? { q: trimmedSearch } : {}),
    ...(filters.sort !== DEFAULT_CHEQUE_SORT ? { sort: filters.sort } : {}),
    ...(blankLeavesToggleApplies(filters) && !filters.showBlankLeaves
      ? { exclude_blank: true }
      : {}),
  };
}

/** Every filter back to its default. The tab (direction) stays. */
export function clearFilters(filters: RegisterFilters): RegisterFilters {
  return {
    ...filters,
    status: ALL_STATUSES,
    moneyAccountId: null,
    dueFrom: null,
    dueTo: null,
    bookId: null,
    search: "",
    sort: DEFAULT_CHEQUE_SORT,
    showBlankLeaves: false,
  };
}

/** How many filters narrow the list. The direction is the tab, not a filter. */
export function activeFilterCount(filters: RegisterFilters): number {
  return [
    filters.status !== ALL_STATUSES,
    filters.moneyAccountId !== null,
    filters.dueFrom !== null,
    filters.dueTo !== null,
    filters.bookId !== null,
    filters.search.trim().length > 0,
    filters.sort !== DEFAULT_CHEQUE_SORT,
    blankLeavesToggleApplies(filters) && filters.showBlankLeaves,
  ].filter(Boolean).length;
}

const ISO_DATE_RE = /^\d{4}-\d{2}-\d{2}$/;

function parseIsoDateParam(value: string | null): string | null {
  const trimmed = value?.trim() ?? "";
  return ISO_DATE_RE.test(trimmed) ? trimmed : null;
}

/**
 * Reads register tab and filters from a URL query string. Unknown or
 * direction-mismatched values fall back to the defaults.
 */
export function registerFiltersFromSearch(search: string): RegisterFilters {
  const params = new URLSearchParams(search);
  const rawDirection = params.get("direction")?.trim().toLowerCase();
  const direction: ChequeDirection =
    rawDirection === "received" ? "received" : DEFAULT_DIRECTION;

  const rawStatus = params.get("status")?.trim().toLowerCase() ?? "";
  const allowedStatuses = statusesFor(direction);
  const status: StatusFilter = allowedStatuses.includes(
    rawStatus as ChequeStatus,
  )
    ? (rawStatus as ChequeStatus)
    : ALL_STATUSES;

  const rawSort = params.get("sort")?.trim().toLowerCase() ?? "";
  const sort: NonNullable<ChequeSort> = CHEQUE_SORT_OPTIONS.includes(
    rawSort as NonNullable<ChequeSort>,
  )
    ? (rawSort as NonNullable<ChequeSort>)
    : DEFAULT_CHEQUE_SORT;

  const rawShowBlank = params.get("show_blank")?.trim().toLowerCase() ?? "";
  const showBlankLeaves = rawShowBlank === "1" || rawShowBlank === "true";

  return {
    direction,
    status,
    moneyAccountId: params.get("account")?.trim() || null,
    dueFrom: parseIsoDateParam(params.get("due_from")),
    dueTo: parseIsoDateParam(params.get("due_to")),
    bookId: params.get("book")?.trim() || null,
    search: (params.get("q") ?? "").trim(),
    sort,
    showBlankLeaves,
  };
}

/**
 * Encodes register tab and filters as URL query params, omitting defaults so
 * the base route stays clean. Preserves `?open=` when supplied.
 */
export function registerFiltersToSearch(
  filters: RegisterFilters,
  openId?: string | null,
): URLSearchParams {
  const params = new URLSearchParams();
  if (filters.direction !== DEFAULT_DIRECTION) {
    params.set("direction", filters.direction);
  }
  if (filters.status !== ALL_STATUSES) {
    params.set("status", filters.status);
  }
  if (filters.moneyAccountId) {
    params.set("account", filters.moneyAccountId);
  }
  if (filters.bookId) {
    params.set("book", filters.bookId);
  }
  if (filters.dueFrom) {
    params.set("due_from", filters.dueFrom);
  }
  if (filters.dueTo) {
    params.set("due_to", filters.dueTo);
  }
  const trimmedSearch = filters.search.trim();
  if (trimmedSearch) {
    params.set("q", trimmedSearch);
  }
  if (filters.sort !== DEFAULT_CHEQUE_SORT) {
    params.set("sort", filters.sort);
  }
  if (filters.showBlankLeaves && blankLeavesToggleApplies(filters)) {
    params.set("show_blank", "1");
  }
  const trimmedOpen = openId?.trim();
  if (trimmedOpen) {
    params.set("open", trimmedOpen);
  }
  return params;
}
