import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { screen, waitFor } from "@testing-library/react";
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
});
