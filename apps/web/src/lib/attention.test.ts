import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { MemberInvite } from "@falak/core/api/generated";
import {
  financeAttention,
  inventoryAttention,
  peopleAttention,
  visibleAttentionEntries,
} from "./attention";

function invite(status: string, id = status): MemberInvite {
  return { id, status } as MemberInvite;
}

describe("attention entries", () => {
  it("drops entries whose count is zero", () => {
    const rows = visibleAttentionEntries(
      financeAttention({ permitted: true, unpaid: 0 }),
    );
    assert.deepEqual(rows, []);
  });

  it("keeps only the non-zero entries, in order", () => {
    const rows = visibleAttentionEntries(
      inventoryAttention({ permitted: true, out: 0, low: 4 }),
    );
    assert.deepEqual(
      rows.map((row) => row.key),
      ["low"],
    );
  });

  it("returns no inventory entries without balance read", () => {
    assert.deepEqual(
      inventoryAttention({ permitted: false, out: 2, low: 3 }),
      [],
    );
  });

  it("links inventory entries to their filtered item lists", () => {
    const rows = inventoryAttention({ permitted: true, out: 2, low: 3 });
    assert.deepEqual(
      rows.map((row) => [row.key, row.count, row.href]),
      [
        ["out", 2, "/inventory/items?filter=out"],
        ["low", 3, "/inventory/items?filter=low"],
      ],
    );
  });

  it("links the unpaid expenses entry to the unpaid expense list", () => {
    const rows = financeAttention({ permitted: true, unpaid: 5 });
    assert.deepEqual(rows, [
      {
        key: "unpaid",
        labelKey: "unpaidExpenses",
        count: 5,
        href: "/finance/expenses?status=unpaid",
      },
    ]);
  });

  it("returns no finance entry without expenses read", () => {
    assert.deepEqual(financeAttention({ permitted: false, unpaid: 5 }), []);
  });

  it("counts open and expired invitations, not accepted or revoked ones", () => {
    const [entry] = peopleAttention({
      permitted: true,
      invites: [
        invite("pending", "a"),
        invite("expired", "b"),
        invite("accepted", "c"),
        invite("revoked", "d"),
      ],
    });
    assert.equal(entry?.count, 2);
    assert.equal(entry?.href, "/org/members");
  });

  it("returns no people entry without the members permission", () => {
    assert.deepEqual(
      peopleAttention({ permitted: false, invites: [invite("pending")] }),
      [],
    );
  });

  it("counts zero while the invitations are not loaded", () => {
    const rows = visibleAttentionEntries(
      peopleAttention({ permitted: true, invites: undefined }),
    );
    assert.deepEqual(rows, []);
  });
});
