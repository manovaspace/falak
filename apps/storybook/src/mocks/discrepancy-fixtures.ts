import type {
  DiscrepancyHistoryEntry,
  DiscrepancyKind,
} from "@falak/core/api/generated";
import type {
  DiscrepancyRecord,
  DiscrepancyRefSummary,
} from "@falak/web/features/discrepancies/api/types";
import { MOCK_ORG_ID, MOCK_SITES, MOCK_USER_SUBJECT } from "./fixtures";

export const DISCREPANCY_OVERDUE_ID = "dddddddd-dddd-4ddd-8ddd-ddddddddd001";
export const DISCREPANCY_DUE_TODAY_ID = "dddddddd-dddd-4ddd-8ddd-ddddddddd002";
export const DISCREPANCY_RESOLVED_ID = "dddddddd-dddd-4ddd-8ddd-ddddddddd003";
export const DISCREPANCY_DISMISSED_ID = "dddddddd-dddd-4ddd-8ddd-ddddddddd004";
export const DISCREPANCY_SELF_CLOSED_ID =
  "dddddddd-dddd-4ddd-8ddd-ddddddddd005";
export const DISCREPANCY_CASH_ID = "dddddddd-dddd-4ddd-8ddd-ddddddddd006";

const SITE_A = MOCK_SITES[0]?.id ?? null;
const SITE_B = MOCK_SITES[1]?.id ?? null;
const STAFF_SUBJECT = "usr-story-staff-2";

/** Civil date `YYYY-MM-DD` shifted by `days`; the date is the business day. */
export function shiftDay(day: string, days: number): string {
  const parsed = new Date(`${day}T00:00:00Z`);
  parsed.setUTCDate(parsed.getUTCDate() + days);
  return parsed.toISOString().slice(0, 10);
}

/** An ISO timestamp at 08:00 UTC on `day` shifted by `days`. */
function stampOn(day: string, days: number): string {
  return `${shiftDay(day, days)}T08:00:00Z`;
}

function ref(module: string, type: string, id: string) {
  return { module, type, id };
}

function summary(
  source: { module: string; type: string; id: string },
  label: string,
  accessible: boolean,
  path?: string,
): DiscrepancyRefSummary {
  return accessible
    ? { ref: source, accessible, label, path }
    : { ref: source, accessible, label };
}

export type DiscrepancySeed = {
  records: DiscrepancyRecord[];
  history: Record<string, DiscrepancyHistoryEntry[]>;
};

/** Fixed discrepancies. Dates are relative to `today`, so overdue stays overdue. */
export function buildDiscrepancySeed(today: string): DiscrepancySeed {
  const countRef = ref(
    "inventory",
    "count",
    "eeeeeeee-0000-4000-8000-000000000001",
  );
  const transactionRef = ref(
    "finance",
    "transaction",
    "99999999-9999-4999-8999-999999999901",
  );
  const maskedRef = ref(
    "finance",
    "payment",
    "eeeeeeee-0000-4000-8000-000000000009",
  );
  const movementRef = ref(
    "inventory",
    "movement",
    "eeeeeeee-0000-4000-8000-000000000002",
  );
  const entryRef = ref(
    "finance",
    "entry",
    "eeeeeeee-0000-4000-8000-000000000003",
  );
  const dayCloseRef = ref(
    "finance",
    "day_close",
    "eeeeeeee-0000-4000-8000-000000000004",
  );

  const base = (
    id: string,
    kind: DiscrepancyKind,
    fields: Partial<DiscrepancyRecord> & Pick<DiscrepancyRecord, "source_refs">,
  ): DiscrepancyRecord => ({
    id,
    org_id: MOCK_ORG_ID,
    site_id: SITE_A,
    kind,
    status: "open",
    expected: "0",
    actual: "0",
    difference: "0",
    unit: "IRR",
    detected_at: stampOn(today, -10),
    assigned_role: "supervisor",
    assignee_subject: null,
    due_on: null,
    resolution_kind: null,
    resolution_note: null,
    resolved_by_subject: null,
    resolved_at: null,
    resulting_refs: [],
    ref_summaries: [],
    allowed_actions: ["resolve", "dismiss", "reassign", "reschedule"],
    created_at: stampOn(today, -10),
    updated_at: stampOn(today, -10),
    ...fields,
  });

  const overdue = base(DISCREPANCY_OVERDUE_ID, "quantity_short", {
    site_id: SITE_A,
    expected: "12.500",
    actual: "10.000",
    difference: "-2.500",
    unit: "kg",
    assigned_role: "supervisor",
    assignee_subject: STAFF_SUBJECT,
    due_on: shiftDay(today, -3),
    source_refs: [countRef],
    ref_summaries: [
      summary(countRef, "شمارش انبار مرکزی", true, "/inventory/counts"),
    ],
  });

  const dueToday = base(DISCREPANCY_DUE_TODAY_ID, "price_variance", {
    site_id: SITE_B,
    expected: "850000",
    actual: "900000",
    difference: "50000",
    unit: "IRR",
    assigned_role: "accountant",
    assignee_subject: null,
    due_on: today,
    detected_at: stampOn(today, -2),
    created_at: stampOn(today, -2),
    updated_at: stampOn(today, -2),
    source_refs: [transactionRef, maskedRef],
    ref_summaries: [
      summary(
        transactionRef,
        "هزینه خرید مواد اولیه",
        true,
        "/finance/transactions?transaction=99999999-9999-4999-8999-999999999901",
      ),
      summary(maskedRef, "ارجاع با دسترسی محدود", false),
    ],
  });

  const resolved = base(DISCREPANCY_RESOLVED_ID, "unbilled_receive", {
    status: "resolved",
    site_id: SITE_A,
    expected: "2400000",
    actual: "2400000",
    difference: "0",
    assigned_role: "supervisor",
    due_on: shiftDay(today, -5),
    resolution_kind: "corrected",
    resolution_note: "شمارش اصلاح شد",
    resolved_by_subject: MOCK_USER_SUBJECT,
    resolved_at: stampOn(today, -1),
    updated_at: stampOn(today, -1),
    resulting_refs: [movementRef],
    source_refs: [countRef],
    ref_summaries: [
      summary(countRef, "شمارش انبار مرکزی", true, "/inventory/counts"),
      summary(movementRef, "حرکت اصلاحی انبار", true, "/inventory/movements"),
    ],
  });

  const dismissed = base(
    DISCREPANCY_DISMISSED_ID,
    "reconciliation_difference",
    {
      status: "dismissed",
      site_id: SITE_A,
      expected: "730000",
      actual: "725000",
      difference: "-5000",
      assigned_role: "accountant",
      resolution_kind: "dismissed",
      resolution_note: "اختلاف جزئی و قابل چشم پوشی است",
      resolved_by_subject: MOCK_USER_SUBJECT,
      resolved_at: stampOn(today, -3),
      updated_at: stampOn(today, -3),
      source_refs: [entryRef],
      ref_summaries: [
        summary(entryRef, "ورودی صندوق روزانه", true, "/finance/entries"),
      ],
    },
  );

  const selfClosed = base(DISCREPANCY_SELF_CLOSED_ID, "settlement_mismatch", {
    status: "resolved",
    site_id: SITE_B,
    expected: "1200000",
    actual: "1200000",
    difference: "0",
    assigned_role: "accountant",
    resolution_kind: "auto_closed",
    resolution_note: null,
    resolved_by_subject: null,
    resolved_at: stampOn(today, -2),
    updated_at: stampOn(today, -2),
    resulting_refs: [entryRef],
    source_refs: [entryRef],
    ref_summaries: [
      summary(entryRef, "ورودی تسویه حساب", true, "/finance/entries"),
    ],
  });

  const cash = base(DISCREPANCY_CASH_ID, "cash_over_short", {
    site_id: SITE_A,
    expected: "5000000",
    actual: "4950000",
    difference: "-50000",
    unit: "IRR",
    assigned_role: "site_manager",
    due_on: shiftDay(today, 5),
    detected_at: stampOn(today, -1),
    created_at: stampOn(today, -1),
    updated_at: stampOn(today, -1),
    source_refs: [dayCloseRef],
    ref_summaries: [summary(dayCloseRef, "پایان روز فروش", true, "/finance")],
  });

  const records = [overdue, dueToday, resolved, dismissed, selfClosed, cash];

  const history: Record<string, DiscrepancyHistoryEntry[]> = {};
  const event = (
    discrepancy: DiscrepancyRecord,
    index: number,
    fields: Partial<DiscrepancyHistoryEntry>,
  ): DiscrepancyHistoryEntry => ({
    id: `${discrepancy.id.slice(0, 35)}${index}`,
    org_id: MOCK_ORG_ID,
    discrepancy_id: discrepancy.id,
    event_kind: "opened",
    actor_subject: null,
    created_at: discrepancy.created_at,
    ...fields,
  });

  history[overdue.id] = [
    event(overdue, 1, { event_kind: "opened" }),
    event(overdue, 2, {
      event_kind: "reassigned",
      actor_subject: MOCK_USER_SUBJECT,
      previous_assignee_subject: null,
      new_assignee_subject: STAFF_SUBJECT,
      created_at: stampOn(today, -6),
    }),
  ];
  history[dueToday.id] = [
    event(dueToday, 1, { event_kind: "opened" }),
    event(dueToday, 2, {
      event_kind: "due_on_changed",
      actor_subject: MOCK_USER_SUBJECT,
      previous_due_on: shiftDay(today, 2),
      new_due_on: today,
      created_at: stampOn(today, -1),
    }),
  ];
  history[resolved.id] = [
    event(resolved, 1, { event_kind: "opened" }),
    event(resolved, 2, {
      event_kind: "resolved",
      actor_subject: MOCK_USER_SUBJECT,
      resolution_kind: "corrected",
      note: "شمارش اصلاح شد",
      created_at: stampOn(today, -1),
    }),
  ];
  history[dismissed.id] = [
    event(dismissed, 1, { event_kind: "opened" }),
    event(dismissed, 2, {
      event_kind: "dismissed",
      actor_subject: MOCK_USER_SUBJECT,
      resolution_kind: "dismissed",
      note: "اختلاف جزئی و قابل چشم پوشی است",
      created_at: stampOn(today, -3),
    }),
  ];
  history[selfClosed.id] = [
    event(selfClosed, 1, { event_kind: "opened" }),
    event(selfClosed, 2, {
      event_kind: "auto_closed",
      actor_subject: null,
      resolution_kind: "auto_closed",
      created_at: stampOn(today, -2),
    }),
  ];
  history[cash.id] = [event(cash, 1, { event_kind: "opened" })];

  return { records, history };
}
