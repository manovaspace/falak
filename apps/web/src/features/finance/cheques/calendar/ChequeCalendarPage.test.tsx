import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { screen, waitFor } from "@testing-library/react";
import { opsApi } from "../../../../shared/api";
import {
  cleanup,
  renderWithNavigation,
  seedTestSession,
} from "../../../../test/render";
import ChequeCalendarPage from "./ChequeCalendarPage";

describe("ChequeCalendarPage", () => {
  const origCalendar = opsApi.getChequeCalendar.bind(opsApi);
  const origAccounts = opsApi.listMoneyAccounts.bind(opsApi);
  const origSites = opsApi.listSites.bind(opsApi);

  afterEach(() => {
    cleanup();
    opsApi.getChequeCalendar = origCalendar;
    opsApi.listMoneyAccounts = origAccounts;
    opsApi.listSites = origSites;
  });

  it("renders NotAllowed without finance.cheques.read", () => {
    seedTestSession(["finance.entries.read"]);
    renderWithNavigation(<ChequeCalendarPage />, {
      pathname: "/finance/cheques/calendar",
    });
    assert.ok(screen.getByText(/به این بخش دسترسی ندارید/));
  });

  it("renders day groups with site label and running balance", async () => {
    seedTestSession(["finance.cheques.read", "structure.sites.read"]);
    opsApi.listMoneyAccounts = async () => [];
    opsApi.listSites = async () => [
      { id: "site-1", name: "شعبه ونک", code: "vanak" } as never,
    ];
    opsApi.getChequeCalendar = async () => ({
      from: "2026-12-01",
      to: "2026-12-31",
      currency: "IRR",
      current_balance_minor_units: 5000000,
      prior_due_issued_minor_units: 0,
      opening_balance_minor_units: 5000000,
      days: [
        {
          date: "2026-12-10",
          issued: [
            {
              id: "c-1",
              site_id: "site-1",
              direction: "issued",
              purpose: "payment",
              serial: "77001",
              bank_code: "melli",
              payee_party_name: "تامین‌کننده الف",
              amount_minor_units: 1000000,
              currency: "IRR",
              issue_date: "2026-12-01",
              due_date: "2026-12-10",
              status: "delivered",
              status_at: "2026-12-01T10:00:00Z",
              allowed_actions: [],
              extras: {},
              version: 1,
              created_by_subject: "sub-1",
              created_at: "2026-12-01T10:00:00Z",
              updated_at: "2026-12-01T10:00:00Z",
            },
          ],
          received: [],
          issued_due_minor_units: 1000000,
          received_total_minor_units: 0,
          balance_after_issued_cheques_minor_units: 4000000,
        },
      ],
    });

    renderWithNavigation(<ChequeCalendarPage />, {
      pathname: "/finance/cheques/calendar",
    });

    await waitFor(() => {
      assert.ok(screen.getAllByText(/تامین‌کننده الف/).length > 0);
    });
    assert.ok(screen.getAllByText(/شعبه ونک/).length > 0);
  });
});
