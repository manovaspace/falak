import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import type { CurrentAccountDetail, Party } from "@falak/core/api/generated";
import { SearchParamsContext } from "next/dist/shared/lib/hooks-client-context.shared-runtime";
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
  within,
} from "../../../test/render";
import { memberKeys } from "../../org/api/keys";
import { currentAccountKeys, partyDirectoryKeys } from "../api/keys";
import { CurrentAccountDetailSheet } from "../CurrentAccountDetailSheet";
import CurrentAccountsPage from "../CurrentAccountsPage";
import PartiesDirectoryPage from "./PartiesDirectoryPage";
import { PartyDetailSheet } from "./PartyDetailSheet";

const SAMPLE_PARTY: Party = {
  id: "party-1",
  kind: "person",
  display_name: "رضا کریمی",
  national_code: "0012345678",
  mobile: "09121234567",
  is_active: true,
  version: 1,
  roles: [],
  created_at: "2026-11-01T10:00:00Z",
  updated_at: "2026-11-01T10:00:00Z",
};

const SAMPLE_CURRENT_ACCOUNT: CurrentAccountDetail = {
  party_id: "party-1",
  nature: "operating",
  direction: "business_owes",
  balance_minor_units: "1500000",
  opening_balance_minor_units: "0",
  scope: "org",
  total: 1,
  movements: [
    {
      entry_id: "exp-1",
      payment_id: "pay-1",
      money_account_id: "acc-1",
      site_id: "site-1",
      restricted: false,
      kind: "paid_from_personal_account",
      title: "خرید تجهیزات",
      amount_minor_units: "1500000",
      running_balance_minor_units: "1500000",
      occurred_at: "2026-11-01T10:00:00Z",
    },
  ],
};

describe("parties directory and current accounts permission gates", () => {
  const origListParties = opsApi.listParties.bind(opsApi);
  const origGetParty = opsApi.getParty.bind(opsApi);
  const origListPayDetails = opsApi.listPartyPaymentDetails.bind(opsApi);
  const origUpdateParty = opsApi.updateParty.bind(opsApi);
  const origCreateInvite = opsApi.createMemberInvite.bind(opsApi);
  const origListCurrent = opsApi.listCurrentAccounts.bind(opsApi);
  const origGetCurrent = opsApi.getCurrentAccount.bind(opsApi);

  afterEach(() => {
    cleanup();
    resetTestSession();
    opsApi.listParties = origListParties;
    opsApi.getParty = origGetParty;
    opsApi.listPartyPaymentDetails = origListPayDetails;
    opsApi.updateParty = origUpdateParty;
    opsApi.createMemberInvite = origCreateInvite;
    opsApi.listCurrentAccounts = origListCurrent;
    opsApi.getCurrentAccount = origGetCurrent;
  });

  it("gates PartiesDirectoryPage read on parties.read and addAction on parties.write", () => {
    seedTestSession([]);
    renderWithRouter(
      <SearchParamsContext.Provider value={new URLSearchParams()}>
        <PartiesDirectoryPage />
      </SearchParamsContext.Provider>,
      { queryClient: makeTestQueryClient(), pathname: "/org/parties" },
    );
    assert.ok(screen.getByText(messages.fa.noAccess));

    cleanup();
    resetTestSession();

    const queryClient = makeTestQueryClient();
    const listQuery = { include_inactive: true };
    const page = { items: [SAMPLE_PARTY], page: 1, page_size: 100, total: 1 };
    queryClient.setQueryData(partyDirectoryKeys.list(listQuery), page);
    opsApi.listParties = async () => page;

    seedTestSession(["parties.read"]);
    const { container } = renderWithRouter(
      <SearchParamsContext.Provider value={new URLSearchParams()}>
        <PartiesDirectoryPage />
      </SearchParamsContext.Provider>,
      { queryClient, pathname: "/org/parties" },
    );
    assert.ok(container.querySelector('[data-slot="list-page"]'));
    assert.equal(
      screen.queryByRole("button", { name: messages.fa.addParty }),
      null,
    );

    cleanup();
    resetTestSession();

    seedTestSession(["parties.read", "parties.write"]);
    renderWithRouter(
      <SearchParamsContext.Provider value={new URLSearchParams()}>
        <PartiesDirectoryPage />
      </SearchParamsContext.Provider>,
      { queryClient, pathname: "/org/parties" },
    );
    assert.equal(
      screen.getAllByRole("button", { name: messages.fa.addParty }).length,
      2,
    );
  });

  it("gates payment details, sensitive masking, member linking, invite party_id, and status toggle on PartyDetailSheet", async () => {
    const queryClient = makeTestQueryClient();
    queryClient.setQueryData(
      partyDirectoryKeys.detail("party-1"),
      SAMPLE_PARTY,
    );
    queryClient.setQueryData(
      partyDirectoryKeys.paymentDetails("party-1", true),
      [],
    );
    queryClient.setQueryData(memberKeys.self("user-1"), {
      subject: "user-1",
      display_name: "Test User",
      tier: "owner",
      status: "active",
      joined_at: "2026-01-01T00:00:00Z",
      roles: [],
    });
    opsApi.getParty = async () => SAMPLE_PARTY;
    opsApi.listPartyPaymentDetails = async () => [];

    // parties.read + parties.write only: no payment detail add button, no link/invite, national_id masked.
    seedTestSession(["parties.read", "parties.write"]);
    renderWithRouter(
      <PartyDetailSheet
        partyId="party-1"
        row={SAMPLE_PARTY}
        onClose={() => {}}
        onMissing={() => {}}
      />,
      { queryClient },
    );
    const dialog = screen.getByRole("dialog");
    assert.equal(dialog.textContent?.includes("۰۰۱۲۳۴۵۶۷۸"), false);
    assert.equal(
      within(dialog).queryByRole("button", {
        name: messages.fa.partyAddPaymentDetail,
      }),
      null,
    );
    assert.equal(
      within(dialog).queryByRole("button", {
        name: messages.fa.partyLinkMemberAction,
      }),
      null,
    );
    assert.equal(
      within(dialog).queryByRole("button", {
        name: messages.fa.partyInviteAction,
      }),
      null,
    );
    // Status opens the status sheet with radio options and deactivation warning.
    fireEvent.click(
      within(dialog).getByRole("button", {
        name: new RegExp(messages.fa.status),
      }),
    );
    const statusSheet = screen.getByRole("dialog", {
      name: messages.fa.partyStatusTitle,
    });
    const commitBtn = within(statusSheet).getByRole("button", {
      name: messages.fa.activateParty,
    }) as HTMLButtonElement;
    assert.equal(commitBtn.disabled, true);
    fireEvent.click(
      within(statusSheet).getByRole("radio", {
        name: new RegExp(messages.fa.inactive),
      }),
    );
    assert.ok(within(statusSheet).getByText(messages.fa.deactivatePartyBody));

    cleanup();
    resetTestSession();

    // With parties.write, payment_details.manage, sensitive.read, and users.admins.manage/staff.manage.
    seedTestSession([
      "parties.read",
      "parties.write",
      "parties.payment_details.manage",
      "parties.sensitive.read",
      "iam.members.invite",
      "users.admins.manage",
    ]);
    let invitePartyId: string | undefined;
    opsApi.createMemberInvite = async (body) => {
      invitePartyId = body.party_id;
      return {
        invite: {
          id: "inv-1",
          channel: "phone",
          contact: "09121234567",
          tier: body.tier,
          status: "pending",
          expires_at: "2026-12-01T00:00:00Z",
          created_at: "2026-11-01T00:00:00Z",
        },
        token: "tok-1",
      } as unknown as Awaited<ReturnType<typeof opsApi.createMemberInvite>>;
    };

    renderWithRouter(
      <PartyDetailSheet
        partyId="party-1"
        row={SAMPLE_PARTY}
        onClose={() => {}}
        onMissing={() => {}}
      />,
      { queryClient },
    );
    const fullDialog = screen.getByRole("dialog");
    assert.ok(fullDialog.textContent?.includes("۰۰۱۲۳۴۵۶۷۸"));
    assert.ok(
      within(fullDialog).getByRole("button", {
        name: messages.fa.partyAddPaymentDetail,
      }),
    );
    assert.ok(
      within(fullDialog).getByRole("button", {
        name: messages.fa.partyLinkMemberAction,
      }),
    );

    fireEvent.click(
      within(fullDialog).getByRole("button", {
        name: messages.fa.partyInviteAction,
      }),
    );
    const dialogs = screen.getAllByRole("dialog");
    const inviteDialog = dialogs[dialogs.length - 1]!;
    fireEvent.click(
      within(inviteDialog).getByRole("button", {
        name: messages.fa.inviteSubmit,
      }),
    );
    await new Promise((resolve) => setTimeout(resolve, 20));
    assert.equal(invitePartyId, "party-1");
  });

  it("gates CurrentAccountsPage on finance.entries.read and shows direction and movement labels", () => {
    seedTestSession([]);
    renderWithRouter(
      <SearchParamsContext.Provider value={new URLSearchParams()}>
        <CurrentAccountsPage />
      </SearchParamsContext.Provider>,
      {
        queryClient: makeTestQueryClient(),
        pathname: "/finance/current-accounts",
      },
    );
    assert.ok(screen.getByText(messages.fa.noAccess));

    cleanup();
    resetTestSession();

    seedTestSession(["finance.entries.read"]);
    const queryClient = makeTestQueryClient();
    const listPage = {
      scope: "org" as const,
      items: [
        {
          party_id: "party-1",
          display_name: "رضا کریمی",
          nature: "operating" as const,
          direction: "business_owes" as const,
          balance_minor_units: "1500000",
        },
      ],
      page: 1,
      page_size: 100,
      total: 1,
    };
    queryClient.setQueryData(currentAccountKeys.list({}), listPage);
    queryClient.setQueryData(
      currentAccountKeys.detail("party-1", {}),
      SAMPLE_CURRENT_ACCOUNT,
    );
    opsApi.listCurrentAccounts = async () => listPage;
    opsApi.getCurrentAccount = async () => SAMPLE_CURRENT_ACCOUNT;

    const { container } = renderWithRouter(
      <SearchParamsContext.Provider value={new URLSearchParams()}>
        <CurrentAccountsPage />
      </SearchParamsContext.Provider>,
      { queryClient, pathname: "/finance/current-accounts" },
    );
    assert.ok(container.querySelector('[data-slot="list-page"]'));
    assert.ok(screen.getByText(messages.fa.currentAccountBusinessOwes));

    renderWithRouter(
      <CurrentAccountDetailSheet
        partyId="party-1"
        row={listPage.items[0]}
        onClose={() => {}}
        onMissing={() => {}}
      />,
      { queryClient },
    );
    const dialog = screen.getByRole("dialog");
    assert.ok(within(dialog).getByText("خرید تجهیزات"));
    assert.ok(
      within(dialog).getByText(
        new RegExp(messages.fa.currentAccountMovePaidPersonal),
      ),
    );
  });
});
