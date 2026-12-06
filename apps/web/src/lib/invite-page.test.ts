import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  ERROR_ID,
  fieldErrorId,
  PHONE_CODE_LENGTH,
  PHONE_CODE_RESEND_SECONDS,
  phoneCodeFailureKey,
  previewFailureKey,
} from "./invite-page";

describe("previewFailureKey", () => {
  it("maps each preview failure to its message", () => {
    assert.equal(previewFailureKey("rate-limited"), "inviteRateLimited");
    assert.equal(previewFailureKey("invalid"), "inviteInvalid");
    assert.equal(previewFailureKey("unavailable"), "inviteUnavailable");
  });
});

describe("phoneCodeFailureKey", () => {
  it("maps each phone code failure to its message", () => {
    assert.equal(phoneCodeFailureKey("rate-limited"), "inviteCodeRateLimited");
    assert.equal(phoneCodeFailureKey("invalid"), "inviteInvalid");
    assert.equal(phoneCodeFailureKey("unavailable"), "inviteCodeUnavailable");
  });
});

describe("invite page constants", () => {
  it("keeps the resend wait and code length", () => {
    assert.equal(PHONE_CODE_RESEND_SECONDS, 60);
    assert.equal(PHONE_CODE_LENGTH, 6);
  });

  it("keeps the error element id", () => {
    assert.equal(ERROR_ID, "invite-error");
  });
});

describe("fieldErrorId", () => {
  it("points the named field at the error", () => {
    const error = { field: "password" as const, key: "invalidLogin" as const };
    assert.equal(fieldErrorId(error, "password"), ERROR_ID);
  });

  it("leaves other fields without a describing id", () => {
    const error = { field: "password" as const, key: "invalidLogin" as const };
    assert.equal(fieldErrorId(error, "identifier"), undefined);
    assert.equal(fieldErrorId(null, "password"), undefined);
  });
});
