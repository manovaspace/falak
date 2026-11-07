import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { orgPickerRequired, parseOrgDirectory, resolveActiveOrg } from "./orgs";

const ONLY = { id: "org-a", name: "Anabi" };
const ORGS = [ONLY, { id: "org-b", name: "Saffron" }];

describe("organization directory", () => {
  it("reads a bare array", () => {
    assert.deepEqual(parseOrgDirectory(ORGS), {
      orgs: ORGS,
      activeOrgId: null,
    });
  });

  it("reads a wrapped list and the active organization", () => {
    assert.deepEqual(
      parseOrgDirectory({ orgs: ORGS, active_org_id: "org-b" }),
      { orgs: ORGS, activeOrgId: "org-b" },
    );
  });

  it("drops entries without an id and falls back to the id as the name", () => {
    const parsed = parseOrgDirectory([
      { id: "org-a" },
      { name: "no id" },
      { org_id: "org-b", display_name: "  Saffron  " },
    ]);
    assert.deepEqual(parsed.orgs, [
      { id: "org-a", name: "org-a" },
      { id: "org-b", name: "Saffron" },
    ]);
  });

  it("treats an unknown response as no organizations", () => {
    assert.deepEqual(parseOrgDirectory(null), {
      orgs: [],
      activeOrgId: null,
    });
    assert.deepEqual(parseOrgDirectory({ unexpected: true }), {
      orgs: [],
      activeOrgId: null,
    });
  });
});

describe("active organization", () => {
  it("prefers the organization the token is scoped to", () => {
    assert.equal(resolveActiveOrg(ORGS, "org-b", "org-a")?.id, "org-b");
  });

  it("falls back to the remembered choice", () => {
    assert.equal(resolveActiveOrg(ORGS, null, "org-b")?.id, "org-b");
  });

  it("ignores a remembered organization the account left", () => {
    assert.equal(resolveActiveOrg(ORGS, null, "org-gone"), null);
  });

  it("selects the only organization silently", () => {
    assert.equal(resolveActiveOrg([ONLY], null, null)?.id, "org-a");
    assert.equal(resolveActiveOrg([], null, null), null);
  });

  it("requires a picker only for two or more without a choice", () => {
    assert.equal(orgPickerRequired(null, ORGS), true);
    assert.equal(orgPickerRequired(ONLY, ORGS), false);
    assert.equal(orgPickerRequired(null, [ONLY]), false);
    assert.equal(orgPickerRequired(null, []), false);
  });
});

describe("organization slug", () => {
  it("keeps the tenant host label when the gateway sends it", () => {
    const parsed = parseOrgDirectory({
      orgs: [
        { id: "org-a", name: "Anabi", slug: "anabi" },
        { id: "org-b", name: "B" },
      ],
    });
    assert.deepEqual(parsed.orgs, [
      { id: "org-a", name: "Anabi", slug: "anabi" },
      { id: "org-b", name: "B" },
    ]);
  });
});
