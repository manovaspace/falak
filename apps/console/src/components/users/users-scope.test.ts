import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

/**
 * The console manages accounts only as far as the gateway allows: disable and
 * enable with a reason. Passwords, memberships and tiers are never written here.
 */
const USER_FILES = [
  "components/users/UserDirectory.tsx",
  "components/users/UserDetail.tsx",
  "components/users/UserEvents.tsx",
  "components/users/UserMembershipsSection.tsx",
  "components/users/UserProfileCards.tsx",
  "components/users/UserStateDialog.tsx",
];
const FORBIDDEN = [
  "setStaffUserPassword",
  "resetStaffUserPassword",
  "addStaffTenantMember",
  "createMemberInvite",
  "updateStaffTenantOwnerTier",
  "password_reset",
];

describe("staff account screens stay within disable and enable", () => {
  for (const file of USER_FILES) {
    const source = fs.readFileSync(
      path.resolve(__dirname, "..", "..", file),
      "utf-8",
    );

    it(`${file} calls no password, membership or tier write`, () => {
      for (const name of FORBIDDEN) {
        assert.equal(
          source.includes(name),
          false,
          `${file} must not use ${name}`,
        );
      }
    });

    it(`${file} never reads a message field`, () => {
      assert.equal(/\.message\b/.test(source), false);
    });
  }
});
