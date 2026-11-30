import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { StockMovement } from "@falak/core/api/generated";
import {
  balancesToUi,
  categoryInputFromUi,
  conditionFromRequirement,
  expenseDraftToBody,
  expenseToUi,
  itemInputFromUi,
  itemToUi,
  locationInputFromUi,
  locationToUi,
  movementsToTransactions,
  operatorsToUi,
  partySummaryToUi,
  paymentToUi,
  requirementFromCondition,
  wasteReasons,
} from "./mappers";

const move = (over: Partial<StockMovement>): StockMovement => ({
  id: "m1",
  item_id: "i1",
  location_id: "l1",
  movement_type: "INBOUND",
  quantity: 5,
  operator_id: "op1",
  operator_name: "Sara",
  created_at: "2026-10-28T10:00:00Z",
  ...over,
});

describe("stock and count fields", () => {
  const apiItem = {
    id: "i1",
    category_id: "c1",
    sku: "S",
    name_fa: "ف",
    name_en: "E",
    unit: "kg",
    min_threshold: 0,
    storage_requirement: "fridge",
    color: "sage",
    is_active: true,
    target_stock: 0,
    created_at: "",
    updated_at: "",
  };

  it("maps stock and stock status when the server sends them", () => {
    const item = itemToUi({
      ...apiItem,
      current_stock: 0,
      stock_status: "OUT_OF_STOCK",
    } as never);
    assert.equal(item.stock, 0);
    assert.equal(item.stockStatus, "OUT_OF_STOCK");
  });

  it("leaves stock undefined, not zero, when the server omits it", () => {
    const item = itemToUi(apiItem as never);
    assert.equal(item.stock, undefined);
    assert.equal(item.stockStatus, undefined);
    assert.equal("stock" in item, false);
    assert.equal("stockStatus" in item, false);
  });

  it("maps a location item count when present and leaves it undefined otherwise", () => {
    const counted = locationToUi({
      id: "l1",
      name_fa: "ف",
      name_en: "Shelf",
      is_active: true,
      item_count: 4,
    } as never);
    assert.equal(counted.itemCount, 4);

    const hidden = locationToUi({
      id: "l2",
      name_fa: "ف",
      name_en: "Shelf",
      is_active: true,
    } as never);
    assert.equal(hidden.itemCount, undefined);
    assert.equal("itemCount" in hidden, false);
  });
});

describe("storage condition mapping", () => {
  it("maps icebox to freezer and back", () => {
    assert.equal(conditionFromRequirement("icebox"), "freezer");
    assert.equal(conditionFromRequirement("fridge"), "fridge");
    assert.equal(requirementFromCondition("freezer"), "icebox");
    assert.equal(requirementFromCondition("ambient"), "ambient");
  });
});

describe("catalog mapping", () => {
  it("maps API items to UI items with safe fallbacks", () => {
    const item = itemToUi({
      id: "i1",
      category_id: "c1",
      sku: "S",
      name_fa: "ف",
      name_en: "E",
      unit: "l",
      min_threshold: 3,
      storage_requirement: "icebox",
      color: "not-a-color",
      is_active: true,
      target_stock: 0,
      created_at: "",
      updated_at: "",
    } as never);
    assert.equal(item.unit, "liter");
    assert.equal(item.condition, "freezer");
    assert.equal(item.color, "sand");
    assert.equal(item.minStock, 3);
    assert.equal(item.active, true);
  });

  it("maps a location capability to the UI storage type", () => {
    const location = locationToUi({
      id: "l1",
      name_fa: "ف",
      name_en: "Freezer",
      is_active: true,
      storage_capability: "icebox",
    } as never);
    assert.equal(location.type, "freezer");
  });

  it("keeps server-owned fields when updating an item", () => {
    const input = itemInputFromUi(
      {
        id: "i1",
        name: { fa: "ف", en: "Beef" },
        categoryId: "c1",
        unit: "kg",
        condition: "fridge",
        glyph: "x",
        color: "rose",
        active: true,
        minStock: 2,
      },
      { sku: "KEEP-1", warn_threshold: 4, image_slug: "beef" } as never,
    );
    assert.equal(input.sku, "KEEP-1");
    assert.equal(input.warn_threshold, 4);
    assert.equal(input.image_slug, "beef");
    assert.equal(input.min_threshold, 2);
    assert.equal(input.storage_requirement, "fridge");
  });

  it("generates unique-looking slugs, codes and SKUs for new entities", () => {
    const fixed = () => 0.5;
    const entity = {
      id: "",
      name: { fa: "خشکبار", en: "خشکبار" },
      active: true,
    };
    assert.match(
      categoryInputFromUi(entity, fixed).slug,
      /^category-[0-9a-z]{4}$/,
    );
    const location = locationInputFromUi({ ...entity, type: "freezer" }, fixed);
    assert.match(location.code, /^LOC-[0-9A-Z]{4}$/);
    assert.equal(location.storage_capability, "icebox");
    assert.equal(location.zone_slug, "inventory_storage");
    assert.equal(location.class_slug, "perishable");
  });
});

describe("balances", () => {
  it("keys balances by item and location", () => {
    const result = balancesToUi([
      { item_id: "i1", location_id: "l1", current_stock: 7 },
    ] as never);
    assert.deepEqual(Object.values(result), [7]);
  });
});

describe("movementsToTransactions", () => {
  it("groups rows by batch and sorts newest first", () => {
    const txs = movementsToTransactions([
      move({ id: "a", batch_id: "b1", location_id: "l1", quantity: 2 }),
      move({
        id: "b",
        batch_id: "b1",
        item_id: "i2",
        location_id: "l2",
        quantity: 3,
      }),
      move({ id: "c", batch_id: "b2", created_at: "2026-10-28T12:00:00Z" }),
    ]);
    assert.equal(txs.length, 2);
    assert.equal(txs[0]?.id, "b2");
    assert.equal(txs[1]?.lines.length, 2);
    assert.equal(txs[1]?.type, "receive");
  });

  it("collapses a transfer out/in pair into one line with both ends", () => {
    const txs = movementsToTransactions([
      move({
        id: "in",
        batch_id: "t",
        movement_type: "TRANSFER_IN",
        location_id: "dest",
        quantity: 4,
      }),
      move({
        id: "out",
        batch_id: "t",
        movement_type: "TRANSFER_OUT",
        location_id: "src",
        quantity: -4,
      }),
    ]);
    assert.equal(txs.length, 1);
    assert.deepEqual(txs[0]?.lines, [
      {
        itemId: "i1",
        quantity: 4,
        from: "src",
        to: "dest",
        reasonId: undefined,
        description: undefined,
      },
    ]);
  });

  it("reads a transfer destination from the logical operation row", () => {
    const [transfer] = movementsToTransactions([
      move({
        movement_type: "TRANSFER_OUT",
        location_id: "src",
        to_location_id: "dest",
        quantity: -4,
      }),
    ]);
    assert.equal(transfer?.lines[0]?.from, "src");
    assert.equal(transfer?.lines[0]?.to, "dest");
  });

  it("records waste and consume as positive quantities leaving a location", () => {
    const [waste] = movementsToTransactions([
      move({ movement_type: "WASTE", quantity: -2, reason_code: "spoiled" }),
    ]);
    assert.equal(waste?.type, "waste");
    assert.equal(waste?.lines[0]?.quantity, 2);
    assert.equal(waste?.lines[0]?.from, "l1");
    assert.equal(waste?.lines[0]?.reasonId, "spoiled");
  });

  it("splits adjustments by the sign of the difference", () => {
    const [up] = movementsToTransactions([
      move({ movement_type: "ADJUSTMENT", quantity: 3 }),
    ]);
    const [down] = movementsToTransactions([
      move({ movement_type: "ADJUSTMENT", quantity: -3 }),
    ]);
    assert.equal(up?.lines[0]?.to, "l1");
    assert.equal(down?.lines[0]?.from, "l1");
  });
});

describe("operators and reasons", () => {
  it("adds ledger operators missing from the local people list", () => {
    const known = [{ id: "u1" }] as never;
    const added = operatorsToUi(
      [
        { operator_id: "u1", operator_name: "Ali" },
        { operator_id: "op2", operator_name: "Nima" },
      ],
      known,
    );
    assert.equal(added.length, 1);
    assert.equal(added[0]?.id, "op2");
    assert.equal(added[0]?.name.en, "Nima");
  });

  it("offers exactly the four server-accepted waste reasons", () => {
    const reasons = wasteReasons();
    assert.deepEqual(
      reasons.map((reason) => reason.id),
      ["spoiled", "damaged", "prep_error", "other"],
    );
    assert.equal(
      reasons.find((reason) => reason.id === "other")?.isOther,
      true,
    );
  });
});

describe("expenses", () => {
  it("maps an API expense to the UI model", () => {
    const expense = expenseToUi({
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
    assert.equal(expense.amount, 4500000);
    assert.equal(expense.quantity, 2.5);
    assert.equal(expense.title, undefined);
    assert.equal(expense.notes, undefined);
    assert.equal(expense.quantityUnit, "kg");
    assert.equal(expense.categoryNameFA, "اجاره");
    assert.equal(expense.categoryNameEN, "Rent");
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
    const withParties = expenseToUi({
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

    const bare = expenseToUi({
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
    const unpaid = expenseDraftToBody({ ...base, paidAmount: 0 });
    assert.equal("paid_amount" in unpaid, false);
    assert.equal("account_id" in unpaid, false);
    assert.equal("provider_id" in unpaid, false);
    assert.equal("site_id" in unpaid, false);

    const paid = expenseDraftToBody({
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

  it("defaults payment totals on a expense without the new columns", () => {
    // Rows generated before the payment ledger existed have no paid/remaining.
    const expense = expenseToUi({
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
    assert.equal(expense.paid, 0);
    assert.equal(expense.remaining, 0);
    assert.equal(expense.status, "unpaid");
    assert.equal(expense.isOverdue, false);
    assert.equal(expense.dueOn, undefined);
    assert.deepEqual(expense.payments, []);
  });

  it("maps paid, remaining, status, due date and the payment ledger", () => {
    const expense = expenseToUi({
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
        },
      ],
    } as never);
    assert.equal(expense.dueOn, "2026-11-05");
    assert.equal(expense.paid, 2000000);
    assert.equal(expense.remaining, 8000000);
    assert.equal(expense.status, "partial");
    assert.equal(expense.isOverdue, false);
    assert.equal(expense.payments.length, 1);
    assert.deepEqual(expense.payments[0], {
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
    });
  });

  it("keeps the payment ledger oldest first", () => {
    const expense = expenseToUi({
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
      expense.payments.map((payment) => payment.id),
      ["p1", "p2"],
    );
    assert.deepEqual(
      expense.payments.map((payment) => payment.paidAt),
      ["2026-10-01T08:00:00Z", "2026-10-15T08:00:00Z"],
    );
    assert.equal(expense.paid, 1500000);
  });

  it("maps an overdue expense and a voided payment", () => {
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

    const overdue = expenseToUi({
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
    const body = expenseDraftToBody({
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
    const full = expenseDraftToBody({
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
    const body = expenseDraftToBody({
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
    const body = expenseDraftToBody({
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
    const body = expenseDraftToBody({
      categoryId: "c1",
      amount: 850000,
      purchaseAt: "2026-10-24T12:00:00.000Z",
      dueOn: "2026-11-01",
    });
    assert.equal(body.due_on, "2026-11-01");
    assert.equal("paid_amount" in body, false);
  });

  it("sends the first payment only when the draft records one", () => {
    const body = expenseDraftToBody({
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

    const cash = expenseDraftToBody({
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
        expenseCount: 3,
        total: 1500000,
        paid: 400000,
        remaining: 1100000,
        unpaidCount: 2,
      },
    );
  });
});
