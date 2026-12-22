import { z } from "zod";
import {
  CATEGORY_NATURES,
  type CategoryFormValues,
  CORE_FIELD_MODES,
  categoryNameProblem,
  categoryPatch,
  DEFAULT_CORE_FIELD_TOGGLES,
  normalizeFieldToggles,
  type TransactionCategory,
} from "./categories";

const MODE = z.enum(CORE_FIELD_MODES);

/**
 * The category form rules. Both names are required after trimming, each is at
 * most 100 characters, and the English name needs a letter or digit. Each
 * issue carries a MessageKey.
 */
export const categoryFormSchema = z
  .object({
    name_fa: z.string(),
    name_en: z.string(),
    nature: z.enum(CATEGORY_NATURES),
    /** `""` when there is no parent. */
    parent_id: z.string(),
    /** `""` when there is no standard code. */
    standard_category_code: z.string(),
    field_toggles: z.object({
      counterparty: MODE,
      person: MODE,
      site: MODE,
      item_lines: MODE,
      attachment: MODE,
      period: MODE,
    }),
  })
  .superRefine((values, ctx) => {
    const problem = categoryNameProblem(values.name_fa, values.name_en);
    if (problem) {
      ctx.addIssue({
        code: "custom",
        path: [problem.field],
        message: problem.message,
      });
    }
  });

export type CategoryFormFields = z.infer<typeof categoryFormSchema>;

/** Starting values. Edit starts from the stored category; create starts from the defaults. */
export function categoryFormDefaults(
  current?: TransactionCategory,
): CategoryFormFields {
  return {
    name_fa: current?.name_fa ?? "",
    name_en: current?.name_en ?? "",
    nature: current?.nature ?? "operating",
    parent_id: current?.parent_id ?? "",
    standard_category_code: current?.standard_category_code ?? "",
    field_toggles: current
      ? normalizeFieldToggles(current.field_toggles)
      : { ...DEFAULT_CORE_FIELD_TOGGLES },
  };
}

/** The request values for a category form. Empty parent and code become `null`. */
export function toCategoryFormValues(
  fields: CategoryFormFields,
): CategoryFormValues {
  return {
    name_fa: fields.name_fa,
    name_en: fields.name_en,
    nature: fields.nature,
    parent_id: fields.parent_id || null,
    standard_category_code: fields.standard_category_code || null,
    field_toggles: fields.field_toggles,
  };
}

/** Whether the form is valid and, on edit, changes the stored category. */
export function canSaveCategoryForm(
  fields: CategoryFormFields,
  current?: TransactionCategory,
): boolean {
  if (!categoryFormSchema.safeParse(fields).success) return false;
  if (!current) return true;
  return (
    Object.keys(categoryPatch(current, toCategoryFormValues(fields))).length > 0
  );
}
