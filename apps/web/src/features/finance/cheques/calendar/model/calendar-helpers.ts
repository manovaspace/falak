import type {
  ChequeCalendarDay,
  ChequeReminders,
} from "@falak/core/api/generated";

export type CalendarDirectionFilter = "all" | "issued" | "received";

/** Returns `{ from, to }` in `YYYY-MM-DD` (Asia/Tehran): today to today + 30 days. */
export function defaultCalendarRange(now = new Date()): {
  from: string;
  to: string;
} {
  const from = now.toLocaleDateString("en-CA", { timeZone: "Asia/Tehran" });
  const end = new Date(now.getTime() + 30 * 24 * 60 * 60 * 1000);
  const to = end.toLocaleDateString("en-CA", { timeZone: "Asia/Tehran" });
  return { from, to };
}

/** Filters calendar day groups in the client without altering running balances. */
export function filterCalendarDays(
  days: readonly ChequeCalendarDay[],
  direction: CalendarDirectionFilter,
): ChequeCalendarDay[] {
  if (direction === "all") return [...days];
  return days
    .map((day) => ({
      ...day,
      issued: direction === "issued" ? day.issued : [],
      received: direction === "received" ? day.received : [],
    }))
    .filter((day) => day.issued.length > 0 || day.received.length > 0);
}

export type ReminderRowKind =
  | "issued_due_short_balance"
  | "received_due_today_undeposited"
  | "delivered_unregistered_sayad"
  | "overdue_guarantees";

export type VisibleReminderItem = {
  kind: ReminderRowKind;
  count: number;
  href: string;
  shortfallMinorUnits?: number;
};

/** Builds only non-zero reminder rows; guarantees appear only when permitted and included. */
export function visibleReminderRows(
  reminders: ChequeReminders,
  canManageGuarantees: boolean,
): VisibleReminderItem[] {
  const rows: VisibleReminderItem[] = [];
  if (reminders.issued_due_short_balance.length > 0) {
    const first = reminders.issued_due_short_balance[0];
    const totalShortfall = reminders.issued_due_short_balance.reduce(
      (sum, item) => sum + item.shortfall_minor_units,
      0,
    );
    const accountId = first?.cheque.money_account_id;
    rows.push({
      kind: "issued_due_short_balance",
      count: reminders.issued_due_short_balance.length,
      href: accountId
        ? `/finance/cheques/calendar?account=${encodeURIComponent(accountId)}`
        : "/finance/cheques/calendar",
      shortfallMinorUnits: totalShortfall,
    });
  }
  if (reminders.received_due_today_undeposited.length > 0) {
    rows.push({
      kind: "received_due_today_undeposited",
      count: reminders.received_due_today_undeposited.length,
      href: "/finance/cheques?direction=received",
    });
  }
  if (reminders.delivered_unregistered_sayad.length > 0) {
    rows.push({
      kind: "delivered_unregistered_sayad",
      count: reminders.delivered_unregistered_sayad.length,
      href: "/finance/cheques?direction=issued",
    });
  }
  if (
    canManageGuarantees &&
    reminders.guarantees_included &&
    (reminders.overdue_guarantees?.length ?? 0) > 0
  ) {
    rows.push({
      kind: "overdue_guarantees",
      count: reminders.overdue_guarantees?.length ?? 0,
      href: "/finance/cheques/guarantees",
    });
  }
  return rows;
}
