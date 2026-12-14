import type { MessageKey } from "../../../lib/i18n";
import {
  type CategoryNature,
  type CoreFieldToggles,
  DEFAULT_CORE_FIELD_TOGGLES,
} from "./categories";
import { RESTAURANT_TEMPLATE_TOGGLES } from "./restaurant-template-toggles";

export type RestaurantTemplateItem = {
  slug: string;
  parentSlug?: string;
  depth: 1 | 2 | 3;
  nature: CategoryNature;
  labelKey: MessageKey;
  standardCode: string;
  fieldToggles: CoreFieldToggles;
  sortOrder: number;
};

type TemplateRow = readonly [
  slug: string,
  depth: 1 | 2 | 3,
  nature: CategoryNature,
  labelKey: MessageKey,
  standardCode: string,
  sortOrder: number,
  parentSlug?: string,
];

const TEMPLATE_ROWS: readonly TemplateRow[] = [
  [
    "sales-correction",
    1,
    "sales",
    "stdCat_sales_correction",
    "sales_correction",
    10,
  ],
  ["ingredients", 1, "cost_of_sales", "stdCat_ingredients", "ingredients", 20],
  [
    "food-ingredients",
    2,
    "cost_of_sales",
    "stdCat_food_ingredients",
    "food_ingredients",
    21,
    "ingredients",
  ],
  [
    "meat-poultry",
    3,
    "cost_of_sales",
    "stdCat_meat_poultry",
    "meat_poultry",
    22,
    "food-ingredients",
  ],
  [
    "bread",
    3,
    "cost_of_sales",
    "stdCat_bread",
    "bread",
    23,
    "food-ingredients",
  ],
  [
    "produce",
    3,
    "cost_of_sales",
    "stdCat_produce",
    "produce",
    24,
    "food-ingredients",
  ],
  [
    "beverages",
    3,
    "cost_of_sales",
    "stdCat_beverages",
    "beverages",
    25,
    "food-ingredients",
  ],
  ["packaging", 1, "cost_of_sales", "stdCat_packaging", "packaging", 26],
  ["salary", 1, "staff", "stdCat_salary", "salary", 30],
  ["overtime-bonus", 1, "staff", "stdCat_overtime_bonus", "overtime_bonus", 31],
  [
    "employer-insurance",
    1,
    "staff",
    "stdCat_employer_insurance",
    "employer_insurance",
    32,
  ],
  ["staff-meals", 1, "staff", "stdCat_staff_meals", "staff_meals", 33],
  ["rent", 1, "operating", "stdCat_rent", "rent", 40],
  ["energy", 1, "operating", "stdCat_utilities", "utilities", 41],
  ["water", 2, "operating", "stdCat_water", "water", 42, "energy"],
  [
    "electricity",
    2,
    "operating",
    "stdCat_electricity",
    "electricity",
    43,
    "energy",
  ],
  ["gas", 2, "operating", "stdCat_gas", "gas", 44, "energy"],
  ["logistics", 1, "operating", "stdCat_logistics", "logistics", 45],
  [
    "repairs-maintenance",
    1,
    "operating",
    "stdCat_repairs_maintenance",
    "repairs_maintenance",
    46,
  ],
  [
    "cleaning-supplies",
    1,
    "operating",
    "stdCat_cleaning_supplies",
    "cleaning_supplies",
    47,
  ],
  ["consumables", 1, "operating", "stdCat_consumables", "consumables", 48],
  ["research-development", 1, "operating", "stdCat_rd", "rd", 49],
  ["marketing", 1, "operating", "stdCat_marketing", "marketing", 50],
  [
    "bank-platform-fees",
    1,
    "operating",
    "stdCat_bank_platform_fees",
    "bank_platform_fees",
    51,
  ],
  ["services", 1, "operating", "stdCat_services", "services", 52],
  [
    "property-insurance",
    1,
    "operating",
    "stdCat_property_insurance",
    "property_insurance",
    53,
  ],
  ["other", 1, "operating", "stdCat_other", "other", 54],
  [
    "other-income",
    1,
    "other_income",
    "stdCat_other_income",
    "other_income",
    60,
  ],
  ["income-tax", 1, "tax", "stdCat_income_tax", "income_tax", 70],
  [
    "municipal-levies",
    1,
    "tax",
    "stdCat_municipal_levies",
    "municipal_levies",
    71,
  ],
  ["equipment", 1, "assets", "stdCat_equipment", "equipment", 80],
  [
    "renovation-interior",
    1,
    "assets",
    "stdCat_renovation_interior",
    "renovation_interior",
    81,
  ],
  [
    "owner-withdrawal",
    1,
    "owner",
    "stdCat_owner_withdrawal",
    "owner_withdrawal",
    90,
  ],
  [
    "owner-contribution",
    1,
    "owner",
    "stdCat_owner_contribution",
    "owner_contribution",
    91,
  ],
  [
    "deposit-lease",
    1,
    "financing",
    "stdCat_deposit_lease",
    "deposit_lease",
    100,
  ],
  ["loan", 1, "financing", "stdCat_loan", "loan", 101],
  [
    "staff-advance",
    1,
    "financing",
    "stdCat_staff_advance",
    "staff_advance",
    102,
  ],
  ["tips", 1, "held_for_others", "stdCat_tips", "tips", 110],
];

/** Normalized restaurant category tree covering all 10 closed natures (Money §4.3). */
export const RESTAURANT_CATEGORY_TEMPLATE: readonly RestaurantTemplateItem[] =
  TEMPLATE_ROWS.map(
    ([slug, depth, nature, labelKey, standardCode, sortOrder, parentSlug]) => ({
      slug,
      ...(parentSlug ? { parentSlug } : {}),
      depth,
      nature,
      labelKey,
      standardCode,
      fieldToggles:
        RESTAURANT_TEMPLATE_TOGGLES[standardCode] ?? DEFAULT_CORE_FIELD_TOGGLES,
      sortOrder,
    }),
  );
