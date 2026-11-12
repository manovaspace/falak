import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

describe("AppDrawer component contract and architecture", () => {
  const componentPath = path.resolve(__dirname, "./AppDrawer.tsx");
  const content = fs.existsSync(componentPath)
    ? fs.readFileSync(componentPath, "utf-8")
    : "";

  it("exports AppDrawer and AppDrawerProps", () => {
    assert.ok(
      content.includes("export default function AppDrawer") ||
        content.includes("export function AppDrawer"),
      "Must export AppDrawer component",
    );
    assert.ok(content.includes("AppDrawerProps"), "Must define AppDrawerProps");
  });

  it("uses @manovaspace/ui NavMobileSheet primitive", () => {
    assert.ok(
      content.includes("NavMobileSheet"),
      "Must use NavMobileSheet from @manovaspace/ui",
    );
  });

  it("contains zero raw hex colors or inline styles", () => {
    assert.ok(!content.includes("style="), "Must not use inline style=");
    assert.ok(
      !/#[0-9a-fA-F]{3,6}/.test(content),
      "Must not use raw hex colors",
    );
  });

  it("does not list every module or workspace home link directly in drawer", () => {
    assert.ok(
      !content.includes('href="/"'),
      "Must not have direct workspace home link in drawer body",
    );
    assert.ok(
      !content.includes("modules.map"),
      "Must not map over all modules in drawer body",
    );
  });

  it("structures launcher row that calls onOpenLauncher and displays modules count", () => {
    assert.ok(
      content.includes("onOpenLauncher"),
      "Must bind onOpenLauncher to launcher button",
    );
    assert.ok(
      content.includes("allModules"),
      "Must use allModules i18n label",
    );
    assert.ok(
      content.includes("modules.length"),
      "Must display module count",
    );
  });

  it("renders current module sections when present", () => {
    assert.ok(
      content.includes("sections.map"),
      "Must map over module visible sections",
    );
  });

  it("structures links for org, version, and logout", () => {
    assert.ok(
      content.includes("organization"),
      "Must render organization section if present",
    );
    assert.ok(content.includes("SystemVersion"), "Must embed SystemVersion");
    assert.ok(content.includes("onLogout"), "Must handle logout action");
  });
});
