import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { screen, waitFor } from "@testing-library/react";
import {
  cleanup,
  renderWithProviders,
  resetTestSession,
  seedTestSession,
} from "../../../test/render";
import { ProviderDetailSheet } from "../ProviderDetailSheet";
import { PartyBalancesTab } from "./PartyBalancesTab";

describe("PartyBalancesTab & ProviderDetailSheet party balance", () => {
  afterEach(() => {
    cleanup();
    resetTestSession();
  });

  it("renders empty state when party balances list is empty", () => {
    renderWithProviders(
      <PartyBalancesTab
        items={[]}
        isLoading={false}
        isError={false}
        onRetry={() => {}}
      />,
    );
    assert.ok(screen.getByText(/مانده‌ای برای طرف‌حساب‌ها ثبت نشده است/));
  });

  it("surfaces party balance and aging summary in ProviderDetailSheet", async () => {
    seedTestSession(["finance.entries.read"]);
    const originalFetch = globalThis.fetch;
    globalThis.fetch = (async (input: RequestInfo | URL) => {
      const url = new URL(
        typeof input === "string"
          ? input
          : input instanceof URL
            ? input.href
            : input.url,
        "http://falak.test",
      );
      if (url.pathname === "/api/v1/providers/party-1") {
        return new Response(
          JSON.stringify({
            id: "party-1",
            name: "تامین‌کننده بهار",
            is_active: true,
            summary: {
              expense_count: 2,
              total_amount_units: "1500000",
              paid_amount_units: "500000",
              remaining_amount_units: "1000000",
              unpaid_count: 1,
            },
          }),
          { status: 200, headers: { "Content-Type": "application/json" } },
        );
      }
      if (url.pathname === "/api/v1/expenses/party-balances") {
        return new Response(
          JSON.stringify({
            items: [
              {
                counterparty_party_id: "party-1",
                counterparty_name: "تامین‌کننده بهار",
                payable_minor_units: "1000000",
                receivable_minor_units: "0",
                unapplied_credit_minor_units: "250000",
                current_minor_units: "600000",
                days_1_30_minor_units: "400000",
                days_31_60_minor_units: "0",
                days_61_90_minor_units: "0",
                days_90_plus_minor_units: "0",
              },
            ],
          }),
          { status: 200, headers: { "Content-Type": "application/json" } },
        );
      }
      return new Response("{}", { status: 404 });
    }) as typeof fetch;

    try {
      renderWithProviders(
        <ProviderDetailSheet
          providerId="party-1"
          row={{
            id: "party-1",
            name: "تامین‌کننده بهار",
            isActive: true,
          }}
          canWrite={false}
          onClose={() => {}}
          onMissing={() => {}}
        />,
      );
      await waitFor(() => {
        assert.ok(screen.getByText(/سنی‌بندی بدهی/));
      });
      assert.ok(screen.getByText("۲۵٬۰۰۰"));
      assert.ok(screen.getByText("۶۰٬۰۰۰"));
      assert.ok(screen.getByText("۴۰٬۰۰۰"));
    } finally {
      globalThis.fetch = originalFetch;
    }
  });
});
