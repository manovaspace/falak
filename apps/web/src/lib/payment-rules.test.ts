import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { canOf } from "./capabilities";
import {
  applySpreadProposal,
  CLOSED_PAYMENT_METHODS,
  canAllocatePrepayment,
  canReadPayments,
  canRecordPayments,
  canVoidPayment,
  minorUnitsToToman,
  toClosedPaymentMethod,
  unallocatedToman,
  validateAllocatePrepaymentInput,
  validateFinancePaymentInput,
} from "./payment-rules";

describe("payment permission gates", () => {
  it("grants read only with finance.entries.read or finance.entries.read.own", () => {
    assert.equal(canReadPayments(canOf([])), false);
    assert.equal(canReadPayments(canOf(["finance.entries.read"])), true);
    assert.equal(canReadPayments(canOf(["finance.entries.read.own"])), true);
  });

  it("gates recording and voiding separately", () => {
    const recordOnly = canOf(["finance.payments.record"]);
    assert.equal(canRecordPayments(recordOnly), true);
    assert.equal(canVoidPayment(recordOnly, { voided_at: null }), false);

    const voidOnly = canOf(["finance.payments.void"]);
    assert.equal(canRecordPayments(voidOnly), false);
    assert.equal(canVoidPayment(voidOnly, { voided_at: null }), true);
    assert.equal(
      canVoidPayment(voidOnly, { voided_at: "2026-12-01T10:00:00Z" }),
      false,
    );
  });

  it("honors server allowed_actions when present", () => {
    const all = canOf(["finance.payments.record", "finance.payments.void"]);
    assert.equal(
      canVoidPayment(all, { voided_at: null, allowed_actions: [] }),
      false,
    );
    assert.equal(
      canAllocatePrepayment(all, {
        voided_at: null,
        counterparty_party_id: "p-1",
        unallocated_minor_units: "5000000",
        allowed_actions: ["void"],
      }),
      false,
    );
  });

  it("allows prepayment allocation only for active unallocated counterparty payments with record permission", () => {
    const perms = canOf(["finance.payments.record"]);
    assert.equal(
      canAllocatePrepayment(perms, {
        voided_at: null,
        counterparty_party_id: "p-1",
        unallocated_minor_units: "2500000",
      }),
      true,
    );
    assert.equal(
      canAllocatePrepayment(perms, {
        voided_at: null,
        counterparty_party_id: null,
        unallocated_minor_units: "2500000",
      }),
      false,
    );
    assert.equal(
      canAllocatePrepayment(perms, {
        voided_at: null,
        counterparty_party_id: "p-1",
        unallocated_minor_units: "0",
      }),
      false,
    );
  });
});

describe("closed payment methods and spread allocation rules", () => {
  it("exposes all 9 closed M1 payment methods and maps legacy methods", () => {
    assert.equal(CLOSED_PAYMENT_METHODS.length, 9);
    assert.equal(toClosedPaymentMethod("card"), "card_to_card");
    assert.equal(toClosedPaymentMethod("transfer"), "bank_transfer");
    assert.equal(toClosedPaymentMethod("card_on_pos"), "card_on_pos");
  });

  it("converts minor units to whole Toman and computes unallocated prepayment remainder", () => {
    assert.equal(minorUnitsToToman("12500000"), 1_250_000);
    assert.equal(
      unallocatedToman(5_000_000, [{ amount: 3_000_000 }, { amount: 500_000 }]),
      1_500_000,
    );
  });

  it("validates required active money account, positive amount, and allocation bounds", () => {
    const missingAccount = validateFinancePaymentInput({
      direction: "out",
      moneyAccountId: "",
      amount: 100_000,
      paidAt: "2026-12-03T10:00:00Z",
      method: "bank_transfer",
      allocations: [],
    });
    assert.ok(missingAccount.moneyAccountId);

    const overAllocated = validateFinancePaymentInput({
      direction: "out",
      moneyAccountId: "acc-1",
      amount: 100_000,
      paidAt: "2026-12-03T10:00:00Z",
      method: "cash",
      allocations: [
        { entryId: "e-1", amount: 120_000, remainingToman: 200_000 },
      ],
    });
    assert.ok(overAllocated.allocations);

    const valid = validateFinancePaymentInput({
      direction: "out",
      moneyAccountId: "acc-1",
      amount: 100_000,
      paidAt: "2026-12-03T10:00:00Z",
      method: "card_on_pos",
      allocations: [
        { entryId: "e-1", amount: 60_000, remainingToman: 200_000 },
      ],
    });
    assert.deepEqual(valid, {});
  });

  it("maps spread preview rows and validates prepayment allocation limits", () => {
    const rows = applySpreadProposal({
      allocations: [
        {
          entry_id: "e-1",
          entry_title: "Milk",
          occurred_at: "2026-11-20T10:00:00Z",
          total_minor_units: "10000000",
          remaining_minor_units: "10000000",
          amount_minor_units: "6000000",
        },
      ],
      allocated_minor_units: "6000000",
      unallocated_minor_units: "0",
    });
    assert.equal(rows[0]?.totalToman, 1_000_000);
    assert.equal(rows[0]?.allocatedToman, 600_000);

    const emptyAlloc = validateAllocatePrepaymentInput({
      unallocatedToman: 500_000,
      allocations: [],
    });
    assert.ok(emptyAlloc.allocations);

    const overUnallocated = validateAllocatePrepaymentInput({
      unallocatedToman: 500_000,
      allocations: [
        { entryId: "e-1", amount: 600_000, remainingToman: 900_000 },
      ],
    });
    assert.ok(overUnallocated.allocations);
  });
});
