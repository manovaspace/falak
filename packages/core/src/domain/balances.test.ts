import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { balanceKey, parseBalanceKey } from "./balances";

describe("balances", () => {
  it("formats balance key correctly", () => {
    assert.equal(balanceKey("item-1", "loc-1"), "item-1:loc-1");
  });

  it("parses balance key with itemId and locationId", () => {
    assert.deepEqual(parseBalanceKey("item-1:loc-1"), {
      itemId: "item-1",
      locationId: "loc-1",
    });
  });

  it("parses balance key without colon delimiter", () => {
    assert.deepEqual(parseBalanceKey("item-1"), {
      itemId: "item-1",
      locationId: "",
    });
  });
});
