import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { nextOptionIndex } from "./next-option-index";

describe("nextOptionIndex", () => {
  it("moves forward and wraps from the last option to the first", () => {
    assert.equal(nextOptionIndex(0, "next", 3), 1);
    assert.equal(nextOptionIndex(1, "next", 3), 2);
    assert.equal(nextOptionIndex(2, "next", 3), 0);
  });

  it("moves backward and wraps from the first option to the last", () => {
    assert.equal(nextOptionIndex(2, "previous", 3), 1);
    assert.equal(nextOptionIndex(1, "previous", 3), 0);
    assert.equal(nextOptionIndex(0, "previous", 3), 2);
  });

  it("wraps a single option onto itself", () => {
    assert.equal(nextOptionIndex(0, "next", 1), 0);
    assert.equal(nextOptionIndex(0, "previous", 1), 0);
  });

  it("jumps to the first and last options with Home and End", () => {
    assert.equal(nextOptionIndex(2, "first", 4), 0);
    assert.equal(nextOptionIndex(1, "last", 4), 3);
  });

  it("starts from a sensible edge when nothing is selected", () => {
    assert.equal(nextOptionIndex(-1, "next", 3), 0);
    assert.equal(nextOptionIndex(-1, "previous", 3), 2);
  });

  it("clamps an out-of-range current index instead of returning NaN", () => {
    assert.equal(nextOptionIndex(9, "next", 3), 0);
    assert.equal(nextOptionIndex(-4, "previous", 3), 2);
  });

  it("returns -1 for an empty list", () => {
    assert.equal(nextOptionIndex(0, "next", 0), -1);
    assert.equal(nextOptionIndex(0, "first", 0), -1);
  });
});
