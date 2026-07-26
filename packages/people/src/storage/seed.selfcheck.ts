/**
 * Runnable assert demo for People seed fixture.
 * Fail-fast if Ahmad roster / rubric / evaluation shape drifts.
 */
import assert from "node:assert/strict";

import { computePeriodPay } from "../domain/payroll";
import { PEOPLE_SCHEMA_VERSION } from "../domain/types";
import { migratePeopleState } from "./repo";
import {
  AHMAD_EMPLOYEE,
  AHMAD_EVAL_2026_07,
  buildPeopleSeedState,
  COUNTER_L1_RUBRIC,
  DEFAULT_PAY_DEFAULTS,
} from "./seed/index";

const FIXED_NOW = Date.parse("2026-07-26T12:00:00.000Z");

function run(): void {
  const state = buildPeopleSeedState(FIXED_NOW);

  assert.equal(state.schemaVersion, PEOPLE_SCHEMA_VERSION);
  assert.equal(state.meta.seededAt, new Date(FIXED_NOW).toISOString());
  assert.equal(state.employees.length, 1);
  assert.equal(state.employees[0]?.id, AHMAD_EMPLOYEE.id);
  assert.equal(state.employees[0]?.name, "Ahmad Salari");
  assert.equal(state.employees[0]?.active, true);
  assert.equal(state.kpiRubric.length, 6);
  assert.equal(state.evaluations.length, 1);
  assert.equal(state.evaluations[0]?.periodKey, "2026-07");
  assert.equal(
    state.payDefaults.baseWageToman,
    DEFAULT_PAY_DEFAULTS.baseWageToman,
  );
  assert.equal(
    state.payDefaults.insuranceDeductionToman,
    DEFAULT_PAY_DEFAULTS.insuranceDeductionToman,
  );
  assert.equal(
    state.payDefaults.allowances.foodGoodsToman,
    DEFAULT_PAY_DEFAULTS.allowances.foodGoodsToman,
  );

  const learning = state.kpiRubric.find((c) => c.slug === "learning");
  assert.equal(learning?.metrics.length, 1);
  assert.equal(learning?.metrics[0]?.id, "learning_progress");

  assert.equal(COUNTER_L1_RUBRIC.length, 6);
  assert.equal(AHMAD_EVAL_2026_07.employeeId, AHMAD_EMPLOYEE.id);

  const pay = computePeriodPay(
    state.employees[0]!,
    state.kpiRubric,
    state.evaluations[0]!,
  );
  assert.equal(pay.netPayToman, 16_625_550);
  assert.equal(pay.kpiBonusTotal, 5_200_000);

  const empty = migratePeopleState({ schemaVersion: 99 });
  assert.equal(empty.employees.length, 0);
  assert.equal(empty.meta.seededAt, "");
  assert.equal(empty.schemaVersion, PEOPLE_SCHEMA_VERSION);
  assert.equal(
    empty.payDefaults.baseWageToman,
    DEFAULT_PAY_DEFAULTS.baseWageToman,
  );

  // v1 → v2: fill payDefaults when missing
  const fromV1 = migratePeopleState({
    schemaVersion: 1,
    employees: [AHMAD_EMPLOYEE],
    kpiRubric: COUNTER_L1_RUBRIC,
    evaluations: [AHMAD_EVAL_2026_07],
    meta: { seededAt: "2026-07-01T00:00:00.000Z" },
  });
  assert.equal(fromV1.schemaVersion, 2);
  assert.equal(fromV1.employees.length, 1);
  assert.equal(
    fromV1.payDefaults.baseWageToman,
    DEFAULT_PAY_DEFAULTS.baseWageToman,
  );
  assert.equal(fromV1.meta.seededAt, "2026-07-01T00:00:00.000Z");

  console.log("seed.selfcheck: ok");
}

run();
