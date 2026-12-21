"use client";

import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { TextField } from "../../components/ui";
import { useI18n } from "../../lib/i18n";
import { localizedName } from "../../lib/localized-name";
import type { NamedEntity } from "../../lib/store";
import type { useCategories } from "./api/lookups";

const NO_PARENT_VALUE = "__none__";

function descendantIdsOf(
  categories: readonly NamedEntity[],
  rootId: string,
): Set<string> {
  const blocked = new Set<string>([rootId]);
  let changed = true;
  while (changed) {
    changed = false;
    for (const cat of categories) {
      if (cat.parentId && blocked.has(cat.parentId) && !blocked.has(cat.id)) {
        blocked.add(cat.id);
        changed = true;
      }
    }
  }
  return blocked;
}

export function CatalogCategoryFields({
  categories,
  editingId,
  nameEn,
  setNameEn,
  parentId,
  setParentId,
  iconSlug,
  setIconSlug,
}: {
  categories: ReturnType<typeof useCategories>;
  editingId?: string;
  nameEn: string;
  setNameEn: (value: string) => void;
  parentId: string | null;
  setParentId: (value: string | null) => void;
  iconSlug: string;
  setIconSlug: (value: string) => void;
}) {
  const { locale, t } = useI18n();
  const all = categories.data ?? [];
  const blocked = editingId
    ? descendantIdsOf(all, editingId)
    : new Set<string>();
  const parentOptions = all.filter(
    (category) => category.active !== false && !blocked.has(category.id),
  );
  const selectedValue = parentId ?? NO_PARENT_VALUE;

  return (
    <>
      <TextField
        label={t("nameEn")}
        value={nameEn}
        onChange={(e) => setNameEn(e.target.value)}
        dir="ltr"
      />

      <div className="flex flex-col gap-1.5">
        <label
          htmlFor="catalog-category-parent"
          className="text-xs font-semibold text-foreground"
        >
          {t("categoryParent")}
        </label>
        <Select
          value={selectedValue}
          onValueChange={(val: string) =>
            setParentId(val === NO_PARENT_VALUE ? null : val)
          }
          disabled={categories.status !== "ready"}
        >
          <SelectTrigger id="catalog-category-parent" className="w-full">
            <SelectValue placeholder={t("categoryNoParent")} />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value={NO_PARENT_VALUE}>
              {t("categoryNoParent")}
            </SelectItem>
            {parentOptions.map((category) => (
              <SelectItem value={category.id} key={category.id}>
                {localizedName(category, locale)}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      <TextField
        label={t("categoryIconSlug")}
        value={iconSlug}
        onChange={(e) => setIconSlug(e.target.value)}
        placeholder="package"
        dir="ltr"
      />
    </>
  );
}
