import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

// The sheet's markup is split across its parts; read them as one source.
const readSheetSource = () =>
  [
    "./PaymentSheet.tsx",
    "./PaymentAmountField.tsx",
    "./PaymentMethodFields.tsx",
  ]
    .map((file) => fs.readFileSync(path.resolve(__dirname, file), "utf-8"))
    .join("\n");

describe("PaymentSheet refusal copy", () => {
  const source = readSheetSource();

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
  const source = readSheetSource();

  it("uses the kit WheelDateTimePicker instead of a native date input or noon UTC", () => {
    assert.equal(
      source.includes('type="date"'),
      false,
      "must not render a native date input",
    );
    assert.equal(
      source.includes('type="datetime-local"'),
      false,
      "must not render a native datetime-local input",
    );
    assert.equal(
      source.includes("T12:00:00"),
      false,
      "must not synthesize a noon-UTC timestamp",
    );
    assert.ok(
      source.includes("WheelDateTimePicker"),
      "must render the kit WheelDateTimePicker",
    );
    assert.ok(
      source.includes('"@manovaspace/ui/experimental"'),
      "must import WheelDateTimePicker from the experimental entry",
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
