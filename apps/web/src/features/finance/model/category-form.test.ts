import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  CORE_FIELD_TOGGLE_KEYS,
  canSaveCategory,
  DEFAULT_CORE_FIELD_TOGGLES,
  type TransactionCategory,
} from "./categories";
import {
  type CategoryFormFields,
  canSaveCategoryForm,
  categoryFormDefaults,
  categoryFormSchema,
  toCategoryFormValues,
} from "./category-form";

const base: CategoryFormFields = {
  name_fa: "اجاره",
  name_en: "Rent",
  nature: "operating",
  parent_id: "",
  standard_category_code: "",
  field_toggles: { ...DEFAULT_CORE_FIELD_TOGGLES },
};

const stored: TransactionCategory = {
  id: "c1",
  parent_id: null,
  depth: 1,
  nature: "operating",
  nature_locked: false,
  slug: "rent",
  name_fa: "اجاره",
  name_en: "Rent",
  standard_category_code: "rent",
  field_toggles: { ...DEFAULT_CORE_FIELD_TOGGLES },
  sort_order: 1,
  is_active: true,
};

describe("category form schema", () => {
  it("reports the English name when it has no letter or digit", () => {
    const result = categoryFormSchema.safeParse({ ...base, name_en: "---" });
    assert.equal(result.success, false);
    assert.deepEqual(
      result.error?.issues.map((issue) => [issue.path[0], issue.message]),
      [["name_en", "categoryInvalidNameError"]],
    );
  });

  it("counts characters, not UTF-16 units, for the 100 character limit", () => {
    const hundred = "ا".repeat(100);
    assert.equal(
      categoryFormSchema.safeParse({ ...base, name_fa: hundred }).success,
      true,
    );
    assert.equal(
      categoryFormSchema.safeParse({ ...base, name_fa: `${hundred}ا` }).success,
      false,
    );
  });
});

describe("categoryFormDefaults", () => {
  it("starts a create form with the default toggles and no parent or code", () => {
    assert.deepEqual(categoryFormDefaults(undefined), {
      name_fa: "",
      name_en: "",
      nature: "operating",
      parent_id: "",
      standard_category_code: "",
      field_toggles: DEFAULT_CORE_FIELD_TOGGLES,
    });
  });

  it("starts an edit form from the stored category", () => {
    const fields = categoryFormDefaults(stored);
    assert.equal(fields.name_en, "Rent");
    assert.equal(fields.standard_category_code, "rent");
    for (const key of CORE_FIELD_TOGGLE_KEYS) {
      assert.equal(fields.field_toggles[key], "optional");
    }
  });
});

describe("toCategoryFormValues", () => {
  it("sends null for an empty parent and an empty standard code, with the names untrimmed", () => {
    const values = toCategoryFormValues({ ...base, name_en: " Rent " });
    assert.deepEqual(Object.keys(values), [
      "name_fa",
      "name_en",
      "nature",
      "parent_id",
      "standard_category_code",
      "field_toggles",
    ]);
    assert.equal(values.name_en, " Rent ");
    assert.equal(values.parent_id, null);
    assert.equal(values.standard_category_code, null);
  });

  it("keeps a chosen parent and standard code", () => {
    const values = toCategoryFormValues({
      ...base,
      parent_id: "c9",
      standard_category_code: "rent",
    });
    assert.equal(values.parent_id, "c9");
    assert.equal(values.standard_category_code, "rent");
  });
});

describe("canSaveCategoryForm", () => {
  it("agrees with canSaveCategory for create and edit", () => {
    const cases: CategoryFormFields[] = [
      base,
      { ...base, name_fa: "  " },
      { ...base, name_en: "---" },
      { ...base, name_en: "" },
      { ...base, name_fa: "ا".repeat(101) },
      { ...base, name_en: "x".repeat(100) },
      { ...base, parent_id: "c9" },
      { ...base, standard_category_code: "rent" },
      { ...base, name_en: "Rent", nature: "tax" },
    ];
    for (const fields of cases) {
      for (const current of [undefined, stored]) {
        assert.equal(
          canSaveCategoryForm(fields, current),
          canSaveCategory(toCategoryFormValues(fields), current),
        );
      }
    }
  });

  it("requires a change on edit", () => {
    assert.equal(
      canSaveCategoryForm(categoryFormDefaults(stored), stored),
      false,
    );
    assert.equal(
      canSaveCategoryForm(
        { ...categoryFormDefaults(stored), name_en: "Lease" },
        stored,
      ),
      true,
    );
  });
});
