import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { MessageKey } from "../../../lib/i18n";
import {
  changeLine,
  EMPTY_MARK,
  fieldValue,
  type HistoryCopyContext,
  paymentAmountToman,
  paymentMethodText,
  REVISION_ACTION_LABEL_KEYS,
  revisionActionText,
  revisionActorText,
  revisionStateLine,
  revisionVersionText,
  snapshotRows,
  transactionNameLookup,
  voidReasonText,
} from "./transaction-history-copy";

// Identity translator, with the templates the tests check.
const templates: Partial<Record<MessageKey, string>> = {
  transactionHistoryActionRestored: "restored from {n}",
  transactionHistoryVersion: "v{n}",
  transactionRevisionStateLine: "state {n} {date}",
};
const t = (key: MessageKey) => templates[key] ?? key;

const persianDigits = (value: string) =>
  value.replace(/\d/g, (digit) => "۰۱۲۳۴۵۶۷۸۹"[Number(digit)] ?? digit);

const names = transactionNameLookup({
  categories: [{ id: "cat-1", label: "Fruit" }],
  accounts: [{ id: "acc-1", label: "Ali" }],
  providers: [{ id: "rcv-1", label: "Shop" }],
});

const ctx: HistoryCopyContext = {
  locale: "en",
  t,
  localizeDigits: (value) => value,
  names,
};

type Change = Parameters<typeof changeLine>[0];

describe("revision action labels", () => {
  it("maps each action to its label key", () => {
    assert.deepEqual(REVISION_ACTION_LABEL_KEYS, {
      created: "transactionHistoryActionCreated",
      updated: "transactionHistoryActionUpdated",
      restored: "transactionHistoryActionRestored",
      payment_recorded: "transactionHistoryActionPaymentRecorded",
      payment_voided: "transactionHistoryActionPaymentVoided",
      voided: "transactionHistoryActionVoided",
    });
  });

  it("labels every non-restore action with its own key", () => {
    for (const action of [
      "created",
      "updated",
      "payment_recorded",
      "payment_voided",
      "voided",
    ] as const) {
      assert.equal(
        revisionActionText({ action, restored_from: null }, ctx),
        REVISION_ACTION_LABEL_KEYS[action],
      );
    }
  });

  it("names the revision a restore copied", () => {
    assert.equal(
      revisionActionText({ action: "restored", restored_from: 2 }, ctx),
      "restored from 2",
    );
  });

  it("shows the dash when a restore has no source revision", () => {
    assert.equal(
      revisionActionText({ action: "restored", restored_from: null }, ctx),
      `restored from ${EMPTY_MARK}`,
    );
  });

  it("writes the version number in the locale digits", () => {
    const persian = { ...ctx, localizeDigits: persianDigits };
    assert.equal(revisionVersionText(4, persian), "v۴");
  });
});

describe("revisionActorText", () => {
  it("shows the actor name", () => {
    assert.equal(revisionActorText({ name: "Ali" }, t), "Ali");
  });

  it("shows the unknown-user label for a blank name", () => {
    assert.equal(
      revisionActorText({ name: "   " }, t),
      "transactionHistoryUnknownActor",
    );
  });
});

describe("fieldValue", () => {
  it("reads an amount as a Toman number", () => {
    assert.deepEqual(fieldValue("amount", "1500.5", ctx), {
      kind: "toman",
      amount: 1500.5,
    });
  });

  it("reads null and blank values as empty", () => {
    assert.deepEqual(fieldValue("amount", null, ctx), { kind: "empty" });
    assert.deepEqual(fieldValue("title", "", ctx), { kind: "empty" });
    assert.deepEqual(fieldValue("notes", "   ", ctx), { kind: "empty" });
  });

  it("reads a plain text field as text", () => {
    assert.deepEqual(fieldValue("title", "Dinner", ctx), {
      kind: "text",
      text: "Dinner",
    });
  });

  it("resolves a known category, account or provider id to its name", () => {
    assert.deepEqual(fieldValue("category_id", "cat-1", ctx), {
      kind: "text",
      text: "Fruit",
    });
    assert.deepEqual(fieldValue("account_id", "acc-1", ctx), {
      kind: "text",
      text: "Ali",
    });
    assert.deepEqual(fieldValue("provider_id", "rcv-1", ctx), {
      kind: "text",
      text: "Shop",
    });
  });

  it("shows the dash for an id the lists do not know", () => {
    assert.deepEqual(fieldValue("category_id", "cat-9", ctx), {
      kind: "empty",
    });
    assert.deepEqual(fieldValue("account_id", null, ctx), {
      kind: "empty",
    });
  });
});

describe("changeLine", () => {
  it("shows before and after for a value field", () => {
    const change = {
      field: "title",
      before: "Old",
      after: "New",
    } as unknown as Change;
    assert.deepEqual(changeLine(change, ctx), {
      kind: "value",
      label: "transactionTitle",
      before: { kind: "text", text: "Old" },
      after: { kind: "text", text: "New" },
    });
  });

  it("says only that a structural field changed", () => {
    for (const field of ["quantity", "quantity_unit", "extras", "lines"]) {
      const change = {
        field,
        before: 1,
        after: 2,
      } as unknown as Change;
      assert.equal(changeLine(change, ctx).kind, "changed");
    }
  });

  it("uses the generic label for an unknown field and does not show values", () => {
    const change = {
      field: "something_new",
      before: "a",
      after: "b",
    } as unknown as Change;
    assert.deepEqual(changeLine(change, ctx), {
      kind: "changed",
      label: "transactionHistoryOtherField",
    });
  });
});

describe("payment details", () => {
  it("reads the amount from amount_minor_units in Rial, ten Rial to a Toman", () => {
    assert.equal(paymentAmountToman({ amount_minor_units: "15000" }), 1500);
  });

  it("falls back to entered_amount in Toman", () => {
    assert.equal(paymentAmountToman({ entered_amount: "2000" }), 2000);
  });

  it("prefers amount_minor_units when both are present", () => {
    assert.equal(
      paymentAmountToman({ amount_minor_units: "15000", entered_amount: "9" }),
      1500,
    );
  });

  it("returns null when the details carry no amount", () => {
    assert.equal(paymentAmountToman({}), null);
    assert.equal(paymentAmountToman(undefined), null);
  });

  it("names the payment method through its label key", () => {
    assert.equal(paymentMethodText({ method: "card" }, t), "paymentMethodCard");
  });

  it("returns null for an unknown or missing method", () => {
    assert.equal(paymentMethodText({ method: "barter" }, t), null);
    assert.equal(paymentMethodText({}, t), null);
  });

  it("returns the void reason, or null when blank or missing", () => {
    assert.equal(voidReasonText({ reason: "Duplicate" }), "Duplicate");
    assert.equal(voidReasonText({ reason: "   " }), null);
    assert.equal(voidReasonText(undefined), null);
  });
});

describe("revisionStateLine", () => {
  it("names the version before the date", () => {
    const line = revisionStateLine(3, "2026-11-10T08:00:00.000Z", ctx);
    assert.ok(line.startsWith("state 3 "), line);
    assert.ok(line.length > "state 3 ".length, line);
  });
});

describe("transactionNameLookup", () => {
  it("returns undefined for an id outside the lists", () => {
    assert.equal(names.categoryName("missing"), undefined);
    assert.equal(names.accountName("acc-1"), "Ali");
  });
});

describe("snapshotRows", () => {
  it("returns every editable field in display order", () => {
    const rows = snapshotRows({}, ctx);
    assert.deepEqual(
      rows.map((row) => row.field),
      [
        "title",
        "amount",
        "category_id",
        "purchase_at",
        "due_on",
        "account_id",
        "provider_id",
        "notes",
      ],
    );
  });

  it("reads a missing snapshot as all empty", () => {
    assert.ok(
      snapshotRows(undefined, ctx).every((row) => row.value.kind === "empty"),
    );
  });

  it("reads each field of a snapshot by its kind", () => {
    const rows = snapshotRows(
      { title: "Dinner", amount: "2500", category_id: "cat-1" },
      ctx,
    );
    assert.deepEqual(rows[0]?.value, { kind: "text", text: "Dinner" });
    assert.deepEqual(rows[1]?.value, { kind: "toman", amount: 2500 });
    assert.deepEqual(rows[2]?.value, { kind: "text", text: "Fruit" });
  });
});
