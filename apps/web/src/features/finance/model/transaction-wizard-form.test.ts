import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { TransactionCategory } from "./categories";
import {
  defaultPaymentMethodForAccountKind,
  transactionWizardFieldErrors,
  transactionWizardFormDefaults,
  transactionWizardFormSchema,
} from "./transaction-wizard-form";

const OPTIONAL_CATEGORY = {
  id: "cat-1",
  nature: "operating",
  field_toggles: {
    counterparty: "optional",
    person: "optional",
    site: "optional",
    item_lines: "optional",
    attachment: "optional",
    period: "optional",
  },
} as unknown as TransactionCategory;

const STRICT_CATEGORY = {
  id: "cat-2",
  nature: "owner",
  field_toggles: {
    counterparty: "required",
    person: "required",
    site: "required",
    item_lines: "optional",
    attachment: "required",
    period: "required",
  },
} as unknown as TransactionCategory;

describe("transactionWizardFormSchema", () => {
  it("accepts a valid non-transfer entry with amount and category", () => {
    const defaults = transactionWizardFormDefaults(
      [OPTIONAL_CATEGORY],
      () => "2026-12-06T10:00:00.000Z",
    );
    const schema = transactionWizardFormSchema({
      entryType: "out",
      selectedCategory: OPTIONAL_CATEGORY,
      hasAttachment: false,
      multiSite: false,
    });

    assert.equal(schema.safeParse(defaults).success, false);
    assert.equal(
      schema.safeParse({ ...defaults, amount: "250000" }).success,
      true,
    );
  });

  it("reports MessageKey issues for invalid amount, category, and payment", () => {
    const defaults = transactionWizardFormDefaults(
      [],
      () => "2026-12-06T10:00:00.000Z",
    );
    const schema = transactionWizardFormSchema({
      entryType: "out",
      selectedCategory: OPTIONAL_CATEGORY,
      hasAttachment: false,
      multiSite: false,
    });

    const emptyResult = schema.safeParse(defaults);
    assert.equal(emptyResult.success, false);
    if (!emptyResult.success) {
      const byPath = new Map(
        emptyResult.error.issues.map((i) => [String(i.path[0]), i.message]),
      );
      assert.equal(byPath.get("amount"), "transactionEditAmountInvalid");
      assert.equal(byPath.get("categoryId"), "transactionEditCategoryRequired");
    }

    const overpaidErrors = transactionWizardFieldErrors(
      {
        ...defaults,
        categoryId: "cat-1",
        amount: "1000",
        paidAmount: "2000",
        accountId: "",
      },
      {
        entryType: "out",
        selectedCategory: OPTIONAL_CATEGORY,
        hasAttachment: false,
        multiSite: false,
      },
    );
    assert.equal(overpaidErrors.paidAmount, "transactionPaidExceedsTotal");
    assert.equal(overpaidErrors.accountId, "transactionAccountRequired");
  });

  it("follows total when paidAll is true and ignores stale paidAmount", () => {
    const defaults = transactionWizardFormDefaults(
      [OPTIONAL_CATEGORY],
      () => "2026-12-06T10:00:00.000Z",
    );
    const errors = transactionWizardFieldErrors(
      {
        ...defaults,
        amount: "5000",
        paidAmount: "99999",
        paidAll: true,
        accountId: "acc-1",
      },
      {
        entryType: "in",
        selectedCategory: OPTIONAL_CATEGORY,
        hasAttachment: false,
        multiSite: false,
      },
    );
    assert.deepEqual(errors, {});
  });

  it("enforces required category core fields and period order", () => {
    const defaults = transactionWizardFormDefaults(
      [STRICT_CATEGORY],
      () => "2026-12-06T10:00:00.000Z",
    );
    const missing = transactionWizardFieldErrors(
      { ...defaults, amount: "1000" },
      {
        entryType: "out",
        selectedCategory: STRICT_CATEGORY,
        hasAttachment: false,
        multiSite: true,
      },
    );
    assert.equal(missing.providerId, "entryCoreFieldRequired");
    assert.equal(missing.personPartyId, "entryCoreFieldRequired");
    assert.equal(missing.siteId, "entryCoreFieldRequired");
    assert.equal(missing.periodFrom, "entryCoreFieldRequired");
    assert.equal(missing.attachment, "entryCoreFieldRequired");

    const badPeriod = transactionWizardFieldErrors(
      {
        ...defaults,
        amount: "1000",
        providerId: "prov-1",
        personPartyId: "pers-1",
        siteId: "site-1",
        periodFrom: "2026-12-10",
        periodTo: "2026-12-05",
      },
      {
        entryType: "out",
        selectedCategory: STRICT_CATEGORY,
        hasAttachment: true,
        multiSite: true,
      },
    );
    assert.equal(badPeriod.periodFrom, "entryPeriodInvalid");
  });

  it("validates transfers independently of category and attachments", () => {
    const defaults = transactionWizardFormDefaults(
      [],
      () => "2026-12-06T10:00:00.000Z",
    );
    const schema = transactionWizardFormSchema({
      entryType: "transfer",
      selectedCategory: STRICT_CATEGORY,
      hasAttachment: false,
      multiSite: true,
    });

    const sameAccount = schema.safeParse({
      ...defaults,
      amount: "1000",
      accountId: "acc-1",
      toMoneyAccountId: "acc-1",
    });
    assert.equal(sameAccount.success, false);
    if (!sameAccount.success) {
      assert.equal(
        sameAccount.error.issues[0]?.message,
        "transferAccountsMustDiffer",
      );
      assert.equal(sameAccount.error.issues[0]?.path[0], "toMoneyAccountId");
    }

    const validTransfer = schema.safeParse({
      ...defaults,
      amount: "1000",
      accountId: "acc-1",
      toMoneyAccountId: "acc-2",
    });
    assert.equal(validTransfer.success, true);
  });

  it("derives default paymentMethod from money account kind and defaults paidAt to purchaseAt", () => {
    const defaults = transactionWizardFormDefaults(
      [OPTIONAL_CATEGORY],
      () => "2026-12-06T10:00:00.000Z",
    );
    assert.equal(defaults.paymentMethod, "cash");
    assert.equal(defaults.paidAt, defaults.purchaseAt);

    assert.equal(defaultPaymentMethodForAccountKind("cash_box"), "cash");
    assert.equal(defaultPaymentMethodForAccountKind("petty_cash"), "cash");
    assert.equal(
      defaultPaymentMethodForAccountKind("bank_account"),
      "bank_transfer",
    );
    assert.equal(
      defaultPaymentMethodForAccountKind("bank_card"),
      "card_to_card",
    );
    assert.equal(
      defaultPaymentMethodForAccountKind("pos_terminal"),
      "card_to_card",
    );
    assert.equal(defaultPaymentMethodForAccountKind("marketplace"), "other");
    assert.equal(defaultPaymentMethodForAccountKind("personal"), "other");
    assert.equal(defaultPaymentMethodForAccountKind(undefined), "other");
  });
});
