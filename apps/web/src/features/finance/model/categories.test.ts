import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { OpsApiClient, OpsApiError } from "@falak/core/api/client";
import { canOf } from "../../../lib/capabilities";
import { transactionCategoryKeys } from "../api/keys";
import {
  CATEGORY_NATURES,
  CATEGORY_PERMISSIONS,
  CORE_FIELD_MODES,
  CORE_FIELD_TOGGLE_KEYS,
  canCategoryAction,
  canSaveCategory,
  categoryErrorKey,
  categoryMatchesDirection,
  categoryName,
  categoryPatch,
  DEFAULT_CORE_FIELD_TOGGLES,
  effectiveCreateNature,
  filterCategories,
  isCategoryConflict,
  isEligibleParent,
  MAX_CATEGORY_DEPTH,
  normalDirectionForCategory,
  normalDirectionForNature,
  normalizeFieldToggles,
  orderCategoriesTree,
  type TransactionCategory,
} from "./categories";
import { RESTAURANT_CATEGORY_TEMPLATE } from "./restaurant-template";
import { STANDARD_CATEGORY_CODES } from "./standard-categories";

const DEFAULT_TOGGLES: TransactionCategory["field_toggles"] = {
  counterparty: "optional",
  person: "optional",
  site: "optional",
  item_lines: "optional",
  attachment: "optional",
  period: "optional",
};

function makeCategory(
  overrides: Partial<TransactionCategory> &
    Pick<TransactionCategory, "id" | "name_fa" | "name_en">,
): TransactionCategory {
  return {
    parent_id: null,
    depth: 1,
    nature: "operating",
    nature_locked: false,
    slug: overrides.name_en.toLowerCase().replace(/[^a-z0-9]+/g, "-"),
    standard_category_code: null,
    field_toggles: { ...DEFAULT_TOGGLES },
    sort_order: 1,
    is_active: true,
    ...overrides,
  };
}

describe("transaction-categories permission gates", () => {
  it("evaluates declarative can(permission) checks for create, edit, archive and entries read", () => {
    const empty = canOf([]);
    assert.equal(empty(CATEGORY_PERMISSIONS.manage), false);
    assert.equal(empty(CATEGORY_PERMISSIONS.readEntries), false);

    const entriesOnly = canOf(["finance.entries.read"]);
    assert.equal(entriesOnly("finance.categories.manage"), false);
    assert.equal(entriesOnly("finance.entries.read"), true);
    assert.deepEqual(canCategoryAction(canOf(["finance.entries.read"])), {
      create: false,
      edit: false,
      archive: false,
      readEntries: true,
    });

    const manageOnly = canOf(["finance.categories.manage"]);
    assert.equal(manageOnly("finance.categories.manage"), true);
    assert.equal(manageOnly("finance.entries.read"), false);
    assert.deepEqual(canCategoryAction(canOf(["finance.categories.manage"])), {
      create: true,
      edit: true,
      archive: true,
      readEntries: false,
    });

    assert.deepEqual(
      canCategoryAction(
        canOf(["finance.categories.manage", "finance.entries.read"]),
      ),
      {
        create: true,
        edit: true,
        archive: true,
        readEntries: true,
      },
    );
  });
});

describe("transaction-categories closed natures and normal directions", () => {
  it("defines all 10 closed natures in canonical order", () => {
    assert.deepEqual(CATEGORY_NATURES, [
      "sales",
      "cost_of_sales",
      "staff",
      "operating",
      "other_income",
      "tax",
      "assets",
      "owner",
      "financing",
      "held_for_others",
    ]);
  });

  it("maps each closed nature to its normal entry direction (in vs out)", () => {
    assert.equal(normalDirectionForNature("sales"), "in");
    assert.equal(normalDirectionForNature("other_income"), "in");
    assert.equal(normalDirectionForNature("held_for_others"), "in");
    assert.equal(normalDirectionForNature("cost_of_sales"), "out");
    assert.equal(normalDirectionForNature("staff"), "out");
    assert.equal(normalDirectionForNature("operating"), "out");
    assert.equal(normalDirectionForNature("tax"), "out");
    assert.equal(normalDirectionForNature("assets"), "out");
    assert.equal(normalDirectionForNature("owner"), "out");
    assert.equal(normalDirectionForNature("financing"), "out");
  });
});

describe("transaction-categories 3-level hierarchy, inheritance, and toggles", () => {
  const root = makeCategory({
    id: "root-1",
    name_fa: "مواد اولیه",
    name_en: "Ingredients",
    nature: "cost_of_sales",
    depth: 1,
    sort_order: 10,
  });
  const level2 = makeCategory({
    id: "lvl2-1",
    parent_id: "root-1",
    name_fa: "خوراکی",
    name_en: "Food & Beverage",
    nature: "cost_of_sales",
    depth: 2,
    sort_order: 11,
  });
  const level3 = makeCategory({
    id: "lvl3-1",
    parent_id: "lvl2-1",
    name_fa: "گوشت و مرغ",
    name_en: "Meat & Poultry",
    nature: "cost_of_sales",
    depth: 3,
    sort_order: 12,
  });
  const otherRoot = makeCategory({
    id: "root-2",
    name_fa: "اجاره",
    name_en: "Rent",
    nature: "operating",
    depth: 1,
    sort_order: 20,
  });
  const inactiveRoot = makeCategory({
    id: "root-inactive",
    name_fa: "بایگانی",
    name_en: "Archived",
    nature: "operating",
    depth: 1,
    is_active: false,
    sort_order: 30,
  });
  const tree = [root, level2, level3, otherRoot, inactiveRoot];

  it("enforces max depth 3, cycle prevention, and active status on eligible parents", () => {
    assert.equal(MAX_CATEGORY_DEPTH, 3);
    // Depth 1 and 2 active categories can be parents when creating.
    assert.equal(isEligibleParent(root, undefined, tree), true);
    assert.equal(isEligibleParent(level2, undefined, tree), true);
    // Depth 3 cannot be a parent (child would be depth 4).
    assert.equal(isEligibleParent(level3, undefined, tree), false);
    // Inactive category cannot be chosen as a new parent.
    assert.equal(isEligibleParent(inactiveRoot, undefined, tree), false);

    // Editing root-1: cannot choose self, descendant level2/level3, or depth 2 parent (subtree depth = 2 -> total > 3).
    assert.equal(isEligibleParent(root, root.id, tree), false);
    assert.equal(isEligibleParent(level2, root.id, tree), false);
    assert.equal(isEligibleParent(level3, root.id, tree), false);
    assert.equal(isEligibleParent(otherRoot, root.id, tree), false);

    // Editing level2 (has depth-3 child, subtree rel depth 1): can stay under root or move under otherRoot (depth 1 -> 1+1+1=3).
    assert.equal(isEligibleParent(otherRoot, level2.id, tree), true);
    assert.equal(isEligibleParent(level2, level2.id, tree), false);
    assert.equal(isEligibleParent(level3, level2.id, tree), false);
  });

  it("inherits parent nature on create unless overridden", () => {
    assert.equal(
      effectiveCreateNature("operating", root.id, tree, false),
      "cost_of_sales",
    );
    assert.equal(
      effectiveCreateNature("assets", root.id, tree, true),
      "assets",
    );
    assert.equal(
      effectiveCreateNature("operating", null, tree, false),
      "operating",
    );
  });

  it("defines all 6 core-field toggles and normalizes defaults to optional", () => {
    assert.deepEqual(CORE_FIELD_TOGGLE_KEYS, [
      "counterparty",
      "person",
      "site",
      "item_lines",
      "attachment",
      "period",
    ]);
    assert.deepEqual(CORE_FIELD_MODES, ["required", "optional", "hidden"]);
    assert.deepEqual(DEFAULT_CORE_FIELD_TOGGLES, DEFAULT_TOGGLES);
    assert.deepEqual(normalizeFieldToggles({ person: "required" }), {
      ...DEFAULT_TOGGLES,
      person: "required",
    });
  });

  it("orders categories in parent-before-child tree order", () => {
    const shuffled = [level3, otherRoot, level2, root];
    const ordered = orderCategoriesTree(shuffled);
    assert.deepEqual(
      ordered.map((entry) => entry.category.id),
      [root.id, level2.id, level3.id, otherRoot.id],
    );
    assert.equal(ordered[2]?.parentChain.length, 2);
  });
});

describe("transaction-categories standard catalog and restaurant template", () => {
  it("covers all 10 closed natures within max depth 3 in the restaurant template", () => {
    const natures = new Set(RESTAURANT_CATEGORY_TEMPLATE.map((c) => c.nature));
    for (const nature of CATEGORY_NATURES) {
      assert.ok(
        natures.has(nature),
        `restaurant template must cover nature ${nature}`,
      );
    }

    const stdCodes = new Set(STANDARD_CATEGORY_CODES.map((s) => s.code));
    const seenSlugs = new Set<string>();
    for (const item of RESTAURANT_CATEGORY_TEMPLATE) {
      assert.ok(
        item.depth >= 1 && item.depth <= MAX_CATEGORY_DEPTH,
        `${item.slug} depth must be 1..3`,
      );
      if (item.parentSlug) {
        assert.ok(
          seenSlugs.has(item.parentSlug),
          `${item.slug} parent ${item.parentSlug} must appear earlier`,
        );
      }
      if (item.standardCode) {
        assert.ok(
          stdCodes.has(item.standardCode),
          `${item.slug} standardCode ${item.standardCode} must exist in catalog`,
        );
      }
      seenSlugs.add(item.slug);
    }

    const salary = RESTAURANT_CATEGORY_TEMPLATE.find(
      (c) => c.slug === "salary",
    );
    assert.equal(salary?.fieldToggles.person, "required");
    const meat = RESTAURANT_CATEGORY_TEMPLATE.find(
      (c) => c.slug === "meat-poultry",
    );
    assert.equal(meat?.depth, 2);
    assert.equal(meat?.parentSlug, "ingredients");
  });
});

describe("transaction-categories validation, patch diffing, filtering, and error mapping", () => {
  it("validates required names on create and requires a change on edit", () => {
    assert.equal(
      canSaveCategory({
        name_fa: "  ",
        name_en: "Rent",
        nature: "operating",
        parent_id: null,
        standard_category_code: null,
        field_toggles: DEFAULT_TOGGLES,
      }),
      false,
    );
    assert.equal(
      canSaveCategory({
        name_fa: "اجاره",
        name_en: "---",
        nature: "operating",
        parent_id: null,
        standard_category_code: null,
        field_toggles: DEFAULT_TOGGLES,
      }),
      false,
    );
    assert.equal(
      canSaveCategory({
        name_fa: "اجاره",
        name_en: "Rent",
        nature: "operating",
        parent_id: null,
        standard_category_code: null,
        field_toggles: DEFAULT_TOGGLES,
      }),
      true,
    );

    const existing = makeCategory({
      id: "c1",
      name_fa: "اجاره",
      name_en: "Rent",
      nature: "operating",
      standard_category_code: "rent",
    });
    assert.equal(
      canSaveCategory(
        {
          name_fa: "اجاره",
          name_en: "Rent",
          nature: "operating",
          parent_id: null,
          standard_category_code: "rent",
          field_toggles: DEFAULT_TOGGLES,
        },
        existing,
      ),
      false,
    );
    assert.equal(
      canSaveCategory(
        {
          name_fa: "اجاره",
          name_en: "Rent",
          nature: "operating",
          parent_id: null,
          standard_category_code: "rent",
          field_toggles: { ...DEFAULT_TOGGLES, period: "required" },
        },
        existing,
      ),
      true,
    );

    assert.deepEqual(
      categoryPatch(existing, {
        name_fa: "اجاره شعبه",
        name_en: "Rent",
        nature: "operating",
        parent_id: null,
        standard_category_code: null,
        field_toggles: { ...DEFAULT_TOGGLES, period: "required" },
      }),
      {
        name_fa: "اجاره شعبه",
        standard_category_code: null,
        field_toggles: { period: "required" },
      },
    );
  });

  it("filters categories client-side by status, nature, and normalized search", () => {
    const list = [
      makeCategory({
        id: "1",
        name_fa: "گوشت و مرغ",
        name_en: "Meat & Poultry",
        nature: "cost_of_sales",
        is_active: true,
      }),
      makeCategory({
        id: "2",
        name_fa: "اجاره قدیمی",
        name_en: "Legacy Rent",
        nature: "operating",
        is_active: false,
      }),
    ];
    assert.equal(filterCategories(list, "active", "all", "").length, 1);
    assert.equal(filterCategories(list, "inactive", "all", "")[0]?.id, "2");
    assert.equal(
      filterCategories(list, "all", "cost_of_sales", "")[0]?.id,
      "1",
    );
    assert.equal(filterCategories(list, "all", "all", "گوشت")[0]?.id, "1");
    assert.equal(filterCategories(list, "all", "all", "legacy")[0]?.id, "2");
  });

  it("maps category API error codes including nature lock and conflict", () => {
    assert.equal(
      categoryErrorKey(
        new OpsApiError("x", 409, undefined, "expense_category_exists"),
      ),
      "categoryConflictError",
    );
    assert.equal(
      categoryErrorKey(
        new OpsApiError("x", 409, undefined, "expense_category_nature_locked"),
      ),
      "categoryNatureLockedError",
    );
    assert.equal(
      categoryErrorKey(
        new OpsApiError("x", 400, undefined, "expense_category_max_depth"),
      ),
      "categoryMaxDepthError",
    );
    assert.equal(categoryErrorKey(new Error("boom")), "errorGeneric");
  });
});

describe("transaction-categories data module", () => {
  it("defines standard query key", () => {
    assert.deepEqual(transactionCategoryKeys.all, ["transaction-categories"]);
  });

  it("defines admin query key", () => {
    assert.deepEqual(transactionCategoryKeys.admin, [
      "transaction-categories",
      "all",
    ]);
  });

  it("resolves category names localized or falls back to id", () => {
    const categories: TransactionCategory[] = [
      makeCategory({
        id: "c1",
        nature: "cost_of_sales",
        slug: "ingredients",
        name_fa: "مواد اولیه",
        name_en: "Ingredients",
        standard_category_code: "ingredients",
      }),
      makeCategory({
        id: "c2",
        nature: "cost_of_sales",
        slug: "produce",
        name_fa: "میوه و سبزیجات",
        name_en: "Produce",
        standard_category_code: "produce",
        sort_order: 2,
      }),
    ];

    assert.equal(categoryName(categories, "c1", "fa"), "مواد اولیه");
    assert.equal(categoryName(categories, "c1", "en"), "Ingredients");
    assert.equal(categoryName(categories, "c2", "fa"), "میوه و سبزیجات");
    assert.equal(categoryName(categories, "c2", "en"), "Produce");
    assert.equal(categoryName(categories, "unknown", "fa"), "unknown");
    assert.equal(categoryName(categories, "unknown", "en"), "unknown");
  });

  it("treats only the transaction_category_exists code as a category conflict", () => {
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

    const result = await api.listTransactionCategories({
      include_inactive: true,
    });

    assert.deepEqual(result, []);
    assert.equal(calls.length, 1);
    assert.equal(calls[0]?.path, "/expense-categories?include_inactive=true");
    assert.equal(calls[0]?.init?.method, "GET");
  });

  it("maps owner_contribution to 'in' in normalDirectionForCategory", () => {
    assert.equal(
      normalDirectionForCategory({
        nature: "owner",
        standard_category_code: "owner_contribution",
      }),
      "in",
    );
    assert.equal(
      normalDirectionForCategory({
        nature: "owner",
        standard_category_code: "owner_withdrawal",
      }),
      "out",
    );
    assert.equal(
      normalDirectionForCategory({
        nature: "cost_of_sales",
        standard_category_code: "ingredients",
      }),
      "out",
    );
  });

  it("allows both directions for custom owner categories without a standard code", () => {
    assert.equal(
      categoryMatchesDirection(
        { nature: "owner", standard_category_code: null },
        "in",
      ),
      true,
    );
    assert.equal(
      categoryMatchesDirection(
        { nature: "owner", standard_category_code: null },
        "out",
      ),
      true,
    );
    assert.equal(
      categoryMatchesDirection(
        { nature: "owner", standard_category_code: "owner_withdrawal" },
        "in",
      ),
      false,
    );
    assert.equal(
      categoryMatchesDirection(
        { nature: "owner", standard_category_code: "owner_contribution" },
        "in",
      ),
      true,
    );
  });
});
