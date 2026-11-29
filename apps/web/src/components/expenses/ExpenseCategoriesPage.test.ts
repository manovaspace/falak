import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

function read(relPath: string) {
  return fs.readFileSync(path.resolve(__dirname, relPath), "utf-8");
}

describe("ExpenseCategoriesPage and ExpenseCategoryDialog", () => {
  it("ExpenseCategoriesPage renders the catalog with AppListPage, its search and filters props and a RowList", () => {
    const source = read("./ExpenseCategoriesPage.tsx");
    assert.ok(source.includes("AppListPage"), "must use the AppListPage shell");
    assert.equal(
      source.includes("EntityBrowser"),
      false,
      "must not render its own EntityBrowser",
    );
    assert.equal(
      source.includes("<ListToolbar"),
      false,
      "must not render the old ListToolbar",
    );
    assert.ok(
      source.includes("search={{") && source.includes("filters={{"),
      "search and filters must be passed as AppListPage props",
    );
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
      source.includes("useExpenseCategoriesAdmin"),
      "must use useExpenseCategoriesAdmin",
    );
    assert.ok(source.includes("ExpenseCategoryDialog"), "must render dialog");
  });

  it("ExpenseCategoriesPage rows are links to the category detail page, with no eye or edit buttons", () => {
    const source = read("./ExpenseCategoriesPage.tsx");
    assert.ok(source.includes("chevron"), "row must show a chevron");
    assert.ok(source.includes("asChild"), "row must render its Link as child");
    assert.ok(
      source.includes("/finance/categories/"),
      "row must link to the category detail route",
    );
    assert.ok(source.includes("Link"), "row must use next/link");
    assert.equal(
      source.includes("eye-off"),
      false,
      "list must not carry the eye toggle button",
    );
    assert.equal(
      source.includes('name="edit"'),
      false,
      "list must not carry the edit icon button",
    );
    assert.equal(
      source.includes("setExpenseCategoryActive"),
      false,
      "toggling moved to the detail page",
    );
    assert.equal(
      source.includes("actionError"),
      false,
      "list has no action error state",
    );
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
      source.includes("addAction={{"),
      "the add action must be the AppListPage addAction (header button, floating button below lg)",
    );
    assert.equal(
      source.includes("FloatingActionButton"),
      false,
      "the page must not render its own FloatingActionButton next to addAction",
    );
    assert.equal(
      source.includes('size="sm"'),
      false,
      'icon buttons must not use size="sm" (below 44px)',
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

  it("ExpenseCategoryDetailPage edits, toggles and lists expenses through the authenticated data layer", () => {
    const source = read("./ExpenseCategoryDetailPage.tsx");
    assert.ok(
      source.includes("saveExpenseCategory"),
      "must save through the authenticated data layer",
    );
    assert.ok(
      source.includes("setExpenseCategoryActive"),
      "must toggle active through the authenticated data layer",
    );
    assert.ok(
      source.includes("deactivateConfirmTitle"),
      "deactivating must ask for confirmation",
    );
    assert.ok(
      source.includes('role="alert"'),
      "write failures must show an alert",
    );
    assert.ok(
      source.includes("category_id"),
      "expenses section must filter the list by category_id",
    );
    assert.ok(
      source.includes("ExpenseRow"),
      "expenses section must render the shared ExpenseRow",
    );
    assert.ok(
      source.includes("useShellTitle"),
      "detail page must set the shell title",
    );
    assert.ok(
      source.includes('"finance.entries.read"'),
      "expenses section must be gated on finance.entries.read",
    );
    assert.equal(source.includes(" style="), false, "no inline styles");
  });

  it("the category detail route page exists and renders ExpenseCategoryDetailPage in Suspense", () => {
    const routePath = path.resolve(
      __dirname,
      "../../app/(ops)/finance/categories/[id]/page.tsx",
    );
    assert.ok(fs.existsSync(routePath), "detail route page must exist");
    const source = fs.readFileSync(routePath, "utf-8");
    assert.ok(source.includes("ExpenseCategoryDetailPage"));
    assert.ok(source.includes("Suspense"));
    assert.ok(source.includes("useParams"));
  });

  it("Finance manifest contains categories admin section", () => {
    const source = fs.readFileSync(
      path.resolve(__dirname, "../../modules/finance/manifest.ts"),
      "utf-8",
    );
    assert.ok(source.includes('path: "/finance/categories"'));
    assert.ok(source.includes('permission: "finance.categories.manage"'));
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
