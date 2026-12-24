import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import type { FinancePayment } from "@falak/core/api/generated";
import { SearchParamsContext } from "next/dist/shared/lib/hooks-client-context.shared-runtime";
import { messages } from "../../lib/i18n";
import { GENERAL_PAYMENT_METHODS } from "../../lib/payment-rules";
import { opsApi } from "../../shared/api";
import {
  cleanup,
  fireEvent,
  makeTestQueryClient,
  renderWithProviders,
  renderWithRouter,
  resetTestSession,
  screen,
  seedTestSession,
  within,
} from "../../test/render";
import {
  financePaymentKeys,
  moneyAccountKeys,
  partyDirectoryKeys,
  providerKeys,
} from "./api/keys";
import { FinancePaymentDetailSheet } from "./FinancePaymentDetailSheet";
import FinancePaymentsPage from "./FinancePaymentsPage";
import { RecordFinancePaymentSheet } from "./RecordFinancePaymentSheet";

const SAMPLE_PAYMENT: FinancePayment = {
  id: "pay-1",
  direction: "out",
  method: "bank_transfer",
  entered_amount: "100000",
  amount_minor_units: "1000000",
  allocated_minor_units: "400000",
  unallocated_minor_units: "600000",
  money_account_id: "acc-1",
  money_account_label: "بانک ملت",
  counterparty_party_id: "party-1",
  counterparty_name: "تامین‌کننده اول",
  paid_at: "2026-11-01T10:00:00Z",
  recorded_at: "2026-11-01T10:00:00Z",
  recorded_by_subject: "u1",
  recorded_by_name: "علی",
  reference: null,
  note: null,
  voided_at: null,
  void_reason: null,
  allocations: [
    {
      id: "alloc-1",
      entry_id: "entry-1",
      amount_minor_units: "200000",
      restricted: true,
      entry_title: "عنوان مخفی",
      category_name_fa: "دسته مخفی",
      category_name_en: "Hidden cat",
      created_at: "2026-11-01T10:00:00Z",
    },
    {
      id: "alloc-2",
      entry_id: "entry-2",
      amount_minor_units: "200000",
      restricted: false,
      entry_title: "فاکتور لبنیات",
      category_name_fa: "مواد اولیه",
      category_name_en: "Ingredients",
      created_at: "2026-11-01T10:00:00Z",
    },
  ],
};

describe("finance payments page and sheets", () => {
  const origListPayments = opsApi.listFinancePayments.bind(opsApi);
  const origGetPayment = opsApi.getFinancePayment.bind(opsApi);
  const origListMoney = opsApi.listMoneyAccounts.bind(opsApi);
  const origListProvs = opsApi.listProviders.bind(opsApi);
  const origListEntries = opsApi.listEntries.bind(opsApi);
  const origSpread = opsApi.spreadFinancePayment.bind(opsApi);
  const origRecord = opsApi.recordFinancePayment.bind(opsApi);

  afterEach(() => {
    cleanup();
    resetTestSession();
    opsApi.listFinancePayments = origListPayments;
    opsApi.getFinancePayment = origGetPayment;
    opsApi.listMoneyAccounts = origListMoney;
    opsApi.listProviders = origListProvs;
    opsApi.listEntries = origListEntries;
    opsApi.spreadFinancePayment = origSpread;
    opsApi.recordFinancePayment = origRecord;
  });

  it("gates standalone payment creation on finance.payments.record inside AppListPage", () => {
    seedTestSession([]);
    const queryClient = makeTestQueryClient();
    const emptyPage = { items: [], page: 1, page_size: 100, total: 0 };
    queryClient.setQueryData(financePaymentKeys.list({}), emptyPage);
    opsApi.listFinancePayments = async () => emptyPage;

    const { container } = renderWithRouter(
      <SearchParamsContext.Provider value={new URLSearchParams()}>
        <FinancePaymentsPage />
      </SearchParamsContext.Provider>,
      { queryClient, pathname: "/finance/payments" },
    );
    assert.ok(container.querySelector('[data-slot="list-page"]'));
    assert.equal(
      screen.queryByRole("button", {
        name: messages.fa.recordStandalonePayment,
      }),
      null,
    );

    cleanup();
    resetTestSession();

    seedTestSession(["finance.payments.record"]);
    const populatedPage = {
      items: [SAMPLE_PAYMENT],
      page: 1,
      page_size: 100,
      total: 1,
    };
    queryClient.setQueryData(financePaymentKeys.list({}), populatedPage);
    opsApi.listFinancePayments = async () => populatedPage;
    renderWithRouter(
      <SearchParamsContext.Provider value={new URLSearchParams()}>
        <FinancePaymentsPage />
      </SearchParamsContext.Provider>,
      { queryClient, pathname: "/finance/payments" },
    );
    // Desktop header + mobile FAB from AppListPage (no extra standalone FAB).
    assert.equal(
      screen.getAllByRole("button", {
        name: messages.fa.recordStandalonePayment,
      }).length,
      2,
    );
  });

  it("hides restricted allocation titles/categories and gates allocate + void on permissions", async () => {
    const queryClient = makeTestQueryClient();
    queryClient.setQueryData(
      financePaymentKeys.detail("pay-1"),
      SAMPLE_PAYMENT,
    );
    opsApi.getFinancePayment = async () => SAMPLE_PAYMENT;
    opsApi.spreadFinancePayment = async () => ({
      total_amount_minor_units: "600000",
      allocated_minor_units: "200000",
      unallocated_minor_units: "400000",
      allocations: [
        {
          entry_id: "e-open",
          entry_title: "قبض برق",
          category_name_fa: "قبوض",
          category_name_en: "Bills",
          occurred_at: "2026-11-01T10:00:00Z",
          total_minor_units: "200000",
          amount_minor_units: "200000",
          remaining_minor_units: "200000",
          suggested_minor_units: "200000",
        },
      ],
    });

    seedTestSession([]);
    renderWithRouter(
      <FinancePaymentDetailSheet
        paymentId="pay-1"
        row={SAMPLE_PAYMENT}
        onClose={() => {}}
        onMissing={() => {}}
      />,
      { queryClient },
    );

    const dialog = screen.getByRole("dialog");
    assert.ok(within(dialog).getByText(messages.fa.accountBindingUnavailable));
    assert.equal(within(dialog).queryByText("عنوان مخفی"), null);
    assert.equal(within(dialog).queryByText("دسته مخفی"), null);
    assert.ok(within(dialog).getByText("فاکتور لبنیات"));
    assert.ok(within(dialog).getByText("مواد اولیه"));

    assert.equal(
      within(dialog).queryByRole("button", {
        name: messages.fa.allocatePrepaymentAction,
      }),
      null,
    );
    assert.equal(
      within(dialog).queryByRole("button", { name: messages.fa.voidPayment }),
      null,
    );

    cleanup();
    resetTestSession();

    seedTestSession(["finance.payments.record", "finance.payments.void"]);
    renderWithRouter(
      <FinancePaymentDetailSheet
        paymentId="pay-1"
        row={SAMPLE_PAYMENT}
        onClose={() => {}}
        onMissing={() => {}}
      />,
      { queryClient },
    );

    const privilegedDialog = screen.getByRole("dialog");
    fireEvent.click(
      within(privilegedDialog).getByRole("button", {
        name: messages.fa.allocatePrepaymentAction,
      }),
    );
    assert.ok(
      await within(privilegedDialog).findByText(
        messages.fa.allocatePrepaymentTitle,
      ),
    );

    fireEvent.click(
      within(privilegedDialog).getByRole("button", {
        name: messages.fa.cancel,
      }),
    );
    fireEvent.click(
      within(privilegedDialog).getByRole("button", {
        name: messages.fa.voidPayment,
      }),
    );
    const dialogs = screen.getAllByRole("dialog");
    assert.ok(
      within(dialogs[dialogs.length - 1]!).getByText(
        messages.fa.voidPaymentTitle,
      ),
    );
  });

  it("RecordFinancePaymentSheet renders closed methods, requires active MoneyAccount, and submits with idempotencyKey", async () => {
    seedTestSession(["finance.payments.record"]);
    const queryClient = makeTestQueryClient();
    const accounts = [
      {
        id: "acc-1",
        kind: "cash" as const,
        label: "صندوق",
        currency: "IRR",
        balanceMinorUnits: 0,
        isTipBox: false,
        isActive: true,
        allowedActions: [],
      },
      {
        id: "acc-2",
        kind: "bank" as const,
        label: "بانک",
        currency: "IRR",
        balanceMinorUnits: 0,
        isTipBox: false,
        isActive: true,
        allowedActions: [],
      },
    ];
    queryClient.setQueryData(moneyAccountKeys.list("", false), accounts);
    queryClient.setQueryData(providerKeys.list("", false), []);
    queryClient.setQueryData(partyDirectoryKeys.options(false), []);
    opsApi.listMoneyAccounts = async () => [];
    opsApi.listProviders = async () => [];

    let recordedPayload: Record<string, unknown> | undefined;
    opsApi.recordFinancePayment = async (body) => {
      recordedPayload = body as unknown as Record<string, unknown>;
      return {
        ...SAMPLE_PAYMENT,
        id: "pay-new",
      };
    };

    renderWithProviders(
      <RecordFinancePaymentSheet open={true} onOpenChange={() => {}} />,
      { queryClient },
    );

    const dialog = screen.getByRole("dialog");
    const methodTrigger = within(dialog).getByRole("combobox", {
      name: messages.fa.paymentMethod,
    });
    assert.ok(methodTrigger);
    fireEvent.click(methodTrigger);
    assert.equal(
      screen.getAllByRole("option").length,
      GENERAL_PAYMENT_METHODS.length,
    );
    fireEvent.keyDown(methodTrigger, { key: "Escape" });

    const submitBtn = within(dialog).getByRole("button", {
      name: messages.fa.recordStandalonePayment,
    }) as HTMLButtonElement;
    assert.equal(submitBtn.disabled, true);

    fireEvent.change(
      within(dialog).getByLabelText(new RegExp(messages.fa.amount)),
      { target: { value: "50000" } },
    );
    // Still disabled without a MoneyAccount selected.
    assert.equal(submitBtn.disabled, true);

    fireEvent.click(
      within(dialog).getByLabelText(
        new RegExp(`^${messages.fa.transactionAccount}`),
      ),
    );
    const dialogs = screen.getAllByRole("dialog");
    const picker = dialogs[dialogs.length - 1]!;
    fireEvent.click(within(picker).getByRole("button", { name: "صندوق" }));

    assert.equal(submitBtn.disabled, false);
    fireEvent.click(submitBtn);
    await new Promise((resolve) => setTimeout(resolve, 20));
    assert.equal(recordedPayload?.money_account_id, "acc-1");
    assert.ok(typeof recordedPayload?.idempotency_key === "string");
  });
});
