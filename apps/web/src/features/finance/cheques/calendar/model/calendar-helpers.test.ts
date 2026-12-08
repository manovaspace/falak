import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type {
  Cheque,
  ChequeCalendarDay,
  ChequeReminders,
} from "@falak/core/api/generated";
import {
  defaultCalendarRange,
  filterCalendarDays,
  visibleReminderRows,
} from "./calendar-helpers";

const SAMPLE_CHEQUE = {
  id: "c1",
  direction: "issued",
  purpose: "payment",
  serial: "1001",
  bank_code: "melli",
  money_account_id: "acc-1",
  amount_minor_units: 100000,
  currency: "IRR",
  issue_date: "2026-12-01",
  due_date: "2026-12-10",
  status: "delivered",
  status_at: "2026-12-01T10:00:00Z",
  allowed_actions: [],
  extras: {},
  version: 1,
  created_by_subject: "s1",
  created_at: "2026-12-01T10:00:00Z",
  updated_at: "2026-12-01T10:00:00Z",
} as unknown as Cheque;

describe("cheque calendar helpers", () => {
  it("computes a 30-day default range in Tehran", () => {
    const range = defaultCalendarRange(new Date("2026-12-01T12:00:00Z"));
    assert.equal(range.from, "2026-12-01");
    assert.equal(range.to, "2026-12-31");
  });

  it("filters day groups by direction in the client", () => {
    const days: ChequeCalendarDay[] = [
      {
        date: "2026-12-10",
        issued: [SAMPLE_CHEQUE],
        received: [],
        issued_due_minor_units: 100000,
        received_total_minor_units: 0,
        balance_after_issued_cheques_minor_units: 500000,
      },
    ];
    assert.equal(filterCalendarDays(days, "issued").length, 1);
    assert.equal(filterCalendarDays(days, "received").length, 0);
  });

  it("hides zero reminder kinds and omits guarantees without permission", () => {
    const reminders: ChequeReminders = {
      as_of_tehran: "2026-12-08",
      due_window_end_tehran: "2026-12-11",
      issued_due_short_balance: [
        {
          cheque: SAMPLE_CHEQUE,
          account_balance_minor_units: 50000,
          account_total_due_minor_units: 100000,
          shortfall_minor_units: 50000,
        },
      ],
      received_due_today_undeposited: [],
      delivered_unregistered_sayad: [],
      guarantees_included: true,
      overdue_guarantees: [{ id: "g1" } as never],
    };

    const withoutGuarantee = visibleReminderRows(reminders, false);
    assert.equal(withoutGuarantee.length, 1);
    assert.equal(withoutGuarantee[0]?.kind, "issued_due_short_balance");

    const withGuarantee = visibleReminderRows(reminders, true);
    assert.equal(withGuarantee.length, 2);
    assert.equal(withGuarantee[1]?.kind, "overdue_guarantees");
  });
});
