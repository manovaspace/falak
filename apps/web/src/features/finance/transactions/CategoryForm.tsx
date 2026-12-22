"use client";

import {
  Input,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { useEffect, useMemo, useState } from "react";
import { useWatch } from "react-hook-form";
import {
  FormControlField,
  FormPicker,
  FormSegmentedControl,
  FormSelect,
  useFormRootMessage,
} from "../../../components/forms";
import { type MessageKey, useI18n } from "../../../lib/i18n";
import { applyServerErrors, useZodForm } from "../../../shared/forms";
import {
  CATEGORY_ERROR_KEYS,
  CATEGORY_NATURES,
  type CategoryFormValues,
  CORE_FIELD_MODES,
  CORE_FIELD_TOGGLE_KEYS,
  effectiveCreateNature,
  eligibleParentsForCategory,
  normalDirectionForNature,
  orderCategoriesTree,
  type TransactionCategory,
} from "../model/categories";
import {
  type CategoryFormFields,
  canSaveCategoryForm,
  categoryFormDefaults,
  categoryFormSchema,
  toCategoryFormValues,
} from "../model/category-form";
import { STANDARD_CATEGORY_CODES } from "../model/standard-categories";
import {
  CATEGORY_NATURE_LABEL_KEYS,
  CORE_FIELD_MODE_LABEL_KEYS,
  CORE_FIELD_TOGGLE_LABEL_KEYS,
} from "./category-helpers";

const NO_PARENT_VALUE = "__no_parent__";
const NO_STANDARD_CODE_VALUE = "__no_standard_code__";

export type CategoryFormProps = {
  formId: string;
  idPrefix: string;
  current?: TransactionCategory;
  categories: readonly TransactionCategory[];
  pending: boolean;
  onSubmit: (values: CategoryFormValues) => Promise<void>;
  onCanSaveChange?: (canSave: boolean) => void;
};

/**
 * Create/edit form for an M1 finance category: Persian/English names, 3-level
 * parent hierarchy (with nature inheritance on create), 10 closed natures,
 * standard-category mapping, and 6 core-field toggles.
 */
export function CategoryForm({
  formId,
  idPrefix,
  current,
  categories,
  pending,
  onSubmit,
  onCanSaveChange,
}: CategoryFormProps) {
  const { t, locale, localizeDigits } = useI18n();
  // Set once the user picks a nature. A parent pick on create then stops
  // changing the nature.
  const [natureOverridden, setNatureOverridden] = useState(Boolean(current));
  const { form, submit } = useZodForm(categoryFormSchema, {
    defaultValues: categoryFormDefaults(current),
    reValidateMode: "onSubmit",
  });
  const values = useWatch({ control: form.control }) as CategoryFormFields;
  const message = useFormRootMessage(form.control);

  const orderedById = useMemo(() => {
    const ordered = orderCategoriesTree(categories);
    return new Map(ordered.map((node) => [node.category.id, node]));
  }, [categories]);

  const parentOptions = useMemo(
    () => eligibleParentsForCategory(categories, current?.id),
    [categories, current?.id],
  );

  const standardOptions = useMemo(
    () => [
      { value: NO_STANDARD_CODE_VALUE, label: t("categoryNoStandardCode") },
      ...STANDARD_CATEGORY_CODES.map((item) => ({
        value: item.code,
        label: t(item.labelKey),
      })),
    ],
    [t],
  );

  const canSave = canSaveCategoryForm(values, current);

  useEffect(() => {
    onCanSaveChange?.(canSave);
  }, [canSave, onCanSaveChange]);

  const save = submit(async (fields) => {
    try {
      await onSubmit(toCategoryFormValues(fields));
    } catch (error) {
      applyServerErrors(form, error, {
        codes: CATEGORY_ERROR_KEYS,
        fallback: "errorGeneric",
      });
    }
  });

  const directionLabel =
    normalDirectionForNature(values.nature) === "in"
      ? t("categoryDirectionIn")
      : t("categoryDirectionOut");

  const toggleModeOptions = useMemo(
    () =>
      CORE_FIELD_MODES.map((mode) => ({
        value: mode,
        label: t(CORE_FIELD_MODE_LABEL_KEYS[mode]),
      })),
    [t],
  );

  return (
    <form
      id={formId}
      onSubmit={(event) => {
        event.preventDefault();
        if (!canSave || pending) return;
        void save(event);
      }}
      className="flex flex-col gap-3"
    >
      <FormControlField
        control={form.control}
        name="name_fa"
        label={t("transactionCategoryNameFA")}
        htmlFor={`${idPrefix}-name-fa`}
        required
      >
        {(field) => (
          <Input
            id={`${idPrefix}-name-fa`}
            type="text"
            size="touch"
            dir="rtl"
            maxLength={100}
            ref={field.ref}
            value={field.value}
            onChange={field.onChange}
            onBlur={field.onBlur}
            required
          />
        )}
      </FormControlField>

      <FormControlField
        control={form.control}
        name="name_en"
        label={t("transactionCategoryNameEN")}
        htmlFor={`${idPrefix}-name-en`}
        required
      >
        {(field) => (
          <Input
            id={`${idPrefix}-name-en`}
            type="text"
            size="touch"
            dir="ltr"
            maxLength={100}
            value={field.value}
            onChange={field.onChange}
            onBlur={field.onBlur}
            required
          />
        )}
      </FormControlField>

      <FormSelect
        control={form.control}
        name="parent_id"
        label={t("categoryParent")}
        htmlFor={`${idPrefix}-parent`}
        displayValue={(value) => value || NO_PARENT_VALUE}
        fromDisplay={(next) => (next === NO_PARENT_VALUE ? "" : next)}
        onValueChange={(parentId) => {
          if (current) return;
          form.setValue(
            "nature",
            effectiveCreateNature(
              form.getValues("nature"),
              parentId || null,
              categories,
              natureOverridden,
            ),
          );
        }}
      >
        <SelectTrigger
          id={`${idPrefix}-parent`}
          size="touch"
          className="w-full"
        >
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value={NO_PARENT_VALUE}>
            {t("categoryNoParent")}
          </SelectItem>
          {parentOptions.map((option) => {
            const node = orderedById.get(option.id);
            const chainNames = [...(node?.parentChain ?? []), option].map(
              (item) => (locale === "fa" ? item.name_fa : item.name_en),
            );
            const levelText = t("categoryLevelValue").replace(
              "{n}",
              localizeDigits(String(option.depth)),
            );
            return (
              <SelectItem key={option.id} value={option.id}>
                {`${chainNames.join(" › ")} (${levelText})`}
              </SelectItem>
            );
          })}
        </SelectContent>
      </FormSelect>

      <FormSelect
        control={form.control}
        name="nature"
        label={t("categoryNature")}
        htmlFor={`${idPrefix}-nature`}
        hint={`${t("categoryNormalDirection")}: ${directionLabel} — ${t("categoryNatureHint")}`}
        required
        onValueChange={() => setNatureOverridden(true)}
      >
        <SelectTrigger
          id={`${idPrefix}-nature`}
          size="touch"
          className="w-full"
        >
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          {CATEGORY_NATURES.map((item) => (
            <SelectItem key={item} value={item}>
              {t(CATEGORY_NATURE_LABEL_KEYS[item])}
            </SelectItem>
          ))}
        </SelectContent>
      </FormSelect>

      <FormPicker
        control={form.control}
        name="standard_category_code"
        label={t("categoryStandardCode")}
        htmlFor={`${idPrefix}-standard-code`}
        id={`${idPrefix}-standard-code`}
        trigger="button"
        size="touch"
        locale={locale === "fa" ? "fa-IR" : "en-US"}
        options={standardOptions}
        displayValue={(value) => value || NO_STANDARD_CODE_VALUE}
        fromDisplay={(next) => (next === NO_STANDARD_CODE_VALUE ? "" : next)}
        placeholder={t("categoryNoStandardCode")}
        searchPlaceholder={t("searchStandardCategories")}
        emptyText={t("noStandardCategoriesFound")}
      />

      <div className="space-y-2.5 pt-1">
        <div className="space-y-0.5 text-start">
          <p className="m-0 text-sm font-semibold text-foreground">
            {t("categoryFieldToggles")}
          </p>
          <p className="m-0 text-xs text-muted-foreground">
            {t("categoryFieldTogglesHint")}
          </p>
        </div>
        <div className="flex flex-col gap-2.5">
          {CORE_FIELD_TOGGLE_KEYS.map((key) => {
            const label = t(CORE_FIELD_TOGGLE_LABEL_KEYS[key]);
            return (
              <div
                key={key}
                className="flex flex-col gap-1.5 rounded-lg border border-border p-2.5"
              >
                <span className="text-xs font-medium text-foreground">
                  {label}
                </span>
                <FormSegmentedControl
                  control={form.control}
                  name={`field_toggles.${key}` as const}
                  size="lg"
                  aria-label={label}
                  className="w-full"
                  options={toggleModeOptions}
                />
              </div>
            );
          })}
        </div>
      </div>

      {message && (
        <p role="alert" className="m-0 text-xs text-destructive">
          {t(message as MessageKey)}
        </p>
      )}
    </form>
  );
}
