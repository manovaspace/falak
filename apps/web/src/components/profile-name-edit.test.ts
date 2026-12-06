import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import { messages } from "../lib/i18n";

function read(relPath: string): string {
  const fullPath = path.resolve(__dirname, relPath);
  return fs.readFileSync(fullPath, "utf8");
}

describe("ProfilePage name edit sheet integration", () => {
  const profileSource = read("../features/me/ProfilePage.tsx");

  it("removes inline editing state (editingName, nameDraft, savingName)", () => {
    assert.ok(
      !profileSource.includes("editingName"),
      "ProfilePage must not contain editingName state",
    );
    assert.ok(
      !profileSource.includes("nameDraft"),
      "ProfilePage must not contain nameDraft state",
    );
    assert.ok(
      !profileSource.includes("savingName"),
      "ProfilePage must not contain savingName state",
    );
  });

  it("imports and mounts EditFieldSheet from @manovaspace/ui", () => {
    assert.ok(
      profileSource.includes("EditFieldSheet"),
      "ProfilePage must import and mount EditFieldSheet",
    );
    assert.ok(
      profileSource.includes("onSaveName"),
      "ProfilePage must pass onSaveName to EditFieldSheet",
    );
  });

  it("renders a Name row button with accessible name and min 44px height", () => {
    assert.ok(
      profileSource.includes("<Button"),
      "Name row must be rendered as a button trigger",
    );
    assert.ok(
      profileSource.includes("min-h-11") ||
        profileSource.includes("h-11") ||
        profileSource.includes("touch-target"),
      "Name row button must have at least 44px touch target height",
    );
    assert.ok(
      profileSource.includes("aria-label={`") ||
        profileSource.includes('aria-label="') ||
        profileSource.includes("aria-label={"),
      "Name row button must provide an accessible aria-label",
    );
    assert.ok(
      profileSource.includes('name="chevron"') &&
        (profileSource.includes("rtl:-scale-x-100") ||
          profileSource.includes("rtl:rotate-180")),
      "Name row button must mirror chevron for RTL/LTR",
    );
  });

  it("defines profileNameSaved and editName copy keys in fa and en", () => {
    assert.equal(typeof messages.fa.profileNameSaved, "string");
    assert.equal(typeof messages.en.profileNameSaved, "string");
    assert.equal(typeof messages.fa.editName, "string");
    assert.equal(typeof messages.en.editName, "string");
  });
});
