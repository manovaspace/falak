import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { OpsApiError } from "@falak/core";
import FinancePeriodsRoute from "../../app/(ops)/finance/periods/page";
import FinanceTipsRoute from "../../app/(ops)/finance/tips/page";
import { DialogProvider } from "../../components/Dialog";
import { messages } from "../../lib/i18n";
import finance from "../../modules/finance/manifest";
import { opsApi } from "../../shared/api";
import {
  cleanup,
  fireEvent,
  makeTestQueryClient,
  renderWithProviders,
  resetTestSession,
  screen,
  seedTestSession,
} from "../../test/render";
import { iamKeys } from "../org/api/keys";
import { tipKeys } from "./api/keys";
import FinancePeriodsPage from "./FinancePeriodsPage";
import FinanceTipsPage from "./FinanceTipsPage";

describe("fiscal periods page", () => {
  const origClose = opsApi.closeFiscalPeriod.bind(opsApi);
  const origReopen = opsApi.reopenFiscalPeriod.bind(opsApi);

  afterEach(() => {
    cleanup();
    resetTestSession();
    opsApi.closeFiscalPeriod = origClose;
    opsApi.reopenFiscalPeriod = origReopen;
  });

  it("gates close and reopen on their own permissions and renders the route", () => {
    seedTestSession(["finance.periods.close"]);
    renderWithProviders(<FinancePeriodsRoute />);
    assert.ok(
      screen.getByRole("button", { name: messages.fa.closePeriodAction }),
    );
    assert.equal(
      screen.queryByRole("button", { name: messages.fa.reopenPeriodAction }),
      null,
    );

    cleanup();
    resetTestSession();

    seedTestSession(["finance.periods.reopen"]);
    renderWithProviders(<FinancePeriodsPage />);
    assert.ok(
      screen.getByRole("button", { name: messages.fa.reopenPeriodAction }),
    );
    assert.equal(
      screen.queryByRole("button", { name: messages.fa.closePeriodAction }),
      null,
    );
  });

  it("labels inputs as Jalali, sends year/month with no date conversion, and maps errors without raw server text", async () => {
    seedTestSession(["finance.periods.close", "finance.periods.reopen"]);
    const calls: Array<{ kind: string; year: number; month: number }> = [];
    let shouldFail = true;
    opsApi.closeFiscalPeriod = async (year, month) => {
      calls.push({ kind: "close", year, month });
      if (shouldFail) {
        throw new OpsApiError(
          "RAW ENGLISH LOCKED",
          409,
          undefined,
          "period_locked",
        );
      }
      return {
        period: { year, month, status: "closed" },
        changed: true,
        warnings: [],
      } as unknown as Awaited<ReturnType<typeof opsApi.closeFiscalPeriod>>;
    };
    opsApi.reopenFiscalPeriod = async (year, month) => {
      calls.push({ kind: "reopen", year, month });
      return {
        period: { year, month, status: "open" },
      } as unknown as Awaited<ReturnType<typeof opsApi.reopenFiscalPeriod>>;
    };

    renderWithProviders(<FinancePeriodsPage />);
    fireEvent.change(
      screen.getByLabelText(messages.fa.periodJalaliYear, { exact: false }),
      { target: { value: "۱۴۰۵" } },
    );
    fireEvent.change(
      screen.getByLabelText(messages.fa.periodJalaliMonth, { exact: false }),
      { target: { value: "۲" } },
    );

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.closePeriodAction }),
    );
    const alert = await screen.findByRole("alert");
    assert.equal(alert.textContent?.includes("RAW ENGLISH LOCKED"), false);

    shouldFail = false;
    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.closePeriodAction }),
    );
    await screen.findByRole("status");

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.reopenPeriodAction }),
    );
    await new Promise((resolve) => setTimeout(resolve, 20));
    assert.deepEqual(calls, [
      { kind: "close", year: 1405, month: 2 },
      { kind: "close", year: 1405, month: 2 },
      { kind: "reopen", year: 1405, month: 2 },
    ]);
  });
});

describe("tips page", () => {
  const origListSites = opsApi.listSites.bind(opsApi);
  const origGetTipBalances = opsApi.getTipBalances.bind(opsApi);
  const origCreateTipPayout = opsApi.createTipPayout.bind(opsApi);

  afterEach(() => {
    cleanup();
    resetTestSession();
    opsApi.listSites = origListSites;
    opsApi.getTipBalances = origGetTipBalances;
    opsApi.createTipPayout = origCreateTipPayout;
  });

  function setupTipsQueryClient() {
    const queryClient = makeTestQueryClient();
    const sites = [{ id: "site-1", name: "شعبه اصلی", active: true }];
    const balances = {
      site_id: "site-1",
      shared_minor: 500000,
      persons: [{ party_id: "p1", party_name: "علی", amount_minor: 200000 }],
    };
    queryClient.setQueryData(iamKeys.sites, sites);
    queryClient.setQueryData(tipKeys.balances("site-1"), balances);
    opsApi.listSites = async () =>
      sites as unknown as Awaited<ReturnType<typeof opsApi.listSites>>;
    opsApi.getTipBalances = async () => balances;
    return queryClient;
  }

  it("gates payout controls on sales.tips.payout and renders the list shape", () => {
    seedTestSession(["sales.day_close.read", "structure.sites.read"]);
    renderWithProviders(
      <DialogProvider>
        <FinanceTipsRoute />
      </DialogProvider>,
      {
        queryClient: setupTipsQueryClient(),
      },
    );
    assert.ok(screen.getByText("علی"));
    assert.equal(
      screen.queryByRole("button", { name: messages.fa.tipsPayCash }),
      null,
    );
    assert.equal(
      screen.queryByRole("button", { name: messages.fa.tipsPayShared }),
      null,
    );

    cleanup();
    resetTestSession();

    seedTestSession([
      "sales.day_close.read",
      "sales.tips.payout",
      "structure.sites.read",
    ]);
    renderWithProviders(
      <DialogProvider>
        <FinanceTipsPage />
      </DialogProvider>,
      {
        queryClient: setupTipsQueryClient(),
      },
    );
    assert.ok(screen.getByRole("button", { name: messages.fa.tipsPayCash }));
    assert.ok(
      screen.getAllByRole("button", { name: messages.fa.tipsPayShared })[0],
    );
  });

  it("sends a cash person payout with stable idempotencyKey, no amount, reloads balances and maps errors", async () => {
    seedTestSession([
      "sales.day_close.read",
      "sales.tips.payout",
      "structure.sites.read",
    ]);
    const queryClient = setupTipsQueryClient();
    const calls: Array<Record<string, unknown>> = [];
    let balanceRefetches = 0;
    opsApi.getTipBalances = async () => {
      balanceRefetches += 1;
      return {
        site_id: "site-1",
        shared_minor: 500000,
        persons: [{ party_id: "p1", party_name: "علی", amount_minor: 200000 }],
      };
    };

    let shouldFail = true;
    opsApi.createTipPayout = async (body) => {
      calls.push(body as unknown as Record<string, unknown>);
      if (shouldFail) {
        throw new OpsApiError(
          "RAW ENGLISH TIP ERROR",
          409,
          undefined,
          "conflict",
        );
      }
      return {} as Awaited<ReturnType<typeof opsApi.createTipPayout>>;
    };

    renderWithProviders(
      <DialogProvider>
        <FinanceTipsPage />
      </DialogProvider>,
      { queryClient },
    );

    const payBtn = screen.getByRole("button", {
      name: messages.fa.tipsPayCash,
    });
    fireEvent.click(payBtn);
    const confirmBtns = await screen.findAllByRole("button", {
      name: messages.fa.tipsPayCash,
    });
    fireEvent.click(confirmBtns[confirmBtns.length - 1]!);

    const alert = await screen.findByRole("alert");
    assert.equal(alert.textContent?.includes("RAW ENGLISH TIP ERROR"), false);

    shouldFail = false;
    fireEvent.click(payBtn);
    const confirmBtns2 = await screen.findAllByRole("button", {
      name: messages.fa.tipsPayCash,
    });
    fireEvent.click(confirmBtns2[confirmBtns2.length - 1]!);
    await new Promise((resolve) => setTimeout(resolve, 30));

    assert.equal(calls.length, 2);
    assert.equal(calls[0]?.pool, "person");
    assert.equal(calls[0]?.kind, "cash");
    assert.equal("amount" in (calls[0] ?? {}), false);
    assert.equal("amount_minor" in (calls[0] ?? {}), false);
    assert.ok(typeof calls[0]?.idempotency_key === "string");
    assert.equal(calls[0]?.idempotency_key, calls[1]?.idempotency_key);
    assert.ok(balanceRefetches >= 1);
  });
});

describe("finance manifest links", () => {
  it("adds periods and tips as sections with the matching permissions", () => {
    const periodsSection = finance.sections.find((s) => s.key === "periods");
    const tipsSection = finance.sections.find((s) => s.key === "tips");
    assert.equal(periodsSection?.path, "/finance/periods");
    assert.equal(periodsSection?.permission, "finance.periods.close");
    assert.deepEqual(periodsSection?.extraPermissions, [
      "finance.periods.reopen",
    ]);
    assert.equal(tipsSection?.path, "/finance/tips");
    assert.equal(tipsSection?.permission, "sales.tips.payout");
    assert.deepEqual(tipsSection?.extraPermissions, ["sales.day_close.read"]);
  });
});
