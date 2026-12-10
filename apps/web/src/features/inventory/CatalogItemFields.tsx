"use client";

import {
  Button,
  cn,
  DecimalInput,
  SearchInput,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import type { KeyboardEvent as ReactKeyboardEvent } from "react";
import { InlineLoadError } from "../../components/InlineLoadError";
import {
  itemAvatarBaseClass,
  itemAvatarColorClass,
  itemAvatarLogoClass,
} from "../../components/ItemAvatar";
import { countLabel } from "../../lib/count-label";
import { useI18n } from "../../lib/i18n";
import { type filterItemLogos, itemLogoSrc } from "../../lib/item-logos";
import type { Item } from "../../lib/store";
import type { useCategories } from "./api/lookups";
import { colors, conditions, units } from "./model/catalog-entry";

export function CatalogItemFields({
  categories,
  categoryId,
  setCategoryPick,
  unit,
  setUnit,
  condition,
  setCondition,
  color,
  setColor,
  minStockDraft,
  setMinStockDraft,
  logoQuery,
  setLogoQuery,
  filteredLogos,
  imageSlug,
  setImageSlug,
}: {
  categories: ReturnType<typeof useCategories>;
  categoryId: string;
  setCategoryPick: (value: string) => void;
  unit: Item["unit"];
  setUnit: (value: Item["unit"]) => void;
  condition: Item["condition"];
  setCondition: (value: Item["condition"]) => void;
  color: Item["color"];
  setColor: (value: Item["color"]) => void;
  minStockDraft: string;
  setMinStockDraft: (value: string) => void;
  logoQuery: string;
  setLogoQuery: (value: string) => void;
  filteredLogos: ReturnType<typeof filterItemLogos>;
  imageSlug: string | null;
  setImageSlug: (value: string | null) => void;
}) {
  const { locale, t, localizeDigits } = useI18n();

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
  return (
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
          <SelectTrigger id="catalog-item-category">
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
            onValueChange={(val: string) => setUnit(val as Item["unit"])}
          >
            <SelectTrigger id="catalog-item-unit">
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
            <SelectTrigger id="catalog-item-condition">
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
        />
        <p className="-mt-1 text-xs leading-relaxed text-muted-foreground">
          {t("minStockHint")}
        </p>
      </div>
      <div className="flex flex-col gap-1.5 min-w-0">
        <div className="flex items-center justify-between gap-3">
          <span className="text-xs font-semibold text-foreground">
            {t("itemLogo")}
          </span>
          <span className="text-xs text-muted-foreground" aria-live="polite">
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
            <p className="text-sm text-muted-foreground">{t("noIconsFound")}</p>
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
      <div className="flex flex-col gap-1.5 min-w-0">
        <span className="text-xs font-semibold text-foreground">
          {t("color")}
        </span>
        <div className="flex flex-wrap gap-2 pt-1">
          {colors.map((entry) => (
            <button
              type="button"
              key={entry}
              aria-pressed={color === entry}
              className={cn(
                itemAvatarBaseClass,
                itemAvatarColorClass[entry],
                "size-10 rounded-xl opacity-50 transition duration-150 hover:opacity-85 aria-pressed:opacity-100 aria-pressed:ring-2 aria-pressed:ring-primary aria-pressed:ring-offset-2 aria-pressed:ring-offset-card",
              )}
              onClick={() => setColor(entry)}
            >
              {itemLogoSrc(imageSlug) && (
                <img
                  src={itemLogoSrc(imageSlug)}
                  alt=""
                  className={itemAvatarLogoClass}
                />
              )}
            </button>
          ))}
        </div>
      </div>
    </>
  );
}
