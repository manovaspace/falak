import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { OpsApiError } from "@falak/core";
import { messages } from "../../../lib/i18n";
import { CLOSED_PAYMENT_METHODS } from "../../../lib/payment-rules";
import type { Expense } from "../../../lib/store";
import { opsApi } from "../../../shared/api";
import {
  cleanup,
  fireEvent,
  makeTestQueryClient,
  renderWithProviders,
  screen,
  within,
} from "../../../test/render";
import { moneyAccountKeys } from "../api/keys";
import { PaymentSheet } from "./PaymentSheet";

const SAMPLE_EXPENSE = {
  id: "exp-1",
  version: 1,
  title: "خرید",
  categoryId: "cat-1",
  amount: 100000,
  paid: 20000,
  remaining: 80000,
  status: "partial",
  isOverdue: false,
  payments: [],
  purchaseAt: "2026-11-01T10:00:00Z",
  uploaderSubject: "u1",
} as unknown as Expense;

describe("PaymentSheet refusal copy and controls", () => {
  const origListMoney = opsApi.listMoneyAccounts.bind(opsApi);

  afterEach(() => {
    cleanup();
    opsApi.listMoneyAccounts = origListMoney;
  });

  function makeClient() {
    const queryClient = makeTestQueryClient();
    queryClient.setQueryData(moneyAccountKeys.list("", false), []);
    opsApi.listMoneyAccounts = async () => [];
    return queryClient;
  }

  it("maps payment_exceeds_remaining to localized copy and never shows raw server message", async () => {
    renderWithProviders(
      <PaymentSheet
        expense={SAMPLE_EXPENSE}
        open={true}
        onOpenChange={() => {}}
        onSubmit={async () => {
          throw new OpsApiError(
            "RAW ENGLISH SERVER TEXT",
            409,
            undefined,
            "payment_exceeds_remaining",
          );
        }}
      />,
      { queryClient: makeClient() },
    );

    const dialog = screen.getByRole("dialog");
    const submitBtn = within(dialog).getByRole("button", {
      name: new RegExp(messages.fa.submitPayment),
    });
    fireEvent.click(submitBtn);

    await new Promise((resolve) => setTimeout(resolve, 20));
    assert.ok(within(dialog).getByText(messages.fa.paymentExceedsRemaining));
    assert.equal(
      dialog.textContent?.includes("RAW ENGLISH SERVER TEXT"),
      false,
    );
  });

  it("renders kit WheelDateTimePicker (no native date inputs) and 44px touch buttons for pills", () => {
    renderWithProviders(
      <PaymentSheet
        expense={SAMPLE_EXPENSE}
        open={true}
        onOpenChange={() => {}}
        onSubmit={async () => {}}
      />,
      { queryClient: makeClient() },
    );

    const dialog = screen.getByRole("dialog");
    assert.equal(
      dialog.querySelector('input[type="date"], input[type="datetime-local"]'),
      null,
    );
    assert.ok(within(dialog).getByText(messages.fa.paymentDate));

    for (const label of [
      messages.fa.paymentChipFull,
      messages.fa.paymentChipHalf,
      messages.fa.paymentChipPlusMillion,
    ]) {
      const btn = within(dialog).getByRole("button", { name: label });
      assert.ok(
        btn.classList.contains("h-11") || btn.classList.contains("min-h-11"),
      );
      assert.equal(btn.getAttribute("data-size"), "touch");
    }

    const methodGroup = within(dialog).getByRole("group", {
      name: messages.fa.paymentMethod,
    });
    const methodButtons = within(methodGroup).getAllByRole("button");
    assert.equal(methodButtons.length, CLOSED_PAYMENT_METHODS.length);
    for (const btn of methodButtons) {
      assert.ok(
        btn.classList.contains("h-11") || btn.classList.contains("min-h-11"),
      );
      assert.equal(btn.getAttribute("data-size"), "touch");
    }
  });
});
