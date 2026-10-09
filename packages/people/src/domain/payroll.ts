import type {
  Employee,
  EmployeeEvaluation,
  KpiCategory,
  KpiScore,
  PayCalculation,
} from "./types";

export function calculatePay(
  employee: Employee,
  categories: KpiCategory[],
  evaluation?: EmployeeEvaluation,
): PayCalculation {
  const allowanceTotal = Object.values(employee.allowances).reduce(
    (total, value) => total + value,
    0,
  );
  const categoryResults = categories.map((category) => {
    const scores = category.metrics.map(
      (metric) => evaluation?.scores[metric.id] ?? 0,
    );
    const earnedRatio = scores.length
      ? scores.reduce<number>((total, score) => total + score, 0) /
        scores.length
      : 0;
    return {
      categoryId: category.id,
      earnedRatio,
      bonusToman: Math.round(category.maxBonusToman * earnedRatio),
    };
  });
  const kpiBonusTotal = categoryResults.reduce(
    (total, category) => total + category.bonusToman,
    0,
  );
  const deductionTotal = Object.values(employee.deductions).reduce(
    (total, value) => total + value,
    0,
  );
  return {
    allowanceTotal,
    grossTotal: employee.baseWageToman + allowanceTotal,
    kpiBonusTotal,
    deductionTotal,
    netPay:
      employee.baseWageToman + allowanceTotal + kpiBonusTotal - deductionTotal,
    categories: categoryResults,
  };
}

export function normalizeScore(value: number): KpiScore {
  if (value === 0.5 || value === 1) return value;
  return 0;
}
