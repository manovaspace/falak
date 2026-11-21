import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

function read(relPath: string) {
  return fs.readFileSync(path.resolve(__dirname, relPath), "utf-8");
}

describe("ExpenseCategoriesPage and ExpenseCategoryDialog", () => {
  it("ExpenseCategoriesPage renders the catalog with ListPage, ListToolbar and a RowList", () => {
    const source = read("./ExpenseCategoriesPage.tsx");
    assert.ok(source.includes("ListPage"), "must use the ListPage shell");
    assert.equal(
      source.includes("EntityBrowser"),
      false,
      "must not render its own EntityBrowser",
    );
    assert.ok(source.includes("ListToolbar"), "must use the search toolbar");
    assert.ok(source.includes("RowList"), "must import and use RowList");
    assert.ok(
      source.includes("normalizeSearchText"),
      "search must use the app's search normaliser",
    );
    assert.ok(
      source.includes("searchCategories") && source.includes("noResults"),
      "search placeholder and no-results state must use existing i18n keys",
    );
    assert.ok(source.includes("Badge"), "must use Badge");
    assert.ok(
      source.includes("setExpenseCategoryActive"),
      "must toggle through the authenticated data layer",
    );
    assert.ok(
      source.includes("useExpenseCategoriesAdmin"),
      "must use useExpenseCategoriesAdmin",
    );
    assert.ok(
      source.includes("editExpenseCategory"),
      "must have aria-label for edit button",
    );
    assert.ok(
      source.includes("deactivateCategory"),
      "must have aria-label for toggle button",
    );
    assert.ok(
      source.includes("actionError"),
      "toggleActive must set actionError on failure",
    );
    assert.ok(source.includes("ExpenseCategoryDialog"), "must render dialog");
  });

  it("ExpenseCategoriesPage follows the list-page pattern: status filter sheet, count placeholder and skeleton loading", () => {
    const source = read("./ExpenseCategoriesPage.tsx");
    assert.ok(
      source.includes("singleField") && source.includes("fields: ["),
      "status filter must be a singleField row passed through the fields prop of the filter sheet",
    );
    assert.ok(
      source.includes("searchCategoriesCount"),
      "placeholder must carry the filtered count via searchCategoriesCount",
    );
    assert.ok(
      source.includes("onClearChips"),
      "active status filter must be removable through onClearChips",
    );
    assert.equal(
      source.includes("isLoading ? null"),
      false,
      "loading must render a skeleton, not nothing",
    );
  });

  it("i18n has searchCategoriesCount in both locales and no expenseCategoriesEmpty", () => {
    const source = read("../../lib/i18n.tsx");
    assert.equal(
      source.includes("expenseCategoriesEmpty"),
      false,
      "unused key expenseCategoriesEmpty must be deleted",
    );
    assert.equal(
      source.split("searchCategoriesCount").length - 1,
      2,
      "searchCategoriesCount must exist in both fa and en maps",
    );
  });

  it("ExpenseCategoriesPage has no table markup and follows the mobile-first catalog pattern", () => {
    const source = read("./ExpenseCategoriesPage.tsx");
    assert.equal(source.includes("<Table"), false, "must not render a table");
    assert.equal(source.includes("TableHeader"), false, "no TableHeader");
    assert.equal(source.includes("TableRow"), false, "no TableRow");
    assert.equal(source.includes("TableCell"), false, "no TableCell");
    assert.ok(
      source.includes("FloatingActionButton"),
      "mobile add action must be the FloatingActionButton",
    );
    assert.equal(
      source.includes('size="sm"'),
      false,
      'icon buttons must not use size="sm" (below 44px)',
    );
    assert.ok(
      source.includes('size="icon"') && source.includes('className="size-11"'),
      "icon buttons must be 44px (size-11)",
    );
  });

  it("ExpenseCategoryDialog wraps form in ResponsiveSheet with text fields, actions, and conflict handling", () => {
    const source = read("./ExpenseCategoryDialog.tsx");
    assert.ok(source.includes("ResponsiveSheet"), "must use ResponsiveSheet");
    assert.ok(
      source.includes("<form"),
      "must wrap content in form for keyboard submission",
    );
    assert.ok(source.includes("TextField"), "must use TextField");
    assert.ok(
      source.includes("saveExpenseCategory"),
      "must save through the authenticated data layer",
    );
    assert.equal(
      /from "@falak\/core\/api\/generated";/.test(
        source.replace(/import type [^;]+;/g, ""),
      ),
      false,
      "must not call the generated SDK directly: its global client sends no token",
    );
    assert.ok(source.includes("Spinner"), "must render Spinner during save");
    assert.ok(
      source.includes("categoryConflictError"),
      "must handle 409 conflict and display categoryConflictError",
    );
  });

  it("Finance manifest contains categories admin section", () => {
    const source = fs.readFileSync(
      path.resolve(__dirname, "../../modules/finance/manifest.ts"),
      "utf-8",
    );
    assert.ok(source.includes('path: "/finance/categories"'));
    assert.ok(source.includes('permission: "expenses.categories.manage"'));
    assert.ok(source.includes('icon: "list"'));
  });

  it("Route page wraps categories page in Suspense with ListPageSkeleton", () => {
    const source = fs.readFileSync(
      path.resolve(__dirname, "../../app/(ops)/finance/categories/page.tsx"),
      "utf-8",
    );
    assert.ok(source.includes("ListPageSkeleton"));
    assert.ok(source.includes("ExpenseCategoriesPage"));
    assert.ok(source.includes("Suspense"));
  });
});
