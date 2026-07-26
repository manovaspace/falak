import type {
  Employee,
  KpiCategoryDef,
  KpiScore,
  PeriodEvaluation,
} from "./types";

export type CategoryPayResult = {
  slug: KpiCategoryDef["slug"];
  earnedRatio: number;
  maxBonusToman: number;
  bonusToman: number;
};

export type PeriodPayResult = {
  allowanceTotal: number;
  /** Sheet “حقوق ناخالص”; v1 = allowanceTotal (no % amplifiers). */
  legalGross: number;
  categories: CategoryPayResult[];
  kpiBonusTotal: number;
  insuranceDeductionToman: number;
  baseWageToman: number;
  netPayToman: number;
};

/** Sum of all allowance fields on the employee. */
export function sumAllowances(e: Employee): number {
  const a = e.allowances;
  return (
    a.foodGoodsToman +
    a.housingToman +
    a.seniorityToman +
    a.overtimeToman +
    a.nightToman +
    a.holidayToman +
    a.childToman +
    a.marriageToman
  );
}

/**
 * earnedRatio = average of metric scores (missing → 0).
 * categoryBonus = round(maxBonus × earnedRatio). No % amplifiers in v1.
 */
export function computeCategoryBonus(
  cat: KpiCategoryDef,
  scores: Record<string, KpiScore>,
): CategoryPayResult {
  const n = cat.metrics.length;
  const earnedRatio =
    n === 0
      ? 0
      : cat.metrics.reduce((sum, m) => sum + (scores[m.id] ?? 0), 0) / n;
  const bonusToman = Math.round(cat.maxBonusToman * earnedRatio);
  return {
    slug: cat.slug,
    earnedRatio,
    maxBonusToman: cat.maxBonusToman,
    bonusToman,
  };
}

/**
 * netPay = baseWage + allowanceTotal + kpiBonusTotal − insurance.
 * legalGross = allowanceTotal (sheet gross is the allowance sum).
 */
export function computePeriodPay(
  employee: Employee,
  rubric: KpiCategoryDef[],
  evaluation: PeriodEvaluation,
): PeriodPayResult {
  const allowanceTotal = sumAllowances(employee);
  const legalGross = allowanceTotal;
  const categories = rubric.map((cat) =>
    computeCategoryBonus(cat, evaluation.scores),
  );
  const kpiBonusTotal = categories.reduce((s, c) => s + c.bonusToman, 0);
  const insuranceDeductionToman = employee.insuranceDeductionToman;
  const baseWageToman = employee.baseWageToman;
  const netPayToman =
    baseWageToman + allowanceTotal + kpiBonusTotal - insuranceDeductionToman;

  return {
    allowanceTotal,
    legalGross,
    categories,
    kpiBonusTotal,
    insuranceDeductionToman,
    baseWageToman,
    netPayToman,
  };
}
