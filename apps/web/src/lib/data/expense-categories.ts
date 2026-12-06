"use client";

import { apiErrorCode } from "@falak/core";
import type {
  CategoryNature,
  CoreFieldMode,
  CoreFieldToggles,
  CoreFieldTogglesPatch,
  ExpenseCategory,
  ExpenseCategoryInput,
  ExpenseCategoryPatch,
} from "@falak/core/api/generated";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { opsApi } from "../../shared/api";
import { queryRoots } from "../../shared/query-keys";
import type { MessageKey } from "../i18n";
import { normalizeSearchText } from "../search-text";

export type {
  CategoryNature,
  CoreFieldMode,
  CoreFieldToggles,
  CoreFieldTogglesPatch,
  ExpenseCategory,
  ExpenseCategoryInput,
  ExpenseCategoryPatch,
};

export const EXPENSE_CATEGORIES_QUERY_KEY = queryRoots.expenseCategories;

export const MAX_CATEGORY_DEPTH = 3;

export const CATEGORY_PERMISSIONS = {
  manage: "finance.categories.manage",
  readEntries: "finance.entries.read",
} as const;

export type CategoryPermission =
  (typeof CATEGORY_PERMISSIONS)[keyof typeof CATEGORY_PERMISSIONS];

export type CanFn = (permission: string) => boolean;

/** Creates a declarative `can(permission)` predicate from the caller's permission set. */
export function createCan(permissions: ReadonlySet<string>): CanFn {
  return (permission: string) => permissions.has(permission);
}

/** Evaluates all category screen capabilities declaratively via `can(permission)`. */
export function canCategoryAction(permissions: ReadonlySet<string>): {
  create: boolean;
  edit: boolean;
  archive: boolean;
  readEntries: boolean;
} {
  const can = createCan(permissions);
  const manage = can(CATEGORY_PERMISSIONS.manage);
  return {
    create: manage,
    edit: manage,
    archive: manage,
    readEntries: can(CATEGORY_PERMISSIONS.readEntries),
  };
}

/** Ten closed financial natures (ADR-079, Money §3). */
export const CATEGORY_NATURES = [
  ...queryRoots.sales,
  "cost_of_sales",
  "staff",
  "operating",
  "other_income",
  "tax",
  "assets",
  "owner",
  "financing",
  "held_for_others",
] as const satisfies readonly CategoryNature[];

export type CategoryNatureFilter = "all" | CategoryNature;
export type CategoryStatusFilter = "all" | "active" | "inactive";

/** Normal entry direction ("in" | "out") for a closed nature. */
export function normalDirectionForNature(nature: CategoryNature): "in" | "out" {
  switch (nature) {
    case "sales":
    case "other_income":
    case "held_for_others":
      return "in";
    case "cost_of_sales":
    case "staff":
    case "operating":
    case "tax":
    case "assets":
    case "owner":
    case "financing":
      return "out";
  }
}

export type CoreFieldToggleKey = keyof CoreFieldToggles;

/** Six core-field toggles per category (ADR-079, Money §4.2). */
export const CORE_FIELD_TOGGLE_KEYS = [
  "counterparty",
  "person",
  "site",
  "item_lines",
  "attachment",
  "period",
] as const satisfies readonly CoreFieldToggleKey[];

export const CORE_FIELD_MODES = [
  "required",
  "optional",
  "hidden",
] as const satisfies readonly CoreFieldMode[];

export const DEFAULT_CORE_FIELD_TOGGLES: CoreFieldToggles = {
  counterparty: "optional",
  person: "optional",
  site: "optional",
  item_lines: "optional",
  attachment: "optional",
  period: "optional",
};

export function normalizeFieldToggles(
  patch?: CoreFieldTogglesPatch | CoreFieldToggles,
): CoreFieldToggles {
  return {
    counterparty: patch?.counterparty ?? "optional",
    person: patch?.person ?? "optional",
    site: patch?.site ?? "optional",
    item_lines: patch?.item_lines ?? "optional",
    attachment: patch?.attachment ?? "optional",
    period: patch?.period ?? "optional",
  };
}

export type StandardCategoryOption = {
  code: string;
  nature: CategoryNature;
  labelKey: MessageKey;
};

/** Global read-only `expenses.standard_categories` catalog seeded in migration 00062. */
export const STANDARD_CATEGORY_CODES: readonly StandardCategoryOption[] = [
  {
    code: "sales_correction",
    nature: "sales",
    labelKey: "stdCat_sales_correction",
  },
  {
    code: "ingredients",
    nature: "cost_of_sales",
    labelKey: "stdCat_ingredients",
  },
  {
    code: "food_ingredients",
    nature: "cost_of_sales",
    labelKey: "stdCat_food_ingredients",
  },
  {
    code: "meat_poultry",
    nature: "cost_of_sales",
    labelKey: "stdCat_meat_poultry",
  },
  { code: "bread", nature: "cost_of_sales", labelKey: "stdCat_bread" },
  { code: "produce", nature: "cost_of_sales", labelKey: "stdCat_produce" },
  { code: "beverages", nature: "cost_of_sales", labelKey: "stdCat_beverages" },
  { code: "packaging", nature: "cost_of_sales", labelKey: "stdCat_packaging" },
  { code: "salary", nature: "staff", labelKey: "stdCat_salary" },
  {
    code: "overtime_bonus",
    nature: "staff",
    labelKey: "stdCat_overtime_bonus",
  },
  {
    code: "employer_insurance",
    nature: "staff",
    labelKey: "stdCat_employer_insurance",
  },
  { code: "staff_meals", nature: "staff", labelKey: "stdCat_staff_meals" },
  { code: "rent", nature: "operating", labelKey: "stdCat_rent" },
  { code: "utilities", nature: "operating", labelKey: "stdCat_utilities" },
  { code: "water", nature: "operating", labelKey: "stdCat_water" },
  { code: "electricity", nature: "operating", labelKey: "stdCat_electricity" },
  { code: "gas", nature: "operating", labelKey: "stdCat_gas" },
  { code: "logistics", nature: "operating", labelKey: "stdCat_logistics" },
  {
    code: "repairs_maintenance",
    nature: "operating",
    labelKey: "stdCat_repairs_maintenance",
  },
  {
    code: "cleaning_supplies",
    nature: "operating",
    labelKey: "stdCat_cleaning_supplies",
  },
  { code: "consumables", nature: "operating", labelKey: "stdCat_consumables" },
  { code: "rd", nature: "operating", labelKey: "stdCat_rd" },
  { code: "marketing", nature: "operating", labelKey: "stdCat_marketing" },
  {
    code: "bank_platform_fees",
    nature: "operating",
    labelKey: "stdCat_bank_platform_fees",
  },
  { code: "services", nature: "operating", labelKey: "stdCat_services" },
  {
    code: "property_insurance",
    nature: "operating",
    labelKey: "stdCat_property_insurance",
  },
  { code: "other", nature: "operating", labelKey: "stdCat_other" },
  {
    code: "other_income",
    nature: "other_income",
    labelKey: "stdCat_other_income",
  },
  { code: "income_tax", nature: "tax", labelKey: "stdCat_income_tax" },
  {
    code: "municipal_levies",
    nature: "tax",
    labelKey: "stdCat_municipal_levies",
  },
  { code: "equipment", nature: "assets", labelKey: "stdCat_equipment" },
  {
    code: "renovation_interior",
    nature: "assets",
    labelKey: "stdCat_renovation_interior",
  },
  {
    code: "owner_withdrawal",
    nature: "owner",
    labelKey: "stdCat_owner_withdrawal",
  },
  {
    code: "owner_contribution",
    nature: "owner",
    labelKey: "stdCat_owner_contribution",
  },
  {
    code: "deposit_lease",
    nature: "financing",
    labelKey: "stdCat_deposit_lease",
  },
  { code: "loan", nature: "financing", labelKey: "stdCat_loan" },
  {
    code: "staff_advance",
    nature: "financing",
    labelKey: "stdCat_staff_advance",
  },
  { code: "tips", nature: "held_for_others", labelKey: "stdCat_tips" },
];

export type RestaurantTemplateItem = {
  slug: string;
  parentSlug?: string;
  depth: 1 | 2 | 3;
  nature: CategoryNature;
  labelKey: MessageKey;
  standardCode: string;
  fieldToggles: CoreFieldToggles;
  sortOrder: number;
};

function withToggleOverrides(
  overrides: Partial<CoreFieldToggles>,
): CoreFieldToggles {
  return { ...DEFAULT_CORE_FIELD_TOGGLES, ...overrides };
}

const PERSON_REQUIRED = withToggleOverrides({ person: "required" });

/** Normalized restaurant category tree covering all 10 closed natures (Money §4.3). */
export const RESTAURANT_CATEGORY_TEMPLATE: readonly RestaurantTemplateItem[] = [
  {
    slug: "sales-correction",
    depth: 1,
    nature: "sales",
    labelKey: "stdCat_sales_correction",
    standardCode: "sales_correction",
    fieldToggles: DEFAULT_CORE_FIELD_TOGGLES,
    sortOrder: 10,
  },
  {
    slug: "ingredients",
    depth: 1,
    nature: "cost_of_sales",
    labelKey: "stdCat_ingredients",
    standardCode: "ingredients",
    fieldToggles: DEFAULT_CORE_FIELD_TOGGLES,
    sortOrder: 20,
  },
  {
    slug: "food-ingredients",
    parentSlug: "ingredients",
    depth: 2,
    nature: "cost_of_sales",
    labelKey: "stdCat_food_ingredients",
    standardCode: "food_ingredients",
    fieldToggles: DEFAULT_CORE_FIELD_TOGGLES,
    sortOrder: 21,
  },
  {
    slug: "meat-poultry",
    parentSlug: "food-ingredients",
    depth: 3,
    nature: "cost_of_sales",
    labelKey: "stdCat_meat_poultry",
    standardCode: "meat_poultry",
    fieldToggles: DEFAULT_CORE_FIELD_TOGGLES,
    sortOrder: 22,
  },
  {
    slug: "bread",
    parentSlug: "food-ingredients",
    depth: 3,
    nature: "cost_of_sales",
    labelKey: "stdCat_bread",
    standardCode: "bread",
    fieldToggles: DEFAULT_CORE_FIELD_TOGGLES,
    sortOrder: 23,
  },
  {
    slug: "produce",
    parentSlug: "food-ingredients",
    depth: 3,
    nature: "cost_of_sales",
    labelKey: "stdCat_produce",
    standardCode: "produce",
    fieldToggles: DEFAULT_CORE_FIELD_TOGGLES,
    sortOrder: 24,
  },
  {
    slug: "beverages",
    parentSlug: "food-ingredients",
    depth: 3,
    nature: "cost_of_sales",
    labelKey: "stdCat_beverages",
    standardCode: "beverages",
    fieldToggles: DEFAULT_CORE_FIELD_TOGGLES,
    sortOrder: 25,
  },
  {
    slug: "packaging",
    depth: 1,
    nature: "cost_of_sales",
    labelKey: "stdCat_packaging",
    standardCode: "packaging",
    fieldToggles: DEFAULT_CORE_FIELD_TOGGLES,
    sortOrder: 26,
  },
  {
    slug: "salary",
    depth: 1,
    nature: "staff",
    labelKey: "stdCat_salary",
    standardCode: "salary",
    fieldToggles: PERSON_REQUIRED,
    sortOrder: 30,
  },
  {
    slug: "overtime-bonus",
    depth: 1,
    nature: "staff",
    labelKey: "stdCat_overtime_bonus",
    standardCode: "overtime_bonus",
    fieldToggles: PERSON_REQUIRED,
    sortOrder: 31,
  },
  {
    slug: "employer-insurance",
    depth: 1,
    nature: "staff",
    labelKey: "stdCat_employer_insurance",
    standardCode: "employer_insurance",
    fieldToggles: PERSON_REQUIRED,
    sortOrder: 32,
  },
  {
    slug: "staff-meals",
    depth: 1,
    nature: "staff",
    labelKey: "stdCat_staff_meals",
    standardCode: "staff_meals",
    fieldToggles: PERSON_REQUIRED,
    sortOrder: 33,
  },
  {
    slug: "rent",
    depth: 1,
    nature: "operating",
    labelKey: "stdCat_rent",
    standardCode: "rent",
    fieldToggles: DEFAULT_CORE_FIELD_TOGGLES,
    sortOrder: 40,
  },
  {
    slug: "energy",
    depth: 1,
    nature: "operating",
    labelKey: "stdCat_utilities",
    standardCode: "utilities",
    fieldToggles: DEFAULT_CORE_FIELD_TOGGLES,
    sortOrder: 41,
  },
  {
    slug: "water",
    parentSlug: "energy",
    depth: 2,
    nature: "operating",
    labelKey: "stdCat_water",
    standardCode: "water",
    fieldToggles: DEFAULT_CORE_FIELD_TOGGLES,
    sortOrder: 42,
  },
  {
    slug: "electricity",
    parentSlug: "energy",
    depth: 2,
    nature: "operating",
    labelKey: "stdCat_electricity",
    standardCode: "electricity",
    fieldToggles: DEFAULT_CORE_FIELD_TOGGLES,
    sortOrder: 43,
  },
  {
    slug: "gas",
    parentSlug: "energy",
    depth: 2,
    nature: "operating",
    labelKey: "stdCat_gas",
    standardCode: "gas",
    fieldToggles: DEFAULT_CORE_FIELD_TOGGLES,
    sortOrder: 44,
  },
  {
    slug: "logistics",
    depth: 1,
    nature: "operating",
    labelKey: "stdCat_logistics",
    standardCode: "logistics",
    fieldToggles: DEFAULT_CORE_FIELD_TOGGLES,
    sortOrder: 45,
  },
  {
    slug: "repairs-maintenance",
    depth: 1,
    nature: "operating",
    labelKey: "stdCat_repairs_maintenance",
    standardCode: "repairs_maintenance",
    fieldToggles: DEFAULT_CORE_FIELD_TOGGLES,
    sortOrder: 46,
  },
  {
    slug: "cleaning-supplies",
    depth: 1,
    nature: "operating",
    labelKey: "stdCat_cleaning_supplies",
    standardCode: "cleaning_supplies",
    fieldToggles: DEFAULT_CORE_FIELD_TOGGLES,
    sortOrder: 47,
  },
  {
    slug: "consumables",
    depth: 1,
    nature: "operating",
    labelKey: "stdCat_consumables",
    standardCode: "consumables",
    fieldToggles: DEFAULT_CORE_FIELD_TOGGLES,
    sortOrder: 48,
  },
  {
    slug: "research-development",
    depth: 1,
    nature: "operating",
    labelKey: "stdCat_rd",
    standardCode: "rd",
    fieldToggles: DEFAULT_CORE_FIELD_TOGGLES,
    sortOrder: 49,
  },
  {
    slug: "marketing",
    depth: 1,
    nature: "operating",
    labelKey: "stdCat_marketing",
    standardCode: "marketing",
    fieldToggles: DEFAULT_CORE_FIELD_TOGGLES,
    sortOrder: 50,
  },
  {
    slug: "bank-platform-fees",
    depth: 1,
    nature: "operating",
    labelKey: "stdCat_bank_platform_fees",
    standardCode: "bank_platform_fees",
    fieldToggles: DEFAULT_CORE_FIELD_TOGGLES,
    sortOrder: 51,
  },
  {
    slug: "services",
    depth: 1,
    nature: "operating",
    labelKey: "stdCat_services",
    standardCode: "services",
    fieldToggles: DEFAULT_CORE_FIELD_TOGGLES,
    sortOrder: 52,
  },
  {
    slug: "property-insurance",
    depth: 1,
    nature: "operating",
    labelKey: "stdCat_property_insurance",
    standardCode: "property_insurance",
    fieldToggles: DEFAULT_CORE_FIELD_TOGGLES,
    sortOrder: 53,
  },
  {
    slug: "other",
    depth: 1,
    nature: "operating",
    labelKey: "stdCat_other",
    standardCode: "other",
    fieldToggles: DEFAULT_CORE_FIELD_TOGGLES,
    sortOrder: 54,
  },
  {
    slug: "other-income",
    depth: 1,
    nature: "other_income",
    labelKey: "stdCat_other_income",
    standardCode: "other_income",
    fieldToggles: DEFAULT_CORE_FIELD_TOGGLES,
    sortOrder: 60,
  },
  {
    slug: "income-tax",
    depth: 1,
    nature: "tax",
    labelKey: "stdCat_income_tax",
    standardCode: "income_tax",
    fieldToggles: DEFAULT_CORE_FIELD_TOGGLES,
    sortOrder: 70,
  },
  {
    slug: "municipal-levies",
    depth: 1,
    nature: "tax",
    labelKey: "stdCat_municipal_levies",
    standardCode: "municipal_levies",
    fieldToggles: DEFAULT_CORE_FIELD_TOGGLES,
    sortOrder: 71,
  },
  {
    slug: "equipment",
    depth: 1,
    nature: "assets",
    labelKey: "stdCat_equipment",
    standardCode: "equipment",
    fieldToggles: DEFAULT_CORE_FIELD_TOGGLES,
    sortOrder: 80,
  },
  {
    slug: "renovation-interior",
    depth: 1,
    nature: "assets",
    labelKey: "stdCat_renovation_interior",
    standardCode: "renovation_interior",
    fieldToggles: DEFAULT_CORE_FIELD_TOGGLES,
    sortOrder: 81,
  },
  {
    slug: "owner-withdrawal",
    depth: 1,
    nature: "owner",
    labelKey: "stdCat_owner_withdrawal",
    standardCode: "owner_withdrawal",
    fieldToggles: PERSON_REQUIRED,
    sortOrder: 90,
  },
  {
    slug: "owner-contribution",
    depth: 1,
    nature: "owner",
    labelKey: "stdCat_owner_contribution",
    standardCode: "owner_contribution",
    fieldToggles: PERSON_REQUIRED,
    sortOrder: 91,
  },
  {
    slug: "deposit-lease",
    depth: 1,
    nature: "financing",
    labelKey: "stdCat_deposit_lease",
    standardCode: "deposit_lease",
    fieldToggles: DEFAULT_CORE_FIELD_TOGGLES,
    sortOrder: 100,
  },
  {
    slug: "loan",
    depth: 1,
    nature: "financing",
    labelKey: "stdCat_loan",
    standardCode: "loan",
    fieldToggles: DEFAULT_CORE_FIELD_TOGGLES,
    sortOrder: 101,
  },
  {
    slug: "staff-advance",
    depth: 1,
    nature: "financing",
    labelKey: "stdCat_staff_advance",
    standardCode: "staff_advance",
    fieldToggles: DEFAULT_CORE_FIELD_TOGGLES,
    sortOrder: 102,
  },
  {
    slug: "tips",
    depth: 1,
    nature: "held_for_others",
    labelKey: "stdCat_tips",
    standardCode: "tips",
    fieldToggles: DEFAULT_CORE_FIELD_TOGGLES,
    sortOrder: 110,
  },
];

function collectDescendantIds(
  rootId: string,
  allCategories: readonly ExpenseCategory[],
): Set<string> {
  const descendants = new Set<string>();
  const queue = [rootId];
  while (queue.length > 0) {
    const current = queue.shift();
    if (!current) continue;
    for (const cat of allCategories) {
      if (cat.parent_id === current && !descendants.has(cat.id)) {
        descendants.add(cat.id);
        queue.push(cat.id);
      }
    }
  }
  return descendants;
}

function maxSubtreeRelativeDepth(
  rootId: string,
  allCategories: readonly ExpenseCategory[],
): number {
  let maxRel = 0;
  const queue: Array<{ id: string; rel: number }> = [{ id: rootId, rel: 0 }];
  const visited = new Set<string>([rootId]);
  while (queue.length > 0) {
    const item = queue.shift();
    if (!item) continue;
    if (item.rel > maxRel) maxRel = item.rel;
    for (const cat of allCategories) {
      if (cat.parent_id === item.id && !visited.has(cat.id)) {
        visited.add(cat.id);
        queue.push({ id: cat.id, rel: item.rel + 1 });
      }
    }
  }
  return maxRel;
}

/**
 * Whether `candidate` is a valid parent for `currentId` (or a new category when
 * `currentId` is undefined). Enforces max depth 3, active parent, and cycle safety.
 */
export function isEligibleParent(
  candidate: ExpenseCategory,
  currentId: string | undefined,
  allCategories: readonly ExpenseCategory[],
): boolean {
  if (candidate.depth >= MAX_CATEGORY_DEPTH) return false;
  if (!currentId) {
    return candidate.is_active;
  }
  if (candidate.id === currentId) return false;
  const current = allCategories.find((c) => c.id === currentId);
  const isCurrentParent = current?.parent_id === candidate.id;
  if (!candidate.is_active && !isCurrentParent) return false;
  const descendants = collectDescendantIds(currentId, allCategories);
  if (descendants.has(candidate.id)) return false;
  const subtreeRelDepth = maxSubtreeRelativeDepth(currentId, allCategories);
  return candidate.depth + 1 + subtreeRelDepth <= MAX_CATEGORY_DEPTH;
}

export function eligibleParentsForCategory(
  allCategories: readonly ExpenseCategory[],
  currentId?: string,
): ExpenseCategory[] {
  return orderCategoriesTree(allCategories)
    .map((entry) => entry.category)
    .filter((candidate) =>
      isEligibleParent(candidate, currentId, allCategories),
    );
}

/** Resolves the effective nature on create: inherits parent's nature unless overridden. */
export function effectiveCreateNature(
  selectedNature: CategoryNature,
  parentId: string | null | undefined,
  allCategories: readonly ExpenseCategory[],
  natureOverridden: boolean,
): CategoryNature {
  if (natureOverridden) return selectedNature;
  if (parentId) {
    const parent = allCategories.find((c) => c.id === parentId);
    if (parent) return parent.nature;
  }
  return selectedNature;
}

export type OrderedCategoryNode = {
  category: ExpenseCategory;
  parentChain: ExpenseCategory[];
};

/** Orders categories parent-before-child while keeping `sort_order` order within siblings. */
export function orderCategoriesTree(
  categories: readonly ExpenseCategory[],
): OrderedCategoryNode[] {
  const byId = new Map(categories.map((c) => [c.id, c]));
  const childrenMap = new Map<string | null, ExpenseCategory[]>();
  for (const cat of categories) {
    const parentKey =
      cat.parent_id && byId.has(cat.parent_id) ? cat.parent_id : null;
    const list = childrenMap.get(parentKey);
    if (list) list.push(cat);
    else childrenMap.set(parentKey, [cat]);
  }
  for (const siblings of childrenMap.values()) {
    siblings.sort((a, b) => a.sort_order - b.sort_order);
  }

  const out: OrderedCategoryNode[] = [];
  const visited = new Set<string>();
  const walk = (parentId: string | null, chain: ExpenseCategory[]) => {
    const siblings = childrenMap.get(parentId) ?? [];
    for (const node of siblings) {
      if (visited.has(node.id)) continue;
      visited.add(node.id);
      out.push({ category: node, parentChain: chain });
      walk(node.id, [...chain, node]);
    }
  };
  walk(null, []);
  return out;
}

/** Client-side filter by status, nature, and Persian/English search text. */
export function filterCategories(
  categories: readonly ExpenseCategory[],
  status: CategoryStatusFilter,
  nature: CategoryNatureFilter,
  query: string,
): ExpenseCategory[] {
  const needle = normalizeSearchText(query);
  return categories.filter((cat) => {
    if (status === "active" && !cat.is_active) return false;
    if (status === "inactive" && cat.is_active) return false;
    if (nature !== "all" && cat.nature !== nature) return false;
    if (!needle) return true;
    return [cat.name_fa, cat.name_en].some((name) =>
      normalizeSearchText(name).includes(needle),
    );
  });
}

export type CategoryFormValues = {
  name_fa: string;
  name_en: string;
  nature: CategoryNature;
  parent_id: string | null;
  standard_category_code: string | null;
  field_toggles: CoreFieldToggles;
};

function hasSlugAlphanumeric(nameEn: string): boolean {
  return /[a-z0-9]/i.test(nameEn);
}

/** Computes the minimal patch from `current` to `input`. */
export function categoryPatch(
  current: ExpenseCategory,
  input: CategoryFormValues,
): ExpenseCategoryPatch {
  const patch: ExpenseCategoryPatch = {};
  const nameFa = input.name_fa.trim();
  const nameEn = input.name_en.trim();
  const parentId = input.parent_id?.trim() || null;
  const standardCode =
    input.standard_category_code?.trim().toLowerCase() || null;

  if (nameFa !== current.name_fa) patch.name_fa = nameFa;
  if (nameEn !== current.name_en) patch.name_en = nameEn;
  if (input.nature !== current.nature) patch.nature = input.nature;
  if (parentId !== current.parent_id) patch.parent_id = parentId;
  if (standardCode !== (current.standard_category_code ?? null)) {
    patch.standard_category_code = standardCode;
  }

  const togglePatch: CoreFieldTogglesPatch = {};
  for (const key of CORE_FIELD_TOGGLE_KEYS) {
    if (input.field_toggles[key] !== current.field_toggles[key]) {
      togglePatch[key] = input.field_toggles[key];
    }
  }
  if (Object.keys(togglePatch).length > 0) {
    patch.field_toggles = togglePatch;
  }

  return patch;
}

/** Whether the category create/edit form is valid and (on edit) dirty. */
export function canSaveCategory(
  input: CategoryFormValues,
  current?: ExpenseCategory,
): boolean {
  const nameFa = input.name_fa.trim();
  const nameEn = input.name_en.trim();
  if (!nameFa || !nameEn) return false;
  if (Array.from(nameFa).length > 100 || Array.from(nameEn).length > 100) {
    return false;
  }
  if (!hasSlugAlphanumeric(nameEn)) return false;
  if (!current) return true;
  return Object.keys(categoryPatch(current, input)).length > 0;
}

const CATEGORY_ERROR_KEYS = new Map<string, MessageKey>([
  ["expense_category_exists", "categoryConflictError"],
  ["expense_category_nature_locked", "categoryNatureLockedError"],
  ["expense_category_max_depth", "categoryMaxDepthError"],
  ["expense_category_invalid_parent", "categoryInvalidParentError"],
  ["expense_category_invalid_nature", "categoryInvalidNatureError"],
  [
    "expense_category_invalid_standard_code",
    "categoryInvalidStandardCodeError",
  ],
  ["expense_category_invalid_field_toggles", "categoryInvalidTogglesError"],
  ["invalid_name", "categoryInvalidNameError"],
]);

/** Maps an API error from creating or updating a category to localized copy. */
export function categoryErrorKey(error: unknown): MessageKey {
  const code = apiErrorCode(error);
  const mapped = code ? CATEGORY_ERROR_KEYS.get(code) : undefined;
  return mapped ?? "errorGeneric";
}

export function useExpenseCategories() {
  return useQuery({
    queryKey: EXPENSE_CATEGORIES_QUERY_KEY,
    queryFn: () => opsApi.listExpenseCategories(),
    staleTime: 5 * 60 * 1000,
  });
}

export function useExpenseCategoriesAdmin(enabled = true) {
  return useQuery({
    queryKey: [...EXPENSE_CATEGORIES_QUERY_KEY, "all"],
    queryFn: () => opsApi.listExpenseCategories({ include_inactive: true }),
    staleTime: 5 * 60 * 1000,
    enabled,
  });
}

export function useCreateExpenseCategory() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: CategoryFormValues) =>
      opsApi.createExpenseCategory({
        name_fa: input.name_fa.trim(),
        name_en: input.name_en.trim(),
        nature: input.nature,
        parent_id: input.parent_id?.trim() || null,
        standard_category_code:
          input.standard_category_code?.trim().toLowerCase() || null,
        field_toggles: input.field_toggles,
      }),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: EXPENSE_CATEGORIES_QUERY_KEY });
      void client.invalidateQueries({
        queryKey: [...EXPENSE_CATEGORIES_QUERY_KEY, "all"],
      });
    },
  });
}

export function useUpdateExpenseCategory() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: { id: string; patch: ExpenseCategoryPatch }) =>
      opsApi.updateExpenseCategory(input.id, input.patch),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: EXPENSE_CATEGORIES_QUERY_KEY });
      void client.invalidateQueries({
        queryKey: [...EXPENSE_CATEGORIES_QUERY_KEY, "all"],
      });
    },
  });
}

/** Creates a category when `id` is absent, otherwise patches the existing one. */
export function saveExpenseCategory(input: {
  id?: string;
  name_fa: string;
  name_en: string;
  nature?: CategoryNature;
  parent_id?: string | null;
  standard_category_code?: string | null;
  field_toggles?: CoreFieldTogglesPatch;
}): Promise<ExpenseCategory> {
  const body = {
    name_fa: input.name_fa,
    name_en: input.name_en,
    ...(input.nature !== undefined ? { nature: input.nature } : {}),
    ...(input.parent_id !== undefined ? { parent_id: input.parent_id } : {}),
    ...(input.standard_category_code !== undefined
      ? { standard_category_code: input.standard_category_code }
      : {}),
    ...(input.field_toggles !== undefined
      ? { field_toggles: input.field_toggles }
      : {}),
  };
  return input.id
    ? opsApi.updateExpenseCategory(input.id, body)
    : opsApi.createExpenseCategory(body);
}

export function setExpenseCategoryActive(
  id: string,
  is_active: boolean,
): Promise<ExpenseCategory> {
  return opsApi.updateExpenseCategory(id, { is_active });
}

/** True when the API rejected the write because the category name already exists. */
export function isCategoryConflict(error: unknown): boolean {
  return apiErrorCode(error) === "expense_category_exists";
}

/** Resolve a category id to its localized name. Returns the id if not found. */
export function categoryName(
  categories: ExpenseCategory[],
  id: string,
  locale: "fa" | "en",
): string {
  const cat = categories.find((c) => c.id === id);
  if (!cat) return id;
  return locale === "fa" ? cat.name_fa : cat.name_en;
}
