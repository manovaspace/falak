import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { stockBadgeStatus } from "./inventory-detail";

describe("stockBadgeStatus", () => {
  it("maps the API stock status to the badge vocabulary", () => {
    assert.equal(stockBadgeStatus("OUT_OF_STOCK"), "out");
    assert.equal(stockBadgeStatus("NEGATIVE_STOCK"), "out");
    assert.equal(stockBadgeStatus("LOW_STOCK"), "low");
    assert.equal(stockBadgeStatus("NORMAL"), "ok");
  });

  it("returns undefined when the status is absent, never a default", () => {
    assert.equal(stockBadgeStatus(undefined), undefined);
  });
});
