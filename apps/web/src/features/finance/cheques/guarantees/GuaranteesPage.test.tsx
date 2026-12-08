import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { screen, waitFor } from "@testing-library/react";
import { messages } from "../../../../lib/i18n";
import { opsApi } from "../../../../shared/api";
import {
  cleanup,
  renderWithNavigation,
  seedTestSession,
} from "../../../../test/render";
import GuaranteesPage from "./GuaranteesPage";

describe("GuaranteesPage", () => {
  const origList = opsApi.listGuarantees.bind(opsApi);

  afterEach(() => {
    cleanup();
    opsApi.listGuarantees = origList;
  });

  it("renders NotAllowed without finance.guarantees.manage", () => {
    seedTestSession(["finance.cheques.read"]);
    renderWithNavigation(<GuaranteesPage />, {
      pathname: "/finance/cheques/guarantees",
    });
    assert.ok(screen.getByText(/به این بخش دسترسی ندارید/));
  });

  it("renders guarantees list with overdue badge", async () => {
    seedTestSession(["finance.guarantees.manage"]);
    opsApi.listGuarantees = async () => ({
      items: [
        {
          id: "g-1",
          allowed_actions: ["return", "enforce"],
          direction: "received",
          purpose: "guarantee",
          party_id: "p-1",
          party_name: "علی رضایی",
          reason: "rent_deposit",
          expected_return_on: "2026-01-01",
          is_overdue: true,
          serial: "88001",
          bank_code: "melli",
          amount_minor_units: 150000000,
          currency: "IRR",
          issue_date: "2025-01-01",
          due_date: "2026-01-01",
          status: "held",
          status_at: "2025-01-01T10:00:00Z",
          extras: {},
          version: 1,
          created_by_subject: "sub-1",
          created_at: "2025-01-01T10:00:00Z",
          updated_at: "2025-01-01T10:00:00Z",
        },
      ],
      page: 1,
      page_size: 30,
      total: 1,
    });

    renderWithNavigation(<GuaranteesPage />, {
      pathname: "/finance/cheques/guarantees",
    });

    await waitFor(() => {
      assert.ok(screen.getAllByText("علی رضایی").length > 0);
    });
    assert.ok(screen.getAllByText(messages.fa.guaranteesOverdue).length > 0);
  });
});
