import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { OpsApiError } from "@falak/core";
import {
  advanceErrorKey,
  parseWholeTomanPositiveMinorUnits,
  parseWholeTomanZeroOrMoreMinorUnits,
  validateSettlementMinorUnits,
} from "./advance-helpers";

describe("advance-helpers", () => {
  it("parses whole Toman and refuses decimals", () => {
    assert.equal(parseWholeTomanPositiveMinorUnits("3000000"), "30000000");
    assert.equal(parseWholeTomanPositiveMinorUnits("1000000.5"), null);
    assert.equal(parseWholeTomanPositiveMinorUnits("0"), null);

    assert.equal(parseWholeTomanZeroOrMoreMinorUnits("0"), "0");
    assert.equal(parseWholeTomanZeroOrMoreMinorUnits("250000"), "2500000");
    assert.equal(parseWholeTomanZeroOrMoreMinorUnits("10.5"), null);
  });

  it("validates settlement against net pay", () => {
    assert.equal(validateSettlementMinorUnits("25000000", "25000000"), null);
    assert.equal(
      validateSettlementMinorUnits("26000000", "25000000"),
      "above_net",
    );
  });

  it("maps advance and settlement error codes", () => {
    assert.equal(
      advanceErrorKey(new OpsApiError("bad", 400, undefined, "invalid_amount")),
      "advanceAmountRule",
    );
    assert.equal(
      advanceErrorKey(
        new OpsApiError(
          "exceeds",
          409,
          undefined,
          "advance_settlement_exceeds_open",
        ),
      ),
      "advanceSettlementExceedsOwed",
    );
    assert.equal(
      advanceErrorKey(
        new OpsApiError("cat", 409, undefined, "advance_category_missing"),
      ),
      "advanceRefusedCategory",
    );
  });
});
