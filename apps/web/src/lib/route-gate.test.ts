import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { type ShellGateInput, shellGate } from "./route-gate";
import { sessionUser } from "./session-user";

const READY: ShellGateInput = {
  accessBlock: null,
  authStatus: "authenticated",
  hasUser: true,
  orgsLoaded: true,
  needsOrgPicker: false,
  moduleAllowed: true,
  permitted: true,
};

describe("shell gate ordering", () => {
  it("renders the ready shell when everything passes", () => {
    assert.equal(shellGate(READY), "ready");
  });

  it("blocks before any route renders", () => {
    assert.equal(
      shellGate({
        ...READY,
        accessBlock: { kind: "module", module: "finance" },
      }),
      "blocked",
    );
    assert.equal(
      shellGate({
        ...READY,
        authStatus: "blocked",
        accessBlock: { kind: "org" },
      }),
      "blocked",
    );
  });

  it("blocks every membership and organization pause before routes", () => {
    for (const kind of [
      "org-suspended",
      "membership-suspended",
      "membership-removed",
    ] as const) {
      assert.equal(
        shellGate({ ...READY, accessBlock: { kind } }),
        "blocked",
        kind,
      );
    }
  });

  it("asks for an organization before routes or data", () => {
    assert.equal(shellGate({ ...READY, needsOrgPicker: true }), "org-picker");
  });

  it("refuses a disabled module before the permission check", () => {
    assert.equal(
      shellGate({ ...READY, moduleAllowed: false, permitted: false }),
      "module-disabled",
    );
  });

  it("keeps permission denials after the module gate", () => {
    assert.equal(shellGate({ ...READY, permitted: false }), "forbidden");
  });

  it("treats an account without a role as pending access", () => {
    assert.equal(shellGate({ ...READY, hasUser: false }), "pending");
    const pendingUser = sessionUser({
      subject: "u1",
      displayName: "",
      roles: [],
      permissions: [],
      modules: [],
      org: null,
      orgs: [],
      orgsLoaded: true,
    });
    assert.equal(
      shellGate({ ...READY, hasUser: Boolean(pendingUser) }),
      "pending",
    );
  });

  it("does not treat a custom-role-only member as pending access", () => {
    const customUser = sessionUser({
      subject: "u1",
      displayName: "Night Cashier",
      roles: ["night_cashier"],
      permissions: ["finance.entries.read"],
      modules: ["finance"],
      org: { id: "org-1", name: "Fryto" },
      orgs: [{ id: "org-1", name: "Fryto" }],
      orgsLoaded: true,
    });
    assert.equal(
      shellGate({ ...READY, hasUser: Boolean(customUser) }),
      "ready",
    );
    assert.equal(
      shellGate({ ...READY, hasUser: Boolean(customUser), permitted: false }),
      "forbidden",
    );
  });

  it("waits for the organization list before choosing", () => {
    assert.equal(shellGate({ ...READY, orgsLoaded: false }), "loading");
  });
});

describe("shell gate on a tenant host", () => {
  it("stops a non-member before the picker, modules and routes", () => {
    assert.equal(shellGate({ ...READY, hostMismatch: true }), "not-a-member");
    assert.equal(
      shellGate({ ...READY, hostMismatch: true, needsOrgPicker: true }),
      "not-a-member",
    );
    assert.equal(
      shellGate({
        ...READY,
        hostMismatch: true,
        moduleAllowed: false,
        permitted: false,
      }),
      "not-a-member",
    );
  });

  it("waits for the organization directory before deciding", () => {
    assert.equal(
      shellGate({ ...READY, hostMismatch: true, orgsLoaded: false }),
      "loading",
    );
  });

  it("does not hide an access block or an anonymous visitor", () => {
    assert.equal(
      shellGate({ ...READY, hostMismatch: true, authStatus: "anonymous" }),
      "anonymous",
    );
    assert.equal(
      shellGate({
        ...READY,
        hostMismatch: true,
        accessBlock: { kind: "org" },
      }),
      "blocked",
    );
  });
});
