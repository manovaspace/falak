import type {
  Employee,
  EmployeeEvaluation,
  PeopleState,
} from "../domain/types";
import { PEOPLE_SCHEMA_VERSION } from "../domain/types";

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
