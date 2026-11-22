import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { OpsApiError } from "@falak/core";
import {
  canDisconnectGoogle,
  disconnectErrorKey,
  leaveErrorKey,
  linkErrorKey,
  passwordErrorKey,
} from "./sign-in-methods";

const coded = (code: string) =>
  new OpsApiError("server text", 409, undefined, code);

describe("canDisconnectGoogle", () => {
  it("allows removal when a password remains", () => {
    assert.equal(
      canDisconnectGoogle({
        has_password: true,
        google: [{ email: "a@x.test" }],
      } as never),
      true,
    );
  });

  it("allows removal when a second Google account remains", () => {
    assert.equal(
      canDisconnectGoogle({
        has_password: false,
        google: [{ email: "a@x.test" }, { email: "b@x.test" }],
      } as never),
      true,
    );
  });

  it("refuses removal of the only sign-in method", () => {
    assert.equal(
      canDisconnectGoogle({
        has_password: false,
        google: [{ email: "a@x.test" }],
      } as never),
      false,
    );
  });
});

describe("sign-in method copy follows machine codes", () => {
  it("maps password refusals", () => {
    assert.equal(
      passwordErrorKey(coded("current_password_invalid")),
      "currentPasswordInvalid",
    );
    assert.equal(
      passwordErrorKey(coded("password_too_short")),
      "invitePasswordShort",
    );
    assert.equal(
      passwordErrorKey(coded("no_password_identifier")),
      "noPasswordIdentifier",
    );
    assert.equal(passwordErrorKey(new Error("unknown")), "passwordSaveFailed");
  });

  it("maps disconnect refusal to the only-method copy", () => {
    assert.equal(
      disconnectErrorKey(coded("last_sign_in_method")),
      "googleLastMethod",
    );
  });

  it("maps last-owner refusal to the owner copy", () => {
    assert.equal(leaveErrorKey(coded("last_owner")), "leaveLastOwner");
    assert.equal(leaveErrorKey(coded("something_else")), "leaveFailed");
  });

  it("maps link refusals without reading the server text", () => {
    assert.equal(
      linkErrorKey(coded("google_identity_taken")),
      "googleIdentityTaken",
    );
    assert.equal(linkErrorKey(coded("state_expired")), "googleStateExpired");
  });
});
