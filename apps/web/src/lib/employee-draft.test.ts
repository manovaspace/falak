import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { shouldAdoptEmployee } from "./employee-draft";

describe("shouldAdoptEmployee", () => {
  it("adopts a different person even when the form is dirty", () => {
    assert.equal(
      shouldAdoptEmployee({
        dirty: true,
        draftId: "emp-1",
        incomingId: "emp-2",
      }),
      true,
    );
  });

  it("adopts a different person when there is no draft yet", () => {
    assert.equal(
      shouldAdoptEmployee({
        dirty: false,
        draftId: undefined,
        incomingId: "emp-2",
      }),
      true,
    );
  });

  it("adopts the same person when the form is clean", () => {
    assert.equal(
      shouldAdoptEmployee({
        dirty: false,
        draftId: "emp-1",
        incomingId: "emp-1",
      }),
      true,
    );
  });

  it("keeps unsaved edits for the same person", () => {
    assert.equal(
      shouldAdoptEmployee({
        dirty: true,
        draftId: "emp-1",
        incomingId: "emp-1",
      }),
      false,
    );
  });
});
