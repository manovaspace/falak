import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  categoryName,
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
});
