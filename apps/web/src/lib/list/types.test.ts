import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  asItemId,
  asLocationId,
  asSubjectId,
  asTransactionId,
  DEFAULT_PAGE_SIZE,
  isPageMode,
  PAGE_MODES,
  PAGE_SIZES,
  toPageSize,
} from "./types";

describe("page modes", () => {
  it("exposes a frozen runtime tuple that matches the union", () => {
    assert.equal(Object.isFrozen(PAGE_MODES), true);
    assert.deepEqual(Array.from(PAGE_MODES), ["pages", "load-more"]);
  });

  it("narrows known modes only", () => {
    assert.equal(isPageMode("pages"), true);
    assert.equal(isPageMode("load-more"), true);
    assert.equal(isPageMode("infinite"), false);
    assert.equal(isPageMode(null), false);
  });
});

describe("page sizes", () => {
  it("exposes a frozen 10/20 tuple with a 20 default", () => {
    assert.equal(Object.isFrozen(PAGE_SIZES), true);
    assert.deepEqual(Array.from(PAGE_SIZES), [10, 20]);
    assert.equal(DEFAULT_PAGE_SIZE, 20);
  });

  it("accepts numbers and numeric strings", () => {
    assert.equal(toPageSize(10), 10);
    assert.equal(toPageSize(20), 20);
    assert.equal(toPageSize("10"), 10);
    assert.equal(toPageSize(" 20 "), 20);
  });

  it("falls back to 20 for anything else", () => {
    assert.equal(toPageSize(15), 20);
    assert.equal(toPageSize(100), 20);
    assert.equal(toPageSize(0), 20);
    assert.equal(toPageSize(-10), 20);
    assert.equal(toPageSize("50"), 20);
    assert.equal(toPageSize("abc"), 20);
    assert.equal(toPageSize(null), 20);
    assert.equal(toPageSize(undefined), 20);
    assert.equal(toPageSize({ size: 10 }), 20);
  });
});

describe("branded ids", () => {
  it("constructors preserve the underlying value", () => {
    assert.equal(asItemId("item-1"), "item-1");
    assert.equal(asLocationId("loc-1"), "loc-1");
    assert.equal(asTransactionId("transaction-1"), "transaction-1");
    assert.equal(asSubjectId("subject-1"), "subject-1");
  });
});
