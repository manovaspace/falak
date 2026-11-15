import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { OpsApiClient, OpsApiError } from "@falak/core/api/client";
import {
  categoryName,
  isCategoryConflict,
  RECEIPT_CATEGORIES_QUERY_KEY,
  type ReceiptCategory,
} from "./receipt-categories";

describe("receipt-categories data module", () => {
  it("defines standard query key", () => {
    assert.deepEqual(RECEIPT_CATEGORIES_QUERY_KEY, ["receipt-categories"]);
  });

  it("defines admin query key", () => {
    assert.deepEqual(
      [...RECEIPT_CATEGORIES_QUERY_KEY, "all"],
      ["receipt-categories", "all"],
    );
  });

  it("resolves category names localized or falls back to id", () => {
    const categories: ReceiptCategory[] = [
      {
        id: "c1",
        slug: "ingredients",
        name_fa: "مواد اولیه",
        name_en: "Ingredients",
        sort_order: 1,
        is_active: true,
      },
      {
        id: "c2",
        slug: "produce",
        name_fa: "میوه و سبزیجات",
        name_en: "Produce",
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

  it("treats only the receipt_category_exists code as a category conflict", () => {
    assert.equal(
      isCategoryConflict(
        new OpsApiError("x", 409, undefined, "receipt_category_exists"),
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

    const result = await api.listReceiptCategories({ include_inactive: true });

    assert.deepEqual(result, []);
    assert.equal(calls.length, 1);
    assert.equal(calls[0]?.path, "/receipt-categories?include_inactive=true");
    assert.equal(calls[0]?.init?.method, "GET");
  });
});
