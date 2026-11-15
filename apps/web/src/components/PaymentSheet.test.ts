import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

describe("PaymentSheet refusal copy", () => {
  const source = fs.readFileSync(
    path.resolve(__dirname, "./PaymentSheet.tsx"),
    "utf-8",
  );

  it("picks the exceeds-remaining copy by the payment_exceeds_remaining code", () => {
    assert.ok(
      source.includes('apiErrorCode(failure) === "payment_exceeds_remaining"'),
      "must match the machine code",
    );
    assert.ok(
      source.includes('"paymentExceedsRemaining"'),
      "must use the existing exceeds-remaining key",
    );
  });

  it("never reads the English server message", () => {
    assert.equal(
      source.includes("failure.message"),
      false,
      "must not read the server message",
    );
  });
});
