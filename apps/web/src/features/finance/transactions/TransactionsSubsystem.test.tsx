import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import type { Entry } from "@falak/core/api/generated";
import { SearchParamsContext } from "next/dist/shared/lib/hooks-client-context.shared-runtime";
import { navigationFor } from "../../../lib/access";
import type { Can } from "../../../lib/capabilities";
import { canOf } from "../../../lib/capabilities";
import { messages } from "../../../lib/i18n";
import { asTransactionId } from "../../../lib/list";
import { operationsForPermissions } from "../../../lib/operations";
import { opsApi } from "../../../shared/api";
import {
  cleanup,
  fireEvent,
  makeTestQueryClient,
  renderWithRouter,
  resetTestSession,
  screen,
  seedTestSession,
  within,
} from "../../../test/render";
import {
  moneyAccountKeys,
  providerKeys,
  transactionCategoryKeys,
  transactionKeys,
} from "../api/keys";
import { categoryName, type TransactionCategory } from "../model/categories";
import TransactionsPage from "./TransactionsPage";

const adminPermissions = canOf([
  "inventory.catalog.manage",
  "inventory.balance.read",
  "finance.entries.read",
  "finance.categories.manage",
  "users.staff.manage",
  "reports.read",
]);
const staffPermissions = canOf([
  "inventory.catalog.read",
  "inventory.write",
  "movements.read.own",
]);

describe("Transactions Subsystem", () => {
  const origListCats = opsApi.listTransactionCategories.bind(opsApi);
  const origListEntries = opsApi.listEntries.bind(opsApi);
  const origListMoney = opsApi.listMoneyAccounts.bind(opsApi);
  const origListProvs = opsApi.listProviders.bind(opsApi);

  afterEach(() => {
    cleanup();
    resetTestSession();
    opsApi.listTransactionCategories = origListCats;
    opsApi.listEntries = origListEntries;
    opsApi.listMoneyAccounts = origListMoney;
    opsApi.listProviders = origListProvs;
  });

  it("resolves category names localized or falls back to id", () => {
    const categories: TransactionCategory[] = [
      {
        id: "cat-1",
        parent_id: null,
        depth: 1,
        nature: "cost_of_sales",
        nature_locked: false,
        slug: "ingredients",
        name_fa: "مواد اولیه",
        name_en: "Ingredients",
        standard_category_code: "ingredients",
        field_toggles: {
          counterparty: "optional",
          person: "optional",
          site: "optional",
          item_lines: "optional",
          attachment: "optional",
          period: "optional",
        },
        sort_order: 1,
        is_active: true,
      },
    ];
    assert.equal(categoryName(categories, "cat-1", "fa"), "مواد اولیه");
    assert.equal(categoryName(categories, "cat-1", "en"), "Ingredients");
    assert.equal(categoryName(categories, "missing-id", "fa"), "missing-id");
  });

  it("configures operations menu based on permissions", () => {
    const adminOps = operationsForPermissions(
      canOf([
        "inventory.receive",
        "inventory.write",
        "inventory.adjust",
        "finance.entries.write",
      ]),
    );
    assert.deepEqual(adminOps, [
      "receive",
      "transfer",
      "consume",
      "waste",
      "adjust",
      "transaction",
    ]);
    const staffOps = operationsForPermissions(
      canOf(["inventory.receive", "inventory.write"]),
    );
    assert.deepEqual(staffOps, ["receive", "transfer", "consume", "waste"]);
    assert.equal(staffOps.includes("transaction"), false);
    assert.equal(staffOps.includes("adjust"), false);
  });

  it("shows the finance module with transactions to admin and hides it from staff", () => {
    const enabled = new Set(["inventory", "finance"]);
    const financeFor = (permissions: Can) =>
      navigationFor(permissions, enabled).modules.find(
        (group) => group.manifest.key === "finance",
      );

    const adminFinance = financeFor(adminPermissions);
    assert.equal(
      adminFinance?.sections.some((section) => section.key === "transactions"),
      true,
    );
    assert.equal(
      adminFinance?.sections.some((section) => section.key === "categories"),
      true,
    );

    const readOnlyFinance = financeFor(canOf(["finance.entries.read"]));
    assert.equal(
      readOnlyFinance?.sections.some(
        (section) => section.key === "transactions",
      ),
      true,
    );
    assert.equal(
      readOnlyFinance?.sections.some((section) => section.key === "categories"),
      false,
    );
    assert.equal(financeFor(staffPermissions), undefined);
  });

  it("renders TransactionsPage inside AppListPage with filter sheet, removable chips and search count", () => {
    seedTestSession(["finance.entries.read"]);
    const queryClient = makeTestQueryClient();
    queryClient.setQueryData(transactionCategoryKeys.all, []);
    queryClient.setQueryData(moneyAccountKeys.list("", true), []);
    queryClient.setQueryData(providerKeys.list("", true), []);
    queryClient.setQueryData(
      transactionKeys.listInfinite({ status: "unpaid", sort: "newest" }),
      {
        pages: [{ items: [], page: 1, page_size: 20, total: 2 }],
        pageParams: [1],
      },
    );
    opsApi.listTransactionCategories = async () => [];
    opsApi.listMoneyAccounts = async () => [];
    opsApi.listProviders = async () => [];
    opsApi.listEntries = async () => ({
      items: [],
      page: 1,
      page_size: 20,
      total: 2,
    });

    const { container } = renderWithRouter(
      <SearchParamsContext.Provider
        value={new URLSearchParams("status=unpaid")}
      >
        <TransactionsPage
          onOpenTransactionWizard={() => {}}
          recordPayment={async () => {
            throw new Error("unused");
          }}
          voidPayment={async () => {}}
        />
      </SearchParamsContext.Provider>,
      { queryClient, pathname: "/finance/transactions" },
    );

    const listPage = container.querySelector('[data-slot="list-page"]');
    assert.ok(listPage);
    assert.ok(listPage.querySelector('[data-sticky="true"]'));

    assert.ok(
      screen.getByRole("textbox", {
        name: messages.fa.searchTransactionsCount.replace("{n}", "۲"),
      }),
    );

    const chip = screen.getByRole("button", {
      name: `${messages.fa.clearFilter}: ${messages.fa.statusUnpaid}`,
    });
    assert.ok(chip);

    fireEvent.click(screen.getByRole("button", { name: messages.fa.filters }));
    const dialog = screen.getByRole("dialog");
    assert.ok(within(dialog).getByText(messages.fa.status));
    assert.ok(within(dialog).getByText(messages.fa.transactionCategory));
  });

  it("keeps ?transaction=<id> in the URL while the sheet is open and removes it on close", () => {
    seedTestSession(["finance.entries.read"]);
    const sampleEntry = {
      id: "tx-1",
      type: "out",
      version: 1,
      title: "خرید تست",
      category_id: "cat-1",
      category_slug: "ingredients",
      category_name_fa: "مواد اولیه",
      category_name_en: "Ingredients",
      status: "posted",
      record_status: "posted",
      payment_status: "unpaid",
      currency_code: "IRR",
      currency_label: "Toman",
      denomination_code: "TOMAN",
      entered_amount: "100000",
      amount_minor_units: "1000000",
      amount_paid_units: "0",
      amount_remaining_units: "1000000",
      is_overdue: false,
      occurred_at: "2026-11-01T10:00:00Z",
      purchase_at: "2026-11-01T10:00:00Z",
      recorded_by_subject: "u1",
      recorded_by_name: "Admin",
      uploader_subject: "u1",
      uploader_name: "Admin",
      attachment_count: 0,
      has_receipt: false,
      recorded_at: "2026-11-01T10:00:00Z",
      created_at: "2026-11-01T10:00:00Z",
    } as unknown as Entry;
    const origUrl = window.location.href;
    window.history.replaceState(
      window.history.state,
      "",
      "/finance/transactions?status=unpaid&transaction=tx-1",
    );
    const queryClient = makeTestQueryClient();
    queryClient.setQueryData(transactionCategoryKeys.all, []);
    queryClient.setQueryData(moneyAccountKeys.list("", true), []);
    queryClient.setQueryData(providerKeys.list("", true), []);
    queryClient.setQueryData(
      transactionKeys.listInfinite({ status: "unpaid", sort: "newest" }),
      {
        pages: [{ items: [sampleEntry], page: 1, page_size: 20, total: 1 }],
        pageParams: [1],
      },
    );
    queryClient.setQueryData(transactionKeys.detail(asTransactionId("tx-1")), {
      entry: sampleEntry,
      payments: [],
      files: [],
      lines: [],
      revisions: [],
    });
    opsApi.listTransactionCategories = async () => [];
    opsApi.listMoneyAccounts = async () => [];
    opsApi.listProviders = async () => [];
    opsApi.listEntries = async () => ({
      items: [sampleEntry],
      page: 1,
      page_size: 20,
      total: 1,
    });

    try {
      renderWithRouter(
        <SearchParamsContext.Provider
          value={new URLSearchParams("status=unpaid&transaction=tx-1")}
        >
          <TransactionsPage
            onOpenTransactionWizard={() => {}}
            recordPayment={async () => {
              throw new Error("unused");
            }}
            voidPayment={async () => {}}
          />
        </SearchParamsContext.Provider>,
        { queryClient, pathname: "/finance/transactions" },
      );

      let params = new URLSearchParams(window.location.search);
      assert.equal(params.get("status"), "unpaid");
      assert.equal(params.get("transaction"), "tx-1");

      const closeBtn = screen.getByRole("button", { name: messages.fa.close });
      fireEvent.click(closeBtn);

      params = new URLSearchParams(window.location.search);
      assert.equal(params.get("status"), "unpaid");
      assert.equal(params.get("transaction"), null);

      const row = screen.getByText("خرید تست");
      fireEvent.click(row);

      params = new URLSearchParams(window.location.search);
      assert.equal(params.get("status"), "unpaid");
      assert.equal(params.get("transaction"), "tx-1");
    } finally {
      window.history.replaceState(window.history.state, "", origUrl);
    }
  });
});
