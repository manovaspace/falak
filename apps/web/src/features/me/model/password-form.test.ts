import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { passwordFormSchema } from "./password-form";

/** The issues of a parse, as "path: message" strings in order. */
function issuesOf(
  hasPassword: boolean,
  currentPassword: string,
  newPassword: string,
) {
  const result = passwordFormSchema(hasPassword).safeParse({
    currentPassword,
    newPassword,
  });
  if (result.success) return [];
  return result.error.issues.map(
    (issue) => `${issue.path.join(".")}: ${issue.message}`,
  );
}

describe("passwordFormSchema", () => {
  it("accepts a valid current and new password", () => {
    assert.deepEqual(issuesOf(true, "old-pass", "12345678"), []);
  });

  it("requires the current password when the account has one", () => {
    assert.deepEqual(issuesOf(true, "", "12345678"), [
      "currentPassword: invitePasswordRequired",
    ]);
  });

  it("does not check the current password when the account has none", () => {
    assert.deepEqual(issuesOf(false, "", "12345678"), []);
  });

  it("reports the current password before the new one", () => {
    assert.deepEqual(issuesOf(true, "", ""), [
      "currentPassword: invitePasswordRequired",
    ]);
  });

  it("requires a new password, blank counts as empty after trimming", () => {
    assert.deepEqual(issuesOf(false, "", ""), [
      "newPassword: invitePasswordRequired",
    ]);
    assert.deepEqual(issuesOf(false, "", "        "), [
      "newPassword: invitePasswordRequired",
    ]);
  });

  it("rejects a new password shorter than the minimum", () => {
    assert.deepEqual(issuesOf(false, "", "1234567"), [
      "newPassword: invitePasswordShort",
    ]);
  });

  it("checks the new password after a valid current password", () => {
    assert.deepEqual(issuesOf(true, "old-pass", "short"), [
      "newPassword: invitePasswordShort",
    ]);
  });
});
