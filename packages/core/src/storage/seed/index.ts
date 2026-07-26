import { applyMovement } from "../../domain/movements";
import {
  OPS_SCHEMA_VERSION,
  type OpsState,
  type SeedProfile,
} from "../../domain/types";

import { loadState, saveState } from "../repo";
import { SEED_ITEMS, SEED_LOCATION_PARS, SEED_LOCATIONS } from "./catalog";
import {
  QA_MOVEMENT_TEMPLATES,
  type SeedMovementTemplate,
  STORY_MOVEMENT_TEMPLATES,
} from "./playlists";

function catalogState(): OpsState {
  return {
    schemaVersion: OPS_SCHEMA_VERSION,
    items: SEED_ITEMS.map((i) => ({ ...i })),
    locations: SEED_LOCATIONS.map((l) => ({ ...l })),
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
