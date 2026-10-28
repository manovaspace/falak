import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  type DraftRow,
  exceedsBalance,
  type ItemDetailsContext,
  itemDetailsValid,
  movementRules,
  requestedQuantity,
} from "./rules";

const row = (patch: Partial<DraftRow> = {}): DraftRow => ({
  quantity: "1",
  destination: "",
  reason: "",
  description: "",
  ...patch,
});

const context = (
  patch: Partial<ItemDetailsContext> = {},
): ItemDetailsContext => ({
  source: "source",
  available: 10,
  reasonNeedsText: () => false,
  ...patch,
});

describe("movement rules", () => {
  it("only receive may split one item across destinations", () => {
    assert.equal(movementRules.receive.splitsItem, true);
    assert.equal(movementRules.transfer.splitsItem, false);
    assert.equal(movementRules.waste.splitsItem, false);
    assert.equal(movementRules.consume.splitsItem, false);
  });

  it("receive has no source and transfer needs a destination", () => {
    assert.equal(movementRules.receive.needsSource, false);
    assert.equal(movementRules.transfer.needsDestination, true);
    assert.equal(movementRules.consume.needsDestination, false);
    assert.equal(movementRules.waste.needsReason, true);
  });
});

describe("requestedQuantity and exceedsBalance", () => {
  it("sums quantities across rows, treating blanks as zero", () => {
    assert.equal(
      requestedQuantity([row({ quantity: "2" }), row({ quantity: "" })]),
      2,
    );
  });

  it("flags requests above the source balance only when there is a source", () => {
    assert.equal(
      exceedsBalance("transfer", [row({ quantity: "11" })], 10),
      true,
    );
    assert.equal(
      exceedsBalance("transfer", [row({ quantity: "10" })], 10),
      false,
    );
    assert.equal(
      exceedsBalance("receive", [row({ quantity: "11" })], 10),
      false,
    );
  });
});

describe("itemDetailsValid", () => {
  it("accepts transfer rows with a distinct destination and stock in hand", () => {
    assert.equal(
      itemDetailsValid(
        "transfer",
        [row({ destination: "kitchen" })],
        context(),
      ),
      true,
    );
  });

  it("rejects a transfer to the source location or without a destination", () => {
    assert.equal(
      itemDetailsValid("transfer", [row({ destination: "source" })], context()),
      false,
    );
    assert.equal(itemDetailsValid("transfer", [row()], context()), false);
  });

  it("rejects receive rows that repeat a destination for one item", () => {
    const rows = [row({ destination: "cold" }), row({ destination: "cold" })];
    assert.equal(
      itemDetailsValid("receive", rows, context({ source: "" })),
      false,
    );
    assert.equal(
      itemDetailsValid(
        "receive",
        [row({ destination: "cold" }), row({ destination: "dry" })],
        context({ source: "" }),
      ),
      true,
    );
  });

  it("rejects a total above the balance across all rows of one item", () => {
    const rows = [
      row({ quantity: "6", destination: "kitchen" }),
      row({ quantity: "5", destination: "bar" }),
    ];
    assert.equal(itemDetailsValid("transfer", rows, context()), false);
  });

  it("requires a reason on every waste row", () => {
    assert.equal(
      itemDetailsValid("waste", [row({ reason: "spoiled" })], context()),
      true,
    );
    assert.equal(itemDetailsValid("waste", [row()], context()), false);
  });

  it("requires a description when the reason asks for one", () => {
    const other = context({ reasonNeedsText: (reason) => reason === "other" });
    assert.equal(
      itemDetailsValid("waste", [row({ reason: "other" })], other),
      false,
    );
    assert.equal(
      itemDetailsValid(
        "waste",
        [row({ reason: "other", description: "  dropped tray  " })],
        other,
      ),
      true,
    );
  });

  it("rejects non-positive quantities", () => {
    assert.equal(
      itemDetailsValid("consume", [row({ quantity: "0" })], context()),
      false,
    );
    assert.equal(
      itemDetailsValid("consume", [row({ quantity: "" })], context()),
      false,
    );
  });

  it("consume needs only a positive quantity within balance", () => {
    assert.equal(
      itemDetailsValid("consume", [row({ quantity: "3" })], context()),
      true,
    );
  });
});
