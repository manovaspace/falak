import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { nextOpenId } from "./queue";

const QUEUE = ["a", "b", "c"];

describe("nextOpenId", () => {
  it("returns the second item for the first", () => {
    assert.equal(nextOpenId(QUEUE, "a"), "b");
  });

  it("returns the following item from the middle", () => {
    assert.equal(nextOpenId(QUEUE, "b"), "c");
  });

  it("returns null for the last item", () => {
    assert.equal(nextOpenId(QUEUE, "c"), null);
  });

  it("returns null when the current id is not in the queue", () => {
    assert.equal(nextOpenId(QUEUE, "z"), null);
  });

  it("returns null for an empty queue", () => {
    assert.equal(nextOpenId([], "a"), null);
  });

  it("returns null for a one-item queue", () => {
    assert.equal(nextOpenId(["only"], "only"), null);
  });
});
