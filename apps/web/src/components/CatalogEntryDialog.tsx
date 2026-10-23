"use client";

import { type FormEvent, useEffect, useState } from "react";
import { useI18n } from "../lib/i18n";
import { sanitizeDecimal } from "../lib/numerals";
import type {
  CatalogEntry,
  CatalogKind,
  Item,
  NamedEntity,
  Store,
} from "../lib/store";
import { Button, IconButton, SelectField, TextField } from "./ui";

export const catalogTitleKeys = {
  items: "addItem",
  locations: "addLocation",
  categories: "addCategory",
  reasons: "addReason",
} as const;

const colors: Item["color"][] = [
  "sage",
  "gold",
  "sand",
  "blue",
  "rose",
  "clay",
];
const units: Item["unit"][] = ["kg", "liter", "each"];
const conditions: Item["condition"][] = ["freezer", "fridge", "ambient"];
const reasonTypes = ["waste", "consume"] as const;

function deriveGlyph(name: string) {
  const firstWord = name.trim().split(/\s+/)[0];
  return (firstWord || "").slice(0, 2).toUpperCase();
}

export default function CatalogEntryDialog({
  kind,
  store,
  item,
  initialValue,
  onSave,
  onClose,
}: {
  kind: CatalogKind;
  store: Store;
  // Backward compatibility alias: 'item' or generic 'initialValue'
  item?: Item;
  initialValue?: Item | NamedEntity;
  onSave: (entry: CatalogEntry) => void;
  onClose: () => void;
}) {
  const { locale, t, localizeDigits } = useI18n();

  const targetEntity = (initialValue || item) as Item | NamedEntity | undefined;
  const isEditing = targetEntity !== undefined;
  const targetItem =
    kind === "items" && isEditing ? (targetEntity as Item) : undefined;
  const targetNamedEntity =
    kind !== "items" && isEditing ? (targetEntity as NamedEntity) : undefined;

  const [nameFa, setNameFa] = useState(targetEntity?.name.fa ?? "");
  const [nameEn, setNameEn] = useState(targetEntity?.name.en ?? "");
  const [locationCondition, setLocationCondition] = useState<
    "ambient" | "fridge" | "freezer"
  >((targetNamedEntity?.type as "ambient" | "fridge" | "freezer") ?? "ambient");
  const [categoryId, setCategoryId] = useState(
    targetItem?.categoryId ?? store.categories[0]?.id ?? "",
  );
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
  const trimmedEn = nameEn.trim();
  const primaryName = trimmedEn || trimmedFa;
  const needsCategory = kind === "items";
  const canSave = Boolean(trimmedFa) && (!needsCategory || Boolean(categoryId));

  const submit = (event: FormEvent) => {
    event.preventDefault();
    if (!canSave) return;
    const id = isEditing ? targetEntity.id : crypto.randomUUID();
    const active = isEditing ? (targetEntity.active ?? true) : true;
    const name = { fa: trimmedFa, en: primaryName };

    if (kind === "items") {
      // The avatar glyph follows the name only when the name actually changes,
      // so editing other fields keeps the existing avatar.
      const nameUnchanged =
        targetItem !== undefined &&
        targetItem.name.fa === trimmedFa &&
        targetItem.name.en === primaryName;
      const fields = {
        name,
        categoryId,
        unit,
        condition,
        glyph:
          targetItem && nameUnchanged
            ? targetItem.glyph
            : deriveGlyph(primaryName),
        color,
        minStock: minStockDraft === "" ? undefined : Number(minStockDraft),
      };
      onSave({
        kind,
        value: targetItem
          ? { ...targetItem, ...fields }
          : { ...fields, id, active },
      });
      return;
    }

    if (kind === "locations") {
      onSave({
        kind,
        value: {
          id,
          name,
          type: locationCondition,
          active,
        },
      });
      return;
    }

    if (kind === "reasons") {
      onSave({
        kind,
        value: {
          id,
          name,
          type: reasonType,
          isOther: requiresDescription,
          active,
        },
      });
      return;
    }

    onSave({ kind, value: { id, name, active } });
  };

  return (
    <div
      className="dialog-backdrop"
      role="presentation"
      onMouseDown={(event) => event.target === event.currentTarget && onClose()}
    >
      <form
        className="dialog dialog--form"
        role="dialog"
        aria-modal="true"
        aria-labelledby="catalog-dialog-title"
        onSubmit={submit}
      >
        <IconButton
          type="button"
          icon="close"
          label={t("close")}
          className="dialog__close"
          onClick={onClose}
        />
        <h2 id="catalog-dialog-title">
          {isEditing
            ? kind === "items"
              ? t("itemSettings")
              : `${t("edit")} ${t(kind)}`
            : t(catalogTitleKeys[kind])}
        </h2>
        <div className="catalog-form">
          <TextField
            label={t("nameFa")}
            value={nameFa}
            onChange={(event) => setNameFa(event.target.value)}
            autoFocus
            required
          />
          <TextField
            label={t("nameEn")}
            value={nameEn}
            onChange={(event) => setNameEn(event.target.value)}
            dir="ltr"
          />

          {kind === "locations" && (
            <SelectField
              label={t("storageCondition")}
              value={locationCondition}
              onChange={(e) =>
                setLocationCondition(
                  e.target.value as "ambient" | "fridge" | "freezer",
                )
              }
            >
              <option value="ambient">{t("ambient")}</option>
              <option value="fridge">{t("fridge")}</option>
              <option value="freezer">{t("freezer")}</option>
            </SelectField>
          )}

          {kind === "items" && (
            <>
              <SelectField
                label={t("category")}
                value={categoryId}
                onChange={(event) => setCategoryId(event.target.value)}
              >
                {store.categories.map((category) => (
                  <option value={category.id} key={category.id}>
                    {category.name[locale]}
                  </option>
                ))}
              </SelectField>
              <div className="form-row">
                <SelectField
                  label={t("unit")}
                  value={unit}
                  onChange={(event) =>
                    setUnit(event.target.value as Item["unit"])
                  }
                >
                  {units.map((entry) => (
                    <option value={entry} key={entry}>
                      {t(entry)}
                    </option>
                  ))}
                </SelectField>
                <SelectField
                  label={t("conditions")}
                  value={condition}
                  onChange={(event) =>
                    setCondition(event.target.value as Item["condition"])
                  }
                >
                  {conditions.map((entry) => (
                    <option value={entry} key={entry}>
                      {t(entry)}
                    </option>
                  ))}
                </SelectField>
              </div>
              <TextField
                label={t("minimumStock")}
                inputMode="decimal"
                value={localizeDigits(minStockDraft)}
                onChange={(event) =>
                  setMinStockDraft(sanitizeDecimal(event.target.value))
                }
                placeholder={t("notSet")}
              />
              <p className="field-hint">{t("minStockHint")}</p>
              <div className="field">
                <span className="field__label">{t("color")}</span>
                <div className="swatch-row">
                  {colors.map((entry) => (
                    <button
                      type="button"
                      key={entry}
                      aria-pressed={color === entry}
                      className={`item-avatar item-avatar--${entry} swatch`}
                      onClick={() => setColor(entry)}
                    >
                      {deriveGlyph(primaryName) || "·"}
                    </button>
                  ))}
                </div>
              </div>
            </>
          )}

          {kind === "reasons" && (
            <>
              <SelectField
                label={t("reasonType")}
                value={reasonType}
                onChange={(event) =>
                  setReasonType(event.target.value as typeof reasonType)
                }
              >
                {reasonTypes.map((entry) => (
                  <option value={entry} key={entry}>
                    {t(entry)}
                  </option>
                ))}
              </SelectField>
              <label className="check-row">
                <input
                  type="checkbox"
                  checked={requiresDescription}
                  onChange={(event) =>
                    setRequiresDescription(event.target.checked)
                  }
                />
                <span>{t("requiresDescription")}</span>
              </label>
            </>
          )}
        </div>
        <div className="dialog__actions">
          <Button type="submit" disabled={!canSave}>
            {t("save")}
          </Button>
          <Button type="button" variant="secondary" onClick={onClose}>
            {t("cancel")}
          </Button>
        </div>
      </form>
    </div>
  );
}
