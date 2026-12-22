import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  showsEditAction,
  transactionEditBodyState,
} from "./transaction-edit-gate";

describe("transaction edit entry", () => {
  it("shows the pen on the detail view with canEdit, whatever the detail status", () => {
    // The gate takes no detail status: the pen renders while the detail loads.
    assert.equal(showsEditAction({ kind: "detail" }, true), true);
  });

  it("hides the pen without canEdit", () => {
    assert.equal(showsEditAction({ kind: "detail" }, false), false);
  });

  it("shows the pen only on the detail view", () => {
    assert.equal(showsEditAction({ kind: "history" }, true), false);
    assert.equal(showsEditAction({ kind: "edit" }, true), false);
    assert.equal(showsEditAction({ kind: "revision" }, true), false);
  });
});

describe("transaction edit body", () => {
  it("is a skeleton while the detail loads", () => {
    assert.equal(transactionEditBodyState("loading"), "skeleton");
    assert.equal(transactionEditBodyState("disabled"), "skeleton");
  });

  it("is the form only once the detail is ready", () => {
    assert.equal(transactionEditBodyState("ready"), "form");
  });

  it("is the error with retry when the detail failed", () => {
    assert.equal(transactionEditBodyState("error"), "error");
  });
});
