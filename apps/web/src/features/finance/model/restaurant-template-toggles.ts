import {
  type CoreFieldToggles,
  DEFAULT_CORE_FIELD_TOGGLES,
} from "./categories";

function withToggleOverrides(
  overrides: Partial<CoreFieldToggles>,
): CoreFieldToggles {
  return { ...DEFAULT_CORE_FIELD_TOGGLES, ...overrides };
}

const SALES_CORRECTION_TOGGLES = withToggleOverrides({
  person: "hidden",
  item_lines: "hidden",
  period: "hidden",
});
const ITEM_LINES_ONLY_TOGGLES = withToggleOverrides({
  person: "hidden",
  period: "hidden",
});
const SALARY_TOGGLES = withToggleOverrides({
  counterparty: "hidden",
  person: "required",
  item_lines: "hidden",
});
const STAFF_MEALS_TOGGLES = withToggleOverrides({
  person: "required",
  period: "hidden",
});
const PERIOD_ONLY_TOGGLES = withToggleOverrides({
  person: "hidden",
  item_lines: "hidden",
});
const LOGISTICS_TOGGLES = withToggleOverrides({
  item_lines: "hidden",
  period: "hidden",
});
const MINIMAL_TOGGLES = withToggleOverrides({
  person: "hidden",
  item_lines: "hidden",
  period: "hidden",
});
const OWNER_TOGGLES = withToggleOverrides({
  counterparty: "hidden",
  person: "required",
  site: "hidden",
  item_lines: "hidden",
  period: "hidden",
});
const STAFF_ADVANCE_TOGGLES = withToggleOverrides({
  counterparty: "hidden",
  person: "required",
  item_lines: "hidden",
  period: "hidden",
});
const TIPS_TOGGLES = withToggleOverrides({
  counterparty: "hidden",
  item_lines: "hidden",
  attachment: "hidden",
  period: "hidden",
});

export const RESTAURANT_TEMPLATE_TOGGLES: Record<string, CoreFieldToggles> = {
  sales_correction: SALES_CORRECTION_TOGGLES,
  ingredients: ITEM_LINES_ONLY_TOGGLES,
  food_ingredients: ITEM_LINES_ONLY_TOGGLES,
  meat_poultry: ITEM_LINES_ONLY_TOGGLES,
  bread: ITEM_LINES_ONLY_TOGGLES,
  produce: ITEM_LINES_ONLY_TOGGLES,
  beverages: ITEM_LINES_ONLY_TOGGLES,
  packaging: ITEM_LINES_ONLY_TOGGLES,
  salary: SALARY_TOGGLES,
  overtime_bonus: SALARY_TOGGLES,
  employer_insurance: SALARY_TOGGLES,
  staff_meals: STAFF_MEALS_TOGGLES,
  rent: PERIOD_ONLY_TOGGLES,
  utilities: PERIOD_ONLY_TOGGLES,
  water: PERIOD_ONLY_TOGGLES,
  electricity: PERIOD_ONLY_TOGGLES,
  gas: PERIOD_ONLY_TOGGLES,
  logistics: LOGISTICS_TOGGLES,
  repairs_maintenance: ITEM_LINES_ONLY_TOGGLES,
  cleaning_supplies: ITEM_LINES_ONLY_TOGGLES,
  consumables: ITEM_LINES_ONLY_TOGGLES,
  rd: ITEM_LINES_ONLY_TOGGLES,
  marketing: ITEM_LINES_ONLY_TOGGLES,
  bank_platform_fees: MINIMAL_TOGGLES,
  services: ITEM_LINES_ONLY_TOGGLES,
  property_insurance: MINIMAL_TOGGLES,
  other: MINIMAL_TOGGLES,
  other_income: MINIMAL_TOGGLES,
  income_tax: PERIOD_ONLY_TOGGLES,
  municipal_levies: PERIOD_ONLY_TOGGLES,
  equipment: ITEM_LINES_ONLY_TOGGLES,
  renovation_interior: ITEM_LINES_ONLY_TOGGLES,
  owner_withdrawal: OWNER_TOGGLES,
  owner_contribution: OWNER_TOGGLES,
  deposit_lease: PERIOD_ONLY_TOGGLES,
  loan: PERIOD_ONLY_TOGGLES,
  staff_advance: STAFF_ADVANCE_TOGGLES,
  tips: TIPS_TOGGLES,
};
