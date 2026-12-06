import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

describe("AccountActions sign-out", () => {
  const source = fs.readFileSync(
    path.resolve(__dirname, "./AccountActions.tsx"),
    "utf-8",
  );

  it("clears the session cache with the shell sign-out helper", () => {
    assert.ok(
      source.includes('from "../../lib/session-cache"'),
      "Must import clearSessionCache from lib/session-cache",
    );
  });

  it("clears the cache after every signOut before leaving the page", () => {
    const signOutCalls = source.split("await signOut();").length - 1;
    const clearCalls = source.split("clearSessionCache();").length - 1;
    assert.ok(signOutCalls >= 2, "Revoke and leave paths both sign out");
    assert.equal(clearCalls, signOutCalls, "Each signOut must clear the cache");
    for (const block of source.split("await signOut();").slice(1)) {
      assert.ok(
        block.trimStart().startsWith("clearSessionCache();"),
        "clearSessionCache must follow signOut directly",
      );
    }
  });
});
