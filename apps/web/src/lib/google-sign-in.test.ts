import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { OpsApiError } from "@falak/core";
import {
  googleReturnErrorKey,
  googleStartErrorKey,
  isGoogleAuthorizationUrl,
} from "./google-sign-in";

describe("isGoogleAuthorizationUrl", () => {
  it("accepts an https URL on the Google accounts origin", () => {
    assert.equal(
      isGoogleAuthorizationUrl(
        "https://accounts.google.com/o/oauth2/v2/auth?state=x",
      ),
      true,
    );
  });

  it("refuses other origins, plain http and non-strings", () => {
    assert.equal(
      isGoogleAuthorizationUrl("https://accounts.google.com.evil.test/auth"),
      false,
    );
    assert.equal(
      isGoogleAuthorizationUrl("http://accounts.google.com/auth"),
      false,
    );
    assert.equal(isGoogleAuthorizationUrl("javascript:alert(1)"), false);
    assert.equal(isGoogleAuthorizationUrl(undefined), false);
  });
});

describe("Google return and start copy", () => {
  it("falls back to the generic failure for unknown return codes", () => {
    assert.equal(googleReturnErrorKey("not_a_code"), "googleFailed");
    assert.equal(googleReturnErrorKey("google_cancelled"), "googleCancelled");
  });

  it("maps invitation start refusals", () => {
    const refused = (code: string) =>
      new OpsApiError("server text", 409, undefined, code);
    assert.equal(
      googleStartErrorKey(refused("invite_needs_password")),
      "googleInviteNeedsPassword",
    );
    assert.equal(
      googleStartErrorKey(refused("invite_invalid")),
      "googleInviteInvalid",
    );
    assert.equal(
      googleStartErrorKey(refused("workspace_full")),
      "inviteWorkspaceFull",
    );
    assert.equal(googleStartErrorKey(new Error("x")), "googleFailed");
  });
});
