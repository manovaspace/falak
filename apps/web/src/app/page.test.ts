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

  it("wires operations handling and renders wizards centrally in OpsLayout", () => {
    assert.ok(
      fileContent.includes("OperationsContext.Provider"),
      "layout.tsx must wrap tree in OperationsContext.Provider",
    );
    assert.ok(
      fileContent.includes("<AdjustWizard") &&
        fileContent.includes("<MovementWizard"),
      "layout.tsx must conditionally mount AdjustWizard and MovementWizard",
    );
    assert.ok(
      fileContent.includes("onAction={handleAction}"),
      "layout.tsx must pass working handleAction callback to AppShell",
    );
  });

  it("HomePage routes action card clicks via useOperations context", () => {
    const pageFilePath = path.resolve(__dirname, "./(ops)/page.tsx");
    const pageContent = fs.readFileSync(pageFilePath, "utf-8");

    assert.ok(
      pageContent.includes("useOperations"),
      "page.tsx must import and consume useOperations",
    );
    assert.ok(
      pageContent.includes("onAction={openAction}"),
      "page.tsx must wire HomePage onAction to openAction",
    );
  });
});
