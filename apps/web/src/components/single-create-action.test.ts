import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

function read(relPath: string) {
  return fs.readFileSync(path.resolve(__dirname, relPath), "utf-8");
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

  it("ListToolbar DOM order is filter · search · sort", () => {
    const source = read("./ListToolbar.tsx");
    const filterIdx = source.indexOf("{filter && (");
    const searchIdx = source.indexOf("<EntitySearchField");
    const sortIdx = source.indexOf("{sort && (");

    assert.ok(filterIdx >= 0, "filter must be rendered");
    assert.ok(searchIdx >= 0, "search must be rendered");
    assert.ok(sortIdx >= 0, "sort must be rendered");

    assert.ok(
      filterIdx < searchIdx,
      `Filter (at ${filterIdx}) must come before Search (at ${searchIdx}) in DOM order`,
    );
    assert.ok(
      searchIdx < sortIdx,
      `Search (at ${searchIdx}) must come before Sort (at ${sortIdx}) in DOM order`,
    );
  });

  it("Audit pill group carries only the action filter, not the search text", () => {
    const source = read("./settings/AuditPage.tsx");
    assert.ok(
      !source.includes("query.trim()"),
      "Audit pills must exclude search query text",
    );
    assert.ok(
      source.includes("value: action || null"),
      "Audit action pill value should only be the action filter",
    );
    assert.ok(
      !source.includes("activeCount"),
      "Audit must not pass activeCount once the filter sheet is gone",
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
        source.includes("hidden lg:inline-flex"),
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
      assert.ok(
        read(page).includes("stickyToolbar"),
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

    // Inventory: responsive primaryAction with sr-only label below sm and 44px round
    assert.ok(
      inventory.includes("size-11 rounded-full sm:size-auto sm:rounded-lg"),
      "Inventory primaryAction button must be size-11 rounded-full on mobile and sm:size-auto sm:rounded-lg",
    );
    assert.ok(
      inventory.includes("sr-only sm:not-sr-only"),
      "Inventory primaryAction button label must be sr-only below sm",
    );

    // Expenses: responsive primaryAction with 44px round target
    assert.ok(
      expenses.includes("size-11 rounded-full sm:size-auto sm:rounded-lg"),
      "Expenses primaryAction button must be size-11 rounded-full on mobile",
    );
    assert.ok(
      expenses.includes("sr-only sm:not-sr-only"),
      "Expenses primaryAction button label must be sr-only below sm",
    );

    // Members: responsive primaryAction with plus icon
    assert.ok(
      members.includes("size-11 rounded-full sm:size-auto sm:rounded-lg"),
      "Members primaryAction button must be size-11 rounded-full on mobile",
    );
    assert.ok(
      members.includes('<Icon name="plus"'),
      "Members primaryAction button must have a plus icon",
    );

    // Roles: responsive primaryAction
    assert.ok(
      roles.includes("size-11 rounded-full sm:size-auto sm:rounded-lg"),
      "Roles primaryAction button must be size-11 rounded-full on mobile",
    );
    assert.ok(
      roles.includes("sr-only sm:not-sr-only"),
      "Roles primaryAction button label must be sr-only below sm",
    );

    // People staff: responsive primaryAction that opens the add-employee sheet
    assert.ok(
      staff.includes("size-11 rounded-full sm:size-auto sm:rounded-lg"),
      "Staff primaryAction button must be size-11 rounded-full on mobile",
    );
    assert.ok(
      staff.includes("sr-only sm:not-sr-only"),
      "Staff primaryAction button label must be sr-only below sm",
    );
  });
});
