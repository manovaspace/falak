import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { numberValue } from "./number-value";

describe("numberValue", () => {
  it("truncates a finite non-negative number", () => {
    assert.equal(numberValue("12.9"), 12);
    assert.equal(numberValue("7"), 7);
  });

  it("returns 0 for negative, empty, non-numeric and infinite input", () => {
    assert.equal(numberValue("-3"), 0);
    assert.equal(numberValue(""), 0);
    assert.equal(numberValue("abc"), 0);
    assert.equal(numberValue("Infinity"), 0);
  });
});
