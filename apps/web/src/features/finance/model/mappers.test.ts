import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  entryToUi,
  partySummaryToUi,
  paymentToUi,
  transactionDraftToBody,
  transactionToUi,
} from "./mappers";

describe("transactions", () => {
  it("maps an API transaction to the UI model", () => {
    const transaction = transactionToUi({
      id: "r1",
      title: null,
      category_id: "c1",
      category_name_fa: "اجاره",
      category_name_en: "Rent",
      entered_amount: "4500000",
      amount_minor_units: "45000000",
      quantity: "2.5",
      quantity_unit: "kg",
      notes: null,
      purchase_at: "2026-10-24T12:00:00Z",
      uploader_subject: "sub",
      original_filename: "a.jpg",
      media_type: "image/jpeg",
      file_size: 1200,
      created_at: "2026-10-24T12:00:00Z",
    } as never);
    assert.equal(transaction.amount, 4500000);
    assert.equal(transaction.quantity, 2.5);
    assert.equal(transaction.title, undefined);
    assert.equal(transaction.notes, undefined);
    assert.equal(transaction.quantityUnit, "kg");
    assert.equal(transaction.categoryNameFA, "اجاره");
    assert.equal(transaction.categoryNameEN, "Rent");
  });

  it("maps the account and provider, leaving them absent when unset", () => {
    const base = {
      id: "r1",
      category_id: "c1",
      entered_amount: "1000",
      purchase_at: "2026-10-24T12:00:00Z",
      uploader_subject: "sub",
      uploader_name: "Sara",
      created_at: "2026-10-24T12:00:00Z",
    };
    const withParties = transactionToUi({
      ...base,
      account_id: "acc-1",
      account_name: "Ali Rezaei",
      provider_id: "prov-1",
      provider_name: "Warehouse",
      site_id: "site-1",
    } as never);
    assert.equal(withParties.accountId, "acc-1");
    assert.equal(withParties.accountName, "Ali Rezaei");
    assert.equal(withParties.providerId, "prov-1");
    assert.equal(withParties.providerName, "Warehouse");
    assert.equal(withParties.siteId, "site-1");

    const bare = transactionToUi({
      ...base,
      account_id: null,
      account_name: null,
      provider_id: null,
      provider_name: null,
      site_id: null,
    } as never);
    assert.equal(bare.accountId, undefined);
    assert.equal(bare.providerId, undefined);
    assert.equal(bare.siteId, undefined);
  });

  it("sends account, provider and site only when chosen, and paid only when above zero", () => {
    const base = {
      categoryId: "c1",
      amount: 1000,
      purchaseAt: "2026-10-24T12:00:00.000Z",
    };
    const unpaid = transactionDraftToBody({ ...base, paidAmount: 0 });
    assert.equal("paid_amount" in unpaid, false);
    assert.equal("account_id" in unpaid, false);
    assert.equal("provider_id" in unpaid, false);
    assert.equal("site_id" in unpaid, false);

    const paid = transactionDraftToBody({
      ...base,
      paidAmount: 400,
      accountId: "acc-1",
      providerId: "prov-1",
      siteId: "site-1",
    });
    assert.equal(paid.paid_amount, "400");
    assert.equal(paid.account_id, "acc-1");
    assert.equal(paid.provider_id, "prov-1");
    assert.equal(paid.site_id, "site-1");
  });

  it("defaults payment totals on a transaction without the new columns", () => {
    // Rows generated before the payment ledger existed have no paid/remaining.
    const transaction = transactionToUi({
      id: "r1",
      category_id: "c1",
      entered_amount: "4500000",
      amount_minor_units: "45000000",
      quantity: null,
      quantity_unit: null,
      notes: null,
      purchase_at: "2026-10-24T12:00:00Z",
      uploader_subject: "sub",
      original_filename: null,
      media_type: null,
      file_size: null,
      created_at: "2026-10-24T12:00:00Z",
    } as never);
    assert.equal(transaction.paid, 0);
    assert.equal(transaction.remaining, 0);
    assert.equal(transaction.status, "unpaid");
    assert.equal(transaction.isOverdue, false);
    assert.equal(transaction.dueOn, undefined);
    assert.deepEqual(transaction.payments, []);
  });

  it("maps paid, remaining, status, due date and the payment ledger", () => {
    const transaction = transactionToUi({
      id: "r1",
      title: "Rent",
      category_id: "c1",
      entered_amount: "10000000",
      amount_minor_units: "100000000",
      due_on: "2026-11-05",
      paid_entered_amount: "2000000",
      remaining_entered_amount: "8000000",
      status: "partial",
      is_overdue: false,
      quantity: null,
      quantity_unit: null,
      notes: null,
      purchase_at: "2026-10-24T12:00:00Z",
      uploader_subject: "sub",
      uploader_name: "Ali",
      original_filename: null,
      media_type: null,
      file_size: null,
      created_at: "2026-10-24T12:00:00Z",
      payments: [
        {
          id: "p1",
          expense_id: "r1",
          entered_amount: "2000000",
          amount_minor_units: "20000000",
          paid_at: "2026-10-25T08:00:00Z",
          recorded_at: "2026-10-25T08:01:00Z",
          method: "transfer",
          reference: "REF-1",
          note: "first instalment",
          recorded_by_subject: "sub",
          recorded_by_name: "Ali",
          voided_at: null,
          void_reason: null,
          allowed_actions: ["void"],
        },
      ],
    } as never);
    assert.equal(transaction.dueOn, "2026-11-05");
    assert.equal(transaction.paid, 2000000);
    assert.equal(transaction.remaining, 8000000);
    assert.equal(transaction.status, "partial");
    assert.equal(transaction.isOverdue, false);
    assert.equal(transaction.payments.length, 1);
    assert.deepEqual(transaction.payments[0], {
      id: "p1",
      amount: 2000000,
      paidAt: "2026-10-25T08:00:00Z",
      recordedAt: "2026-10-25T08:01:00Z",
      method: "transfer",
      reference: "REF-1",
      note: "first instalment",
      recordedByName: "Ali",
      voidedAt: undefined,
      voidReason: undefined,
      allowedActions: ["void"],
    });
  });

  it("keeps the payment ledger oldest first", () => {
    const transaction = transactionToUi({
      id: "r3",
      category_id: "c1",
      entered_amount: "3000000",
      amount_minor_units: "30000000",
      due_on: null,
      paid_entered_amount: "1500000",
      remaining_entered_amount: "1500000",
      status: "partial",
      is_overdue: false,
      purchase_at: "2026-09-30T12:00:00Z",
      uploader_subject: "sub",
      uploader_name: "Ali",
      original_filename: null,
      media_type: null,
      file_size: null,
      created_at: "2026-09-30T12:00:00Z",
      payments: [
        {
          id: "p1",
          expense_id: "r3",
          entered_amount: "1000000",
          amount_minor_units: "10000000",
          paid_at: "2026-10-01T08:00:00Z",
          recorded_at: "2026-10-01T08:01:00Z",
          method: "cash",
          reference: null,
          note: null,
          recorded_by_subject: "sub",
          recorded_by_name: "Ali",
          voided_at: null,
          void_reason: null,
        },
        {
          id: "p2",
          expense_id: "r3",
          entered_amount: "500000",
          amount_minor_units: "5000000",
          paid_at: "2026-10-15T08:00:00Z",
          recorded_at: "2026-10-15T08:01:00Z",
          method: "card",
          reference: null,
          note: null,
          recorded_by_subject: "sub",
          recorded_by_name: "Ali",
          voided_at: null,
          void_reason: null,
        },
      ],
    } as never);
    // The API sends ledger rows oldest first; the mapper must not reorder them.
    assert.deepEqual(
      transaction.payments.map((payment) => payment.id),
      ["p1", "p2"],
    );
    assert.deepEqual(
      transaction.payments.map((payment) => payment.paidAt),
      ["2026-10-01T08:00:00Z", "2026-10-15T08:00:00Z"],
    );
    assert.equal(transaction.paid, 1500000);
  });

  it("maps an overdue transaction and a voided payment", () => {
    const payment = paymentToUi({
      id: "p2",
      expense_id: "r2",
      entered_amount: "500000",
      amount_minor_units: "5000000",
      paid_at: "2026-10-01T08:00:00Z",
      recorded_at: "2026-10-01T08:01:00Z",
      method: "cheque",
      reference: null,
      note: null,
      recorded_by_subject: "sub",
      recorded_by_name: "",
      voided_at: "2026-10-02T08:00:00Z",
      void_reason: "bounced",
    } as never);
    assert.equal(payment.voidedAt, "2026-10-02T08:00:00Z");
    assert.equal(payment.voidReason, "bounced");
    assert.equal(payment.reference, undefined);
    assert.equal(payment.amount, 500000);

    const overdue = transactionToUi({
      id: "r2",
      category_id: "c1",
      entered_amount: "1000000",
      amount_minor_units: "10000000",
      due_on: "2026-10-01",
      paid_entered_amount: "0",
      remaining_entered_amount: "1000000",
      status: "unpaid",
      is_overdue: true,
      purchase_at: "2026-09-20T12:00:00Z",
      uploader_subject: "sub",
      uploader_name: "",
      original_filename: null,
      media_type: null,
      file_size: null,
      created_at: "2026-09-20T12:00:00Z",
    } as never);
    assert.equal(overdue.isOverdue, true);
    assert.equal(overdue.status, "unpaid");
  });

  it("builds a multipart body with only the provided optional fields", () => {
    const file = new File(["x"], "r.png", { type: "image/png" });
    const body = transactionDraftToBody({
      categoryId: "c1",
      amount: 850000,
      purchaseAt: "2026-10-24T12:00:00.000Z",
      file,
    });
    assert.deepEqual(Object.keys(body).sort(), [
      "amount",
      "category_id",
      "file",
      "purchase_at",
    ]);
    assert.equal(body.amount, "850000");
    assert.equal(body.file, file);
    const full = transactionDraftToBody({
      categoryId: "c1",
      amount: 1,
      purchaseAt: "2026-10-24T12:00:00.000Z",
      file,
      title: "T",
      notes: "N",
      quantity: 2,
      quantityUnit: "pack",
    });
    assert.equal(full.title, "T");
    assert.equal(full.quantity, "2");
    assert.equal(full.quantity_unit, "pack");
  });

  it("omits the due date and first payment when the draft has neither", () => {
    const body = transactionDraftToBody({
      categoryId: "c1",
      amount: 850000,
      purchaseAt: "2026-10-24T12:00:00.000Z",
    });
    assert.equal("due_on" in body, false);
    assert.equal("paid_amount" in body, false);
    assert.equal("payment_method" in body, false);
    assert.equal("paid_at" in body, false);
  });

  it("treats an empty due date and a zero first payment as absent", () => {
    const body = transactionDraftToBody({
      categoryId: "c1",
      amount: 850000,
      purchaseAt: "2026-10-24T12:00:00.000Z",
      dueOn: "",
      paidAmount: 0,
      paymentMethod: "cash",
      paidAt: "2026-10-24T12:00:00.000Z",
    });
    assert.equal("due_on" in body, false);
    assert.equal("paid_amount" in body, false);
    assert.equal("payment_method" in body, false);
    assert.equal("paid_at" in body, false);
  });

  it("sends the due date only when the draft sets one", () => {
    const body = transactionDraftToBody({
      categoryId: "c1",
      amount: 850000,
      purchaseAt: "2026-10-24T12:00:00.000Z",
      dueOn: "2026-11-01",
    });
    assert.equal(body.due_on, "2026-11-01");
    assert.equal("paid_amount" in body, false);
  });

  it("sends the first payment only when the draft records one", () => {
    const body = transactionDraftToBody({
      categoryId: "c1",
      amount: 850000,
      purchaseAt: "2026-10-24T12:00:00.000Z",
      paidAmount: 350000,
      paymentMethod: "card",
      paidAt: "2026-10-23T09:30:00.000Z",
    });
    assert.equal(body.paid_amount, "350000");
    assert.equal(body.payment_method, "card");
    assert.equal(body.paid_at, "2026-10-23T09:30:00.000Z");

    const cash = transactionDraftToBody({
      categoryId: "c1",
      amount: 850000,
      purchaseAt: "2026-10-24T12:00:00.000Z",
      paidAmount: 850000,
    });
    assert.equal(cash.paid_amount, "850000");
    assert.equal(cash.payment_method, "cash");
    assert.equal("paid_at" in cash, false);
  });
});

describe("partySummaryToUi", () => {
  it("maps the Toman decimals and counts of an account or provider summary", () => {
    assert.deepEqual(
      partySummaryToUi({
        expense_count: 3,
        total_entered_amount: "1500000",
        total_minor_units: "15000000",
        paid_entered_amount: "400000",
        paid_minor_units: "4000000",
        remaining_entered_amount: "1100000",
        remaining_minor_units: "11000000",
        unpaid_count: 2,
      }),
      {
        transactionCount: 3,
        total: 1500000,
        paid: 400000,
        remaining: 1100000,
        unpaidCount: 2,
      },
    );
  });
});

describe("entryToUi", () => {
  const baseEntry = {
    id: "e1",
    version: 1,
    status: "posted",
    payment_status: "unpaid",
    record_status: "posted",
    currency_code: "IRR",
    currency_label: "Toman",
    denomination_code: "TOMAN",
    entered_amount: "100000",
    amount_minor_units: "1000000",
    amount_paid_units: "0",
    amount_remaining_units: "1000000",
    occurred_at: "2026-10-24T12:00:00Z",
    purchase_at: "2026-10-24T12:00:00Z",
    recorded_by_subject: "sub",
    recorded_by_name: "Ali",
    uploader_subject: "sub",
    uploader_name: "Ali",
    attachment_count: 0,
    has_receipt: false,
    recorded_at: "2026-10-24T12:00:00Z",
    created_at: "2026-10-24T12:00:00Z",
  } as const;

  it("maps adjustment_direction for in, out, and absent", () => {
    const adjIn = entryToUi({
      ...baseEntry,
      type: "adjustment",
      adjustment_direction: "in",
    } as never);
    assert.equal(adjIn.adjustmentDirection, "in");

    const adjOut = entryToUi({
      ...baseEntry,
      type: "adjustment",
      adjustment_direction: "out",
    } as never);
    assert.equal(adjOut.adjustmentDirection, "out");

    const adjAbsent = entryToUi({
      ...baseEntry,
      type: "adjustment",
    } as never);
    assert.equal(adjAbsent.adjustmentDirection, undefined);

    const adjNull = entryToUi({
      ...baseEntry,
      type: "adjustment",
      adjustment_direction: null,
    } as never);
    assert.equal(adjNull.adjustmentDirection, undefined);
  });

  it("sets isOverdue to false for transfer, opening, adjustment, and reversal even with a past due_on", () => {
    for (const type of [
      "transfer",
      "opening",
      "adjustment",
      "reversal",
    ] as const) {
      const mapped = entryToUi({
        ...baseEntry,
        type,
        due_on: "2020-01-01",
      } as never);
      assert.equal(
        mapped.isOverdue,
        false,
        `expected isOverdue=false for ${type}`,
      );
    }

    for (const type of ["out", "in"] as const) {
      const mapped = entryToUi({
        ...baseEntry,
        type,
        due_on: "2020-01-01",
      } as never);
      assert.equal(
        mapped.isOverdue,
        true,
        `expected isOverdue=true for ${type}`,
      );
    }
  });
});
