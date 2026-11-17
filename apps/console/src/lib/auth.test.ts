import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { parseSessionBody } from "./auth";

describe("parseSessionBody", () => {
  it("reads a signed-in staff session", () => {
    assert.deepEqual(
      parseSessionBody({
        authenticated: true,
        subject: "user-1",
        name: "Ada",
        email: "ada@example.test",
        isStaff: true,
      }),
      {
        subject: "user-1",
        name: "Ada",
        email: "ada@example.test",
        isStaff: true,
      },
    );
  });

  it("keeps null name and email as null", () => {
    assert.deepEqual(
      parseSessionBody({
        authenticated: true,
        subject: "user-1",
        name: null,
        email: null,
        isStaff: false,
      }),
      { subject: "user-1", name: null, email: null, isStaff: false },
    );
  });

  it("rejects a body that is not an authenticated session", () => {
    assert.equal(parseSessionBody(null), null);
    assert.equal(parseSessionBody("token"), null);
    assert.equal(parseSessionBody({ authenticated: false }), null);
    assert.equal(
      parseSessionBody({ authenticated: true, subject: "", isStaff: true }),
      null,
    );
    assert.equal(
      parseSessionBody({ authenticated: true, subject: "u", isStaff: "yes" }),
      null,
    );
  });

  it("never carries a token field through", () => {
    const parsed = parseSessionBody({
      authenticated: true,
      subject: "u",
      isStaff: true,
      accessToken: "must-not-leak",
    });
    assert.ok(parsed);
    assert.equal("accessToken" in parsed, false);
    assert.equal("token" in parsed, false);
  });
});
