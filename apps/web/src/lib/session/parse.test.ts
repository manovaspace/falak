import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { parseSessionBranding, parseSessionOrg, stringOrNull } from "./parse";

describe("stringOrNull", () => {
  it("trims text and maps blank or non-text values to null", () => {
    assert.equal(stringOrNull("  Falak  "), "Falak");
    assert.equal(stringOrNull("   "), null);
    assert.equal(stringOrNull(42), null);
    assert.equal(stringOrNull(undefined), null);
  });
});

describe("parseSessionOrg", () => {
  it("reads the nested org object and falls back to the id as its name", () => {
    assert.deepEqual(parseSessionOrg({ org: { id: "org-1", name: "Nour" } }), {
      id: "org-1",
      name: "Nour",
    });
    assert.deepEqual(parseSessionOrg({ org: { id: "org-2" } }), {
      id: "org-2",
      name: "org-2",
    });
  });

  it("falls back to the flat org_id and org_name fields", () => {
    assert.deepEqual(parseSessionOrg({ org_id: "org-3", org_name: "Sepehr" }), {
      id: "org-3",
      name: "Sepehr",
    });
    assert.deepEqual(parseSessionOrg({ org_id: "org-4" }), {
      id: "org-4",
      name: "org-4",
    });
  });

  it("returns null when the session names no organization", () => {
    assert.equal(parseSessionOrg({}), null);
    assert.equal(parseSessionOrg({ org: { name: "No id" } }), null);
    assert.equal(parseSessionOrg({ org_id: "" }), null);
  });
});

describe("parseSessionBranding blank values", () => {
  it("returns null when every branding field is blank or invalid", () => {
    assert.equal(
      parseSessionBranding({
        display_name: "  ",
        primary: "blue",
        accent: null,
        logo_url: "",
        icon_url: "   ",
      }),
      null,
    );
  });
});
