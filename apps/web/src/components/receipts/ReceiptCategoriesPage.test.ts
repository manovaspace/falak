import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

function read(relPath: string) {
  return fs.readFileSync(path.resolve(__dirname, relPath), "utf-8");
}

describe("ReceiptCategoriesPage and ReceiptCategoryDialog", () => {
  it("ReceiptCategoriesPage renders category table with RowList and Table primitives", () => {
    const source = read("./ReceiptCategoriesPage.tsx");
    assert.ok(source.includes("RowList"), "must import and use RowList");
    assert.ok(source.includes("TableHeader"), "must use TableHeader");
    assert.ok(source.includes("TableHead"), "must use TableHead");
    assert.ok(source.includes("TableRow"), "must use TableRow");
    assert.ok(source.includes("TableCell"), "must use TableCell");
    assert.ok(source.includes("Badge"), "must use Badge");
    assert.ok(
      source.includes("setReceiptCategoryActive"),
      "must toggle through the authenticated data layer",
    );
    assert.ok(
      source.includes("useReceiptCategoriesAdmin"),
      "must use useReceiptCategoriesAdmin",
    );
    assert.ok(
      source.includes("editReceiptCategory"),
      "must have aria-label for edit button",
    );
    assert.ok(
      source.includes("deactivateCategory"),
      "must have aria-label for toggle button",
    );
    assert.ok(
      source.includes('className="text-end"'),
      "actions table cell must use text-end for logical alignment",
    );
    assert.ok(
      source.includes("actionError"),
      "toggleActive must set actionError on failure",
    );
    assert.ok(source.includes("ReceiptCategoryDialog"), "must render dialog");
  });

  it("ReceiptCategoryDialog wraps form in ResponsiveSheet with text fields, actions, and conflict handling", () => {
    const source = read("./ReceiptCategoryDialog.tsx");
    assert.ok(source.includes("ResponsiveSheet"), "must use ResponsiveSheet");
    assert.ok(
      source.includes("<form"),
      "must wrap content in form for keyboard submission",
    );
    assert.ok(source.includes("TextField"), "must use TextField");
    assert.ok(
      source.includes("saveReceiptCategory"),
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
    assert.ok(source.includes('permission: "receipts.categories.manage"'));
    assert.ok(source.includes('icon: "list"'));
  });

  it("Route page wraps categories page in Suspense with ListPageSkeleton", () => {
    const source = fs.readFileSync(
      path.resolve(__dirname, "../../app/(ops)/finance/categories/page.tsx"),
      "utf-8",
    );
    assert.ok(source.includes("ListPageSkeleton"));
    assert.ok(source.includes("ReceiptCategoriesPage"));
    assert.ok(source.includes("Suspense"));
  });
});
