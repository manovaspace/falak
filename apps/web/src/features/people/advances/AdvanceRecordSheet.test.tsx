import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import type { PayslipDetail } from "@falak/core/api/generated";
import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { messages } from "../../../lib/i18n";
import { opsApi } from "../../../shared/api";
import {
  cleanup,
  renderWithNavigation,
  seedTestSession,
} from "../../../test/render";
import { EmployeeAccountBlock } from "../EmployeeAccountBlock";
import { PayslipSettlementSection } from "../payslips/PayslipSettlementSection";

describe("AdvanceRecordSheet & PayslipSettlementSection", () => {
  const origListMoney = opsApi.listMoneyAccounts.bind(opsApi);
  const origRecordAdvance = opsApi.recordPeopleAdvance.bind(opsApi);
  const origSetSettlement =
    opsApi.setPeoplePayslipAdvanceSettlement.bind(opsApi);

  afterEach(() => {
    cleanup();
    opsApi.listMoneyAccounts = origListMoney;
    opsApi.recordPeopleAdvance = origRecordAdvance;
    opsApi.setPeoplePayslipAdvanceSettlement = origSetSettlement;
  });

  it("hides owed balance without finance.entries.read, refuses decimal before send, and submits Toman*10", async () => {
    seedTestSession([
      "people.manage",
      "people.payroll.read",
      "finance.entries.write",
      "finance.payments.record",
    ]);
    opsApi.listMoneyAccounts = async () => [
      {
        id: "acc-1",
        label: "صندوق اصلی",
        kind: "cash_box",
        is_active: true,
        opening_balance_minor_units: "0",
        balance_minor_units: "50000000",
        version: 1,
        created_at: "2026-01-01T00:00:00Z",
        updated_at: "2026-01-01T00:00:00Z",
      } as never,
    ];
    let sentBody: Record<string, unknown> | null = null;
    opsApi.recordPeopleAdvance = async (body) => {
      sentBody = body as unknown as Record<string, unknown>;
      return {
        entry_id: "e-1",
        payment_id: "pay-1",
        party_id: body.party_id,
        amount_minor_units: body.amount_minor_units,
        money_account_id: body.money_account_id,
        paid_at: "2026-12-08T12:00:00Z",
      };
    };

    renderWithNavigation(
      <EmployeeAccountBlock
        partyId="party-1"
        employeeName="علی رضایی"
        account={
          {
            party: { id: "party-1", name: "علی رضایی" } as never,
            balance_minor_units: "120000000",
            currency: "IRR",
            entries: [],
          } as never
        }
        isLoading={false}
        isError={false}
        onRetry={() => {}}
      />,
      { pathname: "/people/staff/emp-1" },
    );

    assert.equal(screen.queryByText(messages.fa.employeePartyOwed), null);
    fireEvent.click(screen.getByText(messages.fa.employeePartyRecordAdvance));

    const dialog = await screen.findByRole("dialog");
    const amountInput = within(dialog).getByLabelText(
      messages.fa.advanceAmount,
    );
    assert.equal(within(dialog).queryByText(messages.fa.advanceOwed), null);

    const submitBtn = within(dialog).getByRole("button", {
      name: messages.fa.advanceSubmit,
    });
    fireEvent.change(amountInput, { target: { value: "1000000.5" } });
    fireEvent.click(submitBtn);
    await waitFor(() => {
      assert.ok(within(dialog).getByText(messages.fa.advanceAmountRule));
    });
    assert.equal(sentBody, null);

    fireEvent.change(amountInput, { target: { value: "3000000" } });
    fireEvent.click(submitBtn);
    await waitFor(() => {
      assert.ok(sentBody !== null);
    });
    assert.equal(sentBody!.amount_minor_units, "30000000");
  });

  it("refuses settlement above net pay before send", async () => {
    seedTestSession([
      "people.manage",
      "people.payroll.read",
      "finance.entries.write",
    ]);
    let called = false;
    opsApi.setPeoplePayslipAdvanceSettlement = async () => {
      called = true;
      return {} as PayslipDetail;
    };

    const detail: PayslipDetail = {
      id: "ps-1",
      period: "1405-09",
      employee_id: "emp-1",
      party_id: "party-1",
      engagement_id: "eng-1",
      status: "draft",
      version: 1,
      currency: "IRR",
      allowance_minor_units: "0",
      gross_minor_units: "25000000",
      kpi_bonus_minor_units: "0",
      deduction_minor_units: "0",
      net_minor_units: "25000000",
      advance_settlement_minor_units: "0",
      lines: [],
    };

    renderWithNavigation(
      <PayslipSettlementSection detail={detail} period="1405-09" />,
      { pathname: "/people/payroll" },
    );

    const input = screen.getByLabelText(messages.fa.payslipsAdvanceSettlement);
    fireEvent.change(input, { target: { value: "2600000" } });
    fireEvent.click(screen.getByText(messages.fa.advanceSettlementSave));
    await waitFor(() => {
      assert.ok(screen.getByText(messages.fa.advanceSettlementAboveNet));
    });
    assert.equal(called, false);
  });
});
