import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

function read(relPath: string) {
  return fs.readFileSync(path.resolve(__dirname, relPath), "utf-8");
}

// List pages that render through ListPage keep their shared shell (sticky
// toolbar, header add button) in page/ListPage.tsx, not in the page itself.
function listShell(source: string) {
  return source.includes("<ListPage") ? read("./page/ListPage.tsx") : "";
}

describe("Single create action and ListToolbar order", () => {
  it("InventoryToolbar contains no Button import and no addItem", () => {
    const source = read("./inventory/InventoryToolbar.tsx");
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
    const source = read("./settings/AuditPage.tsx");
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

  it("each of the five add-capable list pages renders one FloatingActionButton below lg", () => {
    const pages = [
      "./ExpensesPage.tsx",
      "./InventoryPage.tsx",
      "./members/MembersPage.tsx",
      "./settings/RolesPage.tsx",
      "./CatalogPage.tsx",
    ];
    for (const page of pages) {
      const source = read(page);
      assert.equal(
        source.split("<FloatingActionButton").length - 1,
        1,
        `${page} must render exactly one FloatingActionButton`,
      );
      assert.ok(
        source.includes('className="lg:hidden"'),
        `${page} must hide the FloatingActionButton from lg up`,
      );
      assert.ok(
        source.includes("hidden lg:inline-flex") ||
          listShell(source).includes("hidden lg:inline-flex"),
        `${page} must keep the header add button for lg and up only`,
      );
    }
  });

  it("pages with an EntityBrowser toolbar pin it with stickyToolbar", () => {
    for (const page of [
      "./ExpensesPage.tsx",
      "./InventoryPage.tsx",
      "./members/MembersPage.tsx",
      "./settings/RolesPage.tsx",
    ]) {
      const source = read(page);
      assert.ok(
        source.includes("stickyToolbar") ||
          listShell(source).includes("stickyToolbar"),
        `${page} must pass stickyToolbar to EntityBrowser`,
      );
    }
  });

  it("each list page exposes exactly one add control in primaryAction", () => {
    const inventory = read("./InventoryPage.tsx");
    const expenses = read("./ExpensesPage.tsx");
    const members = read("./members/MembersPage.tsx");
    const roles = read("./settings/RolesPage.tsx");
    const staff = read("../app/(ops)/people/staff/page.tsx");

    // Inventory: the header add button is the shared PageAddButton (lg and up);
    // below lg the page shows the FloatingActionButton instead.
    assert.ok(
      inventory.includes("<PageAddButton"),
      "Inventory primaryAction must be the shared PageAddButton",
    );
    assert.ok(
      read("./page/ListPage.tsx").includes("hidden lg:inline-flex min-h-11"),
      "PageAddButton must be hidden below lg and 44px tall",
    );

    // Expenses: the header add button is the shared PageAddButton (lg and up)
    assert.ok(
      expenses.includes("<PageAddButton"),
      "Expenses primaryAction must be the shared PageAddButton",
    );

    // Members and Roles: the shared PageAddButton inside ListPage
    assert.ok(
      members.includes("<PageAddButton") && members.includes("<ListPage"),
      "Members primaryAction must be the shared PageAddButton inside ListPage",
    );
    assert.ok(
      roles.includes("<PageAddButton") && roles.includes("<ListPage"),
      "Roles primaryAction must be the shared PageAddButton inside ListPage",
    );

    // People staff: the shared PageAddButton opens the add-employee sheet
    assert.ok(
      staff.includes("<PageAddButton"),
      "Staff primaryAction must be the shared PageAddButton",
    );
  });
});
