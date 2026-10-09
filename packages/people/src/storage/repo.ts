import { createDefaultPeopleState } from "../domain/defaults";
import type {
  Employee,
  EmployeeEvaluation,
  PeopleState,
} from "../domain/types";
import { PEOPLE_SCHEMA_VERSION } from "../domain/types";

export const PEOPLE_STORAGE_KEY = "fryto-ops.people.v1";

function browserStorage(): Storage | null {
  return typeof window === "undefined" ? null : window.localStorage;
}

function validState(raw: unknown): raw is PeopleState {
  if (!raw || typeof raw !== "object") return false;
  const state = raw as Partial<PeopleState>;
  return (
    state.schemaVersion === PEOPLE_SCHEMA_VERSION &&
    Array.isArray(state.employees) &&
    Array.isArray(state.categories) &&
    Array.isArray(state.evaluations)
  );
}

export function loadPeopleState(): PeopleState {
  const storage = browserStorage();
  if (!storage) return createDefaultPeopleState();
  try {
    const raw = storage.getItem(PEOPLE_STORAGE_KEY);
    if (!raw) return createDefaultPeopleState();
    const parsed: unknown = JSON.parse(raw);
    return validState(parsed) ? parsed : createDefaultPeopleState();
  } catch {
    return createDefaultPeopleState();
  }
}

export function savePeopleState(state: PeopleState): void {
  const storage = browserStorage();
  if (!storage)
    throw new Error("People storage requires a browser environment");
  if (state.schemaVersion !== PEOPLE_SCHEMA_VERSION) {
    throw new Error("Unsupported People schema version");
  }
  storage.setItem(PEOPLE_STORAGE_KEY, JSON.stringify(state));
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

export function resetPeopleState(): PeopleState {
  const state = createDefaultPeopleState();
  savePeopleState(state);
  return state;
}
