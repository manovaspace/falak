import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

describe("Fryto App Integration: AppVersionToast & onLogout", () => {
  const filePath = path.resolve(__dirname, "./(ops)/layout.tsx");
  const fileContent = fs.readFileSync(filePath, "utf-8");

  it("imports AppVersionToast from @manovaspace/versioning", () => {
    assert.ok(
      fileContent.includes("AppVersionToast") &&
        fileContent.includes("@manovaspace/versioning"),
      "layout.tsx must import AppVersionToast from @manovaspace/versioning",
    );
  });

  it("passes onLogout={handleLogout} to <AppShell>", () => {
    assert.ok(
      fileContent.includes("<AppShell") &&
        fileContent.includes("onLogout={handleLogout}"),
      "layout.tsx must pass onLogout to AppShell",
    );
  });

  it("mounts <AppVersionToast locale={locale} /> inside OpsLayout", () => {
    assert.ok(
      /<AppVersionToast\s+locale=\{locale\}\s*\/>/.test(fileContent),
      "layout.tsx must mount <AppVersionToast locale={locale} />",
    );
  });
});
