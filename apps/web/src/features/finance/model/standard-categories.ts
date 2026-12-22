import type { MessageKey } from "../../../lib/i18n";
import type { CategoryNature } from "./categories";

export type StandardCategoryOption = {
  code: string;
  nature: CategoryNature;
  labelKey: MessageKey;
};

/** Global read-only `transactions.standard_categories` catalog seeded in migration 00062. */
export const STANDARD_CATEGORY_CODES: readonly StandardCategoryOption[] = [
  {
    code: "sales_correction",
    nature: "sales",
    labelKey: "stdCat_sales_correction",
  },
  {
    code: "ingredients",
    nature: "cost_of_sales",
    labelKey: "stdCat_ingredients",
  },
  {
    code: "food_ingredients",
    nature: "cost_of_sales",
    labelKey: "stdCat_food_ingredients",
  },
  {
    code: "meat_poultry",
    nature: "cost_of_sales",
    labelKey: "stdCat_meat_poultry",
  },
  { code: "dairy", nature: "cost_of_sales", labelKey: "stdCat_dairy" },
  { code: "bread", nature: "cost_of_sales", labelKey: "stdCat_bread" },
  { code: "produce", nature: "cost_of_sales", labelKey: "stdCat_produce" },
  { code: "dry_goods", nature: "cost_of_sales", labelKey: "stdCat_dry_goods" },
  { code: "beverages", nature: "cost_of_sales", labelKey: "stdCat_beverages" },
  { code: "packaging", nature: "cost_of_sales", labelKey: "stdCat_packaging" },
  { code: "salary", nature: "staff", labelKey: "stdCat_salary" },
  {
    code: "overtime_bonus",
    nature: "staff",
    labelKey: "stdCat_overtime_bonus",
  },
  {
    code: "employer_insurance",
    nature: "staff",
    labelKey: "stdCat_employer_insurance",
  },
  { code: "staff_meals", nature: "staff", labelKey: "stdCat_staff_meals" },
  { code: "rent", nature: "operating", labelKey: "stdCat_rent" },
  { code: "utilities", nature: "operating", labelKey: "stdCat_utilities" },
  { code: "water", nature: "operating", labelKey: "stdCat_water" },
  { code: "electricity", nature: "operating", labelKey: "stdCat_electricity" },
  { code: "gas", nature: "operating", labelKey: "stdCat_gas" },
  { code: "logistics", nature: "operating", labelKey: "stdCat_logistics" },
  {
    code: "repairs_maintenance",
    nature: "operating",
    labelKey: "stdCat_repairs_maintenance",
  },
  {
    code: "cleaning_supplies",
    nature: "operating",
    labelKey: "stdCat_cleaning_supplies",
  },
  { code: "consumables", nature: "operating", labelKey: "stdCat_consumables" },
  { code: "rd", nature: "operating", labelKey: "stdCat_rd" },
  { code: "marketing", nature: "operating", labelKey: "stdCat_marketing" },
  {
    code: "bank_platform_fees",
    nature: "operating",
    labelKey: "stdCat_bank_platform_fees",
  },
  { code: "services", nature: "operating", labelKey: "stdCat_services" },
  {
    code: "property_insurance",
    nature: "operating",
    labelKey: "stdCat_property_insurance",
  },
  { code: "other", nature: "operating", labelKey: "stdCat_other" },
  {
    code: "other_income",
    nature: "other_income",
    labelKey: "stdCat_other_income",
  },
  { code: "income_tax", nature: "tax", labelKey: "stdCat_income_tax" },
  {
    code: "municipal_levies",
    nature: "tax",
    labelKey: "stdCat_municipal_levies",
  },
  { code: "equipment", nature: "assets", labelKey: "stdCat_equipment" },
  {
    code: "renovation_interior",
    nature: "assets",
    labelKey: "stdCat_renovation_interior",
  },
  {
    code: "owner_withdrawal",
    nature: "owner",
    labelKey: "stdCat_owner_withdrawal",
  },
  {
    code: "owner_contribution",
    nature: "owner",
    labelKey: "stdCat_owner_contribution",
  },
  {
    code: "deposit_lease",
    nature: "financing",
    labelKey: "stdCat_deposit_lease",
  },
  { code: "loan", nature: "financing", labelKey: "stdCat_loan" },
  {
    code: "staff_advance",
    nature: "financing",
    labelKey: "stdCat_staff_advance",
  },
  { code: "tips", nature: "held_for_others", labelKey: "stdCat_tips" },
];
