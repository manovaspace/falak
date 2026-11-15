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

  it("does not list every module directly in drawer body", () => {
    assert.ok(
      !content.includes("modules.map"),
      "Must not map over all modules in drawer body",
    );
  });

  it("header is a module switcher that opens the launcher and has no all-modules, org or me rows", () => {
    assert.ok(!content.includes("allModules"), "Must not use allModules row");
    assert.ok(!content.includes("orgTitle"), "Must not render org group");
    assert.ok(
      content.includes("onOpenLauncher()"),
      "Header switcher must open the launcher",
    );
    assert.ok(
      content.includes("switchModule"),
      "Header switcher must use switchModule i18n label",
    );
    assert.equal(
      content.split('href="/me"').length - 1,
      1,
      'href="/me" must appear only once (profile card)',
    );
  });

  it("renders current module sections when present", () => {
    assert.ok(
      content.includes("sections.map"),
      "Must map over module visible sections",
    );
  });

  it("renders version and logout without organization", () => {
    assert.ok(
      !content.includes("organization"),
      "Must not render organization group in drawer",
    );
    assert.ok(content.includes("SystemVersion"), "Must embed SystemVersion");
    assert.ok(content.includes("onLogout"), "Must handle logout action");
  });
});
