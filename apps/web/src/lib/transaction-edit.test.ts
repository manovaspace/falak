import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { Transaction } from "./store";
import {
  entryEditErrors,
  entryEditFormFrom,
  entryUpdateBody,
  normalizePurchaseInstant,
  shiftInstantToTehranDay,
  tehranCalendarDay,
  transactionEditBody,
  transactionEditErrors,
  transactionEditFormFrom,
  transactionEditHasChanges,
} from "./transaction-edit";

const original = {
  id: "rcpt-1",
  version: 4,
  title: "Shop",
  amount: 1000,
  paid: 0,
  remaining: 1000,
  categoryId: "cat-1",
  purchaseAt: "2026-11-10T08:00:00.000Z",
  dueOn: "2026-11-20",
  accountId: "acc-1",
  providerId: "rcv-1",
  siteId: "site-1",
  notes: "note",
} as unknown as Transaction;

const base = () => transactionEditFormFrom(original);

describe("transactionEditFormFrom", () => {
  it("starts the form from the transaction while preserving the real purchase instant", () => {
    assert.deepEqual(base(), {
      title: "Shop",
      amount: "1000",
      categoryId: "cat-1",
      purchaseAt: "2026-11-10T08:00:00.000Z",
      dueOn: "2026-11-20",
      accountId: "acc-1",
      providerId: "rcv-1",
      siteId: "site-1",
      notes: "note",
    });
  });

  it("normalizes RFC3339 timestamps without milliseconds and legacy date-only values", () => {
    const noMs = {
      ...original,
      purchaseAt: "2026-11-10T08:00:00Z",
    } as unknown as Transaction;
    assert.equal(
      transactionEditFormFrom(noMs).purchaseAt,
      "2026-11-10T08:00:00.000Z",
    );

    const legacyDay = {
      ...original,
      purchaseAt: "2026-11-10",
    } as unknown as Transaction;
    assert.equal(
      tehranCalendarDay(transactionEditFormFrom(legacyDay).purchaseAt),
      "2026-11-10",
    );
  });
});

describe("tehranCalendarDay, shiftInstantToTehranDay and normalizePurchaseInstant", () => {
  it("reads the calendar day in the business time zone", () => {
    // 21:00 UTC is 00:30 the next day in Tehran.
    assert.equal(tehranCalendarDay("2026-11-09T21:00:00.000Z"), "2026-11-10");
  });

  it("preserves the Asia/Tehran time when shifting to another calendar day", () => {
    // 2026-11-10T10:45:00.000Z is 14:15 in Tehran (+03:30).
    const shifted = shiftInstantToTehranDay(
      "2026-11-10T10:45:00.000Z",
      "2026-11-12",
    );
    assert.equal(shifted, "2026-11-12T10:45:00.000Z");
  });

  it("returns empty string for blank or invalid values without throwing", () => {
    assert.equal(normalizePurchaseInstant(""), "");
    assert.equal(normalizePurchaseInstant(null), "");
    assert.equal(normalizePurchaseInstant("not-a-date"), "");
  });
});

describe("transactionEditBody", () => {
  it("sends only the expected version when nothing changed", () => {
    assert.deepEqual(transactionEditBody(original, base()), {
      expected_version: 4,
    });
    assert.equal(transactionEditHasChanges(original, base()), false);
  });

  it("treats timestamps in the same minute as unchanged", () => {
    const withSeconds = {
      ...original,
      purchaseAt: "2026-11-10T08:00:42.123Z",
    } as unknown as Transaction;
    const form = { ...base(), purchaseAt: "2026-11-10T08:00:00.000Z" };
    assert.deepEqual(transactionEditBody(withSeconds, form), {
      expected_version: 4,
    });
    assert.equal(transactionEditHasChanges(withSeconds, form), false);
  });

  it("sends only the changed fields, with the amount as a string", () => {
    const form = { ...base(), title: "  New  ", amount: "1500" };
    assert.deepEqual(transactionEditBody(original, form), {
      expected_version: 4,
      title: "New",
      amount: "1500",
    });
    assert.equal(transactionEditHasChanges(original, form), true);
  });

  it("sends cleared optional fields as null", () => {
    const form = {
      ...base(),
      title: "",
      dueOn: "",
      accountId: "",
      providerId: "",
      siteId: "",
      notes: "   ",
    };
    assert.deepEqual(transactionEditBody(original, form), {
      expected_version: 4,
      title: null,
      due_on: null,
      account_id: null,
      provider_id: null,
      site_id: null,
      notes: null,
    });
  });

  it("sends site_id when changed to another site", () => {
    const form = { ...base(), siteId: "site-2" };
    assert.deepEqual(transactionEditBody(original, form), {
      expected_version: 4,
      site_id: "site-2",
    });
    assert.equal(transactionEditHasChanges(original, form), true);
  });

  it("detects minute-level purchase instant edits", () => {
    const form = { ...base(), purchaseAt: "2026-11-10T08:01:00.000Z" };
    assert.deepEqual(transactionEditBody(original, form), {
      expected_version: 4,
      purchase_at: "2026-11-10T08:01:00.000Z",
    });
    assert.equal(transactionEditHasChanges(original, form), true);
  });

  it("does not treat a trimmed-equal title or notes as a change", () => {
    const form = { ...base(), title: " Shop ", notes: " note " };
    assert.deepEqual(transactionEditBody(original, form), {
      expected_version: 4,
    });
  });
});

describe("transactionEditErrors", () => {
  it("returns no errors for an unchanged valid form", () => {
    assert.deepEqual(transactionEditErrors(original, base()), {});
  });

  it("rejects a zero amount", () => {
    const errors = transactionEditErrors(original, { ...base(), amount: "0" });
    assert.equal(errors.amount, "transactionEditAmountInvalid");
  });

  it("rejects an amount below what is already paid", () => {
    const paid = { ...original, paid: 500 } as unknown as Transaction;
    const errors = transactionEditErrors(paid, { ...base(), amount: "400" });
    assert.equal(errors.amount, "transactionEditAmountBelowPaid");
  });

  it("rejects a title over the limit", () => {
    const errors = transactionEditErrors(original, {
      ...base(),
      title: "x".repeat(201),
    });
    assert.equal(errors.title, "transactionEditTitleTooLong");
  });

  it("requires a category", () => {
    const errors = transactionEditErrors(original, {
      ...base(),
      categoryId: "",
    });
    assert.equal(errors.categoryId, "transactionEditCategoryRequired");
  });

  it("requires a valid ISO instant for the purchase moment", () => {
    for (const invalid of ["", "2026/11/10", "2026-11-10", "not-a-date"]) {
      const errors = transactionEditErrors(original, {
        ...base(),
        purchaseAt: invalid,
      });
      assert.equal(errors.purchaseAt, "transactionEditDateRequired");
    }
  });

  it("requires an account once anything is paid", () => {
    const paid = { ...original, paid: 500 } as unknown as Transaction;
    const errors = transactionEditErrors(paid, { ...base(), accountId: "" });
    assert.equal(errors.accountId, "transactionAccountRequired");
  });

  it("rejects notes over the limit", () => {
    const errors = transactionEditErrors(original, {
      ...base(),
      notes: "n".repeat(10_001),
    });
    assert.equal(errors.notes, "transactionEditNotesTooLong");
  });
});

describe("entryUpdateBody and entryEditErrors", () => {
  it("builds M1 entry diffs including person, period, and money_account_id", () => {
    const entry = {
      ...original,
      type: "out" as const,
      moneyAccountId: "m-1",
      counterpartyPartyId: "p-1",
      personPartyId: "",
      periodFrom: "",
      periodTo: "",
    } as unknown as Transaction;
    const form = {
      ...entryEditFormFrom(entry),
      personPartyId: "p-2",
      periodFrom: "2026-11-01",
      periodTo: "2026-11-30",
      accountId: "m-2",
    };
    assert.deepEqual(entryUpdateBody(entry, form), {
      expected_version: 4,
      money_account_id: "m-2",
      person_party_id: "p-2",
      period_from: "2026-11-01",
      period_to: "2026-11-30",
    });
  });

  it("validates transfer accounts differ and builds transfer update diffs", () => {
    const transfer = {
      ...original,
      type: "transfer" as const,
      moneyAccountId: "m-1",
      toMoneyAccountId: "m-2",
    } as unknown as Transaction;
    const sameErrs = entryEditErrors(transfer, {
      ...entryEditFormFrom(transfer),
      toMoneyAccountId: "m-1",
    });
    assert.equal(sameErrs.toMoneyAccountId, "transferAccountsMustDiffer");

    assert.deepEqual(
      entryUpdateBody(transfer, {
        ...entryEditFormFrom(transfer),
        toMoneyAccountId: "m-3",
        amount: "2000",
      }),
      {
        expected_version: 4,
        amount: "2000",
        to_money_account_id: "m-3",
      },
    );
  });

  it("flags required attachment and item_lines when missing", () => {
    const entry = {
      ...original,
      type: "out" as const,
      hasReceipt: false,
      attachments: [],
      attachmentCount: 0,
      lines: [],
    } as unknown as Transaction;
    const category = {
      nature: "cost_of_sales" as const,
      field_toggles: {
        counterparty: "optional" as const,
        person: "hidden" as const,
        site: "optional" as const,
        item_lines: "required" as const,
        attachment: "required" as const,
        period: "hidden" as const,
      },
    };
    const errs = entryEditErrors(entry, entryEditFormFrom(entry), category);
    assert.equal(errs.attachment, "entryCoreFieldRequired");
    assert.equal(errs.itemLines, "entryCoreFieldRequired");
  });
});
