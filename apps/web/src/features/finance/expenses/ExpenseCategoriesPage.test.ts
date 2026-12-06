import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import { messages } from "../../../lib/i18n/messages";

function read(relPath: string) {
  return fs.readFileSync(path.resolve(__dirname, relPath), "utf-8");
}

describe("ExpenseCategoriesPage, CategoryForm and detail views", () => {
  it("ExpenseCategoriesPage uses AppListPage, RowList, detail sheet and declarative can(permission) gates", () => {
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
    assert.ok(source.includes("Badge"), "must use Badge");
    assert.ok(
      source.includes("useExpenseCategoriesAdmin"),
      "must use useExpenseCategoriesAdmin",
    );
    assert.ok(
      source.includes("ExpenseCategoryDetailSheet"),
      "must render ExpenseCategoryDetailSheet matching the #584 money-accounts pattern",
    );
    assert.ok(
      source.includes("createCan(permissions)") &&
        source.includes('can("finance.categories.manage")'),
      "must gate create action with declarative can('finance.categories.manage')",
    );
    assert.match(
      source,
      /addAction=\{\s*canManage\s*\?\s*\{/,
      "addAction must be gated behind canManage",
    );
    assert.equal(
      source.includes("FloatingActionButton"),
      false,
      "the page must not render its own FloatingActionButton next to addAction",
    );
    assert.equal(source.includes("<Table"), false, "must not render a table");
    assert.equal(source.includes("TableHeader"), false, "no TableHeader");
    assert.equal(source.includes("TableRow"), false, "no TableRow");
    assert.equal(source.includes("TableCell"), false, "no TableCell");
    assert.equal(
      source.includes('size="sm"'),
      false,
      'icon buttons must not use size="sm" (below 44px)',
    );
  });

  it("ExpenseCategoriesPage filters by status and nature in the filter sheet with count placeholder", () => {
    const source = read("./ExpenseCategoriesPage.tsx");
    assert.ok(
      source.includes("singleField") && source.includes("fields: ["),
      "filters must use singleField rows inside the filter sheet",
    );
    assert.ok(
      source.includes("CATEGORY_NATURES"),
      "filter sheet must offer the 10 closed natures",
    );
    assert.ok(
      source.includes("searchCategoriesCount"),
      "placeholder must carry the filtered count via searchCategoriesCount",
    );
    assert.ok(
      source.includes("onClearChips"),
      "active filters must be removable through onClearChips",
    );
    assert.equal(
      source.includes("isLoading ? null"),
      false,
      "loading must render a skeleton, not nothing",
    );
  });

  it("CategoryForm supports 10 closed natures, parent hierarchy, standard mapping, and 6 core-field toggles", () => {
    const source = read("./CategoryForm.tsx");
    assert.ok(
      source.includes("CATEGORY_NATURES"),
      "must render all 10 natures",
    );
    assert.ok(
      source.includes("CORE_FIELD_TOGGLE_KEYS"),
      "must render all 6 core-field toggles",
    );
    assert.ok(
      source.includes("FormSegmentedControl"),
      "toggles must use the kit SegmentedControl through the form binding",
    );
    assert.ok(
      source.includes("eligibleParentsForCategory"),
      "parent selector must enforce depth <= 3 and no cycles",
    );
    assert.ok(
      source.includes("STANDARD_CATEGORY_CODES"),
      "must support standard-category mapping",
    );
    assert.ok(
      source.includes("applyServerErrors") &&
        source.includes("CATEGORY_ERROR_KEYS"),
      "must map API errors including conflict and nature lock",
    );
    assert.equal(
      /from "@falak\/core\/api\/generated";/.test(
        source.replace(/import type [^;]+;/g, ""),
      ),
      false,
      "must not call the generated SDK directly: its global client sends no token",
    );
  });

  it("ExpenseCategoryDetailSheet reuses the #584 detail sheet structure and gates edit, archive, and expenses declaratively", () => {
    const source = read("./ExpenseCategoryDetailSheet.tsx");
    assert.ok(source.includes("ResponsiveSheet"), "must use ResponsiveSheet");
    assert.ok(
      source.includes('variant="full"'),
      "detail sheet must use variant full",
    );
    assert.ok(
      source.includes('can("finance.categories.manage")') &&
        source.includes('can("finance.entries.read")'),
      "must use declarative can(permission) checks for manage and entries read",
    );
    assert.ok(
      source.includes("showsPartyEditPen(view, canManage)"),
      "edit pen must use showsPartyEditPen with canManage",
    );
    assert.ok(
      source.includes("PartyFormFooter"),
      "edit view must reuse PartyFormFooter",
    );
    assert.ok(
      source.includes("CategoryArchiveSection") &&
        read("./CategoryDetailContent.tsx").includes("PartyStatusToggle"),
      "archive/activate must use PartyStatusToggle confirmation flow",
    );
    assert.ok(
      source.includes("PartyFact"),
      "detail view must render facts with PartyFact",
    );
    assert.ok(
      source.includes("CategoryExpenses"),
      "detail sheet must include the expenses-in-category section when permitted",
    );
  });

  it("ExpenseCategoryDetailPage edits, toggles and lists expenses through the shared detail body and data layer", () => {
    const source = read("./ExpenseCategoryDetailPage.tsx");
    assert.ok(
      source.includes("useShellTitle"),
      "detail page must set the shell title",
    );
    assert.ok(
      source.includes('can("finance.categories.manage")') &&
        source.includes('can("finance.entries.read")'),
      "detail page must use declarative can(permission) checks",
    );
    assert.ok(
      source.includes("CategoryForm"),
      "detail page edit mode must reuse CategoryForm",
    );
    assert.ok(
      source.includes("CategoryArchiveSection") &&
        read("./CategoryDetailContent.tsx").includes("PartyStatusToggle"),
      "detail page must reuse PartyStatusToggle for deactivation confirmation",
    );
    const detailContent = read("./CategoryDetailContent.tsx");
    assert.ok(
      source.includes("CategoryExpenses") &&
        detailContent.includes("useCategoryExpensesPage(categoryId, page)") &&
        read("../api/expenses.ts").includes("category_id: categoryId"),
      "expenses section must filter the list by category_id",
    );
    assert.ok(
      detailContent.includes("ExpenseRow"),
      "expenses section must render the shared ExpenseRow",
    );
    assert.equal(source.includes(" style="), false, "no inline styles");
  });

  it("i18n has nature, toggle, standard category, and error copy in both fa and en", () => {
    assert.equal(
      "expenseCategoriesEmpty" in messages.en,
      false,
      "unused key expenseCategoriesEmpty must be deleted",
    );
    for (const key of [
      "searchCategoriesCount",
      "categoryNature",
      "categoryNatureSales",
      "categoryNatureCostOfSales",
      "categoryNatureStaff",
      "categoryNatureOperating",
      "categoryNatureOtherIncome",
      "categoryNatureTax",
      "categoryNatureAssets",
      "categoryNatureOwner",
      "categoryNatureFinancing",
      "categoryNatureHeldForOthers",
      "categoryFieldToggles",
      "categoryToggleCounterparty",
      "categoryTogglePerson",
      "categoryToggleSite",
      "categoryToggleItemLines",
      "categoryToggleAttachment",
      "categoryTogglePeriod",
      "toggleRequired",
      "toggleOptional",
      "toggleHidden",
      "categoryParent",
      "categoryStandardCode",
      "categoryNatureLockedError",
    ]) {
      assert.ok(
        key in messages.fa && key in messages.en,
        `${key} must exist in both fa and en maps`,
      );
    }
  });

  it("the category detail route page exists and renders ExpenseCategoryDetailPage in Suspense", () => {
    const routePath = path.resolve(
      __dirname,
      "../../../app/(ops)/finance/categories/[id]/page.tsx",
    );
    assert.ok(fs.existsSync(routePath), "detail route page must exist");
    const source = fs.readFileSync(routePath, "utf-8");
    assert.ok(source.includes("ExpenseCategoryDetailPage"));
    assert.ok(source.includes("Suspense"));
    assert.ok(source.includes("await params"));
  });

  it("Finance manifest contains categories admin section", () => {
    const source = fs.readFileSync(
      path.resolve(__dirname, "../../../modules/finance/manifest.ts"),
      "utf-8",
    );
    assert.ok(source.includes('path: "/finance/categories"'));
    assert.ok(source.includes('permission: "finance.categories.manage"'));
    assert.ok(source.includes('icon: "list"'));
  });

  it("Route page wraps categories page in Suspense with ListPageSkeleton", () => {
    const source = fs.readFileSync(
      path.resolve(__dirname, "../../../app/(ops)/finance/categories/page.tsx"),
      "utf-8",
    );
    assert.ok(source.includes("ListPageSkeleton"));
    assert.ok(source.includes("ExpenseCategoriesPage"));
    assert.ok(source.includes("Suspense"));
  });
});
