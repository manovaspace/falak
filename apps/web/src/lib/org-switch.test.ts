import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { completeOrgSwitch } from "./org-switch";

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
