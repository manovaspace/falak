import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { SearchParamsContext } from "next/dist/shared/lib/hooks-client-context.shared-runtime";
import { canOf } from "../../../lib/capabilities";
import { canWriteEntries } from "../../../lib/entry-rules";
import { messages } from "../../../lib/i18n";
import { opsApi } from "../../../shared/api";
import {
  cleanup,
  fireEvent,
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

describe("new-expense buttons are gated by the finance write permission", () => {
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

  function renderPage(permissions: string[], onOpenExpenseWizard = () => {}) {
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
          onOpenExpenseWizard={onOpenExpenseWizard}
          recordPayment={async () => {
            throw new Error("unused");
          }}
          voidPayment={async () => {}}
        />
      </SearchParamsContext.Provider>,
      { queryClient, pathname: "/finance/expenses" },
    );
  }

  it("hides the add action for transfer-only permissions", () => {
    renderPage(["finance.entries.read", "finance.transfers.record"]);
    assert.equal(
      screen.queryByRole("button", { name: messages.fa.addExpense }),
      null,
    );
  });

  it("renders the add action for entries.write and entries.write.own and triggers the wizard", () => {
    let opens = 0;
    renderPage(["finance.entries.read", "finance.entries.write"], () => {
      opens += 1;
    });
    const buttons = screen.getAllByRole("button", {
      name: messages.fa.addExpense,
    });
    assert.equal(buttons.length, 2);
    fireEvent.click(buttons[0]!);
    assert.equal(opens, 1);

    cleanup();
    resetTestSession();

    renderPage(["finance.entries.read", "finance.entries.write.own"]);
    assert.equal(
      screen.getAllByRole("button", { name: messages.fa.addExpense }).length,
      2,
    );
  });

  it("the write permission alone grants purchase creation, transfers alone do not", () => {
    assert.equal(canWriteEntries(canOf([])), false);
    assert.equal(canWriteEntries(canOf(["finance.transfers.record"])), false);
    assert.equal(canWriteEntries(canOf(["finance.entries.write"])), true);
    assert.equal(canWriteEntries(canOf(["finance.entries.write.own"])), true);
  });
});
