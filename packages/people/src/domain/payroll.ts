import type {
  Employee,
  EmployeeEvaluation,
  KpiCategory,
  KpiScore,
  PayCalculation,
  PayWarning,
} from "./types";

/** Thrown when the inputs to a pay calculation do not belong together. */
export class PayrollInputError extends Error {
  readonly code: "evaluation_employee_mismatch" | "evaluation_period_mismatch";

  constructor(code: PayrollInputError["code"], message: string) {
    super(message);
    this.name = "PayrollInputError";
    this.code = code;
  }
}

/**
 * Calculates one employee's pay for one period.
 *
 * Rules:
 * - An evaluation that belongs to another employee, or to another period than
 *   `period` (when `period` is given), throws `PayrollInputError`. This check
 *   runs before the inactive short-circuit.
 * - An inactive employee (`active === false`) is paid nothing: every total and
 *   `netPay` are 0, and each category has `earnedRatio` and `bonusToman` 0.
 * - A negative `netPay` is returned as computed (not clamped) and adds the
 *   `negative_net_pay` warning.
 * - `employee.level` never affects the result.
 */
export function calculatePay(
  employee: Employee,
  categories: KpiCategory[],
  evaluation?: EmployeeEvaluation,
  period?: string,
): PayCalculation {
  if (evaluation && evaluation.employeeId !== employee.id) {
    throw new PayrollInputError(
      "evaluation_employee_mismatch",
      `evaluation belongs to ${evaluation.employeeId}, not ${employee.id}`,
    );
  }
  if (evaluation && period !== undefined && evaluation.period !== period) {
    throw new PayrollInputError(
      "evaluation_period_mismatch",
      `evaluation is for ${evaluation.period}, not ${period}`,
    );
  }
  if (!employee.active) {
    return {
      status: "inactive",
      allowanceTotal: 0,
      grossTotal: 0,
      kpiBonusTotal: 0,
      deductionTotal: 0,
      netPay: 0,
      categories: categories.map((category) => ({
        categoryId: category.id,
        earnedRatio: 0,
        bonusToman: 0,
      })),
      warnings: [],
    };
  }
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
  const netPay =
    employee.baseWageToman + allowanceTotal + kpiBonusTotal - deductionTotal;
  const warnings: PayWarning[] = netPay < 0 ? ["negative_net_pay"] : [];
  return {
    status: "payable",
    allowanceTotal,
    grossTotal: employee.baseWageToman + allowanceTotal,
    kpiBonusTotal,
    deductionTotal,
    netPay,
    categories: categoryResults,
    warnings,
  };
}

export function normalizeScore(value: number): KpiScore {
  if (value === 0.5 || value === 1) return value;
  return 0;
}
