import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { SearchParamsContext } from "next/dist/shared/lib/hooks-client-context.shared-runtime";
import { messages } from "../../../lib/i18n";
import { opsApi } from "../../../shared/api";
import {
  cleanup,
  makeTestQueryClient,
  renderWithRouter,
  resetTestSession,
  screen,
  seedTestSession,
} from "../../../test/render";
import {
  expenseCategoryKeys,
  expenseKeys,
  moneyAccountKeys,
  providerKeys,
} from "../api/keys";
import ExpensesPage from "./ExpensesPage";

describe("empty expense list hint respects write permission", () => {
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

  function renderEmptyExpenses(permissions: string[]) {
    seedTestSession(permissions);
    const queryClient = makeTestQueryClient();
    queryClient.setQueryData(expenseCategoryKeys.all, []);
    queryClient.setQueryData(moneyAccountKeys.list("", true), []);
    queryClient.setQueryData(providerKeys.list("", true), []);
    queryClient.setQueryData(expenseKeys.listInfinite({ sort: "newest" }), {
      pages: [{ items: [], page: 1, page_size: 20, total: 0 }],
      pageParams: [1],
    });
    opsApi.listExpenseCategories = async () => [];
    opsApi.listMoneyAccounts = async () => [];
    opsApi.listProviders = async () => [];
    opsApi.listEntries = async () => ({
      items: [],
      page: 1,
      page_size: 20,
      total: 0,
    });

    return renderWithRouter(
      <SearchParamsContext.Provider value={new URLSearchParams()}>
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
  }

  it("shows the write hint when the caller can create expenses", () => {
    renderEmptyExpenses(["finance.entries.read", "finance.entries.write"]);
    assert.ok(screen.getByText(messages.fa.noExpensesHint));
    assert.equal(screen.queryByText(messages.fa.noExpensesHintReadOnly), null);
  });

  it("shows the read-only hint when the caller cannot create expenses", () => {
    renderEmptyExpenses(["finance.entries.read"]);
    assert.ok(screen.getByText(messages.fa.noExpensesHintReadOnly));
    assert.equal(screen.queryByText(messages.fa.noExpensesHint), null);
  });
});
