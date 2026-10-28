import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { createLocalSeed } from "./local-seed";

describe("local seed", () => {
  it("has a team list without credentials", () => {
    const seed = createLocalSeed();
    assert.ok(seed.users.length > 0);
    for (const user of seed.users) {
      assert.equal("pin" in user, false);
    }
  });
});
