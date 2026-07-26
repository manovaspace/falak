import { PEOPLE_SCHEMA_VERSION, type PeopleState } from "../domain/types";

import { STORAGE_KEY } from "./keys";
import { DEFAULT_PAY_DEFAULTS } from "./seed/fixture";

function emptyState(): PeopleState {
  return {
    schemaVersion: PEOPLE_SCHEMA_VERSION,
    employees: [],
    kpiRubric: [],
    evaluations: [],
    payDefaults: {
      baseWageToman: DEFAULT_PAY_DEFAULTS.baseWageToman,
      insuranceDeductionToman: DEFAULT_PAY_DEFAULTS.insuranceDeductionToman,
      allowances: { ...DEFAULT_PAY_DEFAULTS.allowances },
    },
    meta: { seededAt: "" },
  };
}

function isBrowser(): boolean {
  return (
    typeof window !== "undefined" && typeof window.localStorage !== "undefined"
  );
}

function isPayDefaults(raw: unknown): raw is PeopleState["payDefaults"] {
  if (!raw || typeof raw !== "object") return false;
  const obj = raw as Record<string, unknown>;
  return (
    typeof obj.baseWageToman === "number" &&
    typeof obj.insuranceDeductionToman === "number" &&
    obj.allowances != null &&
    typeof obj.allowances === "object"
  );
}

function clonePayDefaults(
  source: PeopleState["payDefaults"] = DEFAULT_PAY_DEFAULTS,
): PeopleState["payDefaults"] {
  return {
    baseWageToman: source.baseWageToman,
    insuranceDeductionToman: source.insuranceDeductionToman,
    allowances: { ...source.allowances },
  };
}

/** Migrate stored JSON to current schema. Unknown versions reset to empty. */
export function migratePeopleState(raw: unknown): PeopleState {
  if (!raw || typeof raw !== "object") {
    return emptyState();
  }
  const obj = raw as Partial<PeopleState> & { schemaVersion?: number };
  const version = typeof obj.schemaVersion === "number" ? obj.schemaVersion : 0;

  if (version !== 1 && version !== PEOPLE_SCHEMA_VERSION) {
    return emptyState();
  }

  const payDefaults = isPayDefaults(obj.payDefaults)
    ? clonePayDefaults(obj.payDefaults)
    : clonePayDefaults();

  return {
    schemaVersion: PEOPLE_SCHEMA_VERSION,
    employees: Array.isArray(obj.employees) ? obj.employees : [],
    kpiRubric: Array.isArray(obj.kpiRubric) ? obj.kpiRubric : [],
    evaluations: Array.isArray(obj.evaluations) ? obj.evaluations : [],
    payDefaults,
    meta: {
      seededAt:
        obj.meta && typeof obj.meta.seededAt === "string"
          ? obj.meta.seededAt
          : "",
    },
  };
}

/** SSR-safe: returns empty state when window is unavailable. */
export function loadPeopleState(): PeopleState {
  if (!isBrowser()) {
    return emptyState();
  }
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY);
    if (!raw) {
      return emptyState();
    }
    return migratePeopleState(JSON.parse(raw) as unknown);
  } catch {
    return emptyState();
  }
}

/** Client-only. Throws if called during SSR. */
export function savePeopleState(state: PeopleState): void {
  if (!isBrowser()) {
    throw new Error("savePeopleState requires a browser environment");
  }
  window.localStorage.setItem(STORAGE_KEY, JSON.stringify(state));
}
