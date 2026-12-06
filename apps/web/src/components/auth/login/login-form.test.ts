import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { LoginMethod } from "../../../lib/login-method";
import { failureMessageKey, loginFormSchema } from "./login-form";

/** The issues of a parse, as "path: message" strings in order. */
function issuesOf(method: LoginMethod, identifier: string, password: string) {
  const result = loginFormSchema(method).safeParse({ identifier, password });
  if (result.success) return [];
  return result.error.issues.map(
    (issue) => `${issue.path.join(".")}: ${issue.message}`,
  );
}

describe("loginFormSchema", () => {
  it("accepts a valid Iranian mobile number with a password in mobile mode", () => {
    assert.deepEqual(issuesOf("mobile", "09121234567", "secret"), []);
    assert.deepEqual(issuesOf("mobile", "۰۹۱۲۱۲۳۴۵۶۷", "secret"), []);
    assert.deepEqual(issuesOf("mobile", "+989121234567", "secret"), []);
  });

  it("rejects an empty or malformed mobile number in mobile mode", () => {
    assert.deepEqual(issuesOf("mobile", "", "secret"), [
      "identifier: invalidPhone",
    ]);
    assert.deepEqual(issuesOf("mobile", "12345", "secret"), [
      "identifier: invalidPhone",
    ]);
    assert.deepEqual(issuesOf("mobile", "ali@example.com", "secret"), [
      "identifier: invalidPhone",
    ]);
  });

  it("accepts username, email or mobile with a password in account mode", () => {
    assert.deepEqual(issuesOf("account", "ali", "secret"), []);
    assert.deepEqual(issuesOf("account", "ali@example.com", "secret"), []);
    assert.deepEqual(issuesOf("account", "09121234567", "secret"), []);
  });

  it("rejects blank, whitespace-containing or oversized identifiers in account mode", () => {
    assert.deepEqual(issuesOf("account", "", "secret"), [
      "identifier: invalidIdentifier",
    ]);
    assert.deepEqual(issuesOf("account", "   ", "secret"), [
      "identifier: invalidIdentifier",
    ]);
    assert.deepEqual(issuesOf("account", "ali reza", "secret"), [
      "identifier: invalidIdentifier",
    ]);
    assert.deepEqual(issuesOf("account", "a".repeat(321), "secret"), [
      "identifier: invalidIdentifier",
    ]);
  });

  it("reports the identifier before an empty password", () => {
    assert.deepEqual(issuesOf("mobile", "", ""), ["identifier: invalidPhone"]);
    assert.deepEqual(issuesOf("account", "", ""), [
      "identifier: invalidIdentifier",
    ]);
  });

  it("requires a password once the identifier is valid", () => {
    assert.deepEqual(issuesOf("mobile", "09121234567", ""), [
      "password: invitePasswordRequired",
    ]);
    assert.deepEqual(issuesOf("account", "ali", ""), [
      "password: invitePasswordRequired",
    ]);
  });
});

describe("failureMessageKey", () => {
  it("maps each login failure to its MessageKey", () => {
    assert.equal(failureMessageKey("invalid-phone"), "invalidPhone");
    assert.equal(failureMessageKey("invalid-identifier"), "invalidIdentifier");
    assert.equal(failureMessageKey("no-org"), "loginNoOrganization");
    assert.equal(failureMessageKey("unavailable"), "loginUnavailable");
    assert.equal(failureMessageKey("invalid"), "invalidLogin");
  });
});
