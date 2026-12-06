import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  matchesPickerQuery,
  paymentDetailLabel,
} from "./payment-picker-options";

describe("paymentDetailLabel", () => {
  it("shows the value alone when there is no holder name", () => {
    assert.equal(
      paymentDetailLabel({ value: "6037-99", holder_name: null }),
      "6037-99",
    );
    assert.equal(paymentDetailLabel({ value: "6037-99" }), "6037-99");
  });

  it("appends the holder name after a middle dot", () => {
    assert.equal(
      paymentDetailLabel({ value: "IR12", holder_name: "Sara" }),
      "IR12 · Sara",
    );
  });

  it("treats an empty holder name as none", () => {
    assert.equal(
      paymentDetailLabel({ value: "IR12", holder_name: "" }),
      "IR12",
    );
  });
});

describe("matchesPickerQuery", () => {
  it("matches any part of the text, ignoring case", () => {
    assert.equal(matchesPickerQuery("Mellat Bank", "BANK"), true);
    assert.equal(matchesPickerQuery("Mellat Bank", "saman"), false);
  });

  it("ignores spaces around the query", () => {
    assert.equal(matchesPickerQuery("Mellat Bank", "  mellat  "), true);
  });

  it("matches everything for an empty query", () => {
    assert.equal(matchesPickerQuery("Mellat Bank", ""), true);
  });
});
