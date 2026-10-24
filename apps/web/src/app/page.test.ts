import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

describe("Fryto App Integration: AppVersionToast & onLogout", () => {
  const filePath = path.resolve(__dirname, "./page.tsx");
  const fileContent = fs.readFileSync(filePath, "utf-8");

  it("imports AppVersionToast from @orbit/versioning", () => {
    assert.ok(
      fileContent.includes("AppVersionToast") &&
        fileContent.includes("@orbit/versioning"),
      "page.tsx must import AppVersionToast from @orbit/versioning",
    );
  });

  it("passes onLogout={logout} to <AppShell>", () => {
    assert.ok(
      fileContent.includes("<AppShell") &&
        fileContent.includes("onLogout={logout}"),
      "page.tsx must pass onLogout={logout} to AppShell",
    );
  });

  it("mounts <AppVersionToast locale={locale} /> inside FrytoApp", () => {
    assert.ok(
      /<AppVersionToast\s+locale=\{locale\}\s*\/>/.test(fileContent),
      "page.tsx must mount <AppVersionToast locale={locale} />",
    );
  });
});
