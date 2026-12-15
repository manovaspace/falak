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
import type { Can } from "../../../lib/capabilities";
import type { MessageKey } from "../../../lib/i18n";
import { normalizeSearchText } from "../../../lib/search-text";
import { errorCopyKey } from "../../../shared/errors";
import { queryRoots } from "../../../shared/query-keys";

export type {
  CategoryNature,
  CoreFieldMode,
  CoreFieldToggles,
  CoreFieldTogglesPatch,
  ExpenseCategory,
  ExpenseCategoryInput,
  ExpenseCategoryPatch,
};

export const MAX_CATEGORY_DEPTH = 3;

export const CATEGORY_PERMISSIONS = {
  manage: "finance.categories.manage",
  readEntries: "finance.entries.read",
} as const;

export type CategoryPermission =
  (typeof CATEGORY_PERMISSIONS)[keyof typeof CATEGORY_PERMISSIONS];

/** Evaluates all category screen capabilities through the caller's `can` check. */
export function canCategoryAction(can: Can): {
  create: boolean;
  edit: boolean;
  archive: boolean;
  readEntries: boolean;
} {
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

/** Normal entry direction ("in" | "out") for one category, accounting for owner contributions. */
export function normalDirectionForCategory(
  category: Pick<ExpenseCategory, "nature" | "standard_category_code">,
): "in" | "out" {
  if (category.standard_category_code === "owner_contribution") return "in";
  return normalDirectionForNature(category.nature);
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

export const CATEGORY_NAME_MAX_LENGTH = 100;

/** The first name rule the category form breaks, or null when both names are valid. */
export function categoryNameProblem(
  nameFaRaw: string,
  nameEnRaw: string,
): { field: "name_fa" | "name_en"; message: MessageKey } | null {
  const nameFa = nameFaRaw.trim();
  const nameEn = nameEnRaw.trim();
  // Copy for a blank or over-long name is generic: the form keeps the submit
  // button disabled until both names pass, so these are not shown in practice.
  if (!nameFa) return { field: "name_fa", message: "errorGeneric" };
  if (!nameEn) return { field: "name_en", message: "errorGeneric" };
  if (Array.from(nameFa).length > CATEGORY_NAME_MAX_LENGTH) {
    return { field: "name_fa", message: "errorGeneric" };
  }
  if (Array.from(nameEn).length > CATEGORY_NAME_MAX_LENGTH) {
    return { field: "name_en", message: "errorGeneric" };
  }
  // The English name becomes the slug, so it needs a letter or digit.
  if (!/[a-z0-9]/i.test(nameEn)) {
    return { field: "name_en", message: "categoryInvalidNameError" };
  }
  return null;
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
  if (categoryNameProblem(input.name_fa, input.name_en) !== null) return false;
  if (!current) return true;
  return Object.keys(categoryPatch(current, input)).length > 0;
}

/** Machine codes of a failed category write, mapped to their copy. */
export const CATEGORY_ERROR_KEYS = new Map<string, MessageKey>([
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
  return errorCopyKey<MessageKey>(error, {
    codes: CATEGORY_ERROR_KEYS,
    fallback: "errorGeneric",
  });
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
