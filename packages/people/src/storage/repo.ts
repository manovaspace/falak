import type {
  Employee,
  EmployeeEvaluation,
  PeopleState,
} from "../domain/types";
import { PEOPLE_SCHEMA_VERSION } from "../domain/types";

/**
 * The key the records used while they lived in the browser. They now live on
 * the API (one versioned document per organization); the key is read once to
 * import records saved before the move, then removed.
 */
export const LEGACY_PEOPLE_STORAGE_KEY = "fryto-ops.people.v1";

/** True when raw has the shape of a People document this build understands. */
export function isPeopleState(raw: unknown): raw is PeopleState {
  if (!raw || typeof raw !== "object") return false;
  const state = raw as Partial<PeopleState>;
  return (
    state.schemaVersion === PEOPLE_SCHEMA_VERSION &&
    Array.isArray(state.employees) &&
    Array.isArray(state.categories) &&
    Array.isArray(state.evaluations)
  );
}

/**
 * The records an older build saved in this browser, or null when there are
 * none or they are unreadable. Never throws: storage can be blocked.
 */
export function readLegacyPeopleState(storage: Storage): PeopleState | null {
  try {
    const raw = storage.getItem(LEGACY_PEOPLE_STORAGE_KEY);
    if (!raw) return null;
    const parsed: unknown = JSON.parse(raw);
    return isPeopleState(parsed) ? parsed : null;
  } catch {
    return null;
  }
}

/** Remove the browser copy once the API holds the records. */
export function clearLegacyPeopleState(storage: Storage): void {
  try {
    storage.removeItem(LEGACY_PEOPLE_STORAGE_KEY);
  } catch {}
}

export function findEmployee(
  state: PeopleState,
  id: string,
): Employee | undefined {
  return state.employees.find((employee) => employee.id === id);
}

export function findEvaluation(
  state: PeopleState,
  employeeId: string,
  period: string,
): EmployeeEvaluation | undefined {
  return state.evaluations.find(
    (evaluation) =>
      evaluation.employeeId === employeeId && evaluation.period === period,
  );
}
