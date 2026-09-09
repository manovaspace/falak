import { applyMovement } from "../../domain/movements";
import {
  OPS_SCHEMA_VERSION,
  type OpsState,
  type SeedProfile,
} from "../../domain/types";

import { loadState, saveState } from "../repo";
import {
  SEED_CATEGORIES,
  SEED_ITEMS,
  SEED_LOCATION_PARS,
  SEED_LOCATIONS,
} from "./catalog";
import {
  QA_MOVEMENT_TEMPLATES,
  type SeedMovementTemplate,
  STORY_MOVEMENT_TEMPLATES,
} from "./playlists";

const seedItemById = new Map(SEED_ITEMS.map((item) => [item.id, item]));

/** Fill catalog fields (e.g. imageSlug, storageRequirement, categoryId) from seed when missing on stored items. */
export function backfillItemCatalogFields(state: OpsState): OpsState {
  let changed = false;
  const items = state.items.map((item) => {
    let next = item;
    const seed = seedItemById.get(item.id);
    if (!item.imageSlug && seed?.imageSlug) {
      changed = true;
      next = { ...next, imageSlug: seed.imageSlug };
    }
    if (!next.categoryId) {
      changed = true;
      next = {
        ...next,
        categoryId:
          seed?.categoryId ??
          (item.categorySlug ? `cat-${item.categorySlug}` : "cat-other"),
      };
    }
    if (!next.storageRequirement) {
      changed = true;
      next = {
        ...next,
        storageRequirement: seed?.storageRequirement ?? "ambient",
      };
    }
    return next;
  });

  let locations = state.locations;
  if (
    locations.some(
      (l) => !l.path || l.depth === undefined || l.isFacility === undefined,
    )
  ) {
    changed = true;
    locations = locations.map((l) => ({
      ...l,
      path: l.path ?? `/${l.id}`,
      depth: l.depth ?? (l.parentId ? 1 : 0),
      isFacility: l.isFacility ?? !l.parentId,
      zoneSlug: l.zoneSlug ?? "inventory_storage",
      classSlug: l.classSlug ?? "perishable",
    }));
  }

  let categories = state.categories;
  if (!categories || categories.length === 0) {
    changed = true;
    categories = SEED_CATEGORIES.map((c) => ({ ...c }));
  }

  return changed ? { ...state, items, locations, categories } : state;
}

function catalogState(): OpsState {
  return {
    schemaVersion: OPS_SCHEMA_VERSION,
    items: SEED_ITEMS.map((i) => ({ ...i })),
    locations: SEED_LOCATIONS.map((l) => ({ ...l })),
    categories: SEED_CATEGORIES.map((c) => ({ ...c })),
    locationPars: SEED_LOCATION_PARS.map((p) => ({ ...p })),
    movements: [],
    meta: { seededAt: "" },
  };
}

function playlistFor(profile: SeedProfile): SeedMovementTemplate[] {
  return profile === "story" ? STORY_MOVEMENT_TEMPLATES : QA_MOVEMENT_TEMPLATES;
}

/** Apply playlist templates onto a fresh catalog (balances derived via applyMovement). */
export function buildSeedState(
  profile: SeedProfile = "story",
  nowMs: number = Date.now(),
): OpsState {
  let state = catalogState();
  for (const row of playlistFor(profile)) {
    const { id, createdAtOffsetMs, ...input } = row;
    state = applyMovement(state, {
      ...input,
      id,
      createdAt: new Date(nowMs + createdAtOffsetMs).toISOString(),
    });
  }
  return {
    ...state,
    meta: {
      seededAt: new Date(nowMs).toISOString(),
      seedProfile: profile,
    },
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
    const backfilled = backfillItemCatalogFields(current);
    if (backfilled !== current) {
      saveState(backfilled);
      return backfilled;
    }
    return current;
  }

  const seeded = buildSeedState("story");
  saveState(seeded);
  return seeded;
}

/** Replace state with demo story seed. */
export function reseedStory(): OpsState {
  const seeded = buildSeedState("story");
  saveState(seeded);
  return seeded;
}

/** Replace state with full QA matrix seed (story prefix + extras). */
export function reseedQa(): OpsState {
  const seeded = buildSeedState("qa");
  saveState(seeded);
  return seeded;
}

/** Alias of reseedStory for existing callers. */
export function reseed(): OpsState {
  return reseedStory();
}

export {
  SEED_CATEGORIES,
  SEED_ITEMS,
  SEED_LOCATION_PARS,
  SEED_LOCATIONS,
} from "./catalog";
export type { SeedMovementTemplate } from "./playlists";
export {
  QA_EXTRA_MOVEMENT_TEMPLATES,
  QA_MOVEMENT_TEMPLATES,
  STORY_MOVEMENT_TEMPLATES,
} from "./playlists";
