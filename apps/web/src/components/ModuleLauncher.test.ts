import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import { type MessageKey, messages } from "../lib/i18n";
import finance from "../modules/finance/manifest";
import inventory from "../modules/inventory/manifest";
import org from "../modules/org/manifest";
import ModuleLauncher, {
  buildLauncherTiles,
  filterLauncherTiles,
} from "./ModuleLauncher";

describe("ModuleLauncher component contract and architecture", () => {
  const componentPath = path.resolve(__dirname, "./ModuleLauncher.tsx");
  const content = fs.readFileSync(componentPath, "utf-8");

  it("exports ModuleLauncher and ModuleLauncherProps", () => {
    assert.equal(typeof ModuleLauncher, "function");
    assert.ok(
      content.includes("export default function ModuleLauncher") ||
        content.includes("export function ModuleLauncher"),
      "Must export ModuleLauncher component",
    );
    assert.ok(
      content.includes("ModuleLauncherProps"),
      "Must define ModuleLauncherProps",
    );
  });

  it("uses DirectionProvider for RTL/LTR support", () => {
    assert.ok(
      content.includes("DirectionProvider"),
      "Must wrap launcher in DirectionProvider",
    );
  });

  it("contains zero raw hex colors or inline styles", () => {
    assert.ok(!content.includes("style="), "Must not use inline style=");
    assert.ok(
      !/#[0-9a-fA-F]{3,6}/.test(content),
      "Must not use raw hex colors",
    );
  });

  it("enforces minimum 44px touch targets for tiles", () => {
    assert.ok(
      content.includes("min-h-11") && content.includes("min-w-11"),
      "Navigation tiles must enforce min-h-11 and min-w-11 (≥ 44px) on touch viewports",
    );
  });

  it("enforces specified responsive grid layout: 3 cols phone, 4 desktop", () => {
    assert.ok(
      content.includes("grid-cols-3 sm:grid-cols-4"),
      "Must declare grid-cols-3 sm:grid-cols-4",
    );
  });

  it("structures links for workspace, modules, and organization", () => {
    assert.ok(content.includes('href: "/"'), "Must have workspace home link");
    assert.ok(
      content.includes("visibleTiles.map"),
      "Must map over visible modules/tiles",
    );
    assert.ok(
      content.includes("aria-current"),
      "Must mark active module with aria-current",
    );
  });

  it("uses ResponsiveSheet with desktop modal and mobile full variant", () => {
    assert.ok(
      content.includes("ResponsiveSheet"),
      "Must use ResponsiveSheet component",
    );
    assert.ok(
      content.includes('variant={isDesktop ? "modal" : "full"}'),
      "Must switch variant based on desktop breakpoint",
    );
  });

  it("renders search input with autoFocus on desktop only", () => {
    assert.ok(content.includes("SearchInput"), "Must render SearchInput");
    assert.ok(
      content.includes("autoFocus={isDesktop}"),
      "Must autoFocus search input on desktop only",
    );
  });
});

describe("ModuleLauncher tile building and filtering logic", () => {
  const sampleModules = [
    { manifest: inventory, sections: inventory.sections },
    { manifest: finance, sections: finance.sections },
  ];

  const sampleOrg = {
    manifest: org,
    sections: org.sections,
  };

  const t = (key: MessageKey) => messages.fa[key] ?? key;

  it("renders tiles for workspace and each permitted module", () => {
    const tiles = buildLauncherTiles({
      currentModule: inventory,
      modules: sampleModules,
      organization: sampleOrg,
      t,
    });

    assert.equal(tiles.length, 4);
    assert.equal(tiles[0]?.href, "/");
    assert.equal(tiles[0]?.icon, "home");
    assert.equal(tiles[1]?.href, inventory.sections[0]?.path);
    assert.equal(tiles[2]?.href, finance.sections[0]?.path);
    assert.equal(tiles[3]?.href, org.sections[0]?.path);
  });

  it("marks active module with active: true", () => {
    const tiles = buildLauncherTiles({
      currentModule: inventory,
      modules: sampleModules,
      t,
    });

    const activeTile = tiles.find((tile) => tile.active);
    assert.ok(activeTile);
    assert.equal(activeTile?.key, inventory.key);
  });

  it("marks workspace active when currentModule is null", () => {
    const tiles = buildLauncherTiles({
      currentModule: null,
      modules: sampleModules,
      t,
    });

    const workspaceTile = tiles.find((tile) => tile.key === "workspace");
    assert.ok(workspaceTile);
    assert.equal(workspaceTile?.active, true);
  });

  it("filters tiles by search query", () => {
    const tiles = buildLauncherTiles({
      currentModule: null,
      modules: sampleModules,
      organization: sampleOrg,
      t,
    });

    const filtered = filterLauncherTiles(tiles, t(inventory.labelKey));
    assert.equal(filtered.length, 1);
    assert.equal(filtered[0]?.key, inventory.key);

    const empty = filterLauncherTiles(tiles, "nonexistent-query-xyz");
    assert.equal(empty.length, 0);
  });
});
