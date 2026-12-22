import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import type { Transaction } from "../../../lib/store";
import {
  cleanup,
  fireEvent,
  renderWithProviders,
  screen,
} from "../../../test/render";
import { TransactionDetailMeta } from "./TransactionDetailMeta";
import { TransactionDetailSummary } from "./TransactionDetailSummary";

const TRANSFER_TRANSACTION = {
  id: "exp-transfer-1",
  version: 1,
  title: "انتقال بین حساب‌ها",
  categoryId: "",
  amount: 2500000,
  paid: 2500000,
  remaining: 0,
  status: "paid",
  isOverdue: false,
  payments: [],
  purchaseAt: "2026-12-10T10:00:00Z",
  uploaderSubject: "u1",
  accountId: "acc-from",
  toMoneyAccountId: "acc-to",
  referenceNo: "REF-14050920-000123456789",
  personName: "محمدرضا حسینی‌نژاد طباطبایی",
  fileSize: 2048,
} as unknown as Transaction;

describe("TransactionDetailMeta and TransactionDetailSummary full-width layout", () => {
  afterEach(() => {
    cleanup();
  });

  it("renders metadata fields in a single-column grid without truncation and keeps card click handlers", () => {
    const openedAccounts: string[] = [];
    const openedProviders: string[] = [];

    const { container } = renderWithProviders(
      <TransactionDetailMeta
        transaction={TRANSFER_TRANSACTION}
        isTransfer={true}
        categoryName={undefined}
        uploaderName="علی رضایی"
        siteLabel="شعبه مرکزی رستوران فرایتو — تهران"
        accountText="رستوران فرایتو — بانک سامان شعبه ولیعصر"
        toAccountText="رستوران فرایتو — بانک ملت شعبه ونک"
        partyId="party-1"
        partyLabel="شرکت پخش مواد غذایی سپهر ایرانیان"
        onOpenAccount={(id) => openedAccounts.push(id)}
        onOpenProvider={(id) => openedProviders.push(id)}
      />,
    );

    const grid = container.firstElementChild as HTMLElement;
    assert.ok(grid.classList.contains("grid-cols-1"));
    assert.ok(!grid.classList.contains("grid-cols-2"));

    const expectedFullValues = [
      "شعبه مرکزی رستوران فرایتو — تهران",
      "REF-14050920-000123456789",
      "محمدرضا حسینی‌نژاد طباطبایی",
      "رستوران فرایتو — بانک سامان شعبه ولیعصر",
      "رستوران فرایتو — بانک ملت شعبه ونک",
      "شرکت پخش مواد غذایی سپهر ایرانیان",
    ];
    for (const text of expectedFullValues) {
      const valueEl = screen.getByText(text);
      assert.ok(
        !valueEl.classList.contains("truncate"),
        `${text} should not truncate`,
      );
      assert.ok(
        valueEl.classList.contains("break-words"),
        `${text} should wrap`,
      );
    }

    const fromButton = screen
      .getByText("رستوران فرایتو — بانک سامان شعبه ولیعصر")
      .closest("button");
    const toButton = screen
      .getByText("رستوران فرایتو — بانک ملت شعبه ونک")
      .closest("button");
    const providerButton = screen
      .getByText("شرکت پخش مواد غذایی سپهر ایرانیان")
      .closest("button");

    assert.ok(fromButton && toButton && providerButton);
    for (const btn of [fromButton, toButton, providerButton]) {
      const wrapper = btn.parentElement;
      assert.ok(wrapper?.classList.contains("[&>button]:min-h-11"));
      assert.ok(wrapper?.classList.contains("[&>button]:h-auto"));
      assert.ok(wrapper?.classList.contains("[&>button]:whitespace-normal"));
      assert.ok(wrapper?.classList.contains("[&>button]:p-2.5"));
    }

    fireEvent.click(fromButton);
    fireEvent.click(toButton);
    fireEvent.click(providerButton);
    assert.deepEqual(openedAccounts, ["acc-from", "acc-to"]);
    assert.deepEqual(openedProviders, ["party-1"]);
  });

  it("stacks transfer summary accounts in full-width rows without truncation", () => {
    const { container } = renderWithProviders(
      <TransactionDetailSummary
        transaction={TRANSFER_TRANSACTION}
        isTransfer={true}
        accountText="رستوران فرایتو — بانک سامان شعبه ولیعصر"
        toAccountText="رستوران فرایتو — بانک ملت شعبه ونک"
      />,
    );

    const accountsGrid = container.querySelector(".grid");
    assert.ok(accountsGrid?.classList.contains("grid-cols-1"));
    assert.ok(!accountsGrid?.classList.contains("grid-cols-2"));

    const fromEl = screen.getByText("رستوران فرایتو — بانک سامان شعبه ولیعصر");
    const toEl = screen.getByText("رستوران فرایتو — بانک ملت شعبه ونک");
    assert.ok(!fromEl.classList.contains("truncate"));
    assert.ok(!toEl.classList.contains("truncate"));
    assert.ok(fromEl.classList.contains("break-words"));
    assert.ok(toEl.classList.contains("break-words"));
  });
});
