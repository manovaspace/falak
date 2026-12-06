import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import { navigationFor } from "../../../lib/access";
import {
  categoryName,
  type ExpenseCategory,
} from "../../../lib/data/expense-categories";
import { operationsForRole } from "../../../lib/operations";

const adminPermissions = new Set([
  "inventory.catalog.manage",
  "inventory.balance.read",
  "finance.entries.read",
  "finance.categories.manage",
  "users.staff.manage",
  "reports.read",
]);
const staffPermissions = new Set([
  "inventory.catalog.read",
  "inventory.write",
  "movements.read.own",
]);

describe("Expenses Subsystem", () => {
  it("resolves category names localized or falls back to id", () => {
    const categories: ExpenseCategory[] = [
      {
        id: "cat-1",
        parent_id: null,
        depth: 1,
        nature: "cost_of_sales",
        nature_locked: false,
        slug: "ingredients",
        name_fa: "مواد اولیه",
        name_en: "Ingredients",
        standard_category_code: "ingredients",
        field_toggles: {
          counterparty: "optional",
          person: "optional",
          site: "optional",
          item_lines: "optional",
          attachment: "optional",
          period: "optional",
        },
        sort_order: 1,
        is_active: true,
      },
    ];
    assert.equal(categoryName(categories, "cat-1", "fa"), "مواد اولیه");
    assert.equal(categoryName(categories, "cat-1", "en"), "Ingredients");
    assert.equal(categoryName(categories, "missing-id", "fa"), "missing-id");
  });

  it("configures operations menu based on user role", () => {
    const adminOps = operationsForRole("admin");
    assert.deepEqual(adminOps, [
      "receive",
      "transfer",
      "consume",
      "waste",
      "adjust",
      "expense",
    ]);

    const devOps = operationsForRole("developer");
    assert.deepEqual(devOps, [
      "receive",
      "transfer",
      "consume",
      "waste",
      "adjust",
      "expense",
    ]);

    const staffOps = operationsForRole("staff");
    assert.deepEqual(staffOps, ["receive", "transfer", "consume", "waste"]);
    assert.equal(staffOps.includes("expense"), false);
    assert.equal(staffOps.includes("adjust"), false);
  });

  it("shows the finance module with expenses to admin and hides it from staff", () => {
    const enabled = new Set(["inventory", "finance"]);
    const financeFor = (permissions: ReadonlySet<string>) =>
      navigationFor(permissions, enabled).modules.find(
        (group) => group.manifest.key === "finance",
      );

    const adminFinance = financeFor(new Set(adminPermissions));
    assert.equal(
      adminFinance?.sections.some((section) => section.key === "expenses"),
      true,
    );
    assert.equal(
      adminFinance?.sections.some((section) => section.key === "categories"),
      true,
    );

    const readOnlyFinance = financeFor(new Set(["finance.entries.read"]));
    assert.equal(
      readOnlyFinance?.sections.some((section) => section.key === "expenses"),
      true,
    );
    assert.equal(
      readOnlyFinance?.sections.some((section) => section.key === "categories"),
      false,
    );
    assert.equal(financeFor(new Set(staffPermissions)), undefined);
  });

  it("filters expenses through the filter sheet and removable chips, not inline pills", () => {
    const toolbar = fs.readFileSync(
      path.resolve(__dirname, "./ExpensesToolbar.tsx"),
      "utf-8",
    );
    assert.ok(
      toolbar.includes("filters: {"),
      "toolbar must open a filter sheet",
    );
    assert.ok(/^\s+chips,$/m.test(toolbar), "toolbar must show filter chips");
    assert.ok(
      !toolbar.includes("pills"),
      "toolbar must not render the always-visible pill row",
    );
    assert.ok(
      !toolbar.includes("variant="),
      "toolbar must not pick a variant; AppListPage frames the controls",
    );
    assert.ok(
      toolbar.includes("searchExpensesCount"),
      "search placeholder must carry the count",
    );
    const page = fs.readFileSync(
      path.resolve(__dirname, "./ExpensesPage.tsx"),
      "utf-8",
    );
    assert.ok(
      !/\bcount=\{/.test(page),
      "the count must not sit in the page header; it lives in the search placeholder",
    );
  });

  it("renders the expenses list through AppListPage, which renders the kit ListPage that pins the toolbar", () => {
    const page = fs.readFileSync(
      path.resolve(__dirname, "./ExpensesPage.tsx"),
      "utf-8",
    );
    assert.ok(
      page.includes("<AppListPage"),
      "ExpensesPage must render through AppListPage, which pins the toolbar",
    );
    assert.equal(
      page.includes("./page/ListPage"),
      false,
      "ExpensesPage must not import the local ListPage shell",
    );
    const appListPage = fs.readFileSync(
      path.resolve(__dirname, "../../../components/page/AppListPage.tsx"),
      "utf-8",
    );
    assert.ok(
      appListPage.includes('from "@manovaspace/ui/experimental"'),
      "AppListPage must render the kit ListPage",
    );
  });
});
