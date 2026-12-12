import type {
  DiscrepancyHistoryEntry,
  DiscrepancyKind,
  DiscrepancySummary,
} from "@falak/core/api/generated";
import type { DiscrepancyRecord } from "@falak/web/features/discrepancies/api/types";
import { businessToday } from "@falak/web/features/discrepancies/model/inbox-query";
import { buildDiscrepancySeed } from "./discrepancy-fixtures";
import type { FalakMockOptions } from "./fetch-mock";
import { ALL_PERMISSIONS, MOCK_USER_SUBJECT } from "./fixtures";

const BASE_PATH = "/api/v1/discrepancies";
const ACTIONS = ["resolve", "dismiss", "reassign", "reschedule"];
const RESOLVABLE = "discrepancies.resolve";

/** Seeded per `installFalakApiMock` call: a new config object means a new story. */
let seededFor: FalakMockOptions | null = null;
let records: DiscrepancyRecord[] = [];
let historyById: Record<string, DiscrepancyHistoryEntry[]> = {};

function ensureSeeded(config: FalakMockOptions) {
  if (seededFor === config) return;
  seededFor = config;
  const seed = buildDiscrepancySeed(businessToday());
  records = seed.records;
  historyById = seed.history;
}

function json(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function error(status: number, code: string): Response {
  return json({ statusCode: status, error: code, message: code }, status);
}

function readBody(init?: RequestInit): Record<string, unknown> {
  try {
    if (typeof init?.body === "string" && init.body.trim()) {
      return JSON.parse(init.body) as Record<string, unknown>;
    }
  } catch {}
  return {};
}

function permissionsOf(config: FalakMockOptions): string[] {
  return config.permissions ?? ALL_PERMISSIONS;
}

/** The record as the API returns it: allowed actions depend on the caller. */
function view(
  record: DiscrepancyRecord,
  config: FalakMockOptions,
): DiscrepancyRecord {
  const canResolve = permissionsOf(config).includes(RESOLVABLE);
  const allowed = record.status === "open" && canResolve ? [...ACTIONS] : [];
  return structuredClone({ ...record, allowed_actions: allowed });
}

function dayOf(record: DiscrepancyRecord): string | null {
  return record.due_on ?? null;
}

function moduleNames(record: DiscrepancyRecord): string[] {
  return [...new Set(record.source_refs.map((ref) => ref.module))];
}

function matchesDue(
  record: DiscrepancyRecord,
  due: string,
  today: string,
): boolean {
  const day = dayOf(record);
  switch (due) {
    case "":
    case "all":
      return true;
    case "overdue":
      return record.status === "open" && day !== null && day < today;
    case "due_today":
      return day === today;
    case "upcoming":
      return day !== null && day > today;
    default:
      return day === due;
  }
}

function matchesText(record: DiscrepancyRecord, q: string): boolean {
  if (!q) return true;
  const haystack = [
    record.kind,
    record.expected,
    record.actual,
    record.difference,
    record.resolution_note ?? "",
    ...(record.ref_summaries ?? []).map((summary) => summary.label),
  ]
    .join(" ")
    .toLowerCase();
  return haystack.includes(q.toLowerCase());
}

function compareBy(sort: string) {
  return (a: DiscrepancyRecord, b: DiscrepancyRecord): number => {
    switch (sort) {
      case "newest":
        return b.detected_at.localeCompare(a.detected_at);
      case "due_asc": {
        const da = a.due_on ?? "9999-99-99";
        const db = b.due_on ?? "9999-99-99";
        return da.localeCompare(db);
      }
      case "difference_desc":
        return Math.abs(Number(b.difference)) - Math.abs(Number(a.difference));
      default:
        return a.detected_at.localeCompare(b.detected_at);
    }
  };
}

function listDiscrepancies(url: URL, config: FalakMockOptions): Response {
  const params = url.searchParams;
  const today = businessToday();
  const status = params.get("status") || "open";
  const kind = (params.get("kind") || "") as DiscrepancyKind | "";
  const siteId = params.get("site_id") || "";
  const module = params.get("module") || "";
  const assignee = params.get("assignee") || "";
  const due = params.get("due") || "";
  const q = (params.get("q") ?? "").trim();
  const sort = params.get("sort") || "oldest";
  const page = Math.max(1, Number.parseInt(params.get("page") ?? "1", 10) || 1);
  const pageSize = Math.min(
    100,
    Math.max(1, Number.parseInt(params.get("page_size") ?? "50", 10) || 50),
  );

  if (config.mode === "empty") {
    return json({ items: [], page, page_size: pageSize, total: 0 });
  }

  const matching = records
    .filter((record) => status === "all" || record.status === status)
    .filter((record) => !kind || record.kind === kind)
    .filter((record) => !siteId || record.site_id === siteId)
    .filter((record) => !module || moduleNames(record).includes(module))
    .filter((record) => !assignee || record.assignee_subject === assignee)
    .filter((record) => matchesDue(record, due, today))
    .filter((record) => matchesText(record, q))
    .sort(compareBy(sort));

  const start = (page - 1) * pageSize;
  return json({
    items: matching
      .slice(start, start + pageSize)
      .map((record) => view(record, config)),
    page,
    page_size: pageSize,
    total: matching.length,
  });
}

function summarize(): DiscrepancySummary {
  const today = businessToday();
  const open = records.filter((record) => record.status === "open");
  const byModule = new Map<string, number>();
  const bySite = new Map<string | null, number>();
  for (const record of open) {
    for (const module of moduleNames(record)) {
      byModule.set(module, (byModule.get(module) ?? 0) + 1);
    }
    const site = record.site_id ?? null;
    bySite.set(site, (bySite.get(site) ?? 0) + 1);
  }
  return {
    total_open: open.length,
    overdue_count: open.filter((record) => matchesDue(record, "overdue", today))
      .length,
    by_module: [...byModule].map(([module, open_count]) => ({
      module,
      open_count,
    })),
    by_site: [...bySite].map(([site_id, open_count]) => ({
      site_id,
      open_count,
    })),
  };
}

function findRecord(id: string): DiscrepancyRecord | undefined {
  return records.find((record) => record.id === id);
}

function appendHistory(
  record: DiscrepancyRecord,
  entry: Omit<DiscrepancyHistoryEntry, "id" | "org_id" | "discrepancy_id">,
) {
  const list = historyById[record.id] ?? [];
  list.push({
    id: `${record.id.slice(0, 35)}${list.length + 1}`,
    org_id: record.org_id,
    discrepancy_id: record.id,
    ...entry,
  });
  historyById[record.id] = list;
}

function replaceRecord(next: DiscrepancyRecord): DiscrepancyRecord {
  records = records.map((record) => (record.id === next.id ? next : record));
  return next;
}

function updateRecord(
  record: DiscrepancyRecord,
  body: Record<string, unknown>,
): Response {
  if (record.status !== "open") {
    return error(409, "discrepancy_already_closed");
  }
  const now = new Date().toISOString();
  const next: DiscrepancyRecord = { ...record, updated_at: now };
  const changedAssignee =
    body.clear_assignee === true ||
    (typeof body.assignee_subject === "string" &&
      body.assignee_subject !== record.assignee_subject);
  const changedRole =
    typeof body.assigned_role === "string" &&
    body.assigned_role !== record.assigned_role;
  if (body.clear_assignee === true) next.assignee_subject = null;
  else if (typeof body.assignee_subject === "string") {
    next.assignee_subject = body.assignee_subject;
  }
  if (typeof body.assigned_role === "string") {
    next.assigned_role = body.assigned_role;
  }
  const changedDue =
    body.clear_due_on === true ||
    (typeof body.due_on === "string" && body.due_on !== record.due_on);
  if (body.clear_due_on === true) next.due_on = null;
  else if (typeof body.due_on === "string") next.due_on = body.due_on;

  if (changedAssignee || changedRole) {
    appendHistory(record, {
      event_kind: "reassigned",
      actor_subject: MOCK_USER_SUBJECT,
      previous_assigned_role: record.assigned_role,
      new_assigned_role: next.assigned_role,
      previous_assignee_subject: record.assignee_subject ?? null,
      new_assignee_subject: next.assignee_subject ?? null,
      created_at: now,
    });
  }
  if (changedDue) {
    appendHistory(record, {
      event_kind: "due_on_changed",
      actor_subject: MOCK_USER_SUBJECT,
      previous_due_on: record.due_on ?? null,
      new_due_on: next.due_on ?? null,
      created_at: now,
    });
  }
  return json(replaceRecord(next));
}

function closeRecord(
  record: DiscrepancyRecord,
  close: {
    status: "resolved" | "dismissed";
    resolution_kind: string;
    note: string | null;
    resulting_refs?: DiscrepancyRecord["resulting_refs"];
  },
): Response {
  if (record.status !== "open") {
    return error(409, "discrepancy_already_closed");
  }
  const now = new Date().toISOString();
  const next: DiscrepancyRecord = {
    ...record,
    status: close.status,
    resolution_kind: close.resolution_kind,
    resolution_note: close.note,
    resolved_by_subject: MOCK_USER_SUBJECT,
    resolved_at: now,
    updated_at: now,
    resulting_refs: close.resulting_refs ?? record.resulting_refs,
  };
  appendHistory(record, {
    event_kind: close.status === "dismissed" ? "dismissed" : "resolved",
    actor_subject: MOCK_USER_SUBJECT,
    resolution_kind: close.resolution_kind,
    note: close.note,
    created_at: now,
  });
  return json(replaceRecord(next));
}

/** Serves `/api/v1/discrepancies` from the in-memory seed. */
export function handleDiscrepancyRequest(
  url: URL,
  init: RequestInit | undefined,
  config: FalakMockOptions,
): Response {
  ensureSeeded(config);
  const method = (init?.method ?? "GET").toUpperCase();
  const rest = url.pathname.slice(BASE_PATH.length);
  const parts = rest.split("/").filter(Boolean);

  if (parts.length === 0 && method === "GET") {
    return listDiscrepancies(url, config);
  }
  if (parts.length === 1 && parts[0] === "summary" && method === "GET") {
    return json(summarize());
  }
  if (
    parts.length === 1 &&
    parts[0] === "unit-conversions" &&
    method === "GET"
  ) {
    return json({ items: [] });
  }

  const [id, action] = parts;
  const record = id ? findRecord(id) : undefined;
  if (!id || !record) return error(404, "discrepancy_not_found");

  if (parts.length === 1) {
    if (method === "GET") return json(view(record, config));
    if (method === "PATCH") {
      return updateRecord(record, readBody(init));
    }
  }
  if (parts.length === 2 && action === "history" && method === "GET") {
    return json({ items: historyById[record.id] ?? [] });
  }
  if (parts.length === 2 && action === "resolve" && method === "POST") {
    const body = readBody(init);
    if (typeof body.resolution_kind !== "string") {
      return error(400, "discrepancy_resolution_kind_required");
    }
    return closeRecord(record, {
      status: "resolved",
      resolution_kind: body.resolution_kind,
      note:
        typeof body.resolution_note === "string" ? body.resolution_note : null,
      resulting_refs: Array.isArray(body.resulting_refs)
        ? (body.resulting_refs as DiscrepancyRecord["resulting_refs"])
        : undefined,
    });
  }
  if (parts.length === 2 && action === "dismiss" && method === "POST") {
    const body = readBody(init);
    const reason = typeof body.reason === "string" ? body.reason : "";
    return closeRecord(record, {
      status: "dismissed",
      resolution_kind: "dismissed",
      note: reason,
    });
  }
  return error(405, "method_not_allowed");
}
