import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import { pageLabelKey } from "../lib/navigation";
import { buildLauncherTiles } from "./ModuleLauncher";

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

  it("pageLabelKey returns allModules for /", () => {
    assert.equal(pageLabelKey("/"), "allModules");
  });

  it("AllModulesPage leaves the heading to the shell header", () => {
    const page = read("AllModulesPage.tsx");
    assert.ok(!page.includes("<h1"), "the shell header is the page's only h1");
    assert.ok(page.includes('t("modulesOn")'), "the module count stays");
  });

  it("AppShell source has no direct href=/me avatar Link in top bars", () => {
    const shell = read("AppShell.tsx");
    assert.ok(
      !shell.includes('href="/me"'),
      "AppShell top bars must not contain direct href=/me avatar links",
    );
  });
});
