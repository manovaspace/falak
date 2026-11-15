import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  purchaseInstantForDay,
  receiptEditBody,
  receiptEditErrors,
  receiptEditFormFrom,
  receiptEditHasChanges,
  receiptPurchaseDay,
} from "./receipt-edit";
import type { Receipt } from "./store";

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
  payerAccountId: "acc-1",
  receiverId: "rcv-1",
  notes: "note",
} as unknown as Receipt;

const base = () => receiptEditFormFrom(original);

describe("receiptEditFormFrom", () => {
  it("starts the form from the receipt as it is now", () => {
    assert.deepEqual(base(), {
      title: "Shop",
      amount: "1000",
      categoryId: "cat-1",
      purchaseDate: "2026-11-10",
      dueOn: "2026-11-20",
      payerAccountId: "acc-1",
      receiverId: "rcv-1",
      notes: "note",
    });
  });
});

describe("receiptPurchaseDay and purchaseInstantForDay", () => {
  it("reads the calendar day in the business time zone", () => {
    // 21:00 UTC is 00:30 the next day in Tehran.
    assert.equal(receiptPurchaseDay("2026-11-09T21:00:00.000Z"), "2026-11-10");
  });

  it("sends a chosen day as a noon UTC instant", () => {
    assert.equal(
      purchaseInstantForDay("2026-11-12"),
      "2026-11-12T12:00:00.000Z",
    );
  });
});

describe("receiptEditBody", () => {
  it("sends only the expected version when nothing changed", () => {
    assert.deepEqual(receiptEditBody(original, base()), {
      expected_version: 4,
    });
    assert.equal(receiptEditHasChanges(original, base()), false);
  });

  it("sends only the changed fields, with the amount as a string", () => {
    const form = { ...base(), title: "  New  ", amount: "1500" };
    assert.deepEqual(receiptEditBody(original, form), {
      expected_version: 4,
      title: "New",
      amount: "1500",
    });
    assert.equal(receiptEditHasChanges(original, form), true);
  });

  it("sends cleared optional fields as null", () => {
    const form = {
      ...base(),
      title: "",
      dueOn: "",
      payerAccountId: "",
      receiverId: "",
      notes: "   ",
    };
    assert.deepEqual(receiptEditBody(original, form), {
      expected_version: 4,
      title: null,
      due_on: null,
      payer_account_id: null,
      receiver_id: null,
      notes: null,
    });
  });

  it("sends a changed purchase day as an instant", () => {
    const form = { ...base(), purchaseDate: "2026-11-12" };
    assert.deepEqual(receiptEditBody(original, form), {
      expected_version: 4,
      purchase_at: "2026-11-12T12:00:00.000Z",
    });
  });

  it("does not treat a trimmed-equal title or notes as a change", () => {
    const form = { ...base(), title: " Shop ", notes: " note " };
    assert.deepEqual(receiptEditBody(original, form), { expected_version: 4 });
  });
});

describe("receiptEditErrors", () => {
  it("returns no errors for an unchanged valid form", () => {
    assert.deepEqual(receiptEditErrors(original, base()), {});
  });

  it("rejects a zero amount", () => {
    const errors = receiptEditErrors(original, { ...base(), amount: "0" });
    assert.equal(errors.amount, "receiptEditAmountInvalid");
  });

  it("rejects an amount below what is already paid", () => {
    const paid = { ...original, paid: 500 } as unknown as Receipt;
    const errors = receiptEditErrors(paid, { ...base(), amount: "400" });
    assert.equal(errors.amount, "receiptEditAmountBelowPaid");
  });

  it("rejects a title over the limit", () => {
    const errors = receiptEditErrors(original, {
      ...base(),
      title: "x".repeat(201),
    });
    assert.equal(errors.title, "receiptEditTitleTooLong");
  });

  it("requires a category", () => {
    const errors = receiptEditErrors(original, { ...base(), categoryId: "" });
    assert.equal(errors.categoryId, "receiptEditCategoryRequired");
  });

  it("requires a calendar day for the purchase date", () => {
    const errors = receiptEditErrors(original, {
      ...base(),
      purchaseDate: "2026/11/10",
    });
    assert.equal(errors.purchaseDate, "receiptEditDateRequired");
  });

  it("requires a payer once anything is paid", () => {
    const paid = { ...original, paid: 500 } as unknown as Receipt;
    const errors = receiptEditErrors(paid, { ...base(), payerAccountId: "" });
    assert.equal(errors.payerAccountId, "receiptPayerRequired");
  });

  it("rejects notes over the limit", () => {
    const errors = receiptEditErrors(original, {
      ...base(),
      notes: "n".repeat(10_001),
    });
    assert.equal(errors.notes, "receiptEditNotesTooLong");
  });
});
