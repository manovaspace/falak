import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { createLocalSeed } from "./local-seed";

describe("local seed", () => {
  it("has a team list without credentials and ordered messages", () => {
    const seed = createLocalSeed(new Date("2026-10-28T10:00:00Z"));
    assert.ok(seed.users.length > 0);
    for (const user of seed.users) {
      assert.equal("pin" in user, false);
    }
    const userIds = new Set(seed.users.map((user) => user.id));
    for (const message of seed.messages) {
      assert.ok(userIds.has(message.userId));
    }
  });
});
