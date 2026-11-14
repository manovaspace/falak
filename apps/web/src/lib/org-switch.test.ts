import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  completeOrgSwitch,
  IDLE_ORG_SWITCH,
  reduceOrgSwitch,
} from "./org-switch";

describe("organization switch state", () => {
  it("starts a switch from idle and remembers the organization", () => {
    assert.deepEqual(
      reduceOrgSwitch(IDLE_ORG_SWITCH, { type: "start", orgId: "org-b" }),
      { kind: "switching", orgId: "org-b" },
    );
  });

  it("ignores a second start while a switch is running", () => {
    const running = { kind: "switching" as const, orgId: "org-b" };
    assert.equal(
      reduceOrgSwitch(running, { type: "start", orgId: "org-c" }),
      running,
    );
  });

  it("returns to idle on success", () => {
    const running = { kind: "switching" as const, orgId: "org-b" };
    assert.equal(reduceOrgSwitch(running, { type: "succeeded" }).kind, "idle");
  });

  it("keeps the switching organization on failure", () => {
    const running = { kind: "switching" as const, orgId: "org-b" };
    assert.deepEqual(reduceOrgSwitch(running, { type: "failed" }), {
      kind: "failed",
      orgId: "org-b",
    });
  });

  it("ignores a failure that is not from a running switch", () => {
    assert.equal(
      reduceOrgSwitch(IDLE_ORG_SWITCH, { type: "failed" }),
      IDLE_ORG_SWITCH,
    );
  });

  it("clears a failure on dismiss", () => {
    const failed = { kind: "failed" as const, orgId: "org-b" };
    assert.equal(reduceOrgSwitch(failed, { type: "dismiss" }), IDLE_ORG_SWITCH);
  });

  it("leaves idle and switching states alone on dismiss", () => {
    const running = { kind: "switching" as const, orgId: "org-b" };
    assert.equal(
      reduceOrgSwitch(IDLE_ORG_SWITCH, { type: "dismiss" }),
      IDLE_ORG_SWITCH,
    );
    assert.equal(reduceOrgSwitch(running, { type: "dismiss" }), running);
  });

  it("starts a new switch from failed and drops the old failure", () => {
    const failed = { kind: "failed" as const, orgId: "org-b" };
    assert.deepEqual(
      reduceOrgSwitch(failed, { type: "start", orgId: "org-c" }),
      { kind: "switching", orgId: "org-c" },
    );
  });
});

describe("organization switch outcome", () => {
  it("adopts the token, clears the cache and returns home", async () => {
    const calls: string[] = [];
    const switched = await completeOrgSwitch("org-b", {
      switchOrg: async (orgId) => {
        calls.push(`switch:${orgId}`);
        return true;
      },
      clearCache: () => calls.push("clear"),
      goHome: () => calls.push("home"),
    });

    assert.equal(switched, true);
    assert.deepEqual(calls, ["switch:org-b", "clear", "home"]);
  });

  it("does not clear the cache or navigate when the switch fails", async () => {
    const calls: string[] = [];
    const switched = await completeOrgSwitch("org-b", {
      switchOrg: async () => {
        calls.push("switch");
        return false;
      },
      clearCache: () => calls.push("clear"),
      goHome: () => calls.push("home"),
    });

    assert.equal(switched, false);
    assert.deepEqual(calls, ["switch"]);
  });

  it("does not clear the cache or navigate when the switch throws", async () => {
    const calls: string[] = [];
    const switched = await completeOrgSwitch("org-b", {
      switchOrg: async () => {
        calls.push("switch");
        throw new Error("offline");
      },
      clearCache: () => calls.push("clear"),
      goHome: () => calls.push("home"),
    });

    assert.equal(switched, false);
    assert.deepEqual(calls, ["switch"]);
  });
});
