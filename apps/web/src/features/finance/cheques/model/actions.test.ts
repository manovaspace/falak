import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { actionLabelKey, chequeActionButtons, splitActions } from "./actions";

describe("allowed_actions to footer buttons", () => {
  it("maps the confirmed received example to the three approved buttons", () => {
    const buttons = chequeActionButtons(
      ["deposit", "transfer", "return"],
      "received",
    );
    assert.deepEqual(
      buttons.map((button) => button.labelKey),
      ["chequesActionDeposit", "chequesActionTransfer", "chequesActionReturn"],
    );
  });

  it("shows no button for an empty list", () => {
    assert.deepEqual(chequeActionButtons([], "issued"), []);
    assert.deepEqual(splitActions([]), { primary: null, more: [] });
  });

  it("drops unknown kinds and keeps the API order", () => {
    const buttons = chequeActionButtons(
      ["attachment_add", "return", "unknown_kind", "clear"],
      "issued",
    );
    assert.deepEqual(
      buttons.map((button) => button.kind),
      ["return", "clear"],
    );
  });

  it("shows a repeated kind once", () => {
    const buttons = chequeActionButtons(["return", "return"], "received");
    assert.equal(buttons.length, 1);
  });

  it("reads clear as cleared on an issued cheque and collected on a received one", () => {
    assert.equal(actionLabelKey("issued", "clear"), "chequesActionClearIssued");
    assert.equal(
      actionLabelKey("received", "clear"),
      "chequesActionClearReceived",
    );
  });

  it("offers the owner reverse bounce only when the API lists it", () => {
    assert.equal(
      actionLabelKey("issued", "reverse_bounce"),
      "chequesActionReverseBounce",
    );
    assert.deepEqual(chequeActionButtons([], "issued"), []);
  });

  it("makes the first action primary and keeps the rest for the menu", () => {
    const buttons = chequeActionButtons(
      ["deposit", "transfer", "return"],
      "received",
    );
    const { primary, more } = splitActions(buttons);
    assert.equal(primary?.kind, "deposit");
    assert.deepEqual(
      more.map((button) => button.kind),
      ["transfer", "return"],
    );
  });
});
