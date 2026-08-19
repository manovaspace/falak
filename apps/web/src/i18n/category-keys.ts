import type { CategorySlug } from "@fryto/ops-core";

import type { MessageKey } from "@/i18n";

export const CATEGORY_KEYS: Record<CategorySlug, MessageKey> = {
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
