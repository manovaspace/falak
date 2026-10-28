import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { messages } from "./i18n";
import * as storeModule from "./store";

describe("Messaging System Eradication Verification", () => {
  it("verifies i18n messages dictionary has zero messaging-related keys", () => {
    const forbiddenKeys = [
      "messages",
      "noMessages",
      "newMessage",
      "unreadMessages",
    ];

    for (const key of forbiddenKeys) {
      assert.strictEqual(
        (messages.fa as Record<string, unknown>)[key],
        undefined,
        `Expected messages.fa.${key} to be deleted`,
      );
      assert.strictEqual(
        (messages.en as Record<string, unknown>)[key],
        undefined,
        `Expected messages.en.${key} to be deleted`,
      );
    }
  });

  it("verifies store module does not export markMessageRead or message types", () => {
    assert.strictEqual(
      (storeModule as Record<string, unknown>).markMessageRead,
      undefined,
      "Expected markMessageRead to be completely purged from store module",
    );
  });
});
