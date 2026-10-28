import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  allDetailsValid,
  canContinue,
  type FlowContext,
  type FlowState,
  initialFlow,
  isPristine,
  movementLines,
  openLocationId,
  reduceFlow,
  stepsFor,
} from "./flow";
import type { MovementKind } from "./rules";

const stock: Record<string, number> = { rice: 5, oil: 2 };

const contextFor = (kind: MovementKind): FlowContext => ({
  kind,
  balance: (itemId) => stock[itemId] ?? 0,
  reasonNeedsText: (reasonId) => reasonId === "other",
});

const draftOf = (state: FlowState, itemId: string) =>
  state.drafts[itemId] ?? [];

const run = (
  kind: MovementKind,
  actions: Parameters<typeof reduceFlow>[1][],
  from: FlowState = initialFlow(kind),
): FlowState =>
  actions.reduce(
    (state, action) => reduceFlow(state, action, contextFor(kind)),
    from,
  );

describe("step order", () => {
  it("starts at source only for movements that take stock out", () => {
    assert.deepEqual(stepsFor("transfer"), [
      "source",
      "items",
      "details",
      "review",
    ]);
    assert.deepEqual(stepsFor("receive"), ["items", "details", "review"]);
    assert.equal(initialFlow("receive").step, "items");
    assert.equal(initialFlow("consume").step, "source");
  });
});

describe("reduceFlow navigation", () => {
  it("choosing a source only records it; Continue moves on", () => {
    const state = run("transfer", [
      { type: "chooseSource", locationId: "dry" },
    ]);
    assert.equal(state.step, "source");
    assert.equal(state.source, "dry");
    assert.equal(
      run("transfer", [
        { type: "chooseSource", locationId: "dry" },
        { type: "continue" },
      ]).step,
      "items",
    );
  });

  it("continue is ignored until a source is chosen", () => {
    const state = run("transfer", [{ type: "continue" }]);
    assert.equal(state.step, "source");
  });

  it("continue moves forward once items are selected", () => {
    const state = run("consume", [
      { type: "chooseSource", locationId: "dry" },
      { type: "continue" },
      { type: "toggleItem", itemId: "rice" },
      { type: "continue" },
    ]);
    assert.equal(state.step, "details");
  });

  it("review never navigates; submission belongs to the caller", () => {
    const state = run("receive", [
      { type: "toggleItem", itemId: "rice" },
      { type: "continue" },
      {
        type: "updateRow",
        itemId: "rice",
        index: 0,
        patch: { quantity: "1", destination: "cold" },
      },
      { type: "continue" },
    ]);
    assert.equal(state.step, "review");
    assert.equal(run("receive", [{ type: "continue" }], state).step, "review");
  });

  it("back stops at the first step", () => {
    const state = run("transfer", [{ type: "back" }]);
    assert.equal(state.step, "source");
  });
});

describe("drafts survive going back", () => {
  it("keeps quantities, destinations and selection through back navigation", () => {
    const entered = run("transfer", [
      { type: "chooseSource", locationId: "dry" },
      { type: "continue" },
      { type: "toggleItem", itemId: "rice" },
      { type: "continue" },
      {
        type: "updateRow",
        itemId: "rice",
        index: 0,
        patch: { quantity: "2", destination: "kitchen" },
      },
      { type: "back" },
      { type: "back" },
    ]);
    assert.equal(entered.step, "source");
    assert.deepEqual(entered.selected, ["rice"]);
    assert.deepEqual(draftOf(entered, "rice"), [
      { quantity: "2", destination: "kitchen", reason: "", description: "" },
    ]);
  });

  it("deselecting an item keeps its draft so reselecting restores it", () => {
    const state = run("consume", [
      { type: "chooseSource", locationId: "dry" },
      { type: "toggleItem", itemId: "rice" },
      { type: "updateRow", itemId: "rice", index: 0, patch: { quantity: "3" } },
      { type: "toggleItem", itemId: "rice" },
      { type: "toggleItem", itemId: "rice" },
    ]);
    assert.deepEqual(
      draftOf(state, "rice").map((row) => row.quantity),
      ["3"],
    );
    assert.deepEqual(state.selected, ["rice"]);
  });

  it("clearing the selection keeps drafts", () => {
    const state = run("consume", [
      { type: "chooseSource", locationId: "dry" },
      { type: "toggleItem", itemId: "rice" },
      { type: "updateRow", itemId: "rice", index: 0, patch: { quantity: "3" } },
      { type: "clearSelection" },
    ]);
    assert.deepEqual(state.selected, []);
    assert.deepEqual(
      draftOf(state, "rice").map((row) => row.quantity),
      ["3"],
    );
  });
});

describe("canContinue", () => {
  it("gates details on the movement rules, including stock", () => {
    const base = run("transfer", [
      { type: "chooseSource", locationId: "dry" },
      { type: "continue" },
      { type: "toggleItem", itemId: "oil" },
      { type: "continue" },
    ]);
    const context = contextFor("transfer");
    assert.equal(canContinue(base, context), false);
    const overdrawn = run(
      "transfer",
      [
        {
          type: "updateRow",
          itemId: "oil",
          index: 0,
          patch: { quantity: "3", destination: "kitchen" },
        },
      ],
      base,
    );
    assert.equal(canContinue(overdrawn, context), false);
    const valid = run(
      "transfer",
      [
        {
          type: "updateRow",
          itemId: "oil",
          index: 0,
          patch: { quantity: "2", destination: "kitchen" },
        },
      ],
      base,
    );
    assert.equal(canContinue(valid, context), true);
    assert.equal(allDetailsValid(valid, context), true);
  });
});

describe("row management", () => {
  it("adds and removes receive allocations by index", () => {
    const withTwo = run("receive", [
      { type: "toggleItem", itemId: "rice" },
      { type: "addRow", itemId: "rice", destination: "cold" },
    ]);
    assert.deepEqual(
      draftOf(withTwo, "rice").map((row) => row.destination),
      ["", "cold"],
    );
    const back = run(
      "receive",
      [{ type: "removeRow", itemId: "rice", index: 0 }],
      withTwo,
    );
    assert.deepEqual(
      draftOf(back, "rice").map((row) => row.destination),
      ["cold"],
    );
  });
});

describe("selectors", () => {
  it("picks the first location not yet used by the item", () => {
    const state = run("transfer", [
      { type: "chooseSource", locationId: "dry" },
      { type: "toggleItem", itemId: "rice" },
      {
        type: "updateRow",
        itemId: "rice",
        index: 0,
        patch: { destination: "cold" },
      },
    ]);
    assert.equal(openLocationId(["dry", "cold", "bar"], state, "rice"), "bar");
    assert.equal(openLocationId(["dry", "cold"], state, "rice"), undefined);
  });

  it("is pristine only before anything is chosen", () => {
    assert.equal(isPristine(initialFlow("transfer"), "transfer"), true);
    const started = run("transfer", [
      { type: "chooseSource", locationId: "dry" },
    ]);
    assert.equal(isPristine(started, "transfer"), false);
  });

  it("builds one line per row with the fields the movement needs", () => {
    const state = run("transfer", [
      { type: "chooseSource", locationId: "dry" },
      { type: "toggleItem", itemId: "rice" },
      { type: "toggleItem", itemId: "oil" },
      {
        type: "updateRow",
        itemId: "rice",
        index: 0,
        patch: { quantity: "2", destination: "kitchen" },
      },
      {
        type: "updateRow",
        itemId: "oil",
        index: 0,
        patch: { quantity: "1", destination: "bar" },
      },
    ]);
    assert.deepEqual(movementLines(state, "transfer"), [
      {
        itemId: "rice",
        quantity: 2,
        from: "dry",
        to: "kitchen",
        reasonId: undefined,
        description: undefined,
      },
      {
        itemId: "oil",
        quantity: 1,
        from: "dry",
        to: "bar",
        reasonId: undefined,
        description: undefined,
      },
    ]);
  });

  it("carries waste reasons and descriptions per line", () => {
    const state = run("waste", [
      { type: "chooseSource", locationId: "freezer" },
      { type: "toggleItem", itemId: "rice" },
      {
        type: "updateRow",
        itemId: "rice",
        index: 0,
        patch: { quantity: "1", reason: "other", description: "tray" },
      },
    ]);
    assert.deepEqual(movementLines(state, "waste"), [
      {
        itemId: "rice",
        quantity: 1,
        from: "freezer",
        to: undefined,
        reasonId: "other",
        description: "tray",
      },
    ]);
  });
});
