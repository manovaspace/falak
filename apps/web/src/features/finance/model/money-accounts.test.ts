import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { canOf } from "../../../lib/capabilities";
import {
  accountEndingDigits,
  canEditMoneyAccount,
  canManageMoneyAccounts,
  canReadSensitiveAccountFields,
  canSaveMoneyAccount,
  filterMoneyAccounts,
  MONEY_ACCOUNT_KINDS,
  type MoneyAccount,
  maskAccountIdentifier,
  minorUnitsToDisplayAmount,
  moneyAccountFromApi,
  moneyAccountPatch,
  requiresHolderBinding,
  requiresSiteBinding,
} from "./money-accounts";

const BASE_ACCOUNT: MoneyAccount = {
  id: "acc-1",
  kind: "bank_card",
  label: "کارت تنخواه بانک ملت",
  notes: "کارت خرید روزانه",
  siteId: "site-1",
  holderPartyId: "party-1",
  currency: "IRR",
  bankCode: "012",
  bankName: "ملت",
  accountNumber: "123456789012",
  iban: "IR060120000000123456789012",
  cardNumber: "6104337812345678",
  isTipBox: false,
  balanceMinorUnits: 25_000_000,
  isActive: true,
  createdAt: "2026-11-01T10:00:00Z",
  updatedAt: "2026-11-01T10:00:00Z",
  allowedActions: ["edit", "reconcile"],
};

describe("money account permission gates", () => {
  it("gates add/manage strictly on finance.accounts.manage", () => {
    assert.equal(canManageMoneyAccounts(canOf([])), false);
    assert.equal(
      canManageMoneyAccounts(canOf(["finance.accounts.read"])),
      false,
    );
    assert.equal(
      canManageMoneyAccounts(canOf(["finance.entries.write"])),
      false,
    );
    assert.equal(
      canManageMoneyAccounts(canOf(["finance.accounts.reconcile"])),
      false,
    );
    assert.equal(
      canManageMoneyAccounts(canOf(["finance.accounts.manage"])),
      true,
    );
  });

  it("gates edit and status toggle on finance.accounts.manage and allowedActions", () => {
    const manageOnly = canOf(["finance.accounts.manage"]);
    const readOnly = canOf(["finance.accounts.read"]);

    assert.equal(canEditMoneyAccount(readOnly, BASE_ACCOUNT), false);
    assert.equal(canEditMoneyAccount(manageOnly, BASE_ACCOUNT), true);
    // Site-scoped manager: holds finance.accounts.manage on Site A, but another site's account omits "edit".
    assert.equal(
      canEditMoneyAccount(manageOnly, { allowedActions: ["reconcile"] }),
      false,
    );
    assert.equal(
      canEditMoneyAccount(manageOnly, { allowedActions: [] }),
      false,
    );
    // Before detail/row arrives, allowedActions is undefined; gate falls back to permission.
    assert.equal(canEditMoneyAccount(manageOnly, undefined), true);
    assert.equal(canEditMoneyAccount(readOnly, undefined), false);
  });

  it("gates unmasked identifiers strictly on parties.sensitive.read", () => {
    assert.equal(canReadSensitiveAccountFields(canOf([])), false);
    assert.equal(
      canReadSensitiveAccountFields(canOf(["finance.accounts.read"])),
      false,
    );
    assert.equal(
      canReadSensitiveAccountFields(canOf(["finance.accounts.manage"])),
      false,
    );
    assert.equal(canReadSensitiveAccountFields(canOf(["parties.read"])), false);
    assert.equal(
      canReadSensitiveAccountFields(canOf(["parties.sensitive.read"])),
      true,
    );
  });
});

describe("money account sensitive field masking", () => {
  it("shows full account number, card number and IBAN only with parties.sensitive.read", () => {
    assert.equal(maskAccountIdentifier("123456789012", true), "123456789012");
    assert.equal(
      maskAccountIdentifier("6104-3378-1234-5678", true),
      "6104-3378-1234-5678",
    );
    assert.equal(
      maskAccountIdentifier("IR060120000000123456789012", true),
      "IR060120000000123456789012",
    );
  });

  it("masks account number, card number and IBAN to the last 4 digits without parties.sensitive.read", () => {
    assert.equal(maskAccountIdentifier("123456789012", false), "****9012");
    assert.equal(
      maskAccountIdentifier("6104-3378-1234-5678", false),
      "****5678",
    );
    assert.equal(
      maskAccountIdentifier("IR060120000000123456789012", false),
      "****9012",
    );
    assert.equal(maskAccountIdentifier("1234", false), "****");
    assert.equal(maskAccountIdentifier("12", false), "****");
    assert.equal(maskAccountIdentifier("   ", false), undefined);
    assert.equal(maskAccountIdentifier(undefined, false), undefined);
    assert.equal(maskAccountIdentifier(null, true), undefined);
  });

  it("does not double-mask values already masked by the API", () => {
    assert.equal(maskAccountIdentifier("****5678", false), "****5678");
  });

  it("extracts last 4 digits safely for row subtitle", () => {
    assert.equal(accountEndingDigits(BASE_ACCOUNT), "5678");
    assert.equal(
      accountEndingDigits({
        ...BASE_ACCOUNT,
        cardNumber: undefined,
        accountNumber: "0000-00000001",
      }),
      "0001",
    );
    assert.equal(
      accountEndingDigits({
        ...BASE_ACCOUNT,
        cardNumber: undefined,
        accountNumber: undefined,
        iban: "IR000000000000000000000100",
      }),
      "0100",
    );
    assert.equal(
      accountEndingDigits({
        ...BASE_ACCOUNT,
        cardNumber: undefined,
        accountNumber: undefined,
        iban: undefined,
      }),
      undefined,
    );
  });
});

describe("money account kinds, bindings, and balance", () => {
  it("supports all 7 closed kinds", () => {
    assert.deepEqual(MONEY_ACCOUNT_KINDS, [
      "cash_box",
      "petty_cash",
      "bank_account",
      "bank_card",
      "pos_terminal",
      "marketplace",
      "personal",
    ]);
  });

  it("enforces site and holder bindings per kind", () => {
    assert.equal(requiresSiteBinding("cash_box", false), true);
    assert.equal(requiresSiteBinding("pos_terminal", false), true);
    assert.equal(requiresSiteBinding("bank_account", true), true);
    assert.equal(requiresSiteBinding("bank_account", false), false);
    assert.equal(requiresSiteBinding("petty_cash", false), false);
    assert.equal(requiresSiteBinding("marketplace", false), false);

    assert.equal(requiresHolderBinding("petty_cash"), true);
    assert.equal(requiresHolderBinding("personal"), true);
    assert.equal(requiresHolderBinding("cash_box"), false);
    assert.equal(requiresHolderBinding("bank_account"), false);
    assert.equal(requiresHolderBinding("bank_card"), false);
    assert.equal(requiresHolderBinding("pos_terminal"), false);
    assert.equal(requiresHolderBinding("marketplace"), false);

    assert.equal(
      canSaveMoneyAccount({ kind: "cash_box", label: "صندوق", siteId: "" }),
      false,
    );
    assert.equal(
      canSaveMoneyAccount({
        kind: "cash_box",
        label: "صندوق",
        siteId: "site-1",
      }),
      true,
    );
    assert.equal(
      canSaveMoneyAccount({
        kind: "petty_cash",
        label: "تنخواه",
        holderPartyId: "",
      }),
      false,
    );
    assert.equal(
      canSaveMoneyAccount({
        kind: "petty_cash",
        label: "تنخواه",
        holderPartyId: "party-1",
      }),
      true,
    );
    assert.equal(
      canSaveMoneyAccount({
        kind: "marketplace",
        label: "اسنپ‌فود",
      }),
      true,
    );
  });

  it("converts IRR minor units (Rial) to Toman while preserving sign", () => {
    assert.deepEqual(minorUnitsToDisplayAmount(25_000_000, "IRR"), {
      amount: 2_500_000,
      isToman: true,
      currency: "IRR",
    });
    assert.deepEqual(minorUnitsToDisplayAmount(-11_000, "IRR"), {
      amount: -1_100,
      isToman: true,
      currency: "IRR",
    });
    assert.deepEqual(minorUnitsToDisplayAmount(0, "IRR"), {
      amount: 0,
      isToman: true,
      currency: "IRR",
    });
    assert.deepEqual(minorUnitsToDisplayAmount(500, "USD"), {
      amount: 500,
      isToman: false,
      currency: "USD",
    });
  });

  it("maps API MoneyAccount shape cleanly", () => {
    const mapped = moneyAccountFromApi({
      id: "ma-1",
      kind: "cash_box",
      label: "صندوق",
      notes: null,
      site_id: "site-1",
      holder_party_id: null,
      currency: "IRR",
      bank_code: null,
      bank_name: null,
      account_number: null,
      iban: null,
      card_number: null,
      is_tip_box: true,
      last_reconciled_at: null,
      last_reconciled_diff_minor: null,
      balance_minor_units: 120_000,
      is_active: true,
      created_at: "2026-12-01T00:00:00Z",
      updated_at: "2026-12-01T00:00:00Z",
      allowed_actions: ["edit"],
    });
    assert.equal(mapped.kind, "cash_box");
    assert.equal(mapped.isTipBox, true);
    assert.equal(mapped.siteId, "site-1");
    assert.equal(mapped.holderPartyId, undefined);
    assert.equal(mapped.balanceMinorUnits, 120_000);
    assert.deepEqual(mapped.allowedActions, ["edit"]);
  });

  it("builds minimal patch and avoids overwriting masked fields when sensitive read is absent", () => {
    const maskedAcc: MoneyAccount = {
      ...BASE_ACCOUNT,
      cardNumber: "****5678",
      iban: "****9012",
      accountNumber: "123456789012",
    };
    // Without parties.sensitive.read, leaving sensitive inputs empty sends no sensitive patch.
    const patchNoSensitive = moneyAccountPatch(
      maskedAcc,
      {
        kind: maskedAcc.kind,
        label: "کارت جدید",
        notes: maskedAcc.notes ?? "",
        siteId: maskedAcc.siteId ?? "",
        holderPartyId: maskedAcc.holderPartyId ?? "",
        bankName: maskedAcc.bankName ?? "",
        bankCode: maskedAcc.bankCode ?? "",
        accountNumber: "",
        cardNumber: "",
        iban: "",
        isTipBox: false,
      },
      { canReadSensitive: false },
    );
    assert.deepEqual(patchNoSensitive, { label: "کارت جدید" });

    // With parties.sensitive.read, clearing accountNumber emits "" to clear.
    const patchWithSensitive = moneyAccountPatch(
      BASE_ACCOUNT,
      {
        kind: BASE_ACCOUNT.kind,
        label: BASE_ACCOUNT.label,
        notes: BASE_ACCOUNT.notes ?? "",
        siteId: BASE_ACCOUNT.siteId ?? "",
        holderPartyId: BASE_ACCOUNT.holderPartyId ?? "",
        bankName: BASE_ACCOUNT.bankName ?? "",
        bankCode: BASE_ACCOUNT.bankCode ?? "",
        accountNumber: "",
        cardNumber: BASE_ACCOUNT.cardNumber ?? "",
        iban: BASE_ACCOUNT.iban ?? "",
        isTipBox: false,
      },
      { canReadSensitive: true },
    );
    assert.deepEqual(patchWithSensitive, { accountNumber: "" });

    // Stripped unwritable fields (undefined) never clear stored values even when canReadSensitive is true.
    const patchWithStripped = moneyAccountPatch(
      BASE_ACCOUNT,
      {
        kind: BASE_ACCOUNT.kind,
        label: "حساب جدید",
        notes: BASE_ACCOUNT.notes ?? "",
        siteId: BASE_ACCOUNT.siteId ?? "",
        holderPartyId: BASE_ACCOUNT.holderPartyId ?? "",
        bankName: BASE_ACCOUNT.bankName ?? "",
        bankCode: BASE_ACCOUNT.bankCode ?? "",
        isTipBox: false,
      },
      { canReadSensitive: true },
    );
    assert.deepEqual(patchWithStripped, { label: "حساب جدید" });
  });

  it("filters money accounts client-side by status and kind", () => {
    const items: MoneyAccount[] = [
      BASE_ACCOUNT,
      { ...BASE_ACCOUNT, id: "acc-2", kind: "cash_box", isActive: false },
      { ...BASE_ACCOUNT, id: "acc-3", kind: "petty_cash", isActive: true },
    ];
    assert.equal(filterMoneyAccounts(items, "all", "all").length, 3);
    assert.deepEqual(
      filterMoneyAccounts(items, "active", "all").map((a) => a.id),
      ["acc-1", "acc-3"],
    );
    assert.deepEqual(
      filterMoneyAccounts(items, "inactive", "all").map((a) => a.id),
      ["acc-2"],
    );
    assert.deepEqual(
      filterMoneyAccounts(items, "all", "petty_cash").map((a) => a.id),
      ["acc-3"],
    );
  });
});
