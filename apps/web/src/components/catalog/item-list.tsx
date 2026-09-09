"use client";

import type { CategorySlug, Item } from "@fryto/ops-core";
import { Button } from "@manovaspace/ui";
import { ItemThumb } from "@/components/catalog/item-thumb";
import { TomanAmount } from "@/components/currency";
import { useLocale, useT } from "@/components/i18n/locale-provider";
import { StorageBadge } from "@/components/wizard/storage-badge";
import { displayItemName, type MessageKey, UNIT_KEYS } from "@/i18n";

const CATEGORY_KEYS: Record<CategorySlug, MessageKey> = {
  protein: "category.protein",
  seafood: "category.seafood",
  dairy_eggs: "category.dairy_eggs",
  produce: "category.produce",
  bakery: "category.bakery",
  dry_goods: "category.dry_goods",
  oils_fats: "category.oils_fats",
  sauces_condiments: "category.sauces_condiments",
  spices: "category.spices",
  beverages: "category.beverages",
  disposables: "category.disposables",
  packaging: "category.packaging",
  cleaning_chemicals: "category.cleaning_chemicals",
  smallwares: "category.smallwares",
  equipment: "category.equipment",
  uniforms: "category.uniforms",
  office: "category.office",
  other: "category.other",
};

export function ItemList({
  items,
  onEdit,
  onDeactivate,
}: {
  items: Item[];
  onEdit: (item: Item) => void;
  onDeactivate: (item: Item) => void;
}) {
  const t = useT();
  const { locale } = useLocale();

  if (items.length === 0) {
    return (
      <p style={{ color: "var(--fryto-steel)" }}>{t("catalog.noItems")}</p>
    );
  }

  return (
    <ul className="divide-y" style={{ borderColor: "var(--fryto-steel)" }}>
      {items.map((item) => (
        <li
          key={item.id}
          className="flex flex-col gap-2 py-3 sm:flex-row sm:items-center sm:justify-between"
          style={{ borderColor: "var(--fryto-steel)" }}
        >
          <div className="flex min-w-0 items-center gap-3">
            <ItemThumb imageSlug={item.imageSlug} size={44} />
            <div className="min-w-0">
              <div className="flex items-center gap-2 flex-wrap">
                <p
                  className="font-medium"
                  style={{
                    color: item.active
                      ? "var(--fryto-charcoal)"
                      : "var(--fryto-steel)",
                    textDecoration: item.active ? undefined : "line-through",
                  }}
                >
                  {displayItemName(item, locale)}
                </p>
                {item.storageRequirement && (
                  <StorageBadge
                    requirement={item.storageRequirement}
                    size="sm"
                  />
                )}
              </div>
              <p
                className="flex flex-wrap items-center gap-x-1 text-sm mt-0.5"
                style={{ color: "var(--fryto-steel)" }}
              >
                <span>
                  {t(CATEGORY_KEYS[item.categorySlug])}
                  {" / "}
                  {t(UNIT_KEYS[item.unit])}
                </span>
                {item.unitCostToman !== undefined ? (
                  <>
                    <span aria-hidden="true">/</span>
                    <TomanAmount
                      amountToman={item.unitCostToman}
                      size="0.9em"
                    />
                  </>
                ) : null}
                {!item.active ? (
                  <>
                    <span aria-hidden="true">/</span>
                    <span>{t("common.inactive")}</span>
                  </>
                ) : null}
              </p>
            </div>
          </div>
          <div className="flex gap-2">
            <Button
              type="button"
              size="sm"
              variant="outline"
              onClick={() => onEdit(item)}
            >
              {t("common.edit")}
            </Button>
            {item.active ? (
              <Button
                type="button"
                size="sm"
                variant="outline"
                onClick={() => onDeactivate(item)}
              >
                {t("common.deactivate")}
              </Button>
            ) : null}
          </div>
        </li>
      ))}
    </ul>
  );
}
