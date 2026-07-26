import { PEOPLE_SCHEMA_VERSION, type PeopleState } from "../../domain/types";

import { loadPeopleState, savePeopleState } from "../repo";
import {
  AHMAD_EMPLOYEE,
  AHMAD_EVAL_2026_07,
  COUNTER_L1_RUBRIC,
  DEFAULT_PAY_DEFAULTS,
} from "./fixture";

/** Build demo PeopleState (Ahmad Salari + Counter L1 rubric). */
export function buildPeopleSeedState(nowMs: number = Date.now()): PeopleState {
  return {
    schemaVersion: PEOPLE_SCHEMA_VERSION,
    employees: [
      { ...AHMAD_EMPLOYEE, allowances: { ...AHMAD_EMPLOYEE.allowances } },
    ],
    kpiRubric: COUNTER_L1_RUBRIC.map((c) => ({
      ...c,
      metrics: c.metrics.map((m) => ({ ...m })),
    })),
    evaluations: [
      {
        ...AHMAD_EVAL_2026_07,
        scores: { ...AHMAD_EVAL_2026_07.scores },
      },
    ],
    payDefaults: {
      baseWageToman: DEFAULT_PAY_DEFAULTS.baseWageToman,
      insuranceDeductionToman: DEFAULT_PAY_DEFAULTS.insuranceDeductionToman,
      allowances: { ...DEFAULT_PAY_DEFAULTS.allowances },
    },
    meta: { seededAt: new Date(nowMs).toISOString() },
  };
}

/** Seed localStorage when empty or never seeded. Idempotent if data exists. */
export function ensurePeopleSeeded(): PeopleState {
  const current = loadPeopleState();
  const hasData =
    current.employees.length > 0 ||
    current.evaluations.length > 0 ||
    current.kpiRubric.length > 0 ||
    Boolean(current.meta.seededAt);

  if (hasData) {
    // Persist in-memory v1→v2 migration (payDefaults, schemaVersion).
    savePeopleState(current);
    return current;
  }

  const seeded = buildPeopleSeedState();
  savePeopleState(seeded);
  return seeded;
}

/** Replace state with demo seed. */
export function resetPeopleDemo(): PeopleState {
  const seeded = buildPeopleSeedState();
  savePeopleState(seeded);
  return seeded;
}

export {
  AHMAD_EMPLOYEE,
  AHMAD_EVAL_2026_07,
  COUNTER_L1_RUBRIC,
  DEFAULT_PAY_DEFAULTS,
} from "./fixture";
