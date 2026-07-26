import type {
  Employee,
  EmployeeAllowances,
  PayDefaults,
  PeopleState,
} from "./types";

export function emptyAllowances(): EmployeeAllowances {
  return {
    foodGoodsToman: 0,
    housingToman: 0,
    seniorityToman: 0,
    overtimeToman: 0,
    nightToman: 0,
    holidayToman: 0,
    childToman: 0,
    marriageToman: 0,
  };
}

export function newEmployeeId(): string {
  return `emp-${crypto.randomUUID()}`;
}

/** Build an employee from global pay defaults + optional overrides. */
export function createEmployeeFromDefaults(
  defaults: PayDefaults,
  partial: Partial<Employee> = {},
): Employee {
  return {
    id: partial.id ?? newEmployeeId(),
    name: partial.name ?? "New employee",
    nameFa: partial.nameFa,
    jobPosition: partial.jobPosition ?? "Staff",
    jobPositionFa: partial.jobPositionFa,
    jobLevel: partial.jobLevel ?? 1,
    active: partial.active ?? true,
    baseWageToman: partial.baseWageToman ?? defaults.baseWageToman,
    insuranceDeductionToman:
      partial.insuranceDeductionToman ?? defaults.insuranceDeductionToman,
    allowances: {
      ...defaults.allowances,
      ...partial.allowances,
    },
  };
}

export function upsertEmployee(
  state: PeopleState,
  employee: Employee,
): PeopleState {
  const idx = state.employees.findIndex((e) => e.id === employee.id);
  const employees =
    idx >= 0
      ? state.employees.map((e, i) => (i === idx ? employee : e))
      : [...state.employees, employee];
  return { ...state, employees };
}
