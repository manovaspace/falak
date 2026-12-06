import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

function read(relPath: string) {
  return fs.readFileSync(path.resolve(__dirname, relPath), "utf-8");
}

// The kit list page owns the sticky toolbar, the header add button (lg and up)
// and the FloatingActionButton (below lg). Falak pages pass addAction to
// AppListPage, which renders the kit ListPage.
function kitListPage() {
  return fs.readFileSync(
    path.resolve(
      __dirname,
      "../../node_modules/@manovaspace/ui/dist/composed/page-templates/list-page.js",
    ),
    "utf-8",
  );
}

const addActionPages = [
  "../features/finance/expenses/ExpensesPage.tsx",
  "../features/inventory/InventoryPage.tsx",
  "../features/org/members/MembersPage.tsx",
  "../features/org/settings/RolesPage.tsx",
  "../features/inventory/CatalogPage.tsx",
];

describe("Single create action and ListToolbar order", () => {
  it("InventoryToolbar contains no Button import and no addItem", () => {
    const source = read("../features/inventory/InventoryToolbar.tsx");
    assert.ok(
      !source.includes("import { Button"),
      "InventoryToolbar must not import Button",
    );
    assert.ok(
      !source.includes("onAddItem"),
      "InventoryToolbar must not receive or render onAddItem",
    );
    assert.ok(
      !source.includes("addItem"),
      "InventoryToolbar must not reference addItem",
    );
  });

  it("ListToolbar DOM order is filter · search · sort by default, sort · search · filter when framed", () => {
    const source = read("./ListToolbar.tsx");
    const searchIdx = source.indexOf("<EntitySearchField");
    assert.ok(searchIdx >= 0, "search must be rendered");

    const defaultFilterIdx = source.indexOf(
      "{!framed && filter && filterButton}",
    );
    const defaultSortIdx = source.indexOf("{!framed && sort && sortButton}");
    assert.ok(defaultFilterIdx >= 0, "default filter must be rendered");
    assert.ok(defaultSortIdx >= 0, "default sort must be rendered");
    assert.ok(
      defaultFilterIdx < searchIdx,
      `Filter (at ${defaultFilterIdx}) must come before Search (at ${searchIdx}) in DOM order`,
    );
    assert.ok(
      searchIdx < defaultSortIdx,
      `Search (at ${searchIdx}) must come before Sort (at ${defaultSortIdx}) in DOM order`,
    );

    const framedSortIdx = source.indexOf("{framed && sort && sortButton}");
    const framedFilterIdx = source.indexOf(
      "{framed && filter && filterButton}",
    );
    assert.ok(framedSortIdx >= 0, "framed sort must be rendered");
    assert.ok(framedFilterIdx >= 0, "framed filter must be rendered");
    assert.ok(
      framedSortIdx < searchIdx,
      `Framed sort (at ${framedSortIdx}) must come before Search (at ${searchIdx}) in DOM order`,
    );
    assert.ok(
      searchIdx < framedFilterIdx,
      `Search (at ${searchIdx}) must come before framed filter (at ${framedFilterIdx}) in DOM order`,
    );
  });

  it("Audit filter sheet carries only the action filter, not the search text", () => {
    const source = read("../features/org/settings/AuditPage.tsx");
    assert.ok(
      !source.includes("query.trim()"),
      "Audit filter must exclude search query text",
    );
    assert.ok(
      source.includes("value: action,") && source.includes('allValue: ""'),
      "Audit filter value must be only the action filter",
    );
    assert.ok(
      !source.includes("pills={{"),
      "Audit must not render the inline pill row",
    );
  });

  it("each add-capable list page passes one addAction to AppListPage and renders no page-level FloatingActionButton", () => {
    for (const page of addActionPages) {
      const source = read(page);
      assert.ok(
        source.includes("<AppListPage"),
        `${page} must render through AppListPage`,
      );
      assert.equal(
        source.split("addAction={").length - 1,
        1,
        `${page} must pass exactly one addAction`,
      );
      assert.equal(
        source.split("<FloatingActionButton").length - 1,
        0,
        `${page} must not render a page-level FloatingActionButton; the kit renders it from addAction`,
      );
    }
  });

  it("the kit list page shows the header add button from lg up and the FloatingActionButton below lg", () => {
    const kit = kitListPage();
    assert.ok(
      kit.includes("hidden min-h-11 lg:inline-flex"),
      "The kit header add button must be hidden below lg and 44px tall",
    );
    assert.ok(
      kit.includes('className: "lg:hidden"'),
      "The kit FloatingActionButton must be hidden from lg up",
    );
  });

  it("the kit list page pins the toolbar with stickyToolbar for every AppListPage", () => {
    const appListPage = read("./page/AppListPage.tsx");
    assert.ok(
      appListPage.includes("<ListPage") &&
        appListPage.includes("addAction={addAction}"),
      "AppListPage must forward addAction to the kit ListPage",
    );
    assert.ok(
      kitListPage().includes("stickyToolbar: true"),
      "The kit ListPage must pin its toolbar with stickyToolbar",
    );
  });

  it("each list page exposes exactly one add control in primaryAction", () => {
    const inventory = read("../features/inventory/InventoryPage.tsx");
    const expenses = read("../features/finance/expenses/ExpensesPage.tsx");
    const members = read("../features/org/members/MembersPage.tsx");
    const roles = read("../features/org/settings/RolesPage.tsx");
    const staff = read("../features/people/StaffPage.tsx");

    // Each page passes its add control as addAction on AppListPage; the kit
    // renders the header button (lg and up) or the FloatingActionButton (below lg).
    assert.ok(
      inventory.includes("<AppListPage") && inventory.includes("addAction={"),
      "Inventory primaryAction must be the AppListPage addAction",
    );
    assert.ok(
      expenses.includes("<AppListPage") && expenses.includes("addAction={"),
      "Expenses primaryAction must be the AppListPage addAction",
    );
    assert.ok(
      members.includes("<AppListPage") && members.includes("addAction={"),
      "Members primaryAction must be the AppListPage addAction",
    );
    assert.ok(
      roles.includes("<AppListPage") && roles.includes("addAction={"),
      "Roles primaryAction must be the AppListPage addAction",
    );
    assert.ok(
      staff.includes("<AppListPage") && staff.includes("addAction={{"),
      "Staff primaryAction must be the AppListPage addAction",
    );
  });
});
