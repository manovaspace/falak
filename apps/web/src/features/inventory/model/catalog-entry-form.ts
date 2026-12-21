import { z } from "zod";
import type { MessageKey } from "../../../lib/i18n";
import type {
  CatalogEntry,
  CatalogKind,
  Item,
  NamedEntity,
} from "../../../lib/store";
import { buildCatalogEntry, reasonTypes } from "./catalog-entry";

/** Stored values for the catalog entry create/edit form across all four kinds. */
export type CatalogEntryFormFields = {
  nameFa: string;
  nameEn: string;
  parentId: string | null;
  iconSlug: string;
  imageSlug: string | null;
  locationCondition: "ambient" | "fridge" | "freezer";
  categoryPick: string | null;
  unit: Item["unit"];
  condition: Item["condition"];
  color: Item["color"];
  minStockDraft: string;
  reasonType: (typeof reasonTypes)[number];
  requiresDescription: boolean;
};

/**
 * Validation schema for the catalog entry dialog. `nameFa` is required for
 * every kind; when `kind === "items"`, a resolved `categoryId` is also required.
 */
export function catalogEntryFormSchema(
  kind: CatalogKind,
  fallbackCategoryId: string,
) {
  return z
    .object({
      nameFa: z.string(),
      nameEn: z.string(),
      parentId: z.string().nullable(),
      iconSlug: z.string(),
      imageSlug: z.string().nullable(),
      locationCondition: z.enum(["ambient", "fridge", "freezer"]),
      categoryPick: z.string().nullable(),
      unit: z.enum(["kg", "liter", "each", "pack"]),
      condition: z.enum(["freezer", "fridge", "ambient"]),
      color: z.enum(["sage", "gold", "sand", "blue", "rose", "clay"]),
      minStockDraft: z.string(),
      reasonType: z.enum(reasonTypes),
      requiresDescription: z.boolean(),
    })
    .superRefine((values, ctx) => {
      if (!values.nameFa.trim()) {
        ctx.addIssue({
          code: "custom",
          path: ["nameFa"],
          message: "nameFa" satisfies MessageKey,
        });
      }
      if (kind === "items" && !(values.categoryPick ?? fallbackCategoryId)) {
        ctx.addIssue({
          code: "custom",
          path: ["categoryPick"],
          message: "category" satisfies MessageKey,
        });
      }
    });
}

/** Starting values for creating or editing a catalog entry. */
export function catalogEntryFormDefaults(
  kind: CatalogKind,
  targetEntity: Item | NamedEntity | undefined,
): CatalogEntryFormFields {
  const isEditing = targetEntity !== undefined;
  const targetItem =
    kind === "items" && isEditing ? (targetEntity as Item) : undefined;
  const targetNamedEntity =
    kind !== "items" && isEditing ? (targetEntity as NamedEntity) : undefined;

  return {
    nameFa: targetEntity?.name.fa ?? "",
    nameEn:
      kind === "categories" &&
      targetNamedEntity &&
      targetNamedEntity.name.en !== targetNamedEntity.name.fa
        ? targetNamedEntity.name.en
        : "",
    parentId:
      kind === "categories" ? (targetNamedEntity?.parentId ?? null) : null,
    iconSlug: kind === "categories" ? (targetNamedEntity?.iconSlug ?? "") : "",
    imageSlug: targetItem?.imageSlug ?? null,
    locationCondition:
      (targetNamedEntity?.type as "ambient" | "fridge" | "freezer") ??
      "ambient",
    categoryPick: targetItem?.categoryId ?? null,
    unit: targetItem?.unit ?? "kg",
    condition: targetItem?.condition ?? "ambient",
    color: targetItem?.color ?? "sage",
    minStockDraft:
      targetItem?.minStock === undefined ? "" : String(targetItem.minStock),
    reasonType:
      (targetNamedEntity?.type as (typeof reasonTypes)[number]) ?? "waste",
    requiresDescription: Boolean(targetNamedEntity?.isOther),
  };
}

/** Maps validated form values to the `CatalogEntry` payload saved by `onSave`. */
export function toCatalogEntry(options: {
  kind: CatalogKind;
  id: string;
  active: boolean;
  targetItem: Item | undefined;
  fallbackCategoryId: string;
  fields: CatalogEntryFormFields;
}): CatalogEntry {
  const { kind, id, active, targetItem, fallbackCategoryId, fields } = options;
  return buildCatalogEntry({
    kind,
    id,
    active,
    trimmedFa: fields.nameFa.trim(),
    ...(kind === "categories"
      ? {
          nameEn: fields.nameEn,
          parentId: fields.parentId,
          iconSlug: fields.iconSlug,
        }
      : {}),
    targetItem,
    categoryId: fields.categoryPick ?? fallbackCategoryId,
    imageSlug: fields.imageSlug,
    unit: fields.unit,
    condition: fields.condition,
    color: fields.color,
    minStockDraft: fields.minStockDraft,
    locationCondition: fields.locationCondition,
    reasonType: fields.reasonType,
    requiresDescription: fields.requiresDescription,
  });
}
