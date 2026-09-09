import { STORAGE_REQUIREMENTS, type StorageRequirement } from "../domain/enums";
import { computePath } from "../domain/trees";
import {
  type Category,
  type Item,
  type Location,
  type LocationPar,
  type Movement,
  OPS_SCHEMA_VERSION,
  type OpsState,
  type SeedProfile,
} from "../domain/types";

import { STORAGE_KEY } from "./keys";
import { SEED_CATEGORIES } from "./seed/catalog";

function emptyState(): OpsState {
  return {
    schemaVersion: OPS_SCHEMA_VERSION,
    items: [],
    locations: [],
    categories: [],
    locationPars: [],
    movements: [],
    meta: { seededAt: "" },
  };
}

function isBrowser(): boolean {
  return (
    typeof window !== "undefined" && typeof window.localStorage !== "undefined"
  );
}

function asLocationPars(raw: unknown): LocationPar[] {
  if (!Array.isArray(raw)) return [];
  const out: LocationPar[] = [];
  for (const row of raw) {
    if (!row || typeof row !== "object") continue;
    const r = row as Partial<LocationPar>;
    if (typeof r.itemId !== "string" || typeof r.locationId !== "string") {
      continue;
    }
    const par: LocationPar = {
      itemId: r.itemId,
      locationId: r.locationId,
    };
    if (typeof r.minQty === "number" && Number.isFinite(r.minQty)) {
      par.minQty = r.minQty;
    }
    if (typeof r.warnQty === "number" && Number.isFinite(r.warnQty)) {
      par.warnQty = r.warnQty;
    }
    out.push(par);
  }
  return out;
}

type LegacyItem = Partial<Item> & { unitCostIRR?: number };

function inferStorageRequirement(r: Partial<Item>): StorageRequirement {
  if (
    r.storageRequirement &&
    STORAGE_REQUIREMENTS.includes(r.storageRequirement as StorageRequirement)
  ) {
    return r.storageRequirement as StorageRequirement;
  }
  const slug = r.categorySlug;
  if (slug === "protein" || slug === "seafood") return "fridge";
  if (slug === "dairy_eggs" || slug === "produce") return "fridge";
  return "ambient";
}

function inferCategoryId(r: Partial<Item>): string {
  if (typeof r.categoryId === "string" && r.categoryId) return r.categoryId;
  if (typeof r.categorySlug === "string" && r.categorySlug)
    return `cat-${r.categorySlug}`;
  return "cat-other";
}

/** v1/v2 stored money as IRR; v3 stores integer toman (÷10); v5 adds categoryId & storageRequirement. */
function migrateItems(raw: unknown, fromVersion: number): Item[] {
  if (!Array.isArray(raw)) return [];
  const out: Item[] = [];
  for (const row of raw) {
    if (!row || typeof row !== "object") continue;
    const r = row as LegacyItem;
    if (typeof r.id !== "string" || typeof r.name !== "string") continue;

    const item: Item = {
      id: r.id,
      name: r.name,
      categoryId: inferCategoryId(r),
      categorySlug: (r.categorySlug as Item["categorySlug"]) ?? "other",
      storageRequirement: inferStorageRequirement(r),
      unit: r.unit as Item["unit"],
      active: Boolean(r.active),
    };

    if (typeof r.minQty === "number" && Number.isFinite(r.minQty)) {
      item.minQty = r.minQty;
    }
    if (typeof r.warnQty === "number" && Number.isFinite(r.warnQty)) {
      item.warnQty = r.warnQty;
    }
    if (typeof r.imageSlug === "string" && r.imageSlug) {
      item.imageSlug = r.imageSlug;
    }

    if (fromVersion < 3) {
      if (typeof r.unitCostIRR === "number" && Number.isFinite(r.unitCostIRR)) {
        item.unitCostToman = Math.trunc(r.unitCostIRR / 10);
      }
    } else if (
      typeof r.unitCostToman === "number" &&
      Number.isFinite(r.unitCostToman)
    ) {
      item.unitCostToman = r.unitCostToman;
    }

    out.push(item);
  }
  return out;
}

function migrateLocations(raw: unknown): Location[] {
  if (!Array.isArray(raw)) return [];
  const out: Location[] = [];
  for (const row of raw) {
    if (!row || typeof row !== "object") continue;
    const r = row as Partial<Location>;
    if (typeof r.id !== "string" || typeof r.name !== "string") continue;
    const parentId =
      typeof r.parentId === "string" && r.parentId ? r.parentId : null;
    const path =
      typeof r.path === "string" && r.path
        ? r.path
        : computePath(parentId, r.id);
    const depth =
      typeof r.depth === "number" && Number.isFinite(r.depth)
        ? r.depth
        : parentId
          ? 1
          : 0;
    const isFacility =
      typeof r.isFacility === "boolean" ? r.isFacility : !parentId;

    const loc: Location = {
      id: r.id,
      name: r.name,
      parentId,
      path,
      depth,
      isFacility,
      zoneSlug: r.zoneSlug ?? "inventory_storage",
      classSlug: r.classSlug ?? "perishable",
      active: Boolean(r.active),
    };

    if (
      r.storageCapability &&
      STORAGE_REQUIREMENTS.includes(r.storageCapability as StorageRequirement)
    ) {
      loc.storageCapability = r.storageCapability as StorageRequirement;
    }

    out.push(loc);
  }
  return out;
}

function migrateCategories(raw: unknown): Category[] {
  if (Array.isArray(raw) && raw.length > 0) {
    const out: Category[] = [];
    for (const row of raw) {
      if (!row || typeof row !== "object") continue;
      const r = row as Partial<Category>;
      if (typeof r.id !== "string" || typeof r.name !== "string") continue;
      const parentId =
        typeof r.parentId === "string" && r.parentId ? r.parentId : null;
      out.push({
        id: r.id,
        name: r.name,
        parentId,
        path:
          typeof r.path === "string" && r.path
            ? r.path
            : computePath(parentId, r.id),
        depth:
          typeof r.depth === "number" && Number.isFinite(r.depth)
            ? r.depth
            : parentId
              ? 1
              : 0,
        iconSlug: typeof r.iconSlug === "string" ? r.iconSlug : undefined,
        active: Boolean(r.active),
      });
    }
    if (out.length > 0) return out;
  }
  return SEED_CATEGORIES.map((c) => ({ ...c }));
}

function migrateMovements(raw: unknown, fromVersion: number): Movement[] {
  if (!Array.isArray(raw)) return [];
  const out: Movement[] = [];
  for (const m of raw) {
    if (!m || typeof m !== "object") continue;
    const next = { ...(m as Movement) };
    if (fromVersion < 3) {
      if (
        typeof next.unitPrice === "number" &&
        Number.isFinite(next.unitPrice)
      ) {
        next.unitPrice = Math.trunc(next.unitPrice / 10);
      }
      if (
        typeof next.lineTotal === "number" &&
        Number.isFinite(next.lineTotal)
      ) {
        next.lineTotal = Math.trunc(next.lineTotal / 10);
      }
    }
    if ((next.type as string) === "receive") {
      next.type = "intake";
    } else if ((next.type as string) === "issue") {
      next.type = "usage";
    }
    out.push(next);
  }
  return out;
}

/** Migrate stored JSON to current schema. Unknown versions reset to empty. */
export function migrate(raw: unknown): OpsState {
  if (!raw || typeof raw !== "object") {
    return emptyState();
  }
  const obj = raw as Partial<OpsState> & { schemaVersion?: number };
  const version = typeof obj.schemaVersion === "number" ? obj.schemaVersion : 0;

  if (version < 1 || version > OPS_SCHEMA_VERSION) {
    return emptyState();
  }

  // v1 → v2: locationPars; v2 → v3: IRR → toman; v4 → v5: hierarchical locs & categories, 4-action movements
  return {
    schemaVersion: OPS_SCHEMA_VERSION,
    items: migrateItems(obj.items, version),
    locations: migrateLocations(obj.locations),
    categories: migrateCategories(obj.categories),
    locationPars: asLocationPars(obj.locationPars),
    movements: migrateMovements(obj.movements, version),
    meta: {
      seededAt:
        obj.meta && typeof obj.meta.seededAt === "string"
          ? obj.meta.seededAt
          : "",
      ...(obj.meta &&
      (obj.meta.seedProfile === "story" || obj.meta.seedProfile === "qa")
        ? { seedProfile: obj.meta.seedProfile as SeedProfile }
        : {}),
    },
  };
}

/** SSR-safe: returns empty state when window is unavailable. */
export function loadState(): OpsState {
  if (!isBrowser()) {
    return emptyState();
  }
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY);
    if (!raw) {
      return emptyState();
    }
    return migrate(JSON.parse(raw) as unknown);
  } catch {
    return emptyState();
  }
}

/** Client-only. Throws if called during SSR. */
export function saveState(state: OpsState): void {
  if (!isBrowser()) {
    throw new Error("saveState requires a browser environment");
  }
  window.localStorage.setItem(STORAGE_KEY, JSON.stringify(state));
}
