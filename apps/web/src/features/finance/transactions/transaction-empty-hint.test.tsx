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
  moneyAccountKeys,
  providerKeys,
  transactionCategoryKeys,
  transactionKeys,
} from "../api/keys";
import TransactionsPage from "./TransactionsPage";

describe("empty transaction list hint respects write permission", () => {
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

  function renderEmptyTransactions(permissions: string[]) {
    seedTestSession(permissions);
    const queryClient = makeTestQueryClient();
    queryClient.setQueryData(transactionCategoryKeys.all, []);
    queryClient.setQueryData(moneyAccountKeys.list("", true), []);
    queryClient.setQueryData(providerKeys.list("", true), []);
    queryClient.setQueryData(transactionKeys.listInfinite({ sort: "newest" }), {
      pages: [{ items: [], page: 1, page_size: 20, total: 0 }],
      pageParams: [1],
    });
    opsApi.listTransactionCategories = async () => [];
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
  }

  it("shows the write hint when the caller can create transactions", () => {
    renderEmptyTransactions(["finance.entries.read", "finance.entries.write"]);
    assert.ok(screen.getByText(messages.fa.noTransactionsHint));
    assert.equal(
      screen.queryByText(messages.fa.noTransactionsHintReadOnly),
      null,
    );
  });

  it("shows the read-only hint when the caller cannot create transactions", () => {
    renderEmptyTransactions(["finance.entries.read"]);
    assert.ok(screen.getByText(messages.fa.noTransactionsHintReadOnly));
    assert.equal(screen.queryByText(messages.fa.noTransactionsHint), null);
  });
});
