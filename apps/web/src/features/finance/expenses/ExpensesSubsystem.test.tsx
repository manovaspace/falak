import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { SearchParamsContext } from "next/dist/shared/lib/hooks-client-context.shared-runtime";
import { navigationFor } from "../../../lib/access";
import type { Can } from "../../../lib/capabilities";
import { canOf } from "../../../lib/capabilities";
import { messages } from "../../../lib/i18n";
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
  expenseCategoryKeys,
  expenseKeys,
  moneyAccountKeys,
  providerKeys,
} from "../api/keys";
import { categoryName, type ExpenseCategory } from "../model/categories";
import ExpensesPage from "./ExpensesPage";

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

describe("Expenses Subsystem", () => {
  const origListCats = opsApi.listExpenseCategories.bind(opsApi);
  const origListEntries = opsApi.listEntries.bind(opsApi);
  const origListMoney = opsApi.listMoneyAccounts.bind(opsApi);
  const origListProvs = opsApi.listProviders.bind(opsApi);

  afterEach(() => {
    cleanup();
    resetTestSession();
    opsApi.listExpenseCategories = origListCats;
    opsApi.listEntries = origListEntries;
    opsApi.listMoneyAccounts = origListMoney;
    opsApi.listProviders = origListProvs;
  });

  it("resolves category names localized or falls back to id", () => {
    const categories: ExpenseCategory[] = [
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
      "expense",
    ]);
    const staffOps = operationsForPermissions(
      canOf(["inventory.receive", "inventory.write"]),
    );
    assert.deepEqual(staffOps, ["receive", "transfer", "consume", "waste"]);
    assert.equal(staffOps.includes("expense"), false);
    assert.equal(staffOps.includes("adjust"), false);
  });

  it("shows the finance module with expenses to admin and hides it from staff", () => {
    const enabled = new Set(["inventory", "finance"]);
    const financeFor = (permissions: Can) =>
      navigationFor(permissions, enabled).modules.find(
        (group) => group.manifest.key === "finance",
      );

    const adminFinance = financeFor(adminPermissions);
    assert.equal(
      adminFinance?.sections.some((section) => section.key === "expenses"),
      true,
    );
    assert.equal(
      adminFinance?.sections.some((section) => section.key === "categories"),
      true,
    );

    const readOnlyFinance = financeFor(canOf(["finance.entries.read"]));
    assert.equal(
      readOnlyFinance?.sections.some((section) => section.key === "expenses"),
      true,
    );
    assert.equal(
      readOnlyFinance?.sections.some((section) => section.key === "categories"),
      false,
    );
    assert.equal(financeFor(staffPermissions), undefined);
  });

  it("renders ExpensesPage inside AppListPage with filter sheet, removable chips and search count", () => {
    seedTestSession(["finance.entries.read"]);
    const queryClient = makeTestQueryClient();
    queryClient.setQueryData(expenseCategoryKeys.all, []);
    queryClient.setQueryData(moneyAccountKeys.list("", true), []);
    queryClient.setQueryData(providerKeys.list("", true), []);
    queryClient.setQueryData(
      expenseKeys.listInfinite({ status: "unpaid", sort: "newest" }),
      {
        pages: [{ items: [], page: 1, page_size: 20, total: 2 }],
        pageParams: [1],
      },
    );
    opsApi.listExpenseCategories = async () => [];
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
        <ExpensesPage
          onOpenExpenseWizard={() => {}}
          recordPayment={async () => {
            throw new Error("unused");
          }}
          voidPayment={async () => {}}
        />
      </SearchParamsContext.Provider>,
      { queryClient, pathname: "/finance/expenses" },
    );

    const listPage = container.querySelector('[data-slot="list-page"]');
    assert.ok(listPage);
    assert.ok(listPage.querySelector('[data-sticky="true"]'));

    assert.ok(
      screen.getByRole("textbox", {
        name: messages.fa.searchExpensesCount.replace("{n}", "۲"),
      }),
    );

    const chip = screen.getByRole("button", {
      name: `${messages.fa.clearFilter}: ${messages.fa.expenseStatusUnpaid}`,
    });
    assert.ok(chip);

    fireEvent.click(screen.getByRole("button", { name: messages.fa.filters }));
    const dialog = screen.getByRole("dialog");
    assert.ok(within(dialog).getByText(messages.fa.status));
    assert.ok(within(dialog).getByText(messages.fa.expenseCategory));
  });
});
