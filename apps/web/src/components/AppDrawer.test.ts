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

  it("structures links for workspace home, modules, org, version, and logout", () => {
    assert.ok(content.includes('href="/"'), "Must link to workspace home");
    assert.ok(content.includes("modules.map"), "Must list enabled modules");
    assert.ok(
      content.includes("organization"),
      "Must render organization section if present",
    );
    assert.ok(content.includes("SystemVersion"), "Must embed SystemVersion");
    assert.ok(content.includes("onLogout"), "Must handle logout action");
  });
});
