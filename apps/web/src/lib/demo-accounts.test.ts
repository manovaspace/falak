import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { parseDemoAccounts } from "./demo-accounts";

describe("parseDemoAccounts", () => {
  it("returns the roles of a valid answer in order", () => {
    assert.deepEqual(
      parseDemoAccounts({ accounts: [{ role: "owner" }, { role: "admin" }] }),
      ["owner", "admin"],
    );
  });

  it("removes duplicate roles and keeps the first position", () => {
    assert.deepEqual(
      parseDemoAccounts({
        accounts: [{ role: "owner" }, { role: "admin" }, { role: "owner" }],
      }),
      ["owner", "admin"],
    );
  });

  it("accepts hyphens and digits after the first letter", () => {
    assert.deepEqual(
      parseDemoAccounts({ accounts: [{ role: "shop-keeper2" }] }),
      ["shop-keeper2"],
    );
  });

  it("gives [] for malformed top-level values", () => {
    for (const value of [
      null,
      undefined,
      "owner",
      42,
      [],
      {},
      { accounts: "owner" },
      { accounts: null },
      { accounts: { role: "owner" } },
    ]) {
      assert.deepEqual(parseDemoAccounts(value), [], JSON.stringify(value));
    }
  });

  it("skips entries that are not objects with a role string", () => {
    assert.deepEqual(
      parseDemoAccounts({
        accounts: [null, "owner", { role: 1 }, {}, { role: "admin" }],
      }),
      ["admin"],
    );
  });

  it("rejects role strings outside the pattern", () => {
    const bad = [
      "",
      "a",
      "Owner",
      "1owner",
      "-owner",
      "own er",
      "owner_x",
      "owner!",
      "a".repeat(25),
      " owner",
      "../owner",
    ];
    assert.deepEqual(
      parseDemoAccounts({ accounts: bad.map((role) => ({ role })) }),
      [],
    );
  });

  it("accepts a role of exactly 24 characters", () => {
    const role = `a${"b".repeat(23)}`;
    assert.equal(role.length, 24);
    assert.deepEqual(parseDemoAccounts({ accounts: [{ role }] }), [role]);
  });
});
