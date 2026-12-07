import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

/**
 * Guards the staff write dialogs: the English server or client `message` never
 * reaches `setError`. Every failure is mapped to localized copy through
 * `staffWriteErrorKey`, so a new dialog must follow the same path.
 */
const DIALOGS = [
  "components/tenants/ChangeSubscriptionDialog.tsx",
  "components/tenants/ToggleModuleDialog.tsx",
  "components/tenants/OverrideLimitsDialog.tsx",
  "components/requests/ResolveRequestDialog.tsx",
  "components/tenants/CreateTenantDialog.tsx",
  "components/tenants/InviteOwnerDialog.tsx",
  "components/tenants/RetryDomainDialog.tsx",
  "components/users/UserStateDialog.tsx",
];

describe("staff write dialogs show localized copy, never server text", () => {
  for (const file of DIALOGS) {
    const source = fs.readFileSync(
      path.resolve(__dirname, "..", file),
      "utf-8",
    );

    it(`${file} never reads a message field`, () => {
      assert.equal(/\.message\b/.test(source), false);
    });

    it(`${file} maps failures through staffWriteErrorKey`, () => {
      assert.equal(
        source.includes("setError(t(staffWriteErrorKey(err)))"),
        true,
      );
    });
  }
});
