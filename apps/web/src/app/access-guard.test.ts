import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

describe("Ops layout access guard", () => {
  const filePath = path.resolve(__dirname, "../shell/OpsFrame.tsx");
  const fileContent = fs.readFileSync(filePath, "utf-8");

  it("delegates route access to the shared manifest", () => {
    assert.ok(
      fileContent.includes("canAccess(pathname, permissions)"),
      "OpsFrame.tsx must evaluate canAccess with the session permissions",
    );
    assert.ok(
      fileContent.includes("shellGate("),
      "OpsFrame.tsx must order its shell states through the shared gate",
    );
    assert.ok(
      fileContent.includes("<NotAllowed />"),
      "OpsFrame.tsx must render the shared NotAllowed screen",
    );
  });

  it("does not special-case the staff role", () => {
    assert.equal(
      /role\s*===\s*["']staff["']/.test(fileContent),
      false,
      "OpsFrame.tsx must not branch on role === 'staff'",
    );
  });

  it("passes a neutral header title when access is denied", () => {
    const deniedStart = fileContent.indexOf('if (gate === "forbidden")');
    assert.notEqual(deniedStart, -1);
    const deniedBlock = fileContent.slice(
      deniedStart,
      fileContent.indexOf("<NotAllowed />", deniedStart),
    );

    assert.match(
      deniedBlock,
      /title=\{t\("accessTitle"\)\}/,
      "the denial shell must show a neutral title, not the route title",
    );
    assert.equal(
      /title=\{t\("balance"\)\}|title=\{t\("expenses"\)\}/.test(deniedBlock),
      false,
      "the denial shell must not render route-specific titles",
    );
  });
});
