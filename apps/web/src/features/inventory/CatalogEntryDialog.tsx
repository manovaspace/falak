"use client";

import { Button, Spinner } from "@manovaspace/ui";
import { type FormEvent, useEffect, useState } from "react";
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
import { useCategories } from "./api/lookups";
import { CatalogItemFields } from "./CatalogItemFields";
import { CatalogLocationFields } from "./CatalogLocationFields";
import { CatalogReasonFields } from "./CatalogReasonFields";
import { buildCatalogEntry, type reasonTypes } from "./model/catalog-entry";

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
  const targetNamedEntity =
    kind !== "items" && isEditing ? (targetEntity as NamedEntity) : undefined;

  const [nameFa, setNameFa] = useState(targetEntity?.name.fa ?? "");
  // Only the Persian name is captured. The English field mirrors it until multilingual names return.
  const [imageSlug, setImageSlug] = useState<string | null>(
    targetItem?.imageSlug ?? null,
  );
  const [locationCondition, setLocationCondition] = useState<
    "ambient" | "fridge" | "freezer"
  >((targetNamedEntity?.type as "ambient" | "fridge" | "freezer") ?? "ambient");
  // The category list loads after the dialog opens. Until the user picks one,
  // the first loaded category is the default.
  const categories = useCategories(kind === "items");
  const [categoryPick, setCategoryPick] = useState<string | null>(
    targetItem?.categoryId ?? null,
  );
  const categoryId = categoryPick ?? categories.data?.[0]?.id ?? "";
  const [unit, setUnit] = useState<Item["unit"]>(targetItem?.unit ?? "kg");
  const [condition, setCondition] = useState<Item["condition"]>(
    targetItem?.condition ?? "ambient",
  );
  const [color, setColor] = useState<Item["color"]>(
    targetItem?.color ?? "sage",
  );
  // Kept as text so partial input such as "1." survives until it is a number.
  const [minStockDraft, setMinStockDraft] = useState(
    targetItem?.minStock === undefined ? "" : String(targetItem.minStock),
  );
  const [reasonType, setReasonType] = useState<(typeof reasonTypes)[number]>(
    (targetNamedEntity?.type as (typeof reasonTypes)[number]) ?? "waste",
  );
  const [requiresDescription, setRequiresDescription] = useState(
    Boolean(targetNamedEntity?.isOther),
  );
  const [logoQuery, setLogoQuery] = useState("");
  const filteredLogos = filterItemLogos(logoQuery, locale);

  useEffect(() => {
    document.body.classList.add("dialog-open");
    return () => document.body.classList.remove("dialog-open");
  }, []);

  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape") onClose();
    };
    document.addEventListener("keydown", onKey);
    return () => document.removeEventListener("keydown", onKey);
  }, [onClose]);

  const trimmedFa = nameFa.trim();
  const needsCategory = kind === "items";
  const canSave = Boolean(trimmedFa) && (!needsCategory || Boolean(categoryId));

  const [saving, setSaving] = useState(false);
  const commit = (entry: CatalogEntry) => {
    setSaving(true);
    void Promise.resolve(onSave(entry)).finally(() => setSaving(false));
  };

  const submit = (event: FormEvent) => {
    event.preventDefault();
    if (!canSave || saving) return;
    const id = isEditing ? targetEntity.id : crypto.randomUUID();
    const active = isEditing ? (targetEntity.active ?? true) : true;
    commit(
      buildCatalogEntry({
        kind,
        id,
        active,
        trimmedFa,
        targetItem,
        categoryId,
        imageSlug,
        unit,
        condition,
        color,
        minStockDraft,
        locationCondition,
        reasonType,
        requiresDescription,
      }),
    );
  };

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
        onSubmit={submit}
        className="flex flex-col gap-4"
      >
        <div className="catalog-form">
          <TextField
            label={t("nameFa")}
            value={nameFa}
            onChange={(event) => setNameFa(event.target.value)}
            required
          />

          {kind === "locations" && (
            <CatalogLocationFields
              locationCondition={locationCondition}
              setLocationCondition={setLocationCondition}
            />
          )}

          {kind === "items" && (
            <CatalogItemFields
              categories={categories}
              categoryId={categoryId}
              setCategoryPick={setCategoryPick}
              unit={unit}
              setUnit={setUnit}
              condition={condition}
              setCondition={setCondition}
              color={color}
              setColor={setColor}
              minStockDraft={minStockDraft}
              setMinStockDraft={setMinStockDraft}
              logoQuery={logoQuery}
              setLogoQuery={setLogoQuery}
              filteredLogos={filteredLogos}
              imageSlug={imageSlug}
              setImageSlug={setImageSlug}
            />
          )}

          {kind === "reasons" && (
            <CatalogReasonFields
              reasonType={reasonType}
              setReasonType={setReasonType}
              requiresDescription={requiresDescription}
              setRequiresDescription={setRequiresDescription}
            />
          )}
        </div>
      </form>
    </ResponsiveSheet>
  );
}
