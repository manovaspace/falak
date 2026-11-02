import type { DateRange } from "./date-filter";
import {
  type ActionType,
  type ActivityFilter,
  ALL_FILTER_VALUE,
  defaultActivityFilter,
} from "./store";

export type ActivityQuery = {
  filter: ActivityFilter;
  dateRange: DateRange;
};

const ACTION_TYPES: readonly ActionType[] = [
  "receive",
  "transfer",
  "waste",
  "consume",
  "adjust",
];

/** Every query key the history filters own; callers clear these before rewriting. */
export const ACTIVITY_QUERY_KEYS = [
  "type",
  "cat",
  "items",
  "user",
  "loc",
  "reason",
  "range",
  "from",
  "to",
] as const;

const DATE_PATTERN = /^\d{4}-\d{2}-\d{2}$/;

/** Reads `type=waste,consume`; unknown names are dropped, repeats collapse. */
function parseTypes(value: string | null): ActionType[] {
  if (!value) return [];
  const types: ActionType[] = [];
  for (const segment of value.split(",")) {
    const type = ACTION_TYPES.find((candidate) => candidate === segment);
    if (type && !types.includes(type)) types.push(type);
  }
  return types;
}

function parseDate(value: string | null): string {
  return value && DATE_PATTERN.test(value) ? value : "";
}

function parseItemIds(value: string | null): string[] {
  if (!value) return [];
  const ids: string[] = [];
  for (const segment of value.split(",")) {
    if (segment === "") continue;
    let id: string;
    try {
      id = decodeURIComponent(segment);
    } catch {
      continue;
    }
    if (id !== "" && !ids.includes(id)) ids.push(id);
  }
  return ids;
}

export function parseActivityQuery(params: URLSearchParams): ActivityQuery {
  const all = params.get("range") === "all";
  const from = all ? "" : parseDate(params.get("from"));
  let to: string | undefined;
  if (from) {
    const parsedTo = parseDate(params.get("to"));
    // biome-ignore lint/complexity/useMathMinMax: ISO date strings, not numbers.
    if (parsedTo) to = parsedTo < from ? from : parsedTo;
  }

  return {
    filter: {
      types: parseTypes(params.get("type")),
      categoryId: params.get("cat") || ALL_FILTER_VALUE,
      itemIds: parseItemIds(params.get("items")),
      userId: params.get("user") || ALL_FILTER_VALUE,
      locationId: params.get("loc") || ALL_FILTER_VALUE,
      reasonId: params.get("reason") || ALL_FILTER_VALUE,
    },
    dateRange: all ? { from: "", all: true } : { from, to },
  };
}

export function serializeActivityQuery(query: ActivityQuery): string {
  const { filter, dateRange } = query;
  const params = new URLSearchParams();

  if (filter.types.length > 0) {
    params.set("type", filter.types.join(","));
  }
  if (filter.categoryId && filter.categoryId !== ALL_FILTER_VALUE) {
    params.set("cat", filter.categoryId);
  }
  if (filter.itemIds.length > 0) {
    params.set("items", filter.itemIds.map(encodeURIComponent).join(","));
  }
  if (filter.userId !== defaultActivityFilter.userId) {
    params.set("user", filter.userId);
  }
  if (filter.locationId && filter.locationId !== ALL_FILTER_VALUE) {
    params.set("loc", filter.locationId);
  }
  if (filter.reasonId && filter.reasonId !== ALL_FILTER_VALUE) {
    params.set("reason", filter.reasonId);
  }
  if (dateRange.all) {
    params.set("range", "all");
  } else if (dateRange.from) {
    params.set("from", dateRange.from);
    if (dateRange.to) params.set("to", dateRange.to);
  }

  return params.toString();
}

export function dropUnknownItemIds(
  ids: string[],
  items: { id: string }[],
): string[] {
  const known = new Set(items.map((item) => item.id));
  return ids.filter((id) => known.has(id));
}
