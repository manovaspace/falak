import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { messages } from "../../../lib/i18n";
import type { Expense } from "../../../lib/store";
import { cleanup, renderWithProviders, screen } from "../../../test/render";
import { ExpenseDetailSummary } from "./ExpenseDetailSummary";
import { ExpensePaymentProgress } from "./ExpensePaymentProgress";

describe("ExpensePaymentProgress completion meter", () => {
  afterEach(() => cleanup());

  it("renders the percentage above the progressbar and the hint below it in default variant", () => {
    renderWithProviders(
      <ExpensePaymentProgress paid={40000} total={100000} locale="fa" />,
    );

    const progress = screen.getByRole("progressbar", {
      name: `۴۰${messages.fa.paidProgress}`,
    });
    assert.equal(progress.getAttribute("aria-valuenow"), "40");

    const label = screen.getByText(`۴۰${messages.fa.paidProgress}`);
    const hint = screen.getByText((text) => text.includes("۶۰٬۰۰۰"));

    assert.ok(
      (label.compareDocumentPosition(progress) &
        Node.DOCUMENT_POSITION_FOLLOWING) !==
        0,
      "percentage label must precede progressbar",
    );
    assert.ok(
      (progress.compareDocumentPosition(hint) &
        Node.DOCUMENT_POSITION_FOLLOWING) !==
        0,
      "hint must follow progressbar",
    );
  });

  it("renders a thinner bar and single-line layout in compact variant", () => {
    renderWithProviders(
      <ExpensePaymentProgress
        paid={40000}
        total={100000}
        locale="fa"
        variant="compact"
      />,
    );

    const progress = screen.getByRole("progressbar", {
      name: `۴۰${messages.fa.paidProgress}`,
    });
    assert.ok(progress.classList.contains("h-1.5"));
    assert.ok(screen.getByText(/۶۰٬۰۰۰/));
  });

  it("uses the success indicator tone when settled and keeps reduced-motion guard", () => {
    const { container } = renderWithProviders(
      <ExpensePaymentProgress paid={100000} total={100000} locale="fa" />,
    );

    const progress = screen.getByRole("progressbar", {
      name: `۱۰۰${messages.fa.paidProgress}`,
    });
    const indicator = progress.querySelector(
      '[data-slot="progress-indicator"]',
    );
    assert.equal(progress.getAttribute("data-tone"), "success");
    assert.ok(indicator?.classList.contains("bg-status-success"));
    assert.ok(indicator?.classList.contains("motion-reduce:transition-none"));
    assert.ok(screen.getByText(messages.fa.paidCompleteHint));
    assert.equal(container.querySelector(".font-mono"), null);
  });

  it("omits the hint inside ExpenseDetailSummary where remaining is shown separately", () => {
    const expense = {
      id: "exp-1",
      title: "خرید",
      categoryId: "cat-1",
      amount: 100000,
      paid: 40000,
      remaining: 60000,
      status: "partial",
      isOverdue: false,
      payments: [],
      purchaseAt: "2026-11-01",
      uploaderSubject: "u1",
    } as unknown as Expense;

    renderWithProviders(
      <ExpenseDetailSummary
        expense={expense}
        isTransfer={false}
        accountText="صندوق"
        toAccountText={undefined}
      />,
    );

    assert.ok(
      screen.getByRole("progressbar", {
        name: `۴۰${messages.fa.paidProgress}`,
      }),
    );
    assert.ok(screen.getByText(messages.fa.paidAmount));
    assert.ok(screen.getByText(messages.fa.remainingAmount));
    assert.equal(screen.queryByText(messages.fa.paidCompleteHint), null);
    assert.equal(screen.queryByText(`۴۰${messages.fa.paidProgress}`), null);
  });
});
