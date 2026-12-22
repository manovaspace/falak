import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { RowList } from "@manovaspace/ui";
import { messages } from "../../../lib/i18n";
import type { Transaction } from "../../../lib/store";
import { opsApi } from "../../../shared/api";
import {
  cleanup,
  fireEvent,
  makeTestQueryClient,
  renderWithProviders,
  screen,
  within,
} from "../../../test/render";
import { transactionCategoryKeys } from "../api/keys";
import { TransactionDirectory } from "./TransactionDirectory";
import { TransactionRow } from "./TransactionRow";

const BASE_TRANSACTION = {
  id: "exp-1",
  title: "خرید لبنیات تازه",
  categoryId: "cat-1",
  categoryNameFA: "لبنیات",
  categoryNameEN: "Dairy",
  amount: 120000,
  paid: 20000,
  remaining: 100000,
  status: "partial",
  isOverdue: false,
  payments: [],
  purchaseAt: "2026-11-01T10:00:00Z",
  uploaderSubject: "u1",
} as unknown as Transaction;

describe("Transactions Row and Directory rendering", () => {
  const origListCats = opsApi.listTransactionCategories.bind(opsApi);

  afterEach(() => {
    cleanup();
    opsApi.listTransactionCategories = origListCats;
  });

  function makeClient() {
    const queryClient = makeTestQueryClient();
    queryClient.setQueryData(transactionCategoryKeys.all, []);
    opsApi.listTransactionCategories = async () => [];
    return queryClient;
  }

  it("renders TransactionDirectory in a flush RowList without table headers", () => {
    renderWithProviders(
      <TransactionDirectory
        query={{ page: 1, size: 20, q: "", filters: {}, sort: "newest" }}
        transactions={[BASE_TRANSACTION]}
        list={{
          total: 1,
          status: "ready",
          hasMore: false,
          loadMore: () => {},
          refetch: () => {},
        }}
        labels={{
          showing: () => "",
          previous: "",
          next: "",
          page: () => "",
          loadMore: "",
        }}
        emptyState={{
          none: <div />,
          noMatch: <div />,
          pageEmpty: <div />,
        }}
        onOpen={() => {}}
      />,
      { queryClient: makeClient() },
    );

    const list = screen.getByRole("list");
    assert.equal(list.getAttribute("data-variant"), "flush");
    assert.equal(within(list).getAllByRole("listitem").length, 1);
    assert.equal(screen.queryByRole("table"), null);
    assert.equal(screen.queryByRole("columnheader"), null);
  });

  it("renders TransactionRow as one Row press target with marker in leading slot and no chevron or trailing control", () => {
    const opened: string[] = [];
    renderWithProviders(
      <RowList variant="flush">
        <TransactionRow
          transaction={BASE_TRANSACTION}
          onOpen={(e) => opened.push(e.id)}
        />
      </RowList>,
      { queryClient: makeClient() },
    );

    const row = screen.getByRole("listitem");
    assert.equal(row.querySelector('[data-slot="row-chevron"]'), null);
    assert.equal(row.querySelector('[data-slot="row-trailing"]'), null);
    const leading = row.querySelector('[data-slot="row-leading"]');
    assert.ok(leading);
    assert.ok(leading.querySelector("svg"));
    assert.equal(row.hasAttribute("data-has-leading"), true);

    const buttons = within(row).getAllByRole("button");
    assert.equal(buttons.length, 1);
    fireEvent.click(buttons[0]!);
    assert.deepEqual(opened, ["exp-1"]);
    assert.equal(row.querySelector('[data-slot="row-check"]'), null);
    assert.equal(row.getAttribute("data-selected"), null);

    const titleEl = screen.getByText("خرید لبنیات تازه");
    assert.ok(titleEl.classList.contains("truncate"));
    assert.ok(titleEl.classList.contains("min-w-0"));
    assert.equal(row.querySelector('[class*="line-clamp"]'), null);
  });

  it("covers all §A.9 entry types and states with markers, pills, signs, and accessible names", () => {
    const client = makeClient();
    const cases: Array<{
      label: string;
      overrides: Partial<Transaction>;
      marker: string;
      pill?: { text: string; icon: string };
      sign?: string;
      hasRemaining?: boolean;
      voided?: boolean;
    }> = [
      {
        label: "out unpaid",
        overrides: {
          id: "c-out-unpaid",
          type: "out",
          status: "unpaid",
          paid: 0,
          remaining: 120000,
        },
        marker: "arrowOut",
        pill: { text: messages.fa.statusUnpaid, icon: "statusUnpaid" },
        sign: "−",
      },
      {
        label: "out partial",
        overrides: {
          id: "c-out-partial",
          type: "out",
          status: "partial",
          paid: 20000,
          remaining: 100000,
        },
        marker: "arrowOut",
        pill: { text: messages.fa.statusPartial, icon: "statusPartial" },
        sign: "−",
        hasRemaining: true,
      },
      {
        label: "out paid",
        overrides: {
          id: "c-out-paid",
          type: "out",
          status: "paid",
          paid: 120000,
          remaining: 0,
        },
        marker: "arrowOut",
        pill: { text: messages.fa.statusPaid, icon: "check" },
        sign: "−",
      },
      {
        label: "out overdue",
        overrides: {
          id: "c-out-overdue",
          type: "out",
          status: "unpaid",
          paid: 0,
          remaining: 120000,
          isOverdue: true,
        },
        marker: "arrowOut",
        pill: { text: messages.fa.transactionStatusOverdue, icon: "warning" },
        sign: "−",
      },
      {
        label: "out overdue+partial",
        overrides: {
          id: "c-out-overdue-partial",
          type: "out",
          status: "partial",
          paid: 20000,
          remaining: 100000,
          isOverdue: true,
        },
        marker: "arrowOut",
        pill: { text: messages.fa.transactionStatusOverdue, icon: "warning" },
        sign: "−",
        hasRemaining: true,
      },
      {
        label: "out void",
        overrides: {
          id: "c-out-void",
          type: "out",
          status: "partial",
          paid: 20000,
          remaining: 100000,
          recordStatus: "void",
        },
        marker: "arrowOut",
        pill: { text: messages.fa.voidedBadge, icon: "statusVoid" },
        sign: "−",
        voided: true,
      },
      {
        label: "in unpaid",
        overrides: {
          id: "c-in-unpaid",
          type: "in",
          status: "unpaid",
          paid: 0,
          remaining: 120000,
        },
        marker: "arrowIn",
        pill: { text: messages.fa.statusUnpaid, icon: "statusUnpaid" },
        sign: "+",
      },
      {
        label: "in void",
        overrides: {
          id: "c-in-void",
          type: "in",
          status: "unpaid",
          paid: 0,
          remaining: 120000,
          recordStatus: "void",
        },
        marker: "arrowIn",
        pill: { text: messages.fa.voidedBadge, icon: "statusVoid" },
        sign: "+",
        voided: true,
      },
      {
        label: "transfer posted",
        overrides: {
          id: "c-transfer-posted",
          type: "transfer",
          status: "paid",
          moneyAccountName: "رستوران فرایتو — سامان",
          toMoneyAccountName: "رستوران فرایتو — ملت",
        },
        marker: "transfer",
      },
      {
        label: "transfer void",
        overrides: {
          id: "c-transfer-void",
          type: "transfer",
          status: "paid",
          recordStatus: "void",
          moneyAccountName: "رستوران فرایتو — سامان",
          toMoneyAccountName: "رستوران فرایتو — ملت",
        },
        marker: "transfer",
        pill: { text: messages.fa.voidedBadge, icon: "statusVoid" },
        voided: true,
      },
      {
        label: "opening posted",
        overrides: {
          id: "c-opening-posted",
          type: "opening",
          status: "paid",
        },
        marker: "flag",
      },
      {
        label: "opening void",
        overrides: {
          id: "c-opening-void",
          type: "opening",
          status: "paid",
          recordStatus: "void",
        },
        marker: "flag",
        pill: { text: messages.fa.voidedBadge, icon: "statusVoid" },
        voided: true,
      },
      {
        label: "adjustment in posted",
        overrides: {
          id: "c-adj-in",
          type: "adjustment",
          adjustmentDirection: "in",
          status: "paid",
        },
        marker: "adjust",
        sign: "+",
      },
      {
        label: "adjustment out void",
        overrides: {
          id: "c-adj-out-void",
          type: "adjustment",
          adjustmentDirection: "out",
          status: "paid",
          recordStatus: "void",
        },
        marker: "adjust",
        pill: { text: messages.fa.voidedBadge, icon: "statusVoid" },
        sign: "−",
        voided: true,
      },
      {
        label: "reversal posted",
        overrides: {
          id: "c-rev-posted",
          type: "reversal",
          status: "paid",
        },
        marker: "undo",
      },
      {
        label: "reversal void",
        overrides: {
          id: "c-rev-void",
          type: "reversal",
          status: "paid",
          recordStatus: "void",
        },
        marker: "undo",
        pill: { text: messages.fa.voidedBadge, icon: "statusVoid" },
        voided: true,
      },
    ];

    renderWithProviders(
      <RowList variant="flush">
        {cases.map((c) => (
          <TransactionRow
            key={c.label}
            transaction={{ ...BASE_TRANSACTION, ...c.overrides }}
            onOpen={() => {}}
          />
        ))}
      </RowList>,
      { queryClient: client },
    );

    const items = screen.getAllByRole("listitem");
    assert.equal(items.length, cases.length);

    cases.forEach((c, idx) => {
      const item = items[idx]!;
      assert.ok(
        item.querySelector(`[data-icon="${c.marker}"]`),
        `${c.label}: missing marker ${c.marker}`,
      );
      const badge = item.querySelector('[data-slot="badge"]');
      if (c.pill) {
        assert.ok(badge, `${c.label}: expected pill`);
        assert.ok(
          badge.textContent?.includes(c.pill.text),
          `${c.label}: expected pill text ${c.pill.text}`,
        );
        assert.ok(
          badge.querySelector(`[data-icon="${c.pill.icon}"]`),
          `${c.label}: expected pill icon ${c.pill.icon}`,
        );
      } else {
        assert.equal(badge, null, `${c.label}: expected no pill`);
      }

      if (c.hasRemaining) {
        assert.ok(
          item.textContent?.includes(`${messages.fa.transactionRemaining} `),
          `${c.label}: expected remaining line`,
        );
      } else {
        assert.ok(
          !item.textContent?.includes(
            `${messages.fa.transactionRemaining} ۱۰۰٬۰۰۰`,
          ),
          `${c.label}: expected no remaining line`,
        );
      }

      if (c.voided) {
        assert.ok(
          !item.className.includes("opacity-"),
          `${c.label}: voided row must not use row opacity`,
        );
        assert.ok(
          item.querySelector(".line-through"),
          `${c.label}: voided row must strike through total/title`,
        );
      }

      assert.ok(
        !item.textContent?.includes(messages.fa.noReceiptBadge),
        `${c.label}: must never show no-receipt chip`,
      );
    });
  });

  it("renders paperclip with localized count, minimal transfer type slot without route, and §A.7 accessible name in fa and en", () => {
    const client = makeClient();
    const transferTransaction: Transaction = {
      ...BASE_TRANSACTION,
      id: "exp-tr",
      type: "transfer",
      title: "شارژ تنخواه آشپزخانه",
      categoryId: "",
      categoryNameFA: "",
      categoryNameEN: "",
      moneyAccountName: "رستوران فرایتو — سامان",
      toMoneyAccountName: "رستوران فرایتو — ملت",
      attachmentCount: 3,
      hasReceipt: false,
      status: "paid",
      paid: 120000,
      remaining: 0,
    };

    renderWithProviders(
      <RowList variant="flush">
        <TransactionRow transaction={transferTransaction} onOpen={() => {}} />
      </RowList>,
      { queryClient: client, locale: "fa" },
    );

    const faRow = screen.getByRole("listitem");
    assert.ok(faRow.querySelector('[data-icon="paperclip"]'));
    assert.ok(faRow.textContent?.includes("۳"));
    assert.ok(!faRow.textContent?.includes("→"));
    assert.ok(!faRow.textContent?.includes("سامان"));
    assert.ok(faRow.textContent?.includes(messages.fa.entryTypeTransfer));
    const faButton = within(faRow).getByRole("button", {
      name: "جابه‌جایی، شارژ تنخواه آشپزخانه، جابه‌جایی، ۱۲۰٬۰۰۰ تومان، ۱۰ آبان، ۳ پیوست",
    });
    assert.ok(faButton);

    cleanup();

    renderWithProviders(
      <RowList variant="flush">
        <TransactionRow
          transaction={{
            ...BASE_TRANSACTION,
            type: "out",
            status: "partial",
            attachmentCount: 2,
          }}
          onOpen={() => {}}
        />
      </RowList>,
      { queryClient: client, locale: "en" },
    );

    const enButton = screen.getByRole("button");
    const enSrOnly = enButton.querySelector(".sr-only")?.textContent ?? "";
    assert.ok(
      enSrOnly.includes(
        `${messages.en.entryTypeOut}, خرید لبنیات تازه, Dairy, ${messages.en.entryDirectionOut} 120,000 ${messages.en.toman}, ${messages.en.statusPartial}, ${messages.en.transactionRemaining} 100,000 ${messages.en.toman}`,
      ),
      `unexpected en sr-only: ${enSrOnly}`,
    );
    assert.ok(enSrOnly.includes("2 attachments"));
  });

  it("shows remaining amount only when partially paid", () => {
    const client = makeClient();
    renderWithProviders(
      <RowList variant="flush">
        <TransactionRow transaction={BASE_TRANSACTION} onOpen={() => {}} />
        <TransactionRow
          transaction={{
            ...BASE_TRANSACTION,
            id: "exp-unpaid",
            title: "پرداخت نشده",
            paid: 0,
            remaining: 120000,
            status: "unpaid",
          }}
          onOpen={() => {}}
        />
        <TransactionRow
          transaction={{
            ...BASE_TRANSACTION,
            id: "exp-paid",
            title: "تسویه شده",
            paid: 120000,
            remaining: 0,
            status: "paid",
          }}
          onOpen={() => {}}
        />
      </RowList>,
      { queryClient: client },
    );

    const items = screen.getAllByRole("listitem");
    assert.ok(
      within(items[0]!).getAllByText(
        new RegExp(messages.fa.transactionRemaining),
      ).length > 0,
    );
    assert.equal(
      within(items[1]!).queryByText(
        new RegExp(messages.fa.transactionRemaining),
      ),
      null,
    );
    assert.equal(
      within(items[2]!).queryByText(
        new RegExp(messages.fa.transactionRemaining),
      ),
      null,
    );

    // Payment status precedes remaining amount in one min-h-5.5 row (right of remaining in RTL).
    const partialStatus = within(items[0]!).getByText(
      messages.fa.statusPartial,
    );
    const statusRow = partialStatus.closest("div");
    assert.ok(statusRow?.className.includes("min-h-5.5"));
    const statusText = statusRow?.textContent ?? "";
    assert.ok(statusText.includes(messages.fa.transactionRemaining));
    assert.ok(
      statusText.indexOf(messages.fa.statusPartial) <
        statusText.indexOf(messages.fa.transactionRemaining),
    );
  });

  it("preserves denormalized historic category names in fa and en", () => {
    renderWithProviders(
      <RowList variant="flush">
        <TransactionRow transaction={BASE_TRANSACTION} onOpen={() => {}} />
      </RowList>,
      { queryClient: makeClient(), locale: "fa" },
    );
    assert.ok(screen.getByText("لبنیات"));

    cleanup();

    renderWithProviders(
      <RowList variant="flush">
        <TransactionRow transaction={BASE_TRANSACTION} onOpen={() => {}} />
      </RowList>,
      { queryClient: makeClient(), locale: "en" },
    );
    assert.ok(screen.getByText("Dairy"));
  });
});
