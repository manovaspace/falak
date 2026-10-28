import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { primaryRole, sessionUser } from "./session-user";

const base = {
  subject: "9f1c2d3e-aaaa-bbbb-cccc-1234567890ab",
  permissions: [],
};

describe("session user", () => {
  it("picks the highest role", () => {
    assert.equal(primaryRole({ ...base, roles: ["staff", "admin"] }), "admin");
    assert.equal(
      primaryRole({ ...base, roles: ["staff", "supervisor"] }),
      "supervisor",
    );
    assert.equal(
      primaryRole({ ...base, roles: ["developer", "admin"] }),
      "developer",
    );
  });

  it("has no user while Fryto access is pending", () => {
    assert.equal(primaryRole({ ...base, roles: [] }), null);
    assert.equal(sessionUser({ ...base, roles: [] }), null);
  });

  it("maps the subject to the presentation user without credentials", () => {
    const user = sessionUser({ ...base, roles: ["staff"] });
    assert.equal(user?.id, base.subject);
    assert.equal(user?.role, "staff");
    assert.equal(user ? "pin" in user : true, false);
    assert.equal(user?.active, true);
  });
});
