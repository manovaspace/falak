/** Fixed domain enums from Ops PRD — do not invent new zones/classes. */

export const ZONE_SLUGS = [
  "inventory_storage",
  "active_service",
  "operational_utility",
] as const;

export type ZoneSlug = (typeof ZONE_SLUGS)[number];

export const ZONE_LABELS: Record<ZoneSlug, string> = {
  inventory_storage: "Inventory Storage (Back-of-House Stock)",
  active_service: "Active Service Storage (Point-of-Use)",
  operational_utility: "Operational & Utility Storage (Non-Food)",
};

export const CLASS_SLUGS = [
  "perishable",
  "non_perishable",
  "controlled_access",
  "cold_line",
  "hot_line",
  "foh_station",
  "chemical_hazardous",
  "packaging_paper",
  "hardware_ffe",
] as const;

export type ClassSlug = (typeof CLASS_SLUGS)[number];

export const CLASS_ZONE: Record<ClassSlug, ZoneSlug> = {
  perishable: "inventory_storage",
  non_perishable: "inventory_storage",
  controlled_access: "inventory_storage",
  cold_line: "active_service",
  hot_line: "active_service",
  foh_station: "active_service",
  chemical_hazardous: "operational_utility",
  packaging_paper: "operational_utility",
  hardware_ffe: "operational_utility",
};

export const CLASS_LABELS: Record<ClassSlug, string> = {
  perishable: "Perishable (Cold/Frozen)",
  non_perishable: "Non-Perishable (Ambient)",
  controlled_access: "Controlled Access (Secure)",
  cold_line: "Cold Line Storage",
  hot_line: "Hot Line Storage",
  foh_station: "Front-of-House (FOH) Stations",
  chemical_hazardous: "Chemical & Hazardous (Sanitation)",
  packaging_paper: "Packaging & Paper Goods",
  hardware_ffe: "Hardware & FF&E",
};

export const FOOD_CATEGORY_SLUGS = [
  "protein",
  "seafood",
  "dairy_eggs",
  "produce",
  "bakery",
  "dry_goods",
  "oils_fats",
  "sauces_condiments",
  "spices",
  "beverages",
] as const;

export const NON_FOOD_CATEGORY_SLUGS = [
  "disposables",
  "packaging",
  "cleaning_chemicals",
  "smallwares",
  "equipment",
  "uniforms",
  "office",
  "other",
] as const;

export const CATEGORY_SLUGS = [
  ...FOOD_CATEGORY_SLUGS,
  ...NON_FOOD_CATEGORY_SLUGS,
] as const;

export type CategorySlug = (typeof CATEGORY_SLUGS)[number];

export const CATEGORY_PARENT: Record<CategorySlug, "food" | "non_food"> = {
  protein: "food",
  seafood: "food",
  dairy_eggs: "food",
  produce: "food",
  bakery: "food",
  dry_goods: "food",
  oils_fats: "food",
  sauces_condiments: "food",
  spices: "food",
  beverages: "food",
  disposables: "non_food",
  packaging: "non_food",
  cleaning_chemicals: "non_food",
  smallwares: "non_food",
  equipment: "non_food",
  uniforms: "non_food",
  office: "non_food",
  other: "non_food",
};

export const CATEGORY_LABELS: Record<CategorySlug, string> = {
  protein: "Protein",
  seafood: "Seafood",
  dairy_eggs: "Dairy & Eggs",
  produce: "Produce",
  bakery: "Bakery",
  dry_goods: "Dry Goods",
  oils_fats: "Oils & Fats",
  sauces_condiments: "Sauces & Condiments",
  spices: "Spices",
  beverages: "Beverages",
  disposables: "Disposables",
  packaging: "Packaging",
  cleaning_chemicals: "Cleaning Chemicals",
  smallwares: "Smallwares",
  equipment: "Equipment",
  uniforms: "Uniforms",
  office: "Office",
  other: "Other",
};

export const UNIT_SLUGS = [
  "each",
  "g",
  "kg",
  "ml",
  "l",
  "box",
  "pack",
  "portion",
] as const;

export type UnitSlug = (typeof UNIT_SLUGS)[number];

export const UNIT_LABELS_FA: Record<UnitSlug, string> = {
  kg: "کیلوگرم",
  g: "گرم",
  l: "لیتر",
  ml: "میلی‌لیتر",
  each: "عدد",
  pack: "بسته",
  box: "جعبه",
  portion: "پیاله",
};

export function formatUnitFa(unit: string): string {
  if (unit in UNIT_LABELS_FA) {
    return UNIT_LABELS_FA[unit as UnitSlug];
  }
  return unit;
}

export const MOVEMENT_TYPES = [
  "receive",
  "transfer",
  "waste",
  "adjust",
  "issue",
] as const;

export type MovementType = (typeof MOVEMENT_TYPES)[number];

export const MOVEMENT_SOURCES = ["manual", "counter", "import"] as const;

export type MovementSource = (typeof MOVEMENT_SOURCES)[number];

export const WASTE_REASON_CODES = [
  "spoiled",
  "damaged",
  "prep_error",
  "other",
] as const;

export type WasteReasonCode = (typeof WASTE_REASON_CODES)[number];

export const WASTE_REASON_LABELS: Record<WasteReasonCode, string> = {
  spoiled: "Spoiled",
  damaged: "Damaged",
  prep_error: "Prep error",
  other: "Other",
};

export const SESSION_ROLES = ["staff", "manager"] as const;

export type SessionRole = (typeof SESSION_ROLES)[number];
