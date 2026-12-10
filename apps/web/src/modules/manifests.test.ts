import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { ACCESS_PERMISSIONS, pathWithin } from "../lib/access";
import { messages } from "../lib/i18n";
import { MODULE_NAMES } from "../lib/modules";
import { MODULE_REGISTRY } from "./registry";

const allSections = MODULE_REGISTRY.flatMap((manifest) =>
  manifest.sections.map((section) => ({ manifest, section })),
);

describe("module manifests", () => {
  it("lists the modules in catalog order", () => {
    assert.deepEqual(
      MODULE_REGISTRY.map((manifest) => manifest.key),
      ["inventory", "finance", "sales", "people", "assets", "org"],
    );
  });

  it("ties each entitlement to a product module the session can report", () => {
    for (const manifest of MODULE_REGISTRY) {
      if (manifest.entitlement === null) {
        assert.equal(manifest.key, "org");
        continue;
      }
      assert.ok(
        (MODULE_NAMES as readonly string[]).includes(manifest.entitlement),
        `${manifest.key} entitlement must be a session module`,
      );
    }
  });

  it("keeps section paths unique across every module", () => {
    const paths = allSections.map(({ section }) => section.path);
    assert.equal(new Set(paths).size, paths.length, paths.join(", "));
  });

  it("keeps section keys unique inside each module", () => {
    for (const manifest of MODULE_REGISTRY) {
      const keys = manifest.sections.map((section) => section.key);
      assert.equal(new Set(keys).size, keys.length, manifest.key);
    }
  });

  it("places every section under its module's base path", () => {
    for (const { manifest, section } of allSections) {
      assert.ok(
        pathWithin(section.path, manifest.basePath),
        `${section.path} must sit under ${manifest.basePath}`,
      );
      if (section.scope) {
        assert.ok(pathWithin(section.path, section.scope));
      }
    }
  });

  it("uses only permission names the access layer knows", () => {
    for (const { section } of allSections) {
      if (section.permission === null) continue;
      assert.ok(
        (ACCESS_PERMISSIONS as readonly string[]).includes(section.permission),
        `${section.path} uses unknown permission ${section.permission}`,
      );
    }
  });

  it("gives every label and description copy in Persian and English", () => {
    const keys = [
      ...MODULE_REGISTRY.flatMap((manifest) => [
        manifest.labelKey,
        manifest.descriptionKey,
      ]),
      ...allSections.map(({ section }) => section.labelKey),
    ];
    for (const key of keys) {
      assert.equal(typeof messages.fa[key], "string", `fa ${key}`);
      assert.equal(typeof messages.en[key], "string", `en ${key}`);
    }
  });

  it("opens the product modules at an overview page when they have one", () => {
    for (const manifest of MODULE_REGISTRY) {
      if (manifest.entitlement === null) continue;
      const overview = manifest.sections.find(
        (section) => section.key === "overview",
      );
      assert.equal(overview?.path, manifest.basePath, manifest.key);
    }
  });

  it("allows at most 5 pinned sections per module with unique positive integers (1..5)", () => {
    for (const manifest of MODULE_REGISTRY) {
      const pinnedSections = manifest.sections.filter(
        (section) => section.pinned !== undefined,
      );
      assert.ok(
        pinnedSections.length <= 5,
        `${manifest.key} has ${pinnedSections.length} pinned sections (must be <= 5)`,
      );
      const slots = pinnedSections.map((section) => section.pinned as number);
      assert.equal(
        new Set(slots).size,
        slots.length,
        `${manifest.key} has duplicate pinned slot numbers: ${slots.join(", ")}`,
      );
      for (const slot of slots) {
        assert.ok(
          Number.isInteger(slot) && slot >= 1 && slot <= 5,
          `${manifest.key} pinned slot must be an integer between 1 and 5, got ${slot}`,
        );
      }
    }
  });

  it("ensures pinned sections are not hidden", () => {
    for (const { manifest, section } of allSections) {
      if (section.pinned !== undefined) {
        assert.notEqual(
          section.hidden,
          true,
          `${manifest.key}.${section.key} is pinned but marked hidden`,
        );
      }
    }
  });

  it("ensures the inventory locations section is not hidden", () => {
    const inventory = MODULE_REGISTRY.find((m) => m.key === "inventory");
    assert.ok(inventory, "inventory manifest must exist");
    const locations = inventory.sections.find((s) => s.key === "locations");
    assert.ok(locations, "inventory locations section must exist");
    assert.notEqual(
      locations.hidden,
      true,
      "inventory locations section must not be hidden",
    );
  });
});
