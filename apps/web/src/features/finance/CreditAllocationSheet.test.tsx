import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import type { Entry, EntryInstallment } from "@falak/core/api/generated";
import { waitFor } from "@testing-library/react";
import { messages } from "../../lib/i18n";
import type { Transaction } from "../../lib/store";
import { opsApi } from "../../shared/api";
import {
  cleanup,
  fireEvent,
  makeTestQueryClient,
  renderWithProviders,
  resetTestSession,
  screen,
  seedTestSession,
  within,
} from "../../test/render";
import {
  financeAccountKeys,
  moneyAccountKeys,
  transactionCategoryKeys,
} from "./api/keys";
import { CreditAllocationSheet } from "./CreditAllocationSheet";
import { TransactionDetailView } from "./transactions/TransactionDetailView";

const BASE_CREDIT_ENTRY: Transaction = {
  id: "credit-1",
  type: "in",
  version: 1,
  recordStatus: "posted",
  title: "بستانکاری مرجوعی",
  categoryId: "cat-1",
  amount: 50000,
  paid: 0,
  remaining: 50000,
  status: "unpaid",
  isOverdue: false,
  payments: [],
  counterpartyPartyId: "party-1",
  counterpartyName: "تامین‌کننده الف",
  purchaseAt: "2026-12-01T10:00:00Z",
  uploaderSubject: "u1",
  uploaderName: "علی",
  createdAt: "2026-12-01T10:00:00Z",
};

const SAMPLE_INSTALLMENTS: EntryInstallment[] = [
  {
    id: "inst-1",
    installment_no: 1,
    due_on: "2026-11-15",
    amount_minor_units: "500000",
    paid_minor_units: "500000",
    remaining_minor_units: "0",
    status: "paid",
    created_at: "2026-11-01T10:00:00Z",
  },
  {
    id: "inst-2",
    installment_no: 2,
    due_on: "2026-12-01",
    amount_minor_units: "500000",
    paid_minor_units: "200000",
    remaining_minor_units: "300000",
    status: "partial",
    created_at: "2026-11-01T10:00:00Z",
  },
  {
    id: "inst-3",
    installment_no: 3,
    due_on: "2026-12-20",
    amount_minor_units: "500000",
    paid_minor_units: "0",
    remaining_minor_units: "500000",
    status: "unpaid",
    created_at: "2026-11-01T10:00:00Z",
  },
  {
    id: "inst-4",
    installment_no: 4,
    due_on: "2026-10-01",
    amount_minor_units: "500000",
    paid_minor_units: "0",
    remaining_minor_units: "500000",
    status: "overdue",
    created_at: "2026-11-01T10:00:00Z",
  },
];

describe("Installment schedule display (D5) and Credit Allocation (D4)", () => {
  const origListCats = opsApi.listTransactionCategories.bind(opsApi);
  const origListAccs = opsApi.listAccounts.bind(opsApi);
  const origListMoney = opsApi.listMoneyAccounts.bind(opsApi);
  const origListAllocs = opsApi.listEntryCreditAllocations.bind(opsApi);
  const origCreateAlloc = opsApi.createEntryCreditAllocation.bind(opsApi);
  const origListEntries = opsApi.listEntries.bind(opsApi);

  afterEach(() => {
    cleanup();
    resetTestSession();
    opsApi.listTransactionCategories = origListCats;
    opsApi.listAccounts = origListAccs;
    opsApi.listMoneyAccounts = origListMoney;
    opsApi.listEntryCreditAllocations = origListAllocs;
    opsApi.createEntryCreditAllocation = origCreateAlloc;
    opsApi.listEntries = origListEntries;
  });

  function makeClient() {
    const queryClient = makeTestQueryClient();
    queryClient.setQueryData(transactionCategoryKeys.all, []);
    queryClient.setQueryData(financeAccountKeys.list("", true), []);
    queryClient.setQueryData(moneyAccountKeys.list("", true), []);
    opsApi.listTransactionCategories = async () => [];
    opsApi.listAccounts = async () => [];
    opsApi.listMoneyAccounts = async () => [];
    opsApi.listEntryCreditAllocations = async () => ({ items: [] });
    return queryClient;
  }

  it("renders installment schedule rows with statuses when entry.installments is non-empty", () => {
    seedTestSession(["finance.entries.read"]);
    const queryClient = makeClient();
    const transactionWithInstallments = {
      ...BASE_CREDIT_ENTRY,
      type: "out" as const,
      installments: SAMPLE_INSTALLMENTS,
    };

    renderWithProviders(
      <TransactionDetailView
        transaction={transactionWithInstallments}
        categoryName="مواد اولیه"
        uploaderName="علی"
        canRecord={false}
        detailStatus="ready"
        notice={null}
        onRetryDetail={() => {}}
        onRecordPayment={() => {}}
        onVoid={() => {}}
      />,
      { queryClient },
    );

    assert.ok(screen.getByText(messages.fa.installmentScheduleTitle));
    assert.ok(screen.getAllByText(messages.fa.statusPaid).length >= 1);
    assert.ok(screen.getAllByText(messages.fa.statusPartial).length >= 1);
    assert.ok(screen.getAllByText(messages.fa.statusUnpaid).length >= 1);
    assert.ok(
      screen.getAllByText(messages.fa.transactionStatusOverdue).length >= 1,
    );
  });

  it("shows existing credit allocations and gates Allocate credit button on in-entry + counterparty + remaining + permission", async () => {
    seedTestSession(["finance.entries.read", "finance.entries.write"]);
    const queryClient = makeClient();
    opsApi.listEntryCreditAllocations = async () => ({
      items: [
        {
          id: "alloc-1",
          credit_entry_id: "credit-1",
          target_entry_id: "bill-9",
          amount_minor_units: "150000",
          created_at: "2026-12-05T12:00:00Z",
        },
      ],
    });

    renderWithProviders(
      <TransactionDetailView
        transaction={BASE_CREDIT_ENTRY}
        categoryName="مرجوعی"
        uploaderName="علی"
        canRecord={true}
        detailStatus="ready"
        notice={null}
        onRetryDetail={() => {}}
        onRecordPayment={() => {}}
        onVoid={() => {}}
      />,
      { queryClient },
    );

    assert.ok(
      screen.getByRole("button", { name: messages.fa.allocateCreditToBill }),
    );
    await waitFor(() => {
      assert.ok(screen.getByText(messages.fa.creditAllocatedToBill));
    });

    cleanup();
    seedTestSession(["finance.entries.read"]);
    renderWithProviders(
      <TransactionDetailView
        transaction={BASE_CREDIT_ENTRY}
        categoryName="مرجوعی"
        uploaderName="علی"
        canRecord={false}
        detailStatus="ready"
        notice={null}
        onRetryDetail={() => {}}
        onRecordPayment={() => {}}
        onVoid={() => {}}
      />,
      { queryClient: makeClient() },
    );
    assert.equal(
      screen.queryByRole("button", { name: messages.fa.allocateCreditToBill }),
      null,
    );
  });

  it("lists open out bills for the counterparty, caps amount at min(credit, bill), and submits allocation", async () => {
    seedTestSession(["finance.entries.read", "finance.entries.write"]);
    const queryClient = makeClient();

    const openBill = {
      id: "bill-1",
      type: "out",
      version: 1,
      record_status: "posted",
      title: "فاکتور آرد",
      entered_amount: "80000",
      amount_paid_units: "500000",
      amount_remaining_units: "300000", // 30,000 Toman remaining (< 50,000 credit remaining)
      occurred_at: "2026-12-02T10:00:00Z",
      purchase_at: "2026-12-02T10:00:00Z",
      recorded_by_subject: "u1",
      recorded_by_name: "علی",
      uploader_subject: "u1",
      uploader_name: "علی",
      attachment_count: 0,
      has_receipt: false,
      recorded_at: "2026-12-02T10:00:00Z",
      created_at: "2026-12-02T10:00:00Z",
    } as unknown as Entry;

    opsApi.listEntries = async () => ({
      items: [openBill],
      total: 1,
      page: 1,
      page_size: 100,
    });

    let submitted: {
      id: string;
      target_entry_id: string;
      amount_minor_units: string;
    } | null = null;
    opsApi.createEntryCreditAllocation = async (id, body) => {
      submitted = { id, ...body };
      return {
        id: "alloc-new",
        credit_entry_id: id,
        target_entry_id: body.target_entry_id,
        amount_minor_units: body.amount_minor_units,
        created_at: "2026-12-10T10:00:00Z",
      };
    };

    let closed = false;
    renderWithProviders(
      <CreditAllocationSheet
        open={true}
        onClose={() => {
          closed = true;
        }}
        creditEntry={BASE_CREDIT_ENTRY}
      />,
      { queryClient },
    );

    const dialog = screen.getByRole("dialog");
    await waitFor(() => {
      assert.ok(within(dialog).getByText("فاکتور آرد"));
    });

    fireEvent.click(within(dialog).getByText("فاکتور آرد"));

    const amountInput = within(dialog).getByRole("textbox") as HTMLInputElement;
    // Pre-filled with min(50000 credit, 30000 bill) = 30000
    assert.equal(amountInput.value.replace(/[^\d۰-۹]/g, ""), "۳۰۰۰۰");

    // Exceeding cap disables submit
    fireEvent.change(amountInput, { target: { value: "40000" } });
    const submitBtn = within(dialog).getByRole("button", {
      name: messages.fa.creditAllocationSubmit,
    }) as HTMLButtonElement;
    assert.equal(submitBtn.disabled, true);

    // Valid amount within cap enables submit and sends minor units (25000 Toman -> 250000 Rial)
    fireEvent.change(amountInput, { target: { value: "25000" } });
    assert.equal(submitBtn.disabled, false);
    fireEvent.click(submitBtn);

    await waitFor(() => {
      assert.ok(submitted);
      assert.equal(closed, true);
    });
    assert.deepEqual(submitted, {
      id: "credit-1",
      target_entry_id: "bill-1",
      amount_minor_units: "250000",
    });
  });
});
