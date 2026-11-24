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

describe("PaymentSheet controls", () => {
  const source = fs.readFileSync(
    path.resolve(__dirname, "./PaymentSheet.tsx"),
    "utf-8",
  );

  it("uses the kit WheelDatePicker instead of a native date input", () => {
    assert.equal(
      source.includes('type="date"'),
      false,
      "must not render a native date input",
    );
    assert.ok(
      source.includes("WheelDatePicker"),
      "must render the kit WheelDatePicker",
    );
    assert.ok(
      source.includes('"@manovaspace/ui/experimental"'),
      "must import WheelDatePicker from the experimental entry",
    );
  });

  it("gives the method and amount pills a 44px hit area", () => {
    assert.ok(
      source.includes('size="touch"'),
      'the method and amount pills must be kit Buttons with size="touch" (44px)',
    );
    assert.equal(
      /<button\b/.test(source),
      false,
      "the pills must not be raw buttons",
    );
  });
});
