import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

/**
 * Guards the code-first rule: refusal copy never matches the English server
 * message. Only status families may pick copy from a response without a code.
 * errors.ts is checked for the fallback marker only: its message test reads
 * browser transport errors ("Failed to fetch"), not server refusals.
 */
const FILES = [
  "../features/org/model/iam.ts",
  "../features/org/model/branding.ts",
  "../features/org/model/accounts.ts",
  "members/access.ts",
  "members/errors.ts",
  "members/identity.ts",
  "members/invites.ts",
  "members/list.ts",
  "../shared/errors.ts",
  "sign-in-methods.ts",
  "google-sign-in.ts",
];
const MESSAGE_MATCHED_FILES = FILES.filter(
  (file) => file !== "../shared/errors.ts",
);

describe("API error copy matches machine codes", () => {
  for (const file of FILES) {
    const source = fs.readFileSync(path.resolve(__dirname, file), "utf-8");

    it(`${file} has no text fallback for APIs without codes`, () => {
      const marker = ["remove after", "the next demo deploy"].join(" ");
      assert.equal(source.includes(marker), false);
    });
  }

  for (const file of MESSAGE_MATCHED_FILES) {
    const source = fs.readFileSync(path.resolve(__dirname, file), "utf-8");

    it(`${file} does not match the English server message`, () => {
      assert.equal(/\.message\.trim\(\)/.test(source), false);
      assert.equal(/\.test\((reason|error\.message)\)/.test(source), false);
    });
  }
});

describe("list error copy never shows the English message", () => {
  const source = fs.readFileSync(
    path.resolve(__dirname, "list/list-results.tsx"),
    "utf-8",
  );

  it("list-results.tsx does not read ListError.message", () => {
    assert.equal(/\.message\b/.test(source), false);
  });
});
