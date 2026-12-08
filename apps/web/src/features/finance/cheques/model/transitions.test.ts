import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { OpsApiError } from "@falak/core";
import {
  isValidSayad16,
  normalizeDigits,
  transitionErrorKey,
} from "./transitions";

describe("cheque transition helpers", () => {
  it("maps known API error codes to localized copy keys", () => {
    assert.equal(
      transitionErrorKey(
        new OpsApiError("x", 409, undefined, "cheque_invalid_transition"),
      ),
      "chequesStateChanged",
    );
    assert.equal(
      transitionErrorKey(
        new OpsApiError("x", 403, undefined, "cheque_owner_required"),
      ),
      "chequesOwnerOnly",
    );
    assert.equal(
      transitionErrorKey(
        new OpsApiError("x", 400, undefined, "reason_required"),
      ),
      "chequesReasonRequired",
    );
    assert.equal(
      transitionErrorKey(new OpsApiError("x", 400, undefined, "unknown_code")),
      "chequesTransitionFailed",
    );
  });

  it("validates 16-digit Sayad IDs including Persian digits", () => {
    assert.equal(normalizeDigits("۱۲۳۴۵۶۷۸۹۰۱۲۳۴۵۶"), "1234567890123456");
    assert.equal(isValidSayad16("۱۲۳۴۵۶۷۸۹۰۱۲۳۴۵۶"), true);
    assert.equal(isValidSayad16("12345"), false);
  });
});
