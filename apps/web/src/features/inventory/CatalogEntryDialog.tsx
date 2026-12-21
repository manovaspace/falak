"use client";

import { Button, Spinner } from "@manovaspace/ui";
import { useEffect, useMemo, useState } from "react";
import { Controller, useWatch } from "react-hook-form";
import ResponsiveSheet from "../../components/Sheet";
import { TextField } from "../../components/ui";
import { useI18n } from "../../lib/i18n";
import { filterItemLogos } from "../../lib/item-logos";
import type {
  CatalogEntry,
  CatalogKind,
  Item,
  NamedEntity,
} from "../../lib/store";
import { useZodForm } from "../../shared/forms";
import { useCategories } from "./api/lookups";
import { CatalogCategoryFields } from "./CatalogCategoryFields";
import { CatalogItemFields } from "./CatalogItemFields";
import { CatalogLocationFields } from "./CatalogLocationFields";
import { CatalogReasonFields } from "./CatalogReasonFields";
import {
  type CatalogEntryFormFields,
  catalogEntryFormDefaults,
  catalogEntryFormSchema,
  toCatalogEntry,
} from "./model/catalog-entry-form";

export const catalogTitleKeys = {
  items: "addItem",
  locations: "addLocation",
  categories: "addCategory",
  reasons: "addReason",
} as const;

export default function CatalogEntryDialog({
  kind,
  item,
  initialValue,
  onSave,
  onClose,
}: {
  kind: CatalogKind;
  // Backward compatibility alias: 'item' or generic 'initialValue'
  item?: Item;
  initialValue?: Item | NamedEntity;
  onSave: (entry: CatalogEntry) => void | Promise<void>;
  onClose: () => void;
}) {
  const { locale, t } = useI18n();

  const targetEntity = (initialValue || item) as Item | NamedEntity | undefined;
  const isEditing = targetEntity !== undefined;
  const targetItem =
    kind === "items" && isEditing ? (targetEntity as Item) : undefined;

  // The category list loads after the dialog opens. Until the user picks one,
  // the first loaded category is the default.
  const categories = useCategories(kind === "items" || kind === "categories");
  const fallbackCategoryId = categories.data?.[0]?.id ?? "";

  const schema = useMemo(
    () => catalogEntryFormSchema(kind, fallbackCategoryId),
    [kind, fallbackCategoryId],
  );
  const { form, submit } = useZodForm(schema, {
    defaultValues: catalogEntryFormDefaults(kind, targetEntity),
    reValidateMode: "onSubmit",
  });
  const values = useWatch({ control: form.control }) as CatalogEntryFormFields;
  const categoryId = values.categoryPick ?? fallbackCategoryId;

  const [logoQuery, setLogoQuery] = useState("");
  const filteredLogos = filterItemLogos(logoQuery, locale);

  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape") onClose();
    };
    document.addEventListener("keydown", onKey);
    return () => document.removeEventListener("keydown", onKey);
  }, [onClose]);

  const trimmedFa = values.nameFa.trim();
  const needsCategory = kind === "items";
  const canSave = Boolean(trimmedFa) && (!needsCategory || Boolean(categoryId));

  const [saving, setSaving] = useState(false);
  const commit = (entry: CatalogEntry) => {
    setSaving(true);
    void Promise.resolve(onSave(entry)).finally(() => setSaving(false));
  };

  const onSubmit = submit((fields) => {
    if (!canSave || saving) return;
    const id = isEditing ? targetEntity.id : crypto.randomUUID();
    const active = isEditing ? (targetEntity.active ?? true) : true;
    commit(
      toCatalogEntry({
        kind,
        id,
        active,
        targetItem,
        fallbackCategoryId,
        fields,
      }),
    );
  });

  const title = isEditing
    ? kind === "items"
      ? t("itemSettings")
      : `${t("edit")} ${t(kind)}`
    : t(catalogTitleKeys[kind]);

  return (
    <ResponsiveSheet
      variant="full"
      title={title}
      onClose={onClose}
      footer={
        <>
          <Button type="button" variant="secondary" onClick={onClose}>
            {t("cancel")}
          </Button>
          <Button
            type="submit"
            form="catalog-entry-form"
            disabled={!canSave || saving}
          >
            {saving ? <Spinner size="sm" decorative /> : null}
            {t("save")}
          </Button>
        </>
      }
    >
      <form
        id="catalog-entry-form"
        onSubmit={(event) => {
          event.preventDefault();
          void onSubmit(event);
        }}
        noValidate
        className="flex flex-col gap-4"
      >
        <div className="grid gap-4 mt-5">
          <Controller
            control={form.control}
            name="nameFa"
            render={({ field }) => (
              <TextField
                label={t("nameFa")}
                value={field.value}
                onChange={field.onChange}
                onBlur={field.onBlur}
                required
              />
            )}
          />

          {kind === "categories" && (
            <CatalogCategoryFields
              categories={categories}
              editingId={isEditing ? targetEntity.id : undefined}
              nameEn={values.nameEn}
              setNameEn={(value) => form.setValue("nameEn", value)}
              parentId={values.parentId}
              setParentId={(value) => form.setValue("parentId", value)}
              iconSlug={values.iconSlug}
              setIconSlug={(value) => form.setValue("iconSlug", value)}
            />
          )}

          {kind === "locations" && (
            <CatalogLocationFields
              locationCondition={values.locationCondition}
              setLocationCondition={(value) =>
                form.setValue("locationCondition", value)
              }
            />
          )}

          {kind === "items" && (
            <CatalogItemFields
              categories={categories}
              categoryId={categoryId}
              setCategoryPick={(value) => form.setValue("categoryPick", value)}
              unit={values.unit}
              setUnit={(value) => form.setValue("unit", value)}
              condition={values.condition}
              setCondition={(value) => form.setValue("condition", value)}
              color={values.color}
              setColor={(value) => form.setValue("color", value)}
              minStockDraft={values.minStockDraft}
              setMinStockDraft={(value) =>
                form.setValue("minStockDraft", value)
              }
              logoQuery={logoQuery}
              setLogoQuery={setLogoQuery}
              filteredLogos={filteredLogos}
              imageSlug={values.imageSlug}
              setImageSlug={(value) => form.setValue("imageSlug", value)}
            />
          )}

          {kind === "reasons" && (
            <CatalogReasonFields
              reasonType={values.reasonType}
              setReasonType={(value) => form.setValue("reasonType", value)}
              requiresDescription={values.requiresDescription}
              setRequiresDescription={(value) =>
                form.setValue("requiresDescription", value)
              }
            />
          )}
        </div>
      </form>
    </ResponsiveSheet>
  );
}
