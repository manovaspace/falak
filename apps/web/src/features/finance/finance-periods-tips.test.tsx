import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { OpsApiError } from "@falak/core";
import FinancePeriodsRoute from "../../app/(ops)/finance/periods/page";
import { messages } from "../../lib/i18n";
import finance from "../../modules/finance/manifest";
import { opsApi } from "../../shared/api";
import {
  cleanup,
  fireEvent,
  renderWithProviders,
  resetTestSession,
  screen,
  seedTestSession,
} from "../../test/render";
import FinancePeriodsPage from "./FinancePeriodsPage";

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

describe("finance manifest links", () => {
  it("keeps periods in finance and removes retired tips route (#1447)", () => {
    const periodsSection = finance.sections.find((s) => s.key === "periods");
    const tipsSection = finance.sections.find((s) => s.key === "tips");
    assert.equal(periodsSection?.path, "/finance/periods");
    assert.equal(periodsSection?.permission, "finance.periods.close");
    assert.deepEqual(periodsSection?.extraPermissions, [
      "finance.periods.reopen",
    ]);
    assert.equal(tipsSection, undefined);
  });
});
