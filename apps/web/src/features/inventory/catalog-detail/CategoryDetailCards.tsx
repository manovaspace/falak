"use client";

import { useI18n } from "../../../lib/i18n";
import { localizedName } from "../../../lib/localized-name";
import type { NamedEntity } from "../../../lib/store";
import { useCategories } from "../api/lookups";
import { LinkedItems } from "./LinkedItems";

export function CategoryDetailCards({ category }: { category: NamedEntity }) {
  const { locale, t } = useI18n();
  const categories = useCategories(Boolean(category.parentId));
  const parent = category.parentId
    ? categories.data?.find((entry) => entry.id === category.parentId)
    : undefined;
  const hasEnglishName =
    Boolean(category.name.en) && category.name.en !== category.name.fa;

  return (
    <div className="flex flex-col gap-6">
      {(hasEnglishName || category.parentId || category.iconSlug) && (
        <dl className="grid grid-cols-2 gap-3 text-xs">
          {hasEnglishName && (
            <div>
              <dt className="text-muted-foreground">{t("nameEn")}</dt>
              <dd dir="ltr" className="m-0 mt-0.5 font-medium text-foreground">
                {category.name.en}
              </dd>
            </div>
          )}
          {category.parentId && (
            <div>
              <dt className="text-muted-foreground">{t("categoryParent")}</dt>
              <dd className="m-0 mt-0.5 font-medium text-foreground">
                {parent ? localizedName(parent, locale) : "—"}
              </dd>
            </div>
          )}
          {category.iconSlug && (
            <div>
              <dt className="text-muted-foreground">{t("categoryIconSlug")}</dt>
              <dd dir="ltr" className="m-0 mt-0.5 font-medium text-foreground">
                {category.iconSlug}
              </dd>
            </div>
          )}
        </dl>
      )}
      <LinkedItems
        heading={t("itemsInCategory")}
        query={{ category_id: category.id, sort: "name_asc" }}
        rowEnd="status"
        showCount
        locale={locale}
      />
    </div>
  );
}
