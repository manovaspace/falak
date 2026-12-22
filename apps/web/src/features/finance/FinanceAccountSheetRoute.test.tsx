import assert from "node:assert/strict";
import { afterEach, beforeEach, describe, it } from "node:test";
import { waitFor } from "@testing-library/react";
import { SearchParamsContext } from "next/dist/shared/lib/hooks-client-context.shared-runtime";
import { opsApi } from "../../shared/api";
import {
  cleanup,
  fireEvent,
  makeTestQueryClient,
  renderWithRouter,
  resetTestSession,
  screen,
  seedTestSession,
} from "../../test/render";
import { FinanceAccountSheetRoute } from "./FinanceAccountSheetRoute";
import FinanceAccountsPage from "./FinanceAccountsPage";

const originalListMoneyAccounts = opsApi.listMoneyAccounts;
const originalGetMoneyAccount = opsApi.getMoneyAccount;
const originalListReconciliations = opsApi.listMoneyAccountReconciliations;
const originalListSites = opsApi.listSites;
const originalListParties = opsApi.listParties;

function accountPayload(id: string) {
  return {
    id,
    kind: "bank_account",
    label: "حساب اصلی",
    currency: "IRR",
    balance_minor_units: "5000000",
    is_tip_box: false,
    is_active: true,
    allowed_actions: [],
  } as unknown as Awaited<ReturnType<typeof opsApi.getMoneyAccount>>;
}

describe("Finance accounts parallel & intercepting routes (#1441)", () => {
  beforeEach(() => {
    seedTestSession(["finance.accounts.read"]);
    opsApi.getMoneyAccount = async (id) => accountPayload(id);
    opsApi.listMoneyAccountReconciliations = async () =>
      ({ items: [], total: 0 }) as unknown as Awaited<
        ReturnType<typeof opsApi.listMoneyAccountReconciliations>
      >;
    opsApi.listSites = async () =>
      ({ items: [], total: 0 }) as unknown as Awaited<
        ReturnType<typeof opsApi.listSites>
      >;
    opsApi.listParties = async () =>
      ({ items: [], total: 0 }) as unknown as Awaited<
        ReturnType<typeof opsApi.listParties>
      >;
  });

  afterEach(() => {
    cleanup();
    resetTestSession();
    opsApi.listMoneyAccounts = originalListMoneyAccounts;
    opsApi.getMoneyAccount = originalGetMoneyAccount;
    opsApi.listMoneyAccountReconciliations = originalListReconciliations;
    opsApi.listSites = originalListSites;
    opsApi.listParties = originalListParties;
  });

  it("redirects legacy ?open=<id> to /finance/accounts/<id>", async () => {
    opsApi.listMoneyAccounts = async () => [];
    const replaced: string[] = [];
    renderWithRouter(
      <SearchParamsContext.Provider
        value={new URLSearchParams("open=acc-legacy-1")}
      >
        <FinanceAccountsPage />
      </SearchParamsContext.Provider>,
      {
        pathname: "/finance/accounts",
        router: { replace: (href) => replaced.push(href) },
      },
    );
    await waitFor(() => {
      assert.deepEqual(replaced, ["/finance/accounts/acc-legacy-1"]);
    });
  });

  it("navigates to /finance/accounts/<id> on row click", async () => {
    opsApi.listMoneyAccounts = async () =>
      [accountPayload("acc-42")] as unknown as Awaited<
        ReturnType<typeof opsApi.listMoneyAccounts>
      >;
    const pushed: string[] = [];
    renderWithRouter(
      <SearchParamsContext.Provider value={new URLSearchParams()}>
        <FinanceAccountsPage />
      </SearchParamsContext.Provider>,
      {
        pathname: "/finance/accounts",
        router: { push: (href) => pushed.push(href) },
      },
    );
    const [rowBtn] = await screen.findAllByRole("button", {
      name: /حساب اصلی/,
    });
    assert.ok(rowBtn);
    fireEvent.click(rowBtn);
    assert.deepEqual(pushed, ["/finance/accounts/acc-42"]);
  });

  it("loads only single account detail in standalone mode and closes to /finance/accounts", async () => {
    let listCalls = 0;
    opsApi.listMoneyAccounts = async () => {
      listCalls += 1;
      return [];
    };
    const pushed: string[] = [];
    renderWithRouter(
      <FinanceAccountSheetRoute id="acc-99" mode="standalone" />,
      {
        queryClient: makeTestQueryClient(),
        pathname: "/finance/accounts/acc-99",
        router: { push: (href) => pushed.push(href) },
      },
    );
    assert.ok(await screen.findByRole("dialog"));
    assert.equal(listCalls, 0);
    fireEvent.click(screen.getByRole("button", { name: "بستن" }));
    assert.deepEqual(pushed, ["/finance/accounts"]);
  });

  it("calls router.back() when closing intercepted sheet mode", async () => {
    let backCalls = 0;
    renderWithRouter(<FinanceAccountSheetRoute id="acc-99" mode="sheet" />, {
      queryClient: makeTestQueryClient(),
      pathname: "/finance/accounts/acc-99",
      router: { back: () => (backCalls += 1) },
    });
    assert.ok(await screen.findByRole("dialog"));
    fireEvent.click(screen.getByRole("button", { name: "بستن" }));
    assert.equal(backCalls, 1);
  });
});
