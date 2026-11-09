import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  breadcrumbsFor,
  locatePage,
  pageLabelKey,
  parentHref,
} from "./navigation";

describe("page titles", () => {
  it("names the Workspace, Me and each module overview", () => {
    assert.equal(pageLabelKey("/"), "workspace");
    assert.equal(pageLabelKey("/me"), "me");
    assert.equal(pageLabelKey("/inventory"), "orgModuleInventory");
    assert.equal(pageLabelKey("/people"), "orgModulePeople");
  });

  it("takes the section label for section and nested pages", () => {
    assert.equal(pageLabelKey("/inventory/items"), "items");
    assert.equal(pageLabelKey("/inventory/history/abc"), "history");
    assert.equal(pageLabelKey("/inventory/catalog/locations"), "catalog");
    assert.equal(pageLabelKey("/people/staff/abc"), "sectionStaff");
    assert.equal(pageLabelKey("/org/members"), "sectionMembers");
  });

  it("falls back to the product name for unknown routes", () => {
    assert.equal(pageLabelKey("/unknown"), "appName");
  });
});

describe("back navigation", () => {
  it("returns a section page to the module overview", () => {
    assert.equal(parentHref("/inventory/items"), "/inventory");
    assert.equal(parentHref("/inventory/catalog/locations"), "/inventory");
    assert.equal(parentHref("/finance/receipts"), "/finance");
  });

  it("returns a nested page to its section", () => {
    assert.equal(parentHref("/inventory/history/abc"), "/inventory/history");
    assert.equal(parentHref("/inventory/history/items"), "/inventory/history");
    assert.equal(parentHref("/people/staff/abc"), "/people/staff");
  });

  it("returns overviews, organization pages and Me to the Workspace", () => {
    assert.equal(parentHref("/inventory"), "/");
    assert.equal(parentHref("/people"), "/");
    assert.equal(parentHref("/org/members"), "/");
    assert.equal(parentHref("/org/plan"), "/");
    assert.equal(parentHref("/me"), "/");
    assert.equal(parentHref("/"), "/");
  });

  it("returns to the Workspace when the module is switched off", () => {
    assert.equal(parentHref("/inventory/items", false), "/");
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

  it("leaves a module without an overview unlinked in the trail", () => {
    assert.deepEqual(breadcrumbsFor("/org/members/abc"), [
      { labelKey: "orgTitle", href: undefined },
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
