"use client";

import type {
  Category,
  Item,
  Location,
  LocationPar,
  StorageRequirement,
} from "@fryto/ops-core";
import {
  CATEGORY_SLUGS,
  type CategorySlug,
  UNIT_SLUGS,
  type UnitSlug,
  validateParThresholds,
} from "@fryto/ops-core";
import { Button } from "@manovaspace/ui";
import type { FormEvent } from "react";
import { ItemHeroPreview } from "@/components/catalog/item-thumb";
import { useT } from "@/components/i18n/locale-provider";
import { CATEGORY_KEYS, UNIT_KEYS } from "@/i18n";

export interface ItemFormValues {
  name: string;
  categorySlug: CategorySlug;
  storageRequirement: StorageRequirement;
  unit: UnitSlug;
  minQty: string;
  warnQty: string;
  imageSlug: string;
  active: boolean;
}

export interface LocationParFormRow {
  key: string;
  locationId: string;
  minQty: string;
  warnQty: string;
}

export const emptyItemForm = (): ItemFormValues => ({
  name: "",
  categorySlug: "protein",
  storageRequirement: "fridge",
  unit: "kg",
  minQty: "",
  warnQty: "",
  imageSlug: "",
  active: true,
});

export function itemToForm(item: Item): ItemFormValues {
  return {
    name: item.name,
    categorySlug: item.categorySlug,
    storageRequirement: item.storageRequirement ?? "ambient",
    unit: item.unit,
    minQty: item.minQty !== undefined ? String(item.minQty) : "",
    warnQty: item.warnQty !== undefined ? String(item.warnQty) : "",
    imageSlug: item.imageSlug ?? "",
    active: item.active,
  };
}

function parseOptionalNonNeg(raw: string): number | undefined | "invalid" {
  const t = raw.trim();
  if (!t) return undefined;
  const n = Number(t);
  if (!Number.isFinite(n) || n < 0) return "invalid";
  return n;
}

export function parseItemForm(values: ItemFormValues): Omit<Item, "id"> | null {
  const name = values.name.trim();
  if (!name) return null;
  const minQty = parseOptionalNonNeg(values.minQty);
  const warnQty = parseOptionalNonNeg(values.warnQty);
  if (minQty === "invalid" || warnQty === "invalid") return null;
  if (validateParThresholds(minQty, warnQty)) return null;
  const imageSlugRaw = values.imageSlug.trim();
  let imageSlug: string | undefined;
  if (imageSlugRaw) {
    if (!/^[a-z0-9]+(?:-[a-z0-9]+)*$/.test(imageSlugRaw)) return null;
    imageSlug = imageSlugRaw;
  }
  return {
    name,
    categoryId: `cat-${values.categorySlug}`,
    categorySlug: values.categorySlug,
    storageRequirement: values.storageRequirement ?? "ambient",
    unit: values.unit,
    minQty,
    warnQty,
    imageSlug,
    active: values.active,
  };
}

export function locationParsToForm(
  itemId: string,
  pars: LocationPar[],
): LocationParFormRow[] {
  return pars
    .filter((p) => p.itemId === itemId)
    .map((p) => ({
      key: `par-${p.itemId}-${p.locationId}`,
      locationId: p.locationId,
      minQty: p.minQty !== undefined ? String(p.minQty) : "",
      warnQty: p.warnQty !== undefined ? String(p.warnQty) : "",
    }));
}

export function parseLocationParForms(
  itemId: string,
  rows: LocationParFormRow[],
): LocationPar[] | null {
  const out: LocationPar[] = [];
  const seen = new Set<string>();
  for (const row of rows) {
    if (!row.locationId) continue;
    if (seen.has(row.locationId)) return null;
    seen.add(row.locationId);
    const minQty = parseOptionalNonNeg(row.minQty);
    const warnQty = parseOptionalNonNeg(row.warnQty);
    if (minQty === "invalid" || warnQty === "invalid") return null;
    if (minQty === undefined && warnQty === undefined) continue;
    if (validateParThresholds(minQty, warnQty)) return null;
    out.push({ itemId, locationId: row.locationId, minQty, warnQty });
  }
  return out;
}

const fieldClass =
  "mt-1 w-full rounded-md border border-input bg-background px-3 py-2 text-base text-foreground outline-none focus:ring-2 focus:ring-ring";

export function ItemForm({
  values,
  onChange,
  onSubmit,
  onCancel,
  submitLabel,
  locations,
  categories,
  showLocationPars = false,
  locationPars,
  onLocationParsChange,
}: {
  values: ItemFormValues;
  onChange: (v: ItemFormValues) => void;
  onSubmit: (e: FormEvent) => void;
  onCancel?: () => void;
  submitLabel: string;
  locations: Location[];
  categories?: Category[];
  showLocationPars?: boolean;
  locationPars?: LocationParFormRow[];
  onLocationParsChange?: (next: LocationParFormRow[]) => void;
}) {
  const t = useT();
  const activeLocations = locations.filter((l) => l.active);

  return (
    <form
      className="space-y-4"
      onSubmit={(e) => {
        e.preventDefault();
        onSubmit(e);
      }}
    >
      <label className="block text-sm font-medium text-foreground">
        {t("common.name")}
        <input
          className={fieldClass}
          value={values.name}
          onChange={(e) => onChange({ ...values, name: e.target.value })}
          required
          autoComplete="off"
        />
      </label>
      <p className="text-xs text-muted-foreground">{t("catalog.nameHelp")}</p>

      <label className="block text-sm font-medium text-foreground">
        {t("catalog.category")}
        <select
          className={fieldClass}
          value={values.categorySlug}
          onChange={(e) =>
            onChange({
              ...values,
              categorySlug: e.target.value as CategorySlug,
            })
          }
        >
          {categories ? (
            <>
              {!categories.some((row) => row.slug === values.categorySlug) ? (
                <option value={values.categorySlug}>
                  {CATEGORY_KEYS[values.categorySlug]
                    ? t(CATEGORY_KEYS[values.categorySlug])
                    : values.categorySlug}
                </option>
              ) : null}
              {categories.map((row) => (
                <option key={row.id} value={row.slug}>
                  {row.name}
                </option>
              ))}
            </>
          ) : (
            CATEGORY_SLUGS.map((slug) => (
              <option key={slug} value={slug}>
                {t(CATEGORY_KEYS[slug])}
              </option>
            ))
          )}
        </select>
      </label>

      <label className="block text-sm font-medium text-foreground">
        {t("catalog.unit")}
        <select
          className={fieldClass}
          value={values.unit}
          onChange={(e) =>
            onChange({ ...values, unit: e.target.value as UnitSlug })
          }
        >
          {UNIT_SLUGS.map((slug) => (
            <option key={slug} value={slug}>
              {t(UNIT_KEYS[slug])}
            </option>
          ))}
        </select>
      </label>

      {/* Storage Requirement */}
      <label className="block text-sm font-medium text-foreground">
        {t("catalog.storageRequirement")}
        <select
          className={fieldClass}
          value={values.storageRequirement}
          onChange={(e) =>
            onChange({
              ...values,
              storageRequirement: e.target.value as StorageRequirement,
            })
          }
        >
          <option value="icebox">❄️ {t("catalog.storageIcebox")}</option>
          <option value="fridge">🧊 {t("catalog.storageFridge")}</option>
          <option value="ambient">📦 {t("catalog.storageAmbient")}</option>
        </select>
      </label>

      <label className="block text-sm font-medium text-foreground">
        {t("catalog.imageSlug")}
        <input
          className={fieldClass}
          value={values.imageSlug}
          onChange={(e) => onChange({ ...values, imageSlug: e.target.value })}
          autoComplete="off"
          spellCheck={false}
          placeholder="chicken-breast"
        />
      </label>
      <p className="text-xs text-muted-foreground">
        {t("catalog.imageSlugHelp")}
      </p>
      <ItemHeroPreview
        imageSlug={values.imageSlug.trim() || undefined}
        name={values.name}
      />

      <fieldset className="space-y-3 border-0 p-0">
        <legend className="text-sm font-medium text-foreground">
          {t("catalog.housePars")}
        </legend>
        <p className="text-xs text-muted-foreground">
          {t("catalog.houseParsHelp")}
        </p>
        <div className="grid grid-cols-2 gap-3">
          <label className="block text-sm font-medium text-foreground">
            {t("catalog.minQty")}
            <input
              className={fieldClass}
              type="number"
              min={0}
              step="any"
              inputMode="decimal"
              value={values.minQty}
              onChange={(e) => onChange({ ...values, minQty: e.target.value })}
            />
          </label>
          <label className="block text-sm font-medium text-foreground">
            {t("catalog.warnQty")}
            <input
              className={fieldClass}
              type="number"
              min={0}
              step="any"
              inputMode="decimal"
              value={values.warnQty}
              onChange={(e) => onChange({ ...values, warnQty: e.target.value })}
            />
          </label>
        </div>
      </fieldset>

      {showLocationPars && onLocationParsChange && locationPars ? (
        <fieldset className="space-y-3 border-0 p-0">
          <legend className="text-sm font-medium text-foreground">
            {t("catalog.locationPars")}
          </legend>
          <p className="text-xs text-muted-foreground">
            {t("catalog.locationParsHelp")}
          </p>
          <ul className="space-y-3">
            {locationPars.map((row, idx) => (
              <li
                key={row.key}
                className="space-y-2 rounded-md border border-border p-3"
              >
                <label className="block text-sm font-medium text-foreground">
                  {t("move.location")}
                  <select
                    className={fieldClass}
                    value={row.locationId}
                    onChange={(e) => {
                      const next = [...locationPars];
                      next[idx] = { ...row, locationId: e.target.value };
                      onLocationParsChange(next);
                    }}
                  >
                    <option value="">{t("catalog.pickLocation")}</option>
                    {row.locationId &&
                    !activeLocations.some(
                      (location) => location.id === row.locationId,
                    ) ? (
                      <option value={row.locationId}>
                        {t("move.location")}
                      </option>
                    ) : null}
                    {activeLocations.map((loc) => (
                      <option key={loc.id} value={loc.id}>
                        {loc.name}
                      </option>
                    ))}
                  </select>
                </label>
                <div className="grid grid-cols-2 gap-3">
                  <label className="block text-sm font-medium text-foreground">
                    {t("catalog.minQty")}
                    <input
                      className={fieldClass}
                      type="number"
                      min={0}
                      step="any"
                      inputMode="decimal"
                      value={row.minQty}
                      onChange={(e) => {
                        const next = [...locationPars];
                        next[idx] = { ...row, minQty: e.target.value };
                        onLocationParsChange(next);
                      }}
                    />
                  </label>
                  <label className="block text-sm font-medium text-foreground">
                    {t("catalog.warnQty")}
                    <input
                      className={fieldClass}
                      type="number"
                      min={0}
                      step="any"
                      inputMode="decimal"
                      value={row.warnQty}
                      onChange={(e) => {
                        const next = [...locationPars];
                        next[idx] = { ...row, warnQty: e.target.value };
                        onLocationParsChange(next);
                      }}
                    />
                  </label>
                </div>
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  onClick={() =>
                    onLocationParsChange(
                      locationPars.filter((_, i) => i !== idx),
                    )
                  }
                >
                  {t("catalog.removePar")}
                </Button>
              </li>
            ))}
          </ul>
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={() =>
              onLocationParsChange([
                ...locationPars,
                {
                  key: `new-${crypto.randomUUID()}`,
                  locationId: "",
                  minQty: "",
                  warnQty: "",
                },
              ])
            }
          >
            {t("catalog.addLocationPar")}
          </Button>
        </fieldset>
      ) : null}

      <label className="flex items-center gap-2 text-sm font-medium text-foreground">
        <input
          type="checkbox"
          checked={values.active}
          onChange={(e) => onChange({ ...values, active: e.target.checked })}
        />
        {t("common.active")}
      </label>

      <div className="flex flex-wrap gap-2">
        <Button type="submit">{submitLabel}</Button>
        {onCancel ? (
          <Button type="button" variant="outline" onClick={onCancel}>
            {t("common.cancel")}
          </Button>
        ) : null}
      </div>
    </form>
  );
}
