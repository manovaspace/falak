import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { SearchParamsContext } from "next/dist/shared/lib/hooks-client-context.shared-runtime";
import FinanceAccountsRoute from "../../app/(ops)/finance/accounts/page";
import ProvidersRoute from "../../app/(ops)/finance/providers/page";
import { messages } from "../../lib/i18n";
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
import { iamKeys } from "../org/api/keys";
import { moneyAccountKeys, partyDirectoryKeys, providerKeys } from "./api/keys";
import {
  moneyAccountDetailQueryOptions,
  useMoneyAccounts,
} from "./api/money-accounts";
import { providerDetailQueryOptions } from "./api/providers";
import { FinanceAccountDetailSheet } from "./FinanceAccountDetailSheet";
import FinanceAccountsPage from "./FinanceAccountsPage";
import type { MoneyAccount } from "./model/money-accounts";
import type { Provider } from "./model/providers";
import { ProviderDetailSheet } from "./ProviderDetailSheet";
import ProvidersPage from "./ProvidersPage";
import { PartyFormFooter } from "./transactions/TransactionPartyForms";

const SAMPLE_ACCOUNT: MoneyAccount = {
  id: "acc-1",
  kind: "bank_account",
  label: "حساب اصلی",
  currency: "IRR",
  balanceMinorUnits: 5000000,
  isTipBox: false,
  isActive: true,
  bankName: "ملت",
  accountNumber: "1234567890",
  cardNumber: "6104337912345678",
  iban: "IR120120000000001234567890",
  allowedActions: ["edit", "deactivate"],
  createdAt: "2026-11-01T10:00:00Z",
  updatedAt: "2026-11-01T10:00:00Z",
};

const SAMPLE_PROVIDER: Provider = {
  id: "prov-1",
  name: "لبنیات سحر",
  phone: "09121234567",
  description: "تامین‌کننده شیر",
  isActive: true,
};

describe("finance accounts and providers pages, sheets and routes", () => {
  const origListMoney = opsApi.listMoneyAccounts.bind(opsApi);
  const origGetMoney = opsApi.getMoneyAccount.bind(opsApi);
  const origUpdateMoney = opsApi.updateMoneyAccount.bind(opsApi);
  const origListProvs = opsApi.listProviders.bind(opsApi);
  const origGetProv = opsApi.getProvider.bind(opsApi);
  const origUpdateProv = opsApi.updateProvider.bind(opsApi);

  afterEach(() => {
    cleanup();
    resetTestSession();
    opsApi.listMoneyAccounts = origListMoney;
    opsApi.getMoneyAccount = origGetMoney;
    opsApi.updateMoneyAccount = origUpdateMoney;
    opsApi.listProviders = origListProvs;
    opsApi.getProvider = origGetProv;
    opsApi.updateProvider = origUpdateProv;
  });

  function setupBaseClient() {
    const queryClient = makeTestQueryClient();
    queryClient.setQueryData(iamKeys.sites, []);
    queryClient.setQueryData(partyDirectoryKeys.options(true), []);
    queryClient.setQueryData(moneyAccountKeys.list("", true), [SAMPLE_ACCOUNT]);
    queryClient.setQueryData(providerKeys.list("", true), [SAMPLE_PROVIDER]);
    opsApi.listMoneyAccounts = async () => [];
    opsApi.listProviders = async () => [];
    return queryClient;
  }

  it("gates FinanceAccountsPage addAction on finance.accounts.manage, prefetches and gates create save", async () => {
    seedTestSession([]);
    const queryClient = setupBaseClient();
    let prefetchedId: string | undefined;
    opsApi.getMoneyAccount = async (id) => {
      prefetchedId = id;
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
    };

    const { container } = renderWithRouter(
      <SearchParamsContext.Provider value={new URLSearchParams()}>
        <FinanceAccountsRoute />
      </SearchParamsContext.Provider>,
      { queryClient, pathname: "/finance/accounts" },
    );
    assert.ok(container.querySelector('[data-slot="list-page"]'));
    assert.equal(
      screen.queryByRole("button", { name: messages.fa.addFinanceAccount }),
      null,
    );

    const rowBtn = screen.getAllByRole("button", { name: /حساب اصلی/ })[0]!;
    fireEvent.pointerDown(rowBtn);
    await new Promise((resolve) => setTimeout(resolve, 10));
    assert.equal(prefetchedId, "acc-1");
    assert.ok(
      queryClient.getQueryState(
        moneyAccountDetailQueryOptions("acc-1").queryKey,
      ),
    );

    cleanup();
    resetTestSession();

    seedTestSession(["finance.accounts.manage"]);
    renderWithRouter(
      <SearchParamsContext.Provider value={new URLSearchParams()}>
        <FinanceAccountsPage />
      </SearchParamsContext.Provider>,
      { queryClient, pathname: "/finance/accounts" },
    );
    const addButtons = screen.getAllByRole("button", {
      name: messages.fa.addFinanceAccount,
    });
    assert.equal(addButtons.length, 2);

    fireEvent.click(addButtons[0]!);
    const dialog = screen.getByRole("dialog");
    const saveBtn = within(dialog).getByRole("button", {
      name: messages.fa.save,
    }) as HTMLButtonElement;
    assert.equal(saveBtn.disabled, true);
    fireEvent.change(
      within(dialog).getByLabelText(new RegExp(messages.fa.accountLabel)),
      { target: { value: "صندوق جدید" } },
    );
    assert.equal(saveBtn.disabled, false);
  });

  it("gates ProvidersPage addAction on finance.entries.write, prefetches and gates create save", async () => {
    seedTestSession([]);
    const queryClient = setupBaseClient();
    let prefetchedId: string | undefined;
    opsApi.getProvider = async (id) => {
      prefetchedId = id;
      return {
        id,
        name: "لبنیات سحر",
        is_active: true,
        summary: {
          total_spent_minor: "0",
          paid_minor: "0",
          unpaid_minor: "0",
          expense_count: 0,
        },
      } as unknown as Awaited<ReturnType<typeof opsApi.getProvider>>;
    };

    const { container } = renderWithRouter(
      <SearchParamsContext.Provider value={new URLSearchParams()}>
        <ProvidersRoute />
      </SearchParamsContext.Provider>,
      { queryClient, pathname: "/finance/providers" },
    );
    assert.ok(container.querySelector('[data-slot="list-page"]'));
    assert.equal(
      screen.queryByRole("button", { name: messages.fa.addProvider }),
      null,
    );

    fireEvent.pointerDown(screen.getByRole("button", { name: /لبنیات سحر/ }));
    await new Promise((resolve) => setTimeout(resolve, 10));
    assert.equal(prefetchedId, "prov-1");
    assert.ok(
      queryClient.getQueryState(providerDetailQueryOptions("prov-1").queryKey),
    );

    cleanup();
    resetTestSession();

    seedTestSession(["finance.entries.write"]);
    renderWithRouter(
      <SearchParamsContext.Provider value={new URLSearchParams()}>
        <ProvidersPage />
      </SearchParamsContext.Provider>,
      { queryClient, pathname: "/finance/providers" },
    );
    const addButtons = screen.getAllByRole("button", {
      name: messages.fa.addProvider,
    });
    assert.equal(addButtons.length, 2);

    fireEvent.click(addButtons[0]!);
    const dialog = screen.getByRole("dialog");
    const saveBtn = within(dialog).getByRole("button", {
      name: messages.fa.save,
    }) as HTMLButtonElement;
    assert.equal(saveBtn.disabled, true);
    fireEvent.change(
      within(dialog).getByLabelText(new RegExp(messages.fa.providerName)),
      { target: { value: "نانوایی" } },
    );
    assert.equal(saveBtn.disabled, false);
  });

  it("masks account identifiers without parties.sensitive.read and enables edit pen even while detail loads", () => {
    seedTestSession(["finance.accounts.manage"]);
    const queryClient = makeTestQueryClient();
    opsApi.getMoneyAccount = () => new Promise(() => {});

    renderWithProviders(
      <FinanceAccountDetailSheet
        accountId="acc-1"
        row={SAMPLE_ACCOUNT}
        sites={[]}
        parties={[]}
        canReadSites={false}
        canReadParties={false}
        onClose={() => {}}
        onMissing={() => {}}
      />,
      { queryClient },
    );

    const dialog = screen.getByRole("dialog");
    const editBtn = within(dialog).getByRole("button", {
      name: messages.fa.edit,
    }) as HTMLButtonElement;
    assert.equal(editBtn.disabled, false);
    assert.equal(dialog.textContent?.includes("1234567890"), false);

    // Status opens the status sheet with radio options and deactivation warning.
    fireEvent.click(
      within(dialog).getByRole("button", {
        name: new RegExp(messages.fa.status),
      }),
    );
    const statusSheet = screen.getByRole("dialog", {
      name: messages.fa.accountStatusTitle,
    });
    const commitBtn = within(statusSheet).getByRole("button", {
      name: messages.fa.activateAccount,
    }) as HTMLButtonElement;
    assert.equal(commitBtn.disabled, true);
    fireEvent.click(
      within(statusSheet).getByRole("radio", {
        name: new RegExp(messages.fa.inactive),
      }),
    );
    assert.ok(within(statusSheet).getByText(messages.fa.deactivateAccountBody));
  });

  it("enables provider edit pen from permission/view, opens status sheet from status field, and shows skeleton when deep-linked row is missing", async () => {
    seedTestSession(["finance.entries.write"]);
    const queryClient = makeTestQueryClient();
    opsApi.getProvider = () => new Promise(() => {});
    let activated: boolean | undefined;
    opsApi.updateProvider = async (_id, patch) => {
      activated = patch.is_active;
      return {
        id: "prov-1",
        name: "لبنیات سحر",
        is_active: true,
      } as unknown as Awaited<ReturnType<typeof opsApi.updateProvider>>;
    };

    renderWithProviders(
      <ProviderDetailSheet
        providerId="prov-1"
        row={undefined}
        canWrite={true}
        onClose={() => {}}
        onMissing={() => {}}
      />,
      { queryClient },
    );

    const dialog = screen.getByRole("dialog");
    const editBtn = within(dialog).getByRole("button", {
      name: messages.fa.edit,
    }) as HTMLButtonElement;
    assert.equal(editBtn.disabled, true);
    assert.equal(within(dialog).queryByRole("status"), null);
    assert.ok(await within(dialog).findByRole("status"));

    cleanup();

    renderWithProviders(
      <ProviderDetailSheet
        providerId="prov-1"
        row={{ ...SAMPLE_PROVIDER, isActive: false }}
        canWrite={true}
        onClose={() => {}}
        onMissing={() => {}}
      />,
      { queryClient },
    );
    const activeDialog = screen.getByRole("dialog");
    assert.equal(
      (
        within(activeDialog).getByRole("button", {
          name: messages.fa.edit,
        }) as HTMLButtonElement
      ).disabled,
      false,
    );
    // No bottom activate button on detail sheet.
    assert.equal(
      within(activeDialog).queryByRole("button", {
        name: messages.fa.activateProvider,
      }),
      null,
    );
    // Status field is an interactive button that opens ProviderStatusSheet.
    fireEvent.click(
      within(activeDialog).getByRole("button", {
        name: new RegExp(messages.fa.status),
      }),
    );
    const statusSheet = screen.getByRole("dialog", {
      name: messages.fa.providerStatusTitle,
    });
    const commitBtn = within(statusSheet).getByRole("button", {
      name: messages.fa.deactivateProvider,
    }) as HTMLButtonElement;
    assert.equal(commitBtn.disabled, true);
    fireEvent.click(
      within(statusSheet).getByRole("radio", {
        name: new RegExp(`^${messages.fa.active}`),
      }),
    );
    const activateBtn = within(statusSheet).getByRole("button", {
      name: messages.fa.activateProvider,
    }) as HTMLButtonElement;
    assert.equal(activateBtn.disabled, false);
    fireEvent.click(activateBtn);
    assert.equal(screen.queryByText(messages.fa.deactivateQuestion), null);
    await new Promise((resolve) => setTimeout(resolve, 10));
    assert.equal(activated, true);
  });

  it("puts cancel before save in PartyFormFooter", () => {
    renderWithProviders(
      <PartyFormFooter
        formId="test-form"
        submitLabel={messages.fa.save}
        disabled={false}
        onCancel={() => {}}
      />,
    );
    const cancel = screen.getByRole("button", { name: messages.fa.cancel });
    const save = screen.getByRole("button", { name: messages.fa.save });
    assert.ok(
      (cancel.compareDocumentPosition(save) &
        Node.DOCUMENT_POSITION_FOLLOWING) !==
        0,
    );
    assert.equal(save.getAttribute("type"), "submit");
  });
});

void useMoneyAccounts;
