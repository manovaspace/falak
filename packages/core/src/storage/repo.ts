import {
  type Item,
  type LocationPar,
  type Movement,
  OPS_SCHEMA_VERSION,
  type OpsState,
  type SeedProfile,
} from "../domain/types";

import { STORAGE_KEY } from "./keys";

function emptyState(): OpsState {
  return {
    schemaVersion: OPS_SCHEMA_VERSION,
    items: [],
    locations: [],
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

/** v1/v2 stored money as IRR; v3 stores integer toman (÷10). */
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
      categorySlug: r.categorySlug as Item["categorySlug"],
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

function migrateMovements(raw: unknown, fromVersion: number): Movement[] {
  if (!Array.isArray(raw)) return [];
  if (fromVersion >= 3) {
    return raw as Movement[];
  }
  return (raw as Movement[]).map((m) => {
    if (!m || typeof m !== "object") return m;
    const next = { ...m };
    if (typeof next.unitPrice === "number" && Number.isFinite(next.unitPrice)) {
      next.unitPrice = Math.trunc(next.unitPrice / 10);
    }
    if (typeof next.lineTotal === "number" && Number.isFinite(next.lineTotal)) {
      next.lineTotal = Math.trunc(next.lineTotal / 10);
    }
    return next;
  });
}

/** Migrate stored JSON to current schema. Unknown versions reset to empty. */
export function migrate(raw: unknown): OpsState {
  if (!raw || typeof raw !== "object") {
    return emptyState();
  }
  const obj = raw as Partial<OpsState> & { schemaVersion?: number };
  const version = typeof obj.schemaVersion === "number" ? obj.schemaVersion : 0;

  if (version !== 1 && version !== 2 && version !== OPS_SCHEMA_VERSION) {
    return emptyState();
  }

  // v1 → v2: locationPars; v2 → v3: IRR → toman
  return {
    schemaVersion: OPS_SCHEMA_VERSION,
    items: migrateItems(obj.items, version),
    locations: Array.isArray(obj.locations) ? obj.locations : [],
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
