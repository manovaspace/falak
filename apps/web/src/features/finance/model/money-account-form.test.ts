import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  type MoneyAccountFields,
  moneyAccountFormDefaults,
  moneyAccountFormSchema,
  toMoneyAccountInput,
} from "./money-account-form";
import {
  canSaveMoneyAccount,
  MONEY_ACCOUNT_KINDS,
  type MoneyAccountInput,
} from "./money-accounts";

const base: MoneyAccountFields = {
  kind: "bank_account",
  label: "حساب",
  notes: "",
  siteId: "",
  holderPartyId: "",
  bankName: "",
  bankCode: "",
  accountNumber: "",
  cardNumber: "",
  iban: "",
  isTipBox: false,
  isPettyCash: false,
};

describe("money account form schema", () => {
  it("reports the site issue for a POS terminal without a site", () => {
    const result = moneyAccountFormSchema.safeParse({
      ...base,
      kind: "pos_terminal",
    });
    assert.deepEqual(
      result.success
        ? []
        : result.error.issues.map((i) => [i.path[0], i.message]),
      [["siteId", "accountSiteRequired"]],
    );
  });

  it("reports the holder issue for petty cash without a holder", () => {
    const result = moneyAccountFormSchema.safeParse({
      ...base,
      kind: "petty_cash",
    });
    assert.deepEqual(
      result.success
        ? []
        : result.error.issues.map((i) => [i.path[0], i.message]),
      [["holderPartyId", "accountHolderPartyRequired"]],
    );
  });

  it("requires a site for a tip box only on a cash box", () => {
    const tip = { ...base, kind: "cash_box" as const, isTipBox: true };
    assert.equal(moneyAccountFormSchema.safeParse(tip).success, false);
    assert.equal(
      moneyAccountFormSchema.safeParse({ ...tip, siteId: "s1" }).success,
      true,
    );
    assert.equal(
      moneyAccountFormSchema.safeParse({ ...base, isTipBox: true }).success,
      true,
    );
  });

  it("agrees with canSaveMoneyAccount across kinds, blanks and tip box", () => {
    for (const kind of MONEY_ACCOUNT_KINDS) {
      for (const label of ["", "  ", "حساب"]) {
        for (const siteId of ["", "s1"]) {
          for (const holderPartyId of ["", "h1"]) {
            for (const isTipBox of [false, true]) {
              const fields = {
                ...base,
                kind,
                label,
                siteId,
                holderPartyId,
                isTipBox,
              };
              assert.equal(
                moneyAccountFormSchema.safeParse(fields).success,
                canSaveMoneyAccount(fields),
                JSON.stringify(fields),
              );
            }
          }
        }
      }
    }
  });
});

describe("moneyAccountFormDefaults", () => {
  it("starts a create form as a bank account", () => {
    assert.equal(
      moneyAccountFormDefaults(undefined, true).kind,
      "bank_account",
    );
  });

  it("does not start sensitive numbers when the caller cannot read them", () => {
    const initial: Partial<MoneyAccountInput> = {
      kind: "bank_card",
      label: "کارت",
      accountNumber: "1234567890",
      cardNumber: "6037997112345678",
      iban: "IR123",
    };
    const masked = moneyAccountFormDefaults(initial, false);
    assert.equal(masked.accountNumber, "");
    assert.equal(masked.cardNumber, "");
    assert.equal(masked.iban, "");
    const readable = moneyAccountFormDefaults(initial, true);
    assert.equal(readable.accountNumber, "1234567890");
    assert.equal(readable.iban, "IR123");
  });
});

describe("toMoneyAccountInput", () => {
  it("keeps strings raw and sends the tip box flag only for a cash box", () => {
    const input = toMoneyAccountInput({
      ...base,
      label: " حساب ",
      notes: "",
      isTipBox: true,
    });
    assert.deepEqual(Object.keys(input), [
      "kind",
      "label",
      "notes",
      "siteId",
      "holderPartyId",
      "bankName",
      "bankCode",
      "accountNumber",
      "cardNumber",
      "iban",
      "isTipBox",
      "isPettyCash",
    ]);
    assert.equal(input.label, " حساب ");
    assert.equal(input.isTipBox, false);
    assert.equal(
      toMoneyAccountInput({ ...base, kind: "cash_box", isTipBox: true })
        .isTipBox,
      true,
    );
  });
});
