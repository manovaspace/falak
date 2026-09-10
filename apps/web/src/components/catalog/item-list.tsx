"use client";

import type { CategorySlug, Item } from "@fryto/ops-core";
import { Button, cn } from "@manovaspace/ui";
import { ItemThumb } from "@/components/catalog/item-thumb";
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
    return <p className="text-muted-foreground">{t("catalog.noItems")}</p>;
  }

  return (
    <ul className="divide-y divide-border">
      {items.map((item) => (
        <li
          key={item.id}
          className="flex flex-col gap-2 py-3 sm:flex-row sm:items-center sm:justify-between"
        >
          <div className="flex min-w-0 items-center gap-3">
            <ItemThumb imageSlug={item.imageSlug} size={44} />
            <div className="min-w-0">
              <div className="flex items-center gap-2 flex-wrap">
                <p
                  className={cn(
                    "font-medium",
                    item.active
                      ? "text-foreground"
                      : "text-muted-foreground line-through",
                  )}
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
              <p className="flex flex-wrap items-center gap-x-1 text-sm mt-0.5 text-muted-foreground">
                <span>
                  {t(CATEGORY_KEYS[item.categorySlug])}
                  {" / "}
                  {t(UNIT_KEYS[item.unit])}
                </span>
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
