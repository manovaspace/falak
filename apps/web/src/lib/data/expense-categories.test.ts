import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { OpsApiClient, OpsApiError } from "@falak/core/api/client";
import {
  categoryName,
  EXPENSE_CATEGORIES_QUERY_KEY,
  type ExpenseCategory,
  isCategoryConflict,
} from "./expense-categories";

describe("expense-categories data module", () => {
  it("defines standard query key", () => {
    assert.deepEqual(EXPENSE_CATEGORIES_QUERY_KEY, ["expense-categories"]);
  });

  it("defines admin query key", () => {
    assert.deepEqual(
      [...EXPENSE_CATEGORIES_QUERY_KEY, "all"],
      ["expense-categories", "all"],
    );
  });

  it("resolves category names localized or falls back to id", () => {
    const field_toggles: ExpenseCategory["field_toggles"] = {
      counterparty: "optional",
      person: "optional",
      site: "optional",
      item_lines: "optional",
      attachment: "optional",
      period: "optional",
    };
    const categories: ExpenseCategory[] = [
      {
        id: "c1",
        parent_id: null,
        depth: 1,
        nature: "cost_of_sales",
        slug: "ingredients",
        name_fa: "مواد اولیه",
        name_en: "Ingredients",
        standard_category_code: "ingredients",
        field_toggles,
        sort_order: 1,
        is_active: true,
      },
      {
        id: "c2",
        parent_id: null,
        depth: 1,
        nature: "cost_of_sales",
        slug: "produce",
        name_fa: "میوه و سبزیجات",
        name_en: "Produce",
        standard_category_code: "produce",
        field_toggles,
        sort_order: 2,
        is_active: true,
      },
    ];

    assert.equal(categoryName(categories, "c1", "fa"), "مواد اولیه");
    assert.equal(categoryName(categories, "c1", "en"), "Ingredients");
    assert.equal(categoryName(categories, "c2", "fa"), "میوه و سبزیجات");
    assert.equal(categoryName(categories, "c2", "en"), "Produce");
    assert.equal(categoryName(categories, "unknown", "fa"), "unknown");
    assert.equal(categoryName(categories, "unknown", "en"), "unknown");
  });

  it("treats only the expense_category_exists code as a category conflict", () => {
    assert.equal(
      isCategoryConflict(
        new OpsApiError("x", 409, undefined, "expense_category_exists"),
      ),
      true,
    );
    assert.equal(isCategoryConflict(new OpsApiError("x", 409)), false);
    assert.equal(
      isCategoryConflict(
        new OpsApiError("x", 500, undefined, "internal_error"),
      ),
      false,
    );
    assert.equal(isCategoryConflict(new Error("conflict")), false);
  });

  it("lists categories with include_inactive through the authenticated adapter", async () => {
    const calls: Array<{ path: string; init?: RequestInit }> = [];
    const api = new OpsApiClient(async (path, init) => {
      calls.push({ path, init });
      return new Response("[]", {
        status: 200,
        headers: { "Content-Type": "application/json" },
      });
    });

    const result = await api.listExpenseCategories({ include_inactive: true });

    assert.deepEqual(result, []);
    assert.equal(calls.length, 1);
    assert.equal(calls[0]?.path, "/expense-categories?include_inactive=true");
    assert.equal(calls[0]?.init?.method, "GET");
  });
});
