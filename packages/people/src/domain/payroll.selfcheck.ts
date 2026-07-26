/**
 * Runnable assert demo for Ahmad Salari period pay math.
 * Fail-fast if category bonuses or net pay drift from the PRD fixture.
 */
import assert from "node:assert/strict";

import {
  AHMAD_EMPLOYEE,
  AHMAD_EVAL_2026_07,
  COUNTER_L1_RUBRIC,
} from "../storage/seed/fixture";
import { computePeriodPay, sumAllowances } from "./payroll";

function run(): void {
  assert.equal(sumAllowances(AHMAD_EMPLOYEE), 5_700_000, "allowance total");

  const pay = computePeriodPay(
    AHMAD_EMPLOYEE,
    COUNTER_L1_RUBRIC,
    AHMAD_EVAL_2026_07,
  );

  assert.equal(pay.allowanceTotal, 5_700_000);
  assert.equal(pay.legalGross, 5_700_000, "legalGross = allowanceTotal in v1");
  assert.equal(pay.baseWageToman, 7_288_050);
  assert.equal(pay.insuranceDeductionToman, 1_562_500);

  const bySlug = Object.fromEntries(pay.categories.map((c) => [c.slug, c]));

  assert.equal(bySlug.attendance?.earnedRatio, 1);
  assert.equal(bySlug.attendance?.bonusToman, 2_000_000);

  assert.equal(bySlug.quality?.earnedRatio, 0.5);
  assert.equal(bySlug.quality?.bonusToman, 1_500_000);

  assert.equal(bySlug.responsibility?.earnedRatio, 0.3);
  assert.equal(bySlug.responsibility?.bonusToman, 600_000);

  assert.equal(bySlug.teamwork?.earnedRatio, 0.6);
  assert.equal(bySlug.teamwork?.bonusToman, 600_000);

  assert.equal(bySlug.profitability?.earnedRatio, 0.5);
  assert.equal(bySlug.profitability?.bonusToman, 500_000);

  assert.equal(bySlug.learning?.earnedRatio, 0);
  assert.equal(bySlug.learning?.bonusToman, 0);
  assert.equal(bySlug.learning?.maxBonusToman, 500_000);

  assert.equal(pay.kpiBonusTotal, 5_200_000);
  // 7_288_050 + 5_700_000 + 5_200_000 − 1_562_500 = 16_625_550
  assert.equal(pay.netPayToman, 16_625_550);

  console.log("payroll.selfcheck: ok");
}

run();
