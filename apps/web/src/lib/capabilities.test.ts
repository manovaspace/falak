import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  type CapabilityManifest,
  can,
  canFor,
  canOf,
  fieldState,
  moduleEnabled,
} from "./capabilities";

const manifest: CapabilityManifest = {
  org_id: "org-1",
  version: "c-8f2a",
  modules: ["finance", "inventory"],
  permissions: {
    "finance.entries.write": {
      scope: "sites",
      sites: ["s-salman"],
      max_amount: 50_000_000,
    },
    "inventory.receive": { scope: "org" },
    "inventory.adjust": { scope: "locations", locations: ["l-1"] },
  },
  fields: {
    "inventory.items.cost": "hidden",
    "parties.national_code": "masked",
    "parties.iban": "editable",
    "parties.card_number": "read_only",
  },
};

describe("can", () => {
  it("grants any permission held at any scope when no site is named", () => {
    assert.equal(can(manifest, "finance.entries.write"), true);
    assert.equal(can(manifest, "inventory.adjust"), true);
    assert.equal(can(manifest, "inventory.receive"), true);
  });

  it("denies a permission the manifest does not list", () => {
    assert.equal(can(manifest, "finance.periods.close"), false);
  });

  it("denies every permission while the manifest is not loaded", () => {
    assert.equal(can(null, "inventory.receive"), false);
    assert.equal(can(undefined, "inventory.receive"), false);
  });

  it("matches a site-scoped grant only for a listed site", () => {
    assert.equal(
      can(manifest, "finance.entries.write", { siteId: "s-salman" }),
      true,
    );
    assert.equal(
      can(manifest, "finance.entries.write", { siteId: "s-other" }),
      false,
    );
    assert.equal(
      can(manifest, "finance.entries.write", { siteId: null }),
      true,
    );
  });

  it("matches an organization-wide grant for any site", () => {
    assert.equal(
      can(manifest, "inventory.receive", { siteId: "s-anything" }),
      true,
    );
  });

  it("does not match a location-only grant against a site", () => {
    assert.equal(
      can(manifest, "inventory.adjust", { siteId: "s-salman" }),
      false,
    );
  });

  it("ignores inherited object keys", () => {
    assert.equal(can(manifest, "constructor"), false);
    assert.equal(can(manifest, "toString"), false);
  });
});

describe("fieldState", () => {
  it("returns the state the manifest names for each field", () => {
    assert.equal(fieldState(manifest, "inventory.items.cost"), "hidden");
    assert.equal(fieldState(manifest, "parties.national_code"), "masked");
    assert.equal(fieldState(manifest, "parties.iban"), "editable");
    assert.equal(fieldState(manifest, "parties.card_number"), "read_only");
  });

  it("returns null for a field the manifest does not name", () => {
    assert.equal(fieldState(manifest, "people.payroll"), null);
    assert.equal(fieldState(null, "parties.iban"), null);
    assert.equal(fieldState(manifest, "constructor"), null);
  });
});

describe("moduleEnabled", () => {
  it("reports the modules the organization has switched on", () => {
    assert.equal(moduleEnabled(manifest, "finance"), true);
    assert.equal(moduleEnabled(manifest, "people"), false);
  });

  it("reports every module as off while the manifest is not loaded", () => {
    assert.equal(moduleEnabled(null, "finance"), false);
  });
});

describe("canFor and canOf", () => {
  it("binds the manifest to a Can check", () => {
    const check = canFor(manifest);
    assert.equal(check("inventory.receive"), true);
    assert.equal(check("inventory.receive", { siteId: "x" }), true);
    assert.equal(canFor(null)("inventory.receive"), false);
  });

  it("builds a Can check over a fixed permission list", () => {
    const check = canOf(["finance.entries.read"]);
    assert.equal(check("finance.entries.read"), true);
    assert.equal(check("finance.entries.write"), false);
  });
});
