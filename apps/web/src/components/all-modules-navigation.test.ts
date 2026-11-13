import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import { pageLabelKey } from "../lib/navigation";
import { activeDockId, dockItemsFor } from "./MainNav";
import { buildLauncherTiles } from "./ModuleLauncher";

const ALL_MODULES = new Set(["inventory", "finance", "people"]);
const adminPermissions = new Set([
  "inventory.catalog.manage",
  "inventory.catalog.read",
  "inventory.balance.read",
  "inventory.adjust",
  "inventory.write",
  "movements.read.all",
  "receipts.read",
  "receipts.write",
  "reports.read",
  "users.staff.manage",
  "people.manage",
  "iam.roles.read",
  "iam.audit.read",
  "settings.branding.manage",
]);

function read(relPath: string): string {
  const fullPath = path.resolve(__dirname, relPath);
  return fs.readFileSync(fullPath, "utf8");
}

describe("Task B4: all-modules home and navigation cleanup", () => {
  it("buildLauncherTiles does not include a workspace tile", () => {
    const tiles = buildLauncherTiles({
      currentModule: null,
      modules: [],
      t: (key) => key,
    });
    assert.ok(
      !tiles.some((t) => t.key === "workspace"),
      "buildLauncherTiles must not return workspace tile",
    );
  });

  it("dockItemsFor returns [allModules, ...modules] with no workspace or me", () => {
    const items = dockItemsFor(adminPermissions, ALL_MODULES);
    assert.equal(items[0]?.id, "allModules");
    assert.equal(items[0]?.href, "/");
    assert.equal(items[0]?.icon, "apps");
    assert.ok(
      !items.some((i) => i.id === "workspace"),
      "dock must not contain workspace item",
    );
    assert.ok(
      !items.some((i) => i.id === "me"),
      "dock must not contain me item",
    );
  });

  it("activeDockId returns allModules for / and null for /me", () => {
    const items = dockItemsFor(adminPermissions, ALL_MODULES);
    assert.equal(activeDockId("/", items), "allModules");
    assert.equal(activeDockId("/me", items), null);
  });

  it("pageLabelKey returns allModules for /", () => {
    assert.equal(pageLabelKey("/"), "allModules");
  });

  it("AllModulesPage renders tenant name as h1", () => {
    const page = read("AllModulesPage.tsx");
    assert.ok(page.includes("<h1"), "AllModulesPage must render an h1");
  });

  it("AppShell source has no direct href=/me avatar Link in top bars", () => {
    const shell = read("AppShell.tsx");
    assert.ok(
      !shell.includes('href="/me"'),
      "AppShell top bars must not contain direct href=/me avatar links",
    );
  });
});
