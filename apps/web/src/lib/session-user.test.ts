import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { primaryRole, sessionUser } from "./session-user";

const base = {
  subject: "9f1c2d3e-aaaa-bbbb-cccc-1234567890ab",
  displayName: "",
  permissions: [],
  modules: [],
  org: null,
  orgs: [],
  orgsLoaded: true,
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

  it("ranks owner above admin and below developer", () => {
    assert.equal(primaryRole({ ...base, roles: ["owner"] }), "owner");
    assert.equal(primaryRole({ ...base, roles: ["admin", "owner"] }), "owner");
    assert.equal(
      primaryRole({ ...base, roles: ["owner", "developer"] }),
      "developer",
    );
    assert.equal(sessionUser({ ...base, roles: ["owner"] })?.role, "owner");
  });

  it("has no user while Falak access is pending", () => {
    assert.equal(primaryRole({ ...base, roles: [] }), null);
    assert.equal(sessionUser({ ...base, roles: [] }), null);
  });

  it("returns an active user when the session holds only a custom or template role", () => {
    assert.equal(primaryRole({ ...base, roles: ["night_cashier"] }), null);
    const custom = sessionUser({ ...base, roles: ["night_cashier"] });
    assert.equal(custom?.id, base.subject);
    assert.equal(custom?.role, "staff");
    assert.equal(custom?.active, true);

    const cashier = sessionUser({ ...base, roles: ["cashier"] });
    assert.equal(cashier?.id, base.subject);
    assert.equal(cashier?.active, true);
  });

  it("maps the subject to the presentation user without credentials", () => {
    const user = sessionUser({ ...base, roles: ["staff"] });
    assert.equal(user?.id, base.subject);
    assert.equal(user?.role, "staff");
    assert.equal(user ? "pin" in user : true, false);
    assert.equal(user?.active, true);
  });

  it("shows the self-reported name, or the unnamed label until one is set", () => {
    const named = sessionUser({
      ...base,
      displayName: "  Sara   Ahmadi ",
      roles: ["staff"],
    });
    assert.deepEqual(named?.name, { fa: "Sara Ahmadi", en: "Sara Ahmadi" });
    const unnamed = sessionUser({ ...base, roles: ["staff"] });
    assert.equal(unnamed?.name.en, "Unnamed user");
    assert.equal(unnamed?.name.fa.includes(base.subject.slice(0, 8)), false);
  });
});
