"use client";

import { useI18n } from "../../../lib/i18n";
import type { NamedEntity } from "../../../lib/store";
import { LinkedItems } from "./LinkedItems";

export function CategoryDetailCards({ category }: { category: NamedEntity }) {
  const { locale, t } = useI18n();

  return (
    <div className="flex flex-col gap-6">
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
