import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { MessageKey } from "./i18n";
import { failureText } from "./login-failure";

// The stub returns the copy key itself, so each case names the key it picks.
const key = (copy: MessageKey) => copy;

describe("failureText", () => {
  it("names the rejected field for a bad phone or identifier", () => {
    assert.equal(failureText("invalid-phone", key), "invalidPhone");
    assert.equal(failureText("invalid-identifier", key), "invalidIdentifier");
  });

  it("explains a missing organization and an outage", () => {
    assert.equal(failureText("no-org", key), "loginNoOrganization");
    assert.equal(failureText("unavailable", key), "loginUnavailable");
  });

  it("falls back to the generic refusal for bad credentials", () => {
    assert.equal(failureText("invalid", key), "invalidLogin");
  });
});
