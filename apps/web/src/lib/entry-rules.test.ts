import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { TransactionCategory } from "./api-types";
import { canOf } from "./capabilities";
import {
  allowedCreateEntryTypes,
  canAttachToEntry,
  canEditEntry,
  canOpenEntryCreate,
  canOverrideEntryRate,
  canReadEntries,
  canReadEntryHistory,
  canRecordTransfers,
  canRestoreEntryHistory,
  canVoidEntry,
  canWriteEntries,
  entryCoreFieldErrors,
  entryFieldVisibility,
  hasReceiptFromAttachments,
  isValidVoidReason,
  MAX_ENTRY_ATTACHMENTS,
  remainingAttachmentSlots,
  validateAttachmentCaption,
  validateRateOverrideInput,
  validateTransferInput,
} from "./entry-rules";

function makeCategory(
  overrides: Partial<TransactionCategory> = {},
): TransactionCategory {
  return {
    id: "cat-1",
    parent_id: null,
    depth: 1,
    nature: "operating",
    nature_locked: false,
    slug: "utilities",
    name_fa: "قبوض",
    name_en: "Utilities",
    standard_category_code: "utilities",
    field_toggles: {
      counterparty: "optional",
      person: "optional",
      site: "optional",
      item_lines: "optional",
      attachment: "optional",
      period: "optional",
    },
    sort_order: 1,
    is_active: true,
    ...overrides,
  };
}

describe("entry permission gates", () => {
  it("grants entry read to finance.entries.read and finance.entries.read.own", () => {
    assert.equal(canReadEntries(canOf([])), false);
    assert.equal(canReadEntries(canOf(["finance.entries.read"])), true);
    assert.equal(canReadEntries(canOf(["finance.entries.read.own"])), true);
    assert.equal(canReadEntries(canOf(["finance.accounts.read"])), false);
  });

  it("gates create types on finance.entries.write/.own and finance.transfers.record", () => {
    assert.equal(canOpenEntryCreate(canOf([])), false);
    assert.equal(canWriteEntries(canOf(["finance.entries.read"])), false);
    assert.equal(canWriteEntries(canOf(["finance.entries.write"])), true);
    assert.equal(canWriteEntries(canOf(["finance.entries.write.own"])), true);
    assert.equal(canRecordTransfers(canOf(["finance.entries.write"])), false);
    assert.equal(canRecordTransfers(canOf(["finance.transfers.record"])), true);

    assert.deepEqual(allowedCreateEntryTypes(canOf([])), []);
    assert.deepEqual(
      allowedCreateEntryTypes(canOf(["finance.entries.write.own"])),
      ["out", "in"],
    );
    assert.deepEqual(
      allowedCreateEntryTypes(canOf(["finance.transfers.record"])),
      ["transfer"],
    );
    assert.deepEqual(
      allowedCreateEntryTypes(
        canOf(["finance.entries.write", "finance.transfers.record"]),
      ),
      ["out", "in", "transfer"],
    );
  });

  it("respects server allowedActions and terminal void status for edit, void, attach, and rate override", () => {
    const full = canOf([
      "finance.entries.write",
      "finance.entries.void",
      "finance.transfers.record",
      "finance.rates.override",
      "finance.history.read",
      "finance.history.restore",
    ]);

    const voided = {
      type: "out" as const,
      recordStatus: "void" as const,
      paid: 0,
      allowedActions: ["edit", "void", "attach", "override_rate"],
    };
    assert.equal(canEditEntry(full, voided), false);
    assert.equal(canVoidEntry(full, voided), false);
    assert.equal(canAttachToEntry(full, voided), false);
    assert.equal(canOverrideEntryRate(full, voided), false);
    assert.equal(canRestoreEntryHistory(full, voided), false);

    // Server allowedActions overrides permission fallback when present (e.g., closed period or site scope).
    const closedPeriod = {
      type: "out" as const,
      recordStatus: "posted" as const,
      paid: 0,
      allowedActions: [] as string[],
    };
    assert.equal(canEditEntry(full, closedPeriod), false);
    assert.equal(canVoidEntry(full, closedPeriod), false);
    assert.equal(canAttachToEntry(full, closedPeriod), false);
    assert.equal(canOverrideEntryRate(full, closedPeriod), false);

    // Cannot void when paid > 0.
    const partlyPaid = {
      type: "out" as const,
      recordStatus: "posted" as const,
      paid: 1000,
    };
    assert.equal(canVoidEntry(full, partlyPaid), false);

    // History is readable for out, in, and transfer entries; restore applies to posted out, in, and transfer.
    assert.equal(
      canReadEntryHistory(full, { type: "out", recordStatus: "posted" }),
      true,
    );
    assert.equal(
      canReadEntryHistory(full, { type: "in", recordStatus: "posted" }),
      true,
    );
    assert.equal(
      canReadEntryHistory(full, { type: "transfer", recordStatus: "posted" }),
      true,
    );
    assert.equal(
      canReadEntryHistory(canOf(["finance.entries.read"]), {
        type: "in",
        recordStatus: "posted",
      }),
      false,
    );
    assert.equal(
      canRestoreEntryHistory(full, { type: "out", recordStatus: "posted" }),
      true,
    );
    assert.equal(
      canRestoreEntryHistory(full, { type: "in", recordStatus: "posted" }),
      true,
    );
    assert.equal(
      canRestoreEntryHistory(full, {
        type: "transfer",
        recordStatus: "posted",
      }),
      true,
    );
    assert.equal(
      canRestoreEntryHistory(full, {
        type: "in",
        recordStatus: "posted",
        allowedActions: [],
      }),
      false,
    );
    assert.equal(
      canRestoreEntryHistory(full, {
        type: "opening",
        recordStatus: "posted",
      }),
      false,
    );
  });

  it("hides attachment action when category attachment toggle is hidden or entry is a transfer", () => {
    const full = canOf(["finance.entries.write"]);
    const hiddenCat = makeCategory({
      field_toggles: {
        counterparty: "optional",
        person: "optional",
        site: "optional",
        item_lines: "optional",
        attachment: "hidden",
        period: "optional",
      },
    });
    assert.equal(
      canAttachToEntry(
        full,
        { type: "out", recordStatus: "posted" },
        hiddenCat,
      ),
      false,
    );
    assert.equal(
      canAttachToEntry(full, { type: "transfer", recordStatus: "posted" }),
      false,
    );
  });
});

describe("entry category field toggle and type rules", () => {
  it("hides category core fields on transfers and mirrors category toggles on in/out", () => {
    const cat = makeCategory({
      nature: "staff",
      field_toggles: {
        counterparty: "hidden",
        person: "required",
        site: "optional",
        item_lines: "hidden",
        attachment: "required",
        period: "required",
      },
    });
    assert.deepEqual(entryFieldVisibility(cat, "transfer"), {
      counterparty: "hidden",
      person: "hidden",
      site: "hidden",
      attachment: "optional",
      period: "hidden",
    });
    assert.deepEqual(entryFieldVisibility(cat, "out"), {
      counterparty: "hidden",
      person: "required",
      site: "optional",
      attachment: "required",
      period: "required",
    });
  });

  it("validates required category toggles and period ordering", () => {
    const cat = makeCategory({
      nature: "staff",
      field_toggles: {
        counterparty: "required",
        person: "required",
        site: "required",
        item_lines: "optional",
        attachment: "required",
        period: "required",
      },
    });
    const missing = entryCoreFieldErrors(cat, {
      hasCounterparty: false,
      hasPerson: false,
      hasSite: false,
      hasAttachment: false,
      periodFrom: "",
      periodTo: "",
      multiSite: true,
    });
    assert.deepEqual(missing, {
      counterparty: "entryCoreFieldRequired",
      person: "entryCoreFieldRequired",
      site: "entryCoreFieldRequired",
      attachment: "entryCoreFieldRequired",
      period: "entryCoreFieldRequired",
    });

    const badPeriod = entryCoreFieldErrors(cat, {
      hasCounterparty: true,
      hasPerson: true,
      hasSite: true,
      hasAttachment: true,
      periodFrom: "2026-10-10",
      periodTo: "2026-10-01",
      multiSite: true,
    });
    assert.equal(badPeriod.period, "entryPeriodInvalid");
  });

  it("validates transfer accounts and amount", () => {
    assert.deepEqual(
      validateTransferInput({
        fromAccountId: "a1",
        toAccountId: "a1",
        amount: 50000,
        occurredAt: "2026-12-01T10:00:00Z",
      }),
      { toAccountId: "transferAccountsMustDiffer" },
    );
    assert.deepEqual(
      validateTransferInput({
        fromAccountId: "",
        toAccountId: "a2",
        amount: 0,
        occurredAt: "",
      }),
      {
        fromAccountId: "transactionAccountRequired",
        amount: "transactionEditAmountInvalid",
        occurredAt: "transactionEditDateRequired",
      },
    );
    assert.deepEqual(
      validateTransferInput({
        fromAccountId: "a1",
        toAccountId: "a2",
        amount: 250000,
        occurredAt: "2026-12-01T10:00:00Z",
      }),
      {},
    );
  });
});

describe("attachment, valuation, and void rules", () => {
  it("derives hasReceipt from receipt attachments and enforces slot/caption limits", () => {
    assert.equal(hasReceiptFromAttachments([]), false);
    assert.equal(
      hasReceiptFromAttachments([{ kind: "other" }, { kind: "other" }]),
      false,
    );
    assert.equal(
      hasReceiptFromAttachments([{ kind: "other" }, { kind: "receipt" }]),
      true,
    );
    assert.equal(remainingAttachmentSlots(3), MAX_ENTRY_ATTACHMENTS - 3);
    assert.equal(remainingAttachmentSlots(25), 0);
    assert.equal(
      validateAttachmentCaption("a".repeat(501)),
      "attachmentCaptionTooLong",
    );
    assert.equal(validateAttachmentCaption("فاکتور رسمی"), undefined);
  });

  it("validates valuation override rate and reason", () => {
    assert.deepEqual(
      validateRateOverrideInput({ rateInIrr: "0", reason: "ab" }),
      {
        rateInIrr: "valuationRateInvalid",
        reason: "voidReasonTooShort",
      },
    );
    assert.deepEqual(
      validateRateOverrideInput({
        rateInIrr: "650000",
        reason: "نرخ بازار آزاد",
      }),
      {},
    );
    assert.equal(isValidVoidReason("  ab "), false);
    assert.equal(isValidVoidReason("ثبت تکراری"), true);
    assert.equal(isValidVoidReason("x".repeat(201)), false);
  });
});
