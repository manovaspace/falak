"use client";

import {
  Button,
  Checkbox,
  DecimalInput,
  SearchInput,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
  Spinner,
} from "@manovaspace/ui";
import {
  type FormEvent,
  type KeyboardEvent as ReactKeyboardEvent,
  useEffect,
  useState,
} from "react";
import { InlineLoadError } from "../../components/InlineLoadError";
import ResponsiveSheet from "../../components/Sheet";
import { TextField } from "../../components/ui";
import { countLabel } from "../../lib/count-label";
import { useCategories } from "../../lib/data/inventory-lookups";
import { useI18n } from "../../lib/i18n";
import { filterItemLogos, itemLogoSrc } from "../../lib/item-logos";
import type {
  CatalogEntry,
  CatalogKind,
  Item,
  NamedEntity,
} from "../../lib/store";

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
const units: Item["unit"][] = ["kg", "liter", "each", "pack"];
const conditions: Item["condition"][] = ["freezer", "fridge", "ambient"];
const reasonTypes = ["waste", "consume"] as const;

function deriveGlyph(name: string) {
  const firstWord = name.trim().split(/\s+/)[0];
  return (firstWord || "").slice(0, 2).toUpperCase();
}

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
  const { locale, t, localizeDigits } = useI18n();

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
    const name = { fa: trimmedFa, en: trimmedFa };

    if (kind === "items") {
      // The fallback glyph follows the Persian name only when that name changes,
      // so editing other fields keeps the existing avatar.
      const nameUnchanged =
        targetItem !== undefined && targetItem.name.fa === trimmedFa;
      const fields = {
        name,
        categoryId,
        unit,
        condition,
        imageSlug,
        glyph:
          targetItem && nameUnchanged
            ? targetItem.glyph
            : deriveGlyph(trimmedFa),
        color,
        minStock: minStockDraft === "" ? undefined : Number(minStockDraft),
      };
      commit({
        kind,
        value: targetItem
          ? { ...targetItem, ...fields }
          : { ...fields, id, active },
      });
      return;
    }

    if (kind === "locations") {
      commit({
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
      commit({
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

    commit({ kind, value: { id, name, active } });
  };

  // Enter in a form field would submit the dialog; Escape clears the icon
  // search instead of closing the whole form while there is a query.
  const onLogoSearchKeyDown = (event: ReactKeyboardEvent<HTMLInputElement>) => {
    if (event.key === "Enter") {
      event.preventDefault();
      return;
    }
    if (event.key === "Escape" && logoQuery) {
      event.preventDefault();
      event.stopPropagation();
      setLogoQuery("");
    }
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
            <div className="flex flex-col gap-1.5">
              <label
                htmlFor="catalog-location-condition"
                className="text-xs font-semibold text-foreground"
              >
                {t("storageCondition")}
              </label>
              <Select
                value={locationCondition}
                onValueChange={(val: string) =>
                  setLocationCondition(val as "ambient" | "fridge" | "freezer")
                }
              >
                <SelectTrigger
                  id="catalog-location-condition"
                  className="h-10 text-sm rounded-lg border-border bg-card text-foreground"
                >
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="ambient">{t("ambient")}</SelectItem>
                  <SelectItem value="fridge">{t("fridge")}</SelectItem>
                  <SelectItem value="freezer">{t("freezer")}</SelectItem>
                </SelectContent>
              </Select>
            </div>
          )}

          {kind === "items" && (
            <>
              <div className="flex flex-col gap-1.5">
                <label
                  htmlFor="catalog-item-category"
                  className="text-xs font-semibold text-foreground"
                >
                  {t("category")}
                </label>
                <Select
                  value={categoryId || undefined}
                  onValueChange={(val: string) => setCategoryPick(val)}
                  disabled={categories.status !== "ready"}
                >
                  <SelectTrigger
                    id="catalog-item-category"
                    className="h-10 text-sm rounded-lg border-border bg-card text-foreground"
                  >
                    <SelectValue
                      placeholder={
                        (t as unknown as (key: string) => string | undefined)(
                          "chooseCategory",
                        ) || t("category")
                      }
                    />
                  </SelectTrigger>
                  <SelectContent className="max-h-60">
                    {(categories.data ?? []).map((category) => (
                      <SelectItem value={category.id} key={category.id}>
                        {category.name[locale]}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                {categories.status === "error" && (
                  <InlineLoadError
                    message={t("listLoadFailed")}
                    onRetry={categories.retry}
                  />
                )}
              </div>
              <div className="grid grid-cols-2 gap-3">
                <div className="flex flex-col gap-1.5">
                  <label
                    htmlFor="catalog-item-unit"
                    className="text-xs font-semibold text-foreground"
                  >
                    {t("unit")}
                  </label>
                  <Select
                    value={unit}
                    onValueChange={(val: string) =>
                      setUnit(val as Item["unit"])
                    }
                  >
                    <SelectTrigger
                      id="catalog-item-unit"
                      className="h-10 text-sm rounded-lg border-border bg-card text-foreground"
                    >
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      {units.map((entry) => (
                        <SelectItem value={entry} key={entry}>
                          {t(entry)}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>
                <div className="flex flex-col gap-1.5">
                  <label
                    htmlFor="catalog-item-condition"
                    className="text-xs font-semibold text-foreground"
                  >
                    {t("conditions")}
                  </label>
                  <Select
                    value={condition}
                    onValueChange={(val: string) =>
                      setCondition(val as Item["condition"])
                    }
                  >
                    <SelectTrigger
                      id="catalog-item-condition"
                      className="h-10 text-sm rounded-lg border-border bg-card text-foreground"
                    >
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      {conditions.map((entry) => (
                        <SelectItem value={entry} key={entry}>
                          {t(entry)}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>
              </div>
              <div className="flex flex-col gap-1.5">
                <label
                  htmlFor="catalog-min-stock"
                  className="text-xs font-semibold text-foreground"
                >
                  {t("minimumStock")}
                </label>
                <DecimalInput
                  id="catalog-min-stock"
                  value={minStockDraft}
                  onValueChange={setMinStockDraft}
                  unitLabel={t(unit)}
                  locale={locale === "fa" ? "fa-IR" : "en-US"}
                  placeholder={t("notSet")}
                  className="h-10 text-sm rounded-lg border-border bg-card text-foreground"
                />
                <p className="field-hint">{t("minStockHint")}</p>
              </div>
              <div className="field">
                <div className="flex items-center justify-between gap-3">
                  <span className="field__label">{t("itemLogo")}</span>
                  <span
                    className="text-xs text-muted-foreground"
                    aria-live="polite"
                  >
                    {localizeDigits(String(filteredLogos.length))}{" "}
                    {countLabel("icon", filteredLogos.length, t)}
                  </span>
                </div>
                <SearchInput
                  className="search-field"
                  type="search"
                  aria-label={t("searchIcons")}
                  placeholder={t("searchIcons")}
                  autoComplete="off"
                  spellCheck={false}
                  value={logoQuery}
                  onChange={(event) => setLogoQuery(event.target.value)}
                  onKeyDown={onLogoSearchKeyDown}
                />
                <button
                  type="button"
                  aria-pressed={imageSlug === null}
                  className="h-9 rounded-xl border border-border bg-card px-3 text-sm text-foreground aria-pressed:border-primary aria-pressed:bg-primary/10"
                  onClick={() => setImageSlug(null)}
                >
                  {t("noLogo")}
                </button>
                {filteredLogos.length === 0 ? (
                  <div className="flex flex-col items-center gap-2 py-3 text-center">
                    <p className="text-sm text-muted-foreground">
                      {t("noIconsFound")}
                    </p>
                    <Button
                      type="button"
                      variant="secondary"
                      onClick={() => setLogoQuery("")}
                    >
                      {t("clearIconSearch")}
                    </Button>
                  </div>
                ) : (
                  <div className="grid grid-cols-6 gap-2 pt-1">
                    {filteredLogos.map((logo) => (
                      <button
                        type="button"
                        key={logo.slug}
                        aria-label={logo.nameFa}
                        aria-pressed={imageSlug === logo.slug}
                        className="flex aspect-square items-center justify-center rounded-xl border border-border bg-card p-1.5 aria-pressed:border-primary aria-pressed:bg-primary/10"
                        onClick={() => setImageSlug(logo.slug)}
                      >
                        <img
                          src={itemLogoSrc(logo.slug)}
                          alt=""
                          className="size-full object-contain"
                        />
                      </button>
                    ))}
                  </div>
                )}
              </div>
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
                      {itemLogoSrc(imageSlug) && (
                        <img
                          src={itemLogoSrc(imageSlug)}
                          alt=""
                          className="item-avatar__logo"
                        />
                      )}
                    </button>
                  ))}
                </div>
              </div>
            </>
          )}

          {kind === "reasons" && (
            <>
              <div className="flex flex-col gap-1.5">
                <label
                  htmlFor="catalog-reason-type"
                  className="text-xs font-semibold text-foreground"
                >
                  {t("reasonType")}
                </label>
                <Select
                  value={reasonType}
                  onValueChange={(val: string) =>
                    setReasonType(val as (typeof reasonTypes)[number])
                  }
                >
                  <SelectTrigger
                    id="catalog-reason-type"
                    className="h-10 text-sm rounded-lg border-border bg-card text-foreground"
                  >
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {reasonTypes.map((entry) => (
                      <SelectItem value={entry} key={entry}>
                        {t(entry)}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
              <label
                htmlFor="catalog-requires-description"
                className="check-row"
              >
                <Checkbox
                  id="catalog-requires-description"
                  checked={requiresDescription}
                  onCheckedChange={(checked) =>
                    setRequiresDescription(checked === true)
                  }
                />
                <span>{t("requiresDescription")}</span>
              </label>
            </>
          )}
        </div>
      </form>
    </ResponsiveSheet>
  );
}
