import type { Item, Location, OpsState } from "../domain/types";
import { OPS_SCHEMA_VERSION } from "../domain/types";

import { loadState, saveState } from "./repo";

const SEED_ITEMS: Item[] = [
  {
    id: "item-chicken-breast",
    name: "Chicken breast",
    categorySlug: "protein",
    unit: "kg",
    unitCostIRR: 2_800_000,
    active: true,
  },
  {
    id: "item-salmon",
    name: "Salmon fillet",
    categorySlug: "seafood",
    unit: "kg",
    unitCostIRR: 4_500_000,
    active: true,
  },
  {
    id: "item-eggs",
    name: "Eggs",
    categorySlug: "dairy_eggs",
    unit: "each",
    unitCostIRR: 45_000,
    active: true,
  },
  {
    id: "item-lettuce",
    name: "Romaine lettuce",
    categorySlug: "produce",
    unit: "kg",
    unitCostIRR: 420_000,
    active: true,
  },
  {
    id: "item-burger-bun",
    name: "Burger bun",
    categorySlug: "bakery",
    unit: "each",
    unitCostIRR: 35_000,
    active: true,
  },
  {
    id: "item-rice",
    name: "Basmati rice",
    categorySlug: "dry_goods",
    unit: "kg",
    unitCostIRR: 380_000,
    active: true,
  },
  {
    id: "item-oil",
    name: "Frying oil",
    categorySlug: "oils_fats",
    unit: "l",
    unitCostIRR: 650_000,
    active: true,
  },
  {
    id: "item-ketchup",
    name: "Ketchup",
    categorySlug: "sauces_condiments",
    unit: "l",
    unitCostIRR: 520_000,
    active: true,
  },
  {
    id: "item-napkins",
    name: "Napkins",
    categorySlug: "disposables",
    unit: "pack",
    unitCostIRR: 180_000,
    active: true,
  },
  {
    id: "item-sanitizer",
    name: "Surface sanitizer",
    categorySlug: "cleaning_chemicals",
    unit: "l",
    unitCostIRR: 410_000,
    active: true,
  },
];

const SEED_LOCATIONS: Location[] = [
  {
    id: "loc-walk-in-cooler",
    name: "Walk-in cooler",
    zoneSlug: "inventory_storage",
    classSlug: "perishable",
    parentId: null,
    active: true,
  },
  {
    id: "loc-dry-store",
    name: "Dry store A",
    zoneSlug: "inventory_storage",
    classSlug: "non_perishable",
    parentId: null,
    active: true,
  },
  {
    id: "loc-secure-locker",
    name: "Secure locker",
    zoneSlug: "inventory_storage",
    classSlug: "controlled_access",
    parentId: null,
    active: true,
  },
  {
    id: "loc-cold-prep",
    name: "Cold prep rail",
    zoneSlug: "active_service",
    classSlug: "cold_line",
    parentId: null,
    active: true,
  },
  {
    id: "loc-fry-station",
    name: "Fry station",
    zoneSlug: "active_service",
    classSlug: "hot_line",
    parentId: null,
    active: true,
  },
  {
    id: "loc-chem-shelf",
    name: "Chem shelf",
    zoneSlug: "operational_utility",
    classSlug: "chemical_hazardous",
    parentId: null,
    active: true,
  },
];

function buildSeedState(): OpsState {
  return {
    schemaVersion: OPS_SCHEMA_VERSION,
    items: SEED_ITEMS,
    locations: SEED_LOCATIONS,
    movements: [],
    meta: { seededAt: new Date().toISOString() },
  };
}

/** Seed localStorage when empty or never seeded. Idempotent if data exists. */
export function ensureSeeded(): OpsState {
  const current = loadState();
  const hasData =
    current.items.length > 0 ||
    current.locations.length > 0 ||
    current.movements.length > 0 ||
    Boolean(current.meta.seededAt);

  if (hasData) {
    return current;
  }

  const seeded = buildSeedState();
  saveState(seeded);
  return seeded;
}

/** Replace state with a fresh seed (manager reset). */
export function reseed(): OpsState {
  const seeded = buildSeedState();
  saveState(seeded);
  return seeded;
}

export { SEED_ITEMS, SEED_LOCATIONS };
