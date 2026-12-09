import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import type { Party } from "@falak/core/api/generated";
import { messages } from "../../lib/i18n";
import {
  cleanup,
  fireEvent,
  makeTestQueryClient,
  renderWithProviders,
  resetTestSession,
  screen,
  seedTestSession,
} from "../../test/render";
import { MoneyAccountForm } from "./MoneyAccountForm";
import type { MoneyAccountInput } from "./model/money-accounts";
import { PartyForm, type PartyFormValues } from "./parties/PartyForm";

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

const SAMPLE_ACCOUNT: MoneyAccountInput = {
  kind: "bank_account",
  label: "حساب ملت",
  notes: "",
  siteId: "",
  holderPartyId: "",
  bankName: "بانک ملت",
  bankCode: "12",
  accountNumber: "1234567890",
  cardNumber: "6104337912345678",
  iban: "IR120120000000001234567890",
  isTipBox: false,
};

afterEach(() => {
  cleanup();
  resetTestSession();
});

describe("PartyForm capability field modes", () => {
  it("renders masked national_code as readOnly and omits it on submit", async () => {
    seedTestSession(
      ["parties.write"],
      {},
      { "parties.national_code": "masked" },
    );
    const submitted: PartyFormValues[] = [];

    renderWithProviders(
      <PartyForm
        formId="party-test-form"
        idPrefix="party-test"
        initial={SAMPLE_PARTY}
        canReadSensitive={false}
        pending={false}
        onSubmit={async (input) => {
          submitted.push(input);
        }}
      />,
      { queryClient: makeTestQueryClient() },
    );

    const input = screen.getByLabelText(
      messages.fa.partyNationalCode,
    ) as HTMLInputElement;
    assert.equal(input.readOnly, true);
    assert.equal(input.getAttribute("aria-readonly"), "true");
    assert.ok(screen.getByText(messages.fa.partySensitiveMaskedHint));

    const form = document.getElementById("party-test-form") as HTMLFormElement;
    fireEvent.submit(form);
    await new Promise((r) => setTimeout(r, 10));

    assert.equal(submitted.length, 1);
    assert.equal("national_code" in submitted[0]!, false);
  });

  it("renders read_only national_code as readOnly and omits it on submit", async () => {
    seedTestSession(
      ["parties.read", "parties.sensitive.read"],
      {},
      { "parties.national_code": "read_only" },
    );
    const submitted: PartyFormValues[] = [];

    renderWithProviders(
      <PartyForm
        formId="party-test-form"
        idPrefix="party-test"
        initial={SAMPLE_PARTY}
        canReadSensitive={true}
        pending={false}
        onSubmit={async (input) => {
          submitted.push(input);
        }}
      />,
      { queryClient: makeTestQueryClient() },
    );

    const input = screen.getByLabelText(
      messages.fa.partyNationalCode,
    ) as HTMLInputElement;
    assert.equal(input.readOnly, true);
    assert.ok(screen.getByText(messages.fa.fieldReadOnlyHint));

    const form = document.getElementById("party-test-form") as HTMLFormElement;
    fireEvent.submit(form);
    await new Promise((r) => setTimeout(r, 10));

    assert.equal(submitted.length, 1);
    assert.equal("national_code" in submitted[0]!, false);
  });

  it("hides national_code when manifest marks it hidden", () => {
    seedTestSession(
      ["parties.write"],
      {},
      { "parties.national_code": "hidden" },
    );

    renderWithProviders(
      <PartyForm
        formId="party-test-form"
        idPrefix="party-test"
        initial={SAMPLE_PARTY}
        canReadSensitive={false}
        pending={false}
        onSubmit={async () => {}}
      />,
      { queryClient: makeTestQueryClient() },
    );

    assert.equal(screen.queryByLabelText(messages.fa.partyNationalCode), null);
  });
});

describe("MoneyAccountForm capability field modes", () => {
  it("renders masked card/account and read_only iban, omitting both on submit", async () => {
    seedTestSession(
      ["finance.accounts.manage"],
      {},
      {
        "parties.card_number": "masked",
        "parties.iban": "read_only",
      },
    );
    const submitted: MoneyAccountInput[] = [];

    renderWithProviders(
      <MoneyAccountForm
        formId="account-test-form"
        idPrefix="account-test"
        initial={SAMPLE_ACCOUNT}
        sites={[]}
        parties={[]}
        canReadSites={false}
        canReadParties={false}
        canReadSensitive={false}
        pending={false}
        onSubmit={async (input) => {
          submitted.push(input);
        }}
      />,
      { queryClient: makeTestQueryClient() },
    );

    const cardInput = screen.getByLabelText(
      messages.fa.cardNumberOptional,
    ) as HTMLInputElement;
    const ibanInput = screen.getByLabelText(
      messages.fa.ibanOptional,
    ) as HTMLInputElement;
    assert.equal(cardInput.readOnly, true);
    assert.equal(ibanInput.readOnly, true);

    const form = document.getElementById(
      "account-test-form",
    ) as HTMLFormElement;
    fireEvent.submit(form);
    await new Promise((r) => setTimeout(r, 10));

    assert.equal(submitted.length, 1);
    assert.equal("cardNumber" in submitted[0]!, false);
    assert.equal("accountNumber" in submitted[0]!, false);
    assert.equal("iban" in submitted[0]!, false);
  });

  it("omits cardNumber and iban from DOM when hidden", () => {
    seedTestSession(
      ["finance.accounts.manage"],
      {},
      {
        "parties.card_number": "hidden",
        "parties.iban": "hidden",
      },
    );

    renderWithProviders(
      <MoneyAccountForm
        formId="account-test-form"
        idPrefix="account-test"
        initial={SAMPLE_ACCOUNT}
        sites={[]}
        parties={[]}
        canReadSites={false}
        canReadParties={false}
        canReadSensitive={false}
        pending={false}
        onSubmit={async () => {}}
      />,
      { queryClient: makeTestQueryClient() },
    );

    assert.equal(screen.queryByLabelText(messages.fa.cardNumberOptional), null);
    assert.equal(screen.queryByLabelText(messages.fa.ibanOptional), null);
  });
});
