import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

describe("Falak App Integration: AppVersionToast & onLogout", () => {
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
      /<AppVersionToast\s+locale=\{locale\}[\s\S]*?\/>/.test(fileContent),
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
      fileContent.includes("openAction: handleAction"),
      "layout.tsx must expose handleAction as the openAction of OperationsContext",
    );
  });

  it("HomePage routes action card clicks via useOperations context", () => {
    const pageFilePath = path.resolve(__dirname, "./(ops)/inventory/page.tsx");
    const pageContent = fs.readFileSync(pageFilePath, "utf-8");

    assert.ok(
      pageContent.includes("useOperations"),
      "inventory/page.tsx must import and consume useOperations",
    );
    assert.ok(
      pageContent.includes("onAction={openAction}"),
      "inventory/page.tsx must wire HomePage onAction to openAction",
    );
  });
});
