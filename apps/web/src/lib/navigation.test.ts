import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { breadcrumbsFor, locatePage, pageLabelKey } from "./navigation";

describe("page titles", () => {
  it("names All Modules, Me and each module overview", () => {
    assert.equal(pageLabelKey("/"), "allModules");
    assert.equal(pageLabelKey("/me"), "me");
    assert.equal(pageLabelKey("/inventory"), "orgModuleInventory");
    assert.equal(pageLabelKey("/people"), "orgModulePeople");
  });

  it("takes the section label for section and nested pages", () => {
    assert.equal(pageLabelKey("/inventory/items"), "items");
    assert.equal(pageLabelKey("/inventory/history/abc"), "history");
    assert.equal(pageLabelKey("/inventory/catalog/locations"), "catalog");
    assert.equal(pageLabelKey("/people/staff/abc"), "sectionStaff");
    assert.equal(pageLabelKey("/org"), "orgTitle");
    assert.equal(pageLabelKey("/org/members"), "sectionMembers");
    assert.equal(pageLabelKey("/org/mcp"), "sectionMcp");
  });

  it("falls back to the product name for unknown routes", () => {
    assert.equal(pageLabelKey("/unknown"), "appName");
  });
});

describe("breadcrumbs", () => {
  it("shows the module and section trail below a nested page", () => {
    assert.deepEqual(breadcrumbsFor("/inventory/history/abc"), [
      { labelKey: "orgModuleInventory", href: "/inventory" },
      { labelKey: "history", href: "/inventory/history" },
    ]);
    assert.deepEqual(breadcrumbsFor("/people/staff/abc"), [
      { labelKey: "orgModulePeople", href: "/people" },
      { labelKey: "sectionStaff", href: "/people/staff" },
    ]);
  });

  it("shows no trail on section pages, overviews and the Workspace", () => {
    assert.equal(breadcrumbsFor("/inventory/items"), null);
    assert.equal(breadcrumbsFor("/inventory"), null);
    assert.equal(breadcrumbsFor("/"), null);
  });

  it("links the org overview in the trail", () => {
    assert.deepEqual(breadcrumbsFor("/org/members/abc"), [
      { labelKey: "orgTitle", href: "/org" },
      { labelKey: "sectionMembers", href: "/org/members" },
    ]);
  });
});

describe("page location", () => {
  it("matches the module and the longest section, including catalog kinds", () => {
    const location = locatePage("/inventory/catalog/reasons");
    assert.equal(location.module?.key, "inventory");
    assert.equal(location.section?.key, "catalog");
    assert.equal(location.nested, false);
  });
});
