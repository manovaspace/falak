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

describe("transactions count copy", () => {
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

  function renderWithCount(locale: "fa" | "en", total: number) {
    seedTestSession(["finance.entries.read"]);
    const queryClient = makeTestQueryClient();
    queryClient.setQueryData(transactionCategoryKeys.all, []);
    queryClient.setQueryData(moneyAccountKeys.list("", true), []);
    queryClient.setQueryData(providerKeys.list("", true), []);
    queryClient.setQueryData(transactionKeys.listInfinite({ sort: "newest" }), {
      pages: [{ items: [], page: 1, page_size: 20, total }],
      pageParams: [1],
    });
    opsApi.listTransactionCategories = async () => [];
    opsApi.listMoneyAccounts = async () => [];
    opsApi.listProviders = async () => [];
    opsApi.listEntries = async () => ({
      items: [],
      page: 1,
      page_size: 20,
      total,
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
      { queryClient, locale, pathname: "/finance/transactions" },
    );
  }

  it("shows the count in the search placeholder and does not leak server hints in fa or en", () => {
    renderWithCount("fa", 12);
    assert.ok(
      screen.getByRole("textbox", {
        name: messages.fa.searchTransactionsCount.replace("{n}", "۱۲"),
      }),
    );
    assert.equal(document.body.textContent?.includes("در سرور"), false);

    cleanup();
    resetTestSession();

    renderWithCount("en", 12);
    assert.ok(
      screen.getByRole("textbox", {
        name: messages.en.searchTransactionsCount.replace("{n}", "12"),
      }),
    );
    assert.equal(
      document.body.textContent?.toLowerCase().includes("on the server"),
      false,
    );
  });

  it("leaves no message key that only holds the removed hint", () => {
    for (const value of Object.values(messages.fa)) {
      assert.notEqual(value, "در سرور");
    }
    for (const value of Object.values(messages.en)) {
      assert.notEqual(value, "on the server");
    }
  });
});
