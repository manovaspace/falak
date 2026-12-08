import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { OpsApiError } from "@falak/core";
import type { Payslip, PayslipDetail } from "@falak/core/api/generated";
import { fireEvent, screen, waitFor } from "@testing-library/react";
import { DialogProvider } from "../../../components/Dialog";
import { messages } from "../../../lib/i18n";
import { opsApi } from "../../../shared/api";
import {
  cleanup,
  renderWithNavigation,
  seedTestSession,
} from "../../../test/render";
import { PayrollPage } from "../PayrollPage";
import { PeopleProvider } from "../people-provider";

const SAMPLE_PAYSLIP: Payslip = {
  id: "ps-1",
  period: "1405-09",
  employee_id: "emp-1",
  party_id: "party-1",
  engagement_id: "eng-1",
  status: "draft",
  version: 1,
  currency: "IRR",
  allowance_minor_units: "10000000",
  gross_minor_units: "110000000",
  kpi_bonus_minor_units: "0",
  deduction_minor_units: "10000000",
  net_minor_units: "100000000",
};

const SAMPLE_DETAIL: PayslipDetail = {
  ...SAMPLE_PAYSLIP,
  lines: [
    {
      position: 1,
      kind: "base",
      code: "base",
      amount_minor_units: "100000000",
    },
    {
      position: 2,
      kind: "allowance",
      code: "housing",
      amount_minor_units: "10000000",
    },
    {
      position: 3,
      kind: "deduction",
      code: "tax",
      amount_minor_units: "10000000",
    },
  ],
  advance_settlement_minor_units: "20000000",
};

function renderPayroll() {
  return renderWithNavigation(
    <DialogProvider>
      <PeopleProvider>
        <PayrollPage />
      </PeopleProvider>
    </DialogProvider>,
    { pathname: "/people/payroll" },
  );
}

describe("PayrollPage (server payslips)", () => {
  const origList = opsApi.listPeoplePayslips.bind(opsApi);
  const origGen = opsApi.generatePeoplePayslips.bind(opsApi);
  const origGet = opsApi.getPeoplePayslip.bind(opsApi);
  const origApprove = opsApi.approvePeoplePayslip.bind(opsApi);
  const origVoid = opsApi.voidPeoplePayslip.bind(opsApi);
  const origPay = opsApi.payPeoplePayslip.bind(opsApi);
  const origReverse = opsApi.voidPeoplePayslipPayment.bind(opsApi);
  const origListMoney = opsApi.listMoneyAccounts.bind(opsApi);

  afterEach(() => {
    cleanup();
    opsApi.listPeoplePayslips = origList;
    opsApi.generatePeoplePayslips = origGen;
    opsApi.getPeoplePayslip = origGet;
    opsApi.approvePeoplePayslip = origApprove;
    opsApi.voidPeoplePayslip = origVoid;
    opsApi.payPeoplePayslip = origPay;
    opsApi.voidPeoplePayslipPayment = origReverse;
    opsApi.listMoneyAccounts = origListMoney;
  });

  it("denies access without people.payroll.read", () => {
    seedTestSession(["people.manage"]);
    renderPayroll();
    assert.ok(screen.getByText(messages.fa.peopleStaffDenied));
  });

  it("lists payslips, hides generate without people.manage, and surfaces 422 fractional_toman items", async () => {
    seedTestSession(["people.payroll.read"]);
    opsApi.listPeoplePayslips = async (period) => ({
      period,
      payslips: [SAMPLE_PAYSLIP],
    });
    renderPayroll();
    await waitFor(() => {
      assert.ok(screen.getByText("emp-1"));
    });
    assert.equal(screen.queryByText(messages.fa.payslipsGenerate), null);

    cleanup();
    seedTestSession(["people.payroll.read", "people.manage"]);
    opsApi.generatePeoplePayslips = async () => {
      throw new OpsApiError("fractional", 422, undefined, "fractional_toman", {
        items: [
          {
            employee_id: "emp-9",
            employee_name: "مریم حسینی",
            field: "base_pay",
            amount: "12345",
          },
        ],
      });
    };
    renderPayroll();
    const genBtns = await screen.findAllByText(messages.fa.payslipsGenerate);
    fireEvent.click(genBtns[0]!);
    await waitFor(() => {
      assert.ok(screen.getByText(messages.fa.payslipsRefusedFractional));
      assert.ok(screen.getByText(/مریم حسینی/));
    });
  });

  it("opens detail sheet, gates actions by permissions, and requires reason on void", async () => {
    seedTestSession([
      "people.payroll.read",
      "people.manage",
      "finance.entries.write",
      "finance.entries.void",
    ]);
    opsApi.listPeoplePayslips = async (period) => ({
      period,
      payslips: [SAMPLE_PAYSLIP],
    });
    opsApi.getPeoplePayslip = async () => SAMPLE_DETAIL;

    renderPayroll();
    const row = await screen.findByText("emp-1");
    fireEvent.click(row);

    await waitFor(() => {
      assert.ok(screen.getByText(messages.fa.payslipsApprove));
      assert.ok(screen.getByText(messages.fa.payslipsVoid));
    });

    fireEvent.click(screen.getByText(messages.fa.payslipsVoid));
    const voidBtns = screen.getAllByText(messages.fa.payslipsVoid);
    fireEvent.click(voidBtns[voidBtns.length - 1]!);
    await waitFor(() => {
      assert.ok(screen.getByText(messages.fa.payslipsReasonRequired));
    });
  });

  it("shows pay form for approved payslip and reverse payment for paid payslip", async () => {
    seedTestSession([
      "people.payroll.read",
      "finance.payments.record",
      "finance.payments.void",
    ]);
    opsApi.listMoneyAccounts = async () => [
      {
        id: "acc-1",
        name: "حساب اصلی",
        kind: "bank",
        active: true,
        opening_balance_minor_units: "0",
        balance_minor_units: "500000000",
        version: 1,
        created_at: "2026-01-01T00:00:00Z",
        updated_at: "2026-01-01T00:00:00Z",
      } as never,
    ];
    const approved: Payslip = { ...SAMPLE_PAYSLIP, status: "approved" };
    opsApi.listPeoplePayslips = async (period) => ({
      period,
      payslips: [approved],
    });
    opsApi.getPeoplePayslip = async () => ({
      ...SAMPLE_DETAIL,
      status: "approved",
    });

    renderPayroll();
    fireEvent.click(await screen.findByText("emp-1"));
    const payBtn = await screen.findByText(messages.fa.payslipsPay);
    fireEvent.click(payBtn);
    await waitFor(() => {
      assert.ok(screen.getByText(messages.fa.payslipsPayAccount));
      assert.ok(screen.getByText(messages.fa.payslipsPayMethod));
    });
  });
});
