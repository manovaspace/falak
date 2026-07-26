import { OPS_SCHEMA_VERSION, type OpsState } from "../domain/types";

import { STORAGE_KEY } from "./keys";

function emptyState(): OpsState {
  return {
    schemaVersion: OPS_SCHEMA_VERSION,
    items: [],
    locations: [],
    movements: [],
    meta: { seededAt: "" },
  };
}

function isBrowser(): boolean {
  return (
    typeof window !== "undefined" && typeof window.localStorage !== "undefined"
  );
}

/** Migrate stored JSON to current schema. Unknown versions reset to empty. */
export function migrate(raw: unknown): OpsState {
  if (!raw || typeof raw !== "object") {
    return emptyState();
  }
  const obj = raw as Partial<OpsState>;
  const version = typeof obj.schemaVersion === "number" ? obj.schemaVersion : 0;

  if (version !== OPS_SCHEMA_VERSION) {
    // ponytail: only v1 exists; bump here when schema changes
    return emptyState();
  }

  return {
    schemaVersion: OPS_SCHEMA_VERSION,
    items: Array.isArray(obj.items) ? obj.items : [],
    locations: Array.isArray(obj.locations) ? obj.locations : [],
    movements: Array.isArray(obj.movements) ? obj.movements : [],
    meta: {
      seededAt:
        obj.meta && typeof obj.meta.seededAt === "string"
          ? obj.meta.seededAt
          : "",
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
