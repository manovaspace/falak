import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { MovementInput, MovementPayload } from "./types";

/**
 * Runtime discriminator helper testing compile-time exhaustiveness
 * and extracting typed fields per movement variant.
 */
function summarizeMovement(m: MovementPayload): string {
  switch (m.type) {
    case "receive":
    case "intake":
      return `${m.type}:${m.itemId}:${m.qty}:${m.toLocationId}${m.unitPrice !== undefined ? `:${m.unitPrice}` : ""}`;
    case "transfer":
      return `${m.type}:${m.itemId}:${m.qty}:${m.fromLocationId}->${m.toLocationId}`;
    case "waste":
      return `${m.type}:${m.itemId}:${m.qty}:${m.fromLocationId}:${m.reasonCode}${m.notes ? `:${m.notes}` : ""}`;
    case "consume":
    case "usage":
    case "issue":
      return `${m.type}:${m.itemId}:${m.qty}:${m.fromLocationId}${m.usagePurpose ? `:${m.usagePurpose}` : ""}`;
    case "adjust":
      return `${m.type}:${m.itemId}:${m.locationId}:${m.physicalCount}`;
    default: {
      const _exhaustive: never = m;
      throw new Error(
        `Unhandled movement type: ${JSON.stringify(_exhaustive)}`,
      );
    }
  }
}

describe("MovementPayload discriminated union", () => {
  it("discriminates by movement type and extracts runtime fields exhaustively", () => {
    const receive: MovementPayload = {
      type: "receive",
      itemId: "item-1",
      qty: 10,
      toLocationId: "loc-1",
      unitPrice: 1000,
    };

    const intake: MovementPayload = {
      type: "intake",
      itemId: "item-1",
      qty: 8,
      toLocationId: "loc-1",
    };

    const transfer: MovementPayload = {
      type: "transfer",
      itemId: "item-1",
      qty: 5,
      fromLocationId: "loc-1",
      toLocationId: "loc-2",
    };

    const waste: MovementPayload = {
      type: "waste",
      itemId: "item-1",
      qty: 2,
      fromLocationId: "loc-1",
      reasonCode: "spoiled",
      notes: "expired batch",
    };

    const consume: MovementPayload = {
      type: "consume",
      itemId: "item-1",
      qty: 4,
      fromLocationId: "loc-1",
    };

    const usage: MovementPayload = {
      type: "usage",
      itemId: "item-1",
      qty: 3,
      fromLocationId: "loc-1",
      usagePurpose: "recipe_batch",
    };

    const issue: MovementPayload = {
      type: "issue",
      itemId: "item-1",
      qty: 1,
      fromLocationId: "loc-1",
      usagePurpose: "production_order",
    };

    const adjust: MovementInput = {
      type: "adjust",
      itemId: "item-1",
      locationId: "loc-1",
      physicalCount: 12,
    };

    assert.equal(summarizeMovement(receive), "receive:item-1:10:loc-1:1000");
    assert.equal(summarizeMovement(intake), "intake:item-1:8:loc-1");
    assert.equal(summarizeMovement(transfer), "transfer:item-1:5:loc-1->loc-2");
    assert.equal(
      summarizeMovement(waste),
      "waste:item-1:2:loc-1:spoiled:expired batch",
    );
    assert.equal(summarizeMovement(consume), "consume:item-1:4:loc-1");
    assert.equal(summarizeMovement(usage), "usage:item-1:3:loc-1:recipe_batch");
    assert.equal(
      summarizeMovement(issue),
      "issue:item-1:1:loc-1:production_order",
    );
    assert.equal(summarizeMovement(adjust), "adjust:item-1:loc-1:12");
  });
});
