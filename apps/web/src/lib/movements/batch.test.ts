import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { InventoryTransaction } from "../store";
import { transactionToBatch } from "./batch";

const transaction = (
  patch: Partial<InventoryTransaction>,
): InventoryTransaction => ({
  id: "request-1",
  type: "transfer",
  userId: "user-1",
  createdAt: "2026-10-28T10:00:00.000Z",
  lines: [],
  ...patch,
});

describe("transactionToBatch", () => {
  it("sends one transfer entry per item with source and destination", () => {
    const batch = transactionToBatch(
      transaction({
        lines: [
          { itemId: "rice", quantity: 2, from: "dry", to: "kitchen" },
          { itemId: "oil", quantity: 1, from: "dry", to: "bar" },
        ],
      }),
    );
    assert.equal(batch.action, "transfer");
    assert.equal(batch.request_id, "request-1");
    assert.deepEqual(batch.entries, [
      {
        item_id: "rice",
        from_location_id: "dry",
        to_location_id: "kitchen",
        quantity: 2,
      },
      {
        item_id: "oil",
        from_location_id: "dry",
        to_location_id: "bar",
        quantity: 1,
      },
    ]);
  });

  it("sends the reason on each waste entry and no batch-level reason", () => {
    const batch = transactionToBatch(
      transaction({
        type: "waste",
        lines: [
          {
            itemId: "fries",
            quantity: 2,
            from: "freezer",
            reasonId: "spoiled",
          },
          {
            itemId: "sauce",
            quantity: 1,
            from: "freezer",
            reasonId: "damaged",
            description: "lid",
          },
        ],
      }),
    );
    assert.equal(batch.action, "waste");
    assert.equal("reason_code" in batch, false);
    assert.deepEqual(batch.entries, [
      {
        item_id: "fries",
        location_id: "freezer",
        quantity: 2,
        reason_code: "spoiled",
        notes: null,
      },
      {
        item_id: "sauce",
        location_id: "freezer",
        quantity: 1,
        reason_code: "damaged",
        notes: "lid",
      },
    ]);
  });

  it("maps receive lines to their destination location", () => {
    const batch = transactionToBatch(
      transaction({
        type: "receive",
        lines: [
          { itemId: "rice", quantity: 3, to: "dry" },
          { itemId: "rice", quantity: 4, to: "cold" },
        ],
      }),
    );
    assert.deepEqual(batch.entries, [
      { item_id: "rice", location_id: "dry", quantity: 3 },
      { item_id: "rice", location_id: "cold", quantity: 4 },
    ]);
  });

  it("refuses adjustments, which are recorded from a physical count", () => {
    assert.throws(
      () => transactionToBatch(transaction({ type: "adjust", lines: [] })),
      /physical count/,
    );
  });
});
