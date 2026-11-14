import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { type MembersOverlay, reduceMembersOverlay } from "./members-overlay";

type Member = { subject: string };

const alice: Member = { subject: "alice" };
const bob: Member = { subject: "bob" };
const none: MembersOverlay<Member> = { kind: "none" };

describe("reduceMembersOverlay", () => {
  it("opens the invite overlay from nothing", () => {
    assert.deepEqual(reduceMembersOverlay(none, { type: "openInvite" }), {
      kind: "invite",
    });
  });

  it("opens the actions overlay for a member", () => {
    assert.deepEqual(
      reduceMembersOverlay(none, { type: "openActions", member: alice }),
      { kind: "actions", member: alice },
    );
  });

  it("opens the roles overlay for a member", () => {
    assert.deepEqual(
      reduceMembersOverlay(none, { type: "openRoles", member: alice }),
      { kind: "roles", member: alice },
    );
  });

  it("close returns none from every overlay", () => {
    const open: MembersOverlay<Member>[] = [
      { kind: "invite" },
      { kind: "actions", member: alice },
      { kind: "roles", member: alice },
    ];
    for (const state of open) {
      assert.deepEqual(reduceMembersOverlay(state, { type: "close" }), none);
    }
  });

  it("close from none stays none", () => {
    assert.deepEqual(reduceMembersOverlay(none, { type: "close" }), none);
  });

  it("opening invite replaces an open actions overlay", () => {
    const state = reduceMembersOverlay(
      { kind: "actions", member: alice },
      { type: "openInvite" },
    );
    assert.deepEqual(state, { kind: "invite" });
  });

  it("opening actions replaces an open invite overlay", () => {
    const state = reduceMembersOverlay(
      { kind: "invite" },
      { type: "openActions", member: bob },
    );
    assert.deepEqual(state, { kind: "actions", member: bob });
  });

  it("opening actions for another member replaces the previous one", () => {
    const state = reduceMembersOverlay(
      { kind: "actions", member: alice },
      { type: "openActions", member: bob },
    );
    assert.deepEqual(state, { kind: "actions", member: bob });
  });

  it("actions to roles leaves only the roles overlay", () => {
    const actions = reduceMembersOverlay(none, {
      type: "openActions",
      member: alice,
    });
    const roles = reduceMembersOverlay(actions, {
      type: "openRoles",
      member: alice,
    });
    assert.deepEqual(roles, { kind: "roles", member: alice });
  });

  it("opening roles replaces an open invite overlay", () => {
    const state = reduceMembersOverlay(
      { kind: "invite" },
      { type: "openRoles", member: bob },
    );
    assert.deepEqual(state, { kind: "roles", member: bob });
  });
});
