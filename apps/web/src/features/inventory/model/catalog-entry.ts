import type { CatalogEntry, CatalogKind, Item } from "../../../lib/store";

export const colors: Item["color"][] = [
  "sage",
  "gold",
  "sand",
  "blue",
  "rose",
  "clay",
];
export const units: Item["unit"][] = ["kg", "liter", "each", "pack"];
export const conditions: Item["condition"][] = ["freezer", "fridge", "ambient"];
export const reasonTypes = ["waste", "consume"] as const;

export function deriveGlyph(name: string) {
  const firstWord = name.trim().split(/\s+/)[0];
  return (firstWord || "").slice(0, 2).toUpperCase();
}

/** The form values the entry dialog holds, after the Persian name is trimmed. */
export type CatalogEntryForm = {
  kind: CatalogKind;
  id: string;
  active: boolean;
  trimmedFa: string;
  nameEn?: string;
  parentId?: string | null;
  iconSlug?: string;
  targetItem: Item | undefined;
  categoryId: string;
  imageSlug: string | null;
  unit: Item["unit"];
  condition: Item["condition"];
  color: Item["color"];
  minStockDraft: string;
  locationCondition: "ambient" | "fridge" | "freezer";
  reasonType: (typeof reasonTypes)[number];
  requiresDescription: boolean;
};

/** The entry the dialog saves for its kind. Pure: no state, no ids generated here. */
export function buildCatalogEntry(form: CatalogEntryForm): CatalogEntry {
  const { kind, id, active, targetItem, trimmedFa } = form;
  const name = { fa: trimmedFa, en: trimmedFa };

  if (kind === "items") {
    // The fallback glyph follows the Persian name only when that name changes,
    // so editing other fields keeps the existing avatar.
    const nameUnchanged =
      targetItem !== undefined && targetItem.name.fa === trimmedFa;
    const fields = {
      name,
      categoryId: form.categoryId,
      unit: form.unit,
      condition: form.condition,
      imageSlug: form.imageSlug,
      glyph:
        targetItem && nameUnchanged ? targetItem.glyph : deriveGlyph(trimmedFa),
      color: form.color,
      minStock:
        form.minStockDraft === "" ? undefined : Number(form.minStockDraft),
    };
    return {
      kind,
      value: targetItem
        ? { ...targetItem, ...fields }
        : { ...fields, id, active },
    };
  }

  if (kind === "locations") {
    return {
      kind,
      value: {
        id,
        name,
        type: form.locationCondition,
        active,
      },
    };
  }

  if (kind === "reasons") {
    return {
      kind,
      value: {
        id,
        name,
        type: form.reasonType,
        isOther: form.requiresDescription,
        active,
      },
    };
  }

  const trimmedEn = form.nameEn?.trim() ?? "";
  return {
    kind,
    value: {
      id,
      name: { fa: trimmedFa, en: trimmedEn || trimmedFa },
      active,
      ...(form.parentId !== undefined ? { parentId: form.parentId } : {}),
      ...(form.iconSlug !== undefined
        ? { iconSlug: form.iconSlug.trim() }
        : {}),
    },
  };
}
