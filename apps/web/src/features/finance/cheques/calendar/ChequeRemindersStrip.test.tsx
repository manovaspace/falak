import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { screen, waitFor } from "@testing-library/react";
import { messages } from "../../../../lib/i18n";
import { opsApi } from "../../../../shared/api";
import {
  cleanup,
  makeTestQueryClient,
  renderWithProviders,
  seedTestSession,
} from "../../../../test/render";
import { ChequeRemindersStrip } from "./ChequeRemindersStrip";

describe("ChequeRemindersStrip", () => {
  const origReminders = opsApi.getChequeReminders.bind(opsApi);

  afterEach(() => {
    cleanup();
    opsApi.getChequeReminders = origReminders;
  });

  it("renders nothing when all reminder kinds are empty", async () => {
    seedTestSession(["finance.cheques.read"]);
    opsApi.getChequeReminders = async () => ({
      as_of_tehran: "2026-12-08",
      due_window_end_tehran: "2026-12-11",
      issued_due_short_balance: [],
      received_due_today_undeposited: [],
      delivered_unregistered_sayad: [],
      guarantees_included: false,
    });

    renderWithProviders(<ChequeRemindersStrip />, {
      queryClient: makeTestQueryClient(),
    });
    await new Promise((r) => setTimeout(r, 20));
    assert.equal(screen.queryByText(messages.fa.remindersTitle), null);
  });

  it("renders non-zero reminders and omits guarantees without finance.guarantees.manage", async () => {
    seedTestSession(["finance.cheques.read"]);
    opsApi.getChequeReminders = async () => ({
      as_of_tehran: "2026-12-08",
      due_window_end_tehran: "2026-12-11",
      issued_due_short_balance: [],
      received_due_today_undeposited: [],
      delivered_unregistered_sayad: [{ id: "c1" } as never],
      guarantees_included: true,
      overdue_guarantees: [{ id: "g1" } as never],
    });

    renderWithProviders(<ChequeRemindersStrip />, {
      queryClient: makeTestQueryClient(),
    });

    await waitFor(() => {
      assert.ok(screen.getByText(messages.fa.remindersDelivered));
    });
    assert.equal(screen.queryByText(messages.fa.remindersGuarantees), null);
  });
});
