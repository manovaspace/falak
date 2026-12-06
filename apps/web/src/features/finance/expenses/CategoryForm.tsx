"use client";

import {
  Combobox,
  Field,
  Input,
  SegmentedControl,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { type FormEvent, useEffect, useMemo, useState } from "react";
import { type MessageKey, useI18n } from "../../../lib/i18n";
import {
  CATEGORY_NATURES,
  type CategoryFormValues,
  type CategoryNature,
  CORE_FIELD_MODES,
  CORE_FIELD_TOGGLE_KEYS,
  type CoreFieldMode,
  type CoreFieldToggleKey,
  canSaveCategory,
  categoryErrorKey,
  DEFAULT_CORE_FIELD_TOGGLES,
  type ExpenseCategory,
  effectiveCreateNature,
  eligibleParentsForCategory,
  normalDirectionForNature,
  normalizeFieldToggles,
  orderCategoriesTree,
} from "../model/categories";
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
  current?: ExpenseCategory;
  categories: readonly ExpenseCategory[];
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
  const [nameFa, setNameFa] = useState(current?.name_fa ?? "");
  const [nameEn, setNameEn] = useState(current?.name_en ?? "");
  const [parentId, setParentId] = useState<string>(current?.parent_id ?? "");
  const [nature, setNature] = useState<CategoryNature>(
    current?.nature ?? "operating",
  );
  const [natureOverridden, setNatureOverridden] = useState(Boolean(current));
  const [standardCode, setStandardCode] = useState<string>(
    current?.standard_category_code ?? "",
  );
  const [fieldToggles, setFieldToggles] = useState(
    current
      ? normalizeFieldToggles(current.field_toggles)
      : { ...DEFAULT_CORE_FIELD_TOGGLES },
  );
  const [errorKey, setErrorKey] = useState<MessageKey | null>(null);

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

  const values: CategoryFormValues = useMemo(
    () => ({
      name_fa: nameFa,
      name_en: nameEn,
      nature,
      parent_id: parentId || null,
      standard_category_code: standardCode || null,
      field_toggles: fieldToggles,
    }),
    [nameFa, nameEn, nature, parentId, standardCode, fieldToggles],
  );

  const canSave = canSaveCategory(values, current);

  useEffect(() => {
    onCanSaveChange?.(canSave);
  }, [canSave, onCanSaveChange]);

  const handleParentChange = (nextRaw: string) => {
    const nextParentId = nextRaw === NO_PARENT_VALUE ? "" : nextRaw;
    setParentId(nextParentId);
    if (!current) {
      setNature((prev) =>
        effectiveCreateNature(
          prev,
          nextParentId || null,
          categories,
          natureOverridden,
        ),
      );
    }
  };

  const handleNatureChange = (next: CategoryNature) => {
    setNature(next);
    setNatureOverridden(true);
  };

  const handleToggleChange = (key: CoreFieldToggleKey, mode: CoreFieldMode) => {
    setFieldToggles((prev) => ({ ...prev, [key]: mode }));
  };

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (!canSave || pending) return;
    setErrorKey(null);
    try {
      await onSubmit(values);
    } catch (error) {
      setErrorKey(categoryErrorKey(error));
    }
  };

  const directionLabel =
    normalDirectionForNature(nature) === "in"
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
    <form id={formId} onSubmit={submit} className="flex flex-col gap-3">
      <Field
        label={t("expenseCategoryNameFA")}
        htmlFor={`${idPrefix}-name-fa`}
        required
      >
        <Input
          id={`${idPrefix}-name-fa`}
          type="text"
          size="touch"
          dir="rtl"
          maxLength={100}
          value={nameFa}
          onChange={(event) => setNameFa(event.target.value)}
          required
        />
      </Field>

      <Field
        label={t("expenseCategoryNameEN")}
        htmlFor={`${idPrefix}-name-en`}
        required
      >
        <Input
          id={`${idPrefix}-name-en`}
          type="text"
          size="touch"
          dir="ltr"
          maxLength={100}
          value={nameEn}
          onChange={(event) => setNameEn(event.target.value)}
          required
        />
      </Field>

      <Field label={t("categoryParent")} htmlFor={`${idPrefix}-parent`}>
        <Select
          value={parentId || NO_PARENT_VALUE}
          onValueChange={handleParentChange}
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
        </Select>
      </Field>

      <Field
        label={t("categoryNature")}
        htmlFor={`${idPrefix}-nature`}
        hint={`${t("categoryNormalDirection")}: ${directionLabel} — ${t("categoryNatureHint")}`}
        required
      >
        <Select
          value={nature}
          onValueChange={(value) => handleNatureChange(value as CategoryNature)}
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
        </Select>
      </Field>

      <Field
        label={t("categoryStandardCode")}
        htmlFor={`${idPrefix}-standard-code`}
      >
        <Combobox
          id={`${idPrefix}-standard-code`}
          trigger="button"
          size="touch"
          locale={locale === "fa" ? "fa-IR" : "en-US"}
          options={standardOptions}
          value={standardCode || NO_STANDARD_CODE_VALUE}
          onChange={(next) =>
            setStandardCode(next === NO_STANDARD_CODE_VALUE ? "" : next)
          }
          placeholder={t("categoryNoStandardCode")}
          searchPlaceholder={t("searchStandardCategories")}
          emptyText={t("noStandardCategoriesFound")}
        />
      </Field>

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
                <SegmentedControl
                  size="lg"
                  aria-label={label}
                  className="w-full"
                  options={toggleModeOptions}
                  value={fieldToggles[key]}
                  onChange={(mode) =>
                    handleToggleChange(key, mode as CoreFieldMode)
                  }
                />
              </div>
            );
          })}
        </div>
      </div>

      {errorKey && (
        <p role="alert" className="m-0 text-xs text-destructive">
          {t(errorKey)}
        </p>
      )}
    </form>
  );
}
