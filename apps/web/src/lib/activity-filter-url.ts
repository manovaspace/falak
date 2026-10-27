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

const DATE_PATTERN = /^\d{4}-\d{2}-\d{2}$/;

function parseType(value: string | null): ActivityFilter["type"] {
  return ACTION_TYPES.find((type) => type === value) ?? ALL_FILTER_VALUE;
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
  const from = parseDate(params.get("from"));
  let to: string | undefined;
  if (from) {
    const parsedTo = parseDate(params.get("to"));
    if (parsedTo) to = parsedTo < from ? from : parsedTo;
  }

  return {
    filter: {
      type: parseType(params.get("type")),
      categoryId: params.get("cat") || ALL_FILTER_VALUE,
      itemIds: parseItemIds(params.get("items")),
      userId: params.get("user") || ALL_FILTER_VALUE,
    },
    dateRange: { from, to },
  };
}

export function serializeActivityQuery(query: ActivityQuery): string {
  const { filter, dateRange } = query;
  const params = new URLSearchParams();

  if (filter.type !== defaultActivityFilter.type) {
    params.set("type", filter.type);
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
  if (dateRange.from) {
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
