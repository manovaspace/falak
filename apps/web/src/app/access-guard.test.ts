import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

describe("Ops layout access guard", () => {
  const filePath = path.resolve(__dirname, "./(ops)/layout.tsx");
  const fileContent = fs.readFileSync(filePath, "utf-8");

  it("delegates route access to the shared manifest", () => {
    assert.ok(
      fileContent.includes("canAccess(pathname, permissions)"),
      "layout.tsx must evaluate canAccess with the session permissions",
    );
    assert.ok(
      fileContent.includes("<NotAllowed />"),
      "layout.tsx must render the shared NotAllowed screen",
    );
  });

  it("does not special-case the staff role", () => {
    assert.equal(
      /role\s*===\s*["']staff["']/.test(fileContent),
      false,
      "layout.tsx must not branch on role === 'staff'",
    );
  });
});
