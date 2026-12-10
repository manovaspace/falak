import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { fireEvent, screen, waitFor } from "@testing-library/react";
import {
  cleanup,
  renderWithNavigation,
  resetTestSession,
  seedTestSession,
} from "../../../test/render";
import { FinanceReportsPage } from "./FinanceReportsPage";

describe("FinanceReportsPage", () => {
  afterEach(() => {
    cleanup();
    resetTestSession();
  });

  it("renders NotAllowed when the user lacks reports.read", () => {
    seedTestSession(["finance.entries.read"]);
    renderWithNavigation(<FinanceReportsPage />, {
      pathname: "/finance/reports",
    });
    assert.ok(screen.getByText(/به این بخش دسترسی ندارید/));
  });

  it("renders P&L KPIs, unit switch without IRR, and masked payroll notice without people.payroll.read", async () => {
    seedTestSession(["reports.read", "finance.entries.read"]);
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
      if (url.pathname === "/api/v1/reference-units") {
        return new Response(
          JSON.stringify({
            items: [
              { code: "IRR", label_fa: "ریال", label_en: "Rial" },
              { code: "USD", label_fa: "دلار", label_en: "USD" },
              {
                code: "GOLD_18K_GRAM",
                label_fa: "طلای ۱۸",
                label_en: "18k Gold",
              },
            ],
          }),
          { status: 200, headers: { "Content-Type": "application/json" } },
        );
      }
      if (url.pathname === "/api/v1/structure/sites") {
        return new Response(JSON.stringify({ items: [] }), {
          status: 200,
          headers: { "Content-Type": "application/json" },
        });
      }
      if (url.pathname === "/api/v1/reports/profit-and-loss") {
        return new Response(
          JSON.stringify({
            unit: "TOMAN",
            decimals: 0,
            sales: {
              gross: "100",
              refunds: "0",
              net: "100",
              entry_count: 1,
              stale_count: 0,
              missing_count: 0,
              rows: [],
            },
            cost_of_sales: {
              total: "20",
              entry_count: 1,
              stale_count: 0,
              missing_count: 0,
              rows: [],
            },
            gross_profit: "80",
            food_cost_percent: "20",
            staff: {
              total: "10",
              entry_count: 1,
              stale_count: 0,
              missing_count: 0,
              rows: [],
              payroll_masked: true,
              masked_count: 1,
            },
            operating: {
              total: "5",
              entry_count: 1,
              stale_count: 0,
              missing_count: 0,
              rows: [],
            },
            operating_profit: "65",
            labor_cost_percent: "10",
            other_income: {
              total: "0",
              entry_count: 0,
              stale_count: 0,
              missing_count: 0,
              rows: [],
            },
            tax: {
              total: "0",
              entry_count: 0,
              stale_count: 0,
              missing_count: 0,
              rows: [],
            },
            net_profit: "65",
            outside_profit: {
              assets: {
                in: "0",
                out: "0",
                net: "0",
                entry_count: 0,
                stale_count: 0,
                missing_count: 0,
              },
              owner: {
                in: "0",
                out: "0",
                net: "0",
                entry_count: 0,
                stale_count: 0,
                missing_count: 0,
              },
              financing: {
                in: "0",
                out: "0",
                net: "0",
                entry_count: 0,
                stale_count: 0,
                missing_count: 0,
              },
              held_for_others: {
                in: "0",
                out: "0",
                net: "0",
                entry_count: 0,
                stale_count: 0,
                missing_count: 0,
              },
              transfers: {
                in: "0",
                out: "0",
                net: "0",
                entry_count: 0,
                stale_count: 0,
                missing_count: 0,
              },
            },
            valuation_warnings: { stale_count: 0, missing_count: 0 },
          }),
          { status: 200, headers: { "Content-Type": "application/json" } },
        );
      }
      return new Response("{}", { status: 404 });
    }) as typeof fetch;

    try {
      renderWithNavigation(<FinanceReportsPage />, {
        pathname: "/finance/reports",
      });
      await waitFor(() => {
        assert.ok(screen.getByText(/فروش خالص/));
      });
      assert.ok(
        screen.getByText(/جزئیات حقوق بدون دسترسی حقوق و دستمزد مخفی است/),
      );
      assert.equal(screen.queryByText("ریال"), null);
      assert.ok(screen.getByText("دلار"));
    } finally {
      globalThis.fetch = originalFetch;
    }
  });

  it("renders party balances tab with payable, receivable, unapplied credit, aging buckets, and search filter", async () => {
    seedTestSession(["reports.read", "finance.entries.read"]);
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
      if (url.pathname === "/api/v1/reference-units") {
        return new Response(JSON.stringify({ items: [] }), {
          status: 200,
          headers: { "Content-Type": "application/json" },
        });
      }
      if (url.pathname === "/api/v1/structure/sites") {
        return new Response(JSON.stringify({ items: [] }), {
          status: 200,
          headers: { "Content-Type": "application/json" },
        });
      }
      if (url.pathname === "/api/v1/expenses/party-balances") {
        return new Response(
          JSON.stringify({
            items: [
              {
                counterparty_party_id: "party-1",
                counterparty_name: "تامین‌کننده بهار",
                payable_minor_units: "1500000",
                receivable_minor_units: "200000",
                unapplied_credit_minor_units: "50000",
                current_minor_units: "500000",
                days_1_30_minor_units: "400000",
                days_31_60_minor_units: "300000",
                days_61_90_minor_units: "200000",
                days_90_plus_minor_units: "100000",
              },
              {
                counterparty_party_id: "party-2",
                counterparty_name: "لبنیات پارس",
                payable_minor_units: "0",
                receivable_minor_units: "800000",
                unapplied_credit_minor_units: "0",
                current_minor_units: "0",
                days_1_30_minor_units: "0",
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
      renderWithNavigation(<FinanceReportsPage />, {
        pathname: "/finance/reports",
        searchParams: "tab=party-balances",
      });
      await waitFor(() => {
        assert.ok(screen.getAllByText("تامین‌کننده بهار").length > 0);
      });
      assert.ok(screen.getAllByText("لبنیات پارس").length > 0);
      // Separate payable (150,000), receivable (20,000), and unapplied credit (5,000) in Toman
      assert.ok(screen.getAllByText("۱۵۰٬۰۰۰").length > 0);
      assert.ok(screen.getAllByText("۲۰٬۰۰۰").length > 0);
      assert.ok(screen.getAllByText("۵٬۰۰۰").length > 0);
      // Aging buckets (50,000, 40,000, 30,000, 20,000, 10,000)
      assert.ok(screen.getAllByText("۵۰٬۰۰۰").length > 0);
      assert.ok(screen.getAllByText("۱۰٬۰۰۰").length > 0);

      const searchInput = screen.getByPlaceholderText(/جستجو در نام طرف‌حساب/);
      fireEvent.change(searchInput, { target: { value: "پارس" } });
      await waitFor(() => {
        assert.equal(screen.queryByText("تامین‌کننده بهار"), null);
        assert.ok(screen.getAllByText("لبنیات پارس").length > 0);
      });

      fireEvent.change(searchInput, { target: { value: "ناموجود" } });
      await waitFor(() => {
        assert.ok(screen.getByText(/طرف‌حسابی با این نام پیدا نشد/));
      });
    } finally {
      globalThis.fetch = originalFetch;
    }
  });

  it("renders error state when party balances request fails", async () => {
    seedTestSession(["reports.read", "finance.entries.read"]);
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
      if (url.pathname === "/api/v1/expenses/party-balances") {
        return new Response(JSON.stringify({ code: "internal_error" }), {
          status: 500,
          headers: { "Content-Type": "application/json" },
        });
      }
      return new Response(JSON.stringify({ items: [] }), {
        status: 200,
        headers: { "Content-Type": "application/json" },
      });
    }) as typeof fetch;

    try {
      renderWithNavigation(<FinanceReportsPage />, {
        pathname: "/finance/reports",
        searchParams: "tab=party-balances",
      });
      await waitFor(() => {
        assert.ok(screen.getByRole("alert"));
      });
    } finally {
      globalThis.fetch = originalFetch;
    }
  });
});
