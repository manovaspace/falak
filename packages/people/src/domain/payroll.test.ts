import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { DEFAULT_CATEGORIES } from "./defaults";
import { calculatePay, normalizeScore, PayrollInputError } from "./payroll";
import type {
  Employee,
  EmployeeAllowances,
  EmployeeDeductions,
  EmployeeEvaluation,
  KpiCategory,
  KpiScore,
} from "./types";

// Expected values were derived by hand from payroll.ts.

const zeroAllowances = (): EmployeeAllowances => ({
  food: 0,
  housing: 0,
  seniority: 0,
  overtime: 0,
  night: 0,
  holiday: 0,
  child: 0,
  marriage: 0,
});

const zeroDeductions = (): EmployeeDeductions => ({ insurance: 0, other: 0 });

function makeEmployee(overrides: Partial<Employee> = {}): Employee {
  return {
    id: "emp-1",
    name: "Test Employee",
    nameFa: "",
    position: "",
    positionFa: "",
    level: 1,
    baseWageToman: 10_000_000,
    allowances: {
      ...zeroAllowances(),
      food: 1_000_000,
      housing: 2_000_000,
      seniority: 500_000,
      child: 300_000,
    },
    deductions: { insurance: 700_000, other: 200_000 },
    active: true,
    ...overrides,
  };
}

// Full plain evaluation for DEFAULT_CATEGORIES. Every category earns exactly
// half of its maximum except teamwork-free ones noted below:
// attendance 3/6 -> 1,000,000; quality 4/8 -> 1,500,000; responsibility 1.5/5
// -> 600,000; teamwork 2.5/5 -> 500,000; profitability 0.5 -> 500,000;
// learning 1 -> 500,000. KPI total 4,600,000.
const plainScores: Record<string, KpiScore> = {
  punctuality: 1,
  attendance: 1,
  leave: 1,
  "early-arrival": 0,
  handover: 0,
  breaks: 0,
  preparation: 1,
  initiative: 1,
  product: 0.5,
  recipe: 0.5,
  customer: 0,
  speed: 1,
  cleanliness: 0,
  detail: 0,
  ownership: 1,
  "extra-tasks": 0.5,
  crisis: 0,
  reporting: 0,
  "follow-up": 0,
  respect: 1,
  training: 1,
  helping: 0,
  participation: 0.5,
  conflict: 0,
  "station-results": 0.5,
  "learning-progress": 1,
};

const plainEvaluation: EmployeeEvaluation = {
  employeeId: "emp-1",
  period: "2026-11",
  scores: plainScores,
};

function categoryWith(
  id: string,
  maxBonusToman: number,
  metricCount: number,
): KpiCategory {
  return {
    id,
    labelEn: id,
    labelFa: id,
    maxBonusToman,
    metrics: Array.from({ length: metricCount }, (_, index) => ({
      id: `${id}-m${index}`,
      labelEn: `${id} metric ${index}`,
      labelFa: `${id} metric ${index}`,
    })),
  };
}

describe("calculatePay: plain case", () => {
  it("computes every total from the default categories with all inputs present", () => {
    const result = calculatePay(
      makeEmployee(),
      DEFAULT_CATEGORIES,
      plainEvaluation,
    );
    assert.deepStrictEqual(result, {
      status: "payable",
      allowanceTotal: 3_800_000,
      grossTotal: 13_800_000,
      kpiBonusTotal: 4_600_000,
      deductionTotal: 900_000,
      netPay: 17_500_000,
      warnings: [],
      categories: [
        { categoryId: "attendance", earnedRatio: 0.5, bonusToman: 1_000_000 },
        { categoryId: "quality", earnedRatio: 0.5, bonusToman: 1_500_000 },
        { categoryId: "responsibility", earnedRatio: 0.3, bonusToman: 600_000 },
        { categoryId: "teamwork", earnedRatio: 0.5, bonusToman: 500_000 },
        {
          categoryId: "profitability",
          earnedRatio: 0.5,
          bonusToman: 500_000,
        },
        { categoryId: "learning", earnedRatio: 1, bonusToman: 500_000 },
      ],
    });
  });
});

describe("calculatePay: KPI ratio thresholds (single metric, max 1000)", () => {
  const cases: Array<{ score: KpiScore; bonus: number }> = [
    { score: 0, bonus: 0 },
    { score: 0.5, bonus: 500 },
    { score: 1, bonus: 1000 },
  ];
  for (const { score, bonus } of cases) {
    it(`score ${score} gives bonus ${bonus}`, () => {
      const result = calculatePay(
        makeEmployee({
          baseWageToman: 0,
          allowances: zeroAllowances(),
          deductions: zeroDeductions(),
        }),
        [categoryWith("c", 1000, 1)],
        {
          employeeId: "emp-1",
          period: "2026-11",
          scores: { "c-m0": score },
        },
      );
      assert.equal(result.categories[0]?.bonusToman, bonus);
      assert.equal(result.kpiBonusTotal, bonus);
      assert.equal(result.netPay, bonus);
    });
  }

  const averageCases: Array<{ scores: [KpiScore, KpiScore]; bonus: number }> = [
    { scores: [0, 0], bonus: 0 },
    { scores: [0, 0.5], bonus: 250 },
    { scores: [0.5, 0.5], bonus: 500 },
    { scores: [0.5, 1], bonus: 750 },
    { scores: [1, 1], bonus: 1000 },
  ];
  for (const { scores, bonus } of averageCases) {
    it(`two metrics ${scores[0]} and ${scores[1]} average to bonus ${bonus}`, () => {
      const result = calculatePay(
        makeEmployee({
          baseWageToman: 0,
          allowances: zeroAllowances(),
          deductions: zeroDeductions(),
        }),
        [categoryWith("c", 1000, 2)],
        {
          employeeId: "emp-1",
          period: "2026-11",
          scores: { "c-m0": scores[0], "c-m1": scores[1] },
        },
      );
      assert.equal(result.kpiBonusTotal, bonus);
    });
  }

  it("a category with no metrics earns ratio 0 and bonus 0 (no division by zero)", () => {
    const result = calculatePay(
      makeEmployee(),
      [categoryWith("empty", 1000, 0)],
      plainEvaluation,
    );
    assert.deepStrictEqual(result.categories, [
      { categoryId: "empty", earnedRatio: 0, bonusToman: 0 },
    ]);
  });
});

describe("calculatePay: missing KPI scores", () => {
  it("treats an undefined evaluation as all scores 0", () => {
    const result = calculatePay(makeEmployee(), DEFAULT_CATEGORIES, undefined);
    assert.equal(result.kpiBonusTotal, 0);
    assert.equal(result.netPay, 12_900_000);
    assert.ok(result.categories.every((c) => c.earnedRatio === 0));
  });

  it("treats an evaluation with no scores as all scores 0", () => {
    const result = calculatePay(makeEmployee(), DEFAULT_CATEGORIES, {
      employeeId: "emp-1",
      period: "2026-11",
      scores: {},
    });
    assert.equal(result.kpiBonusTotal, 0);
    assert.equal(result.netPay, 12_900_000);
  });

  it("counts a missing metric as 0 in the category average", () => {
    // attendance has 6 metrics; only punctuality is scored (1/6 = 0.1667).
    // 2,000,000 * (1/6) = 333,333.33 -> 333,333. Other categories are 0.
    const result = calculatePay(makeEmployee(), DEFAULT_CATEGORIES, {
      employeeId: "emp-1",
      period: "2026-11",
      scores: { punctuality: 1 },
    });
    assert.equal(result.categories[0]?.categoryId, "attendance");
    assert.equal(result.categories[0]?.bonusToman, 333_333);
    assert.equal(result.kpiBonusTotal, 333_333);
    assert.equal(result.netPay, 13_233_333);
  });
});

describe("calculatePay: rounding", () => {
  // Each row: [maxBonusToman, metric scores, expected earnedRatio, expected bonus].
  // bonus = Math.round(maxBonusToman * average score), applied per category.
  const rows: Array<[number, KpiScore[], number, number]> = [
    [1001, [0.5], 0.5, 501],
    [100, [1, 0, 0], 1 / 3, 33],
    [100, [1, 1, 0], 2 / 3, 67],
    [3, [0.5, 0], 0.25, 1],
    [1, [0.5], 0.5, 1],
    [1, [0, 0.5], 0.25, 0],
    [0, [1, 1], 1, 0],
  ];
  for (const [max, scores, ratio, bonus] of rows) {
    it(`max ${max} with scores [${scores.join(", ")}] gives bonus ${bonus}`, () => {
      const evaluation: EmployeeEvaluation = {
        employeeId: "emp-1",
        period: "2026-11",
        scores: Object.fromEntries(scores.map((s, i) => [`c-m${i}`, s])),
      };
      const result = calculatePay(
        makeEmployee({
          baseWageToman: 0,
          allowances: zeroAllowances(),
          deductions: zeroDeductions(),
        }),
        [categoryWith("c", max, scores.length)],
        evaluation,
      );
      assert.equal(result.categories[0]?.earnedRatio, ratio);
      assert.equal(result.categories[0]?.bonusToman, bonus);
      assert.equal(result.kpiBonusTotal, bonus);
    });
  }
});

describe("calculatePay: money edge cases", () => {
  it("zero salary with allowances only pays the allowances", () => {
    const result = calculatePay(
      makeEmployee({
        baseWageToman: 0,
        allowances: { ...zeroAllowances(), food: 1_000_000 },
        deductions: zeroDeductions(),
      }),
      [],
    );
    assert.deepStrictEqual(result, {
      status: "payable",
      allowanceTotal: 1_000_000,
      grossTotal: 1_000_000,
      kpiBonusTotal: 0,
      deductionTotal: 0,
      netPay: 1_000_000,
      warnings: [],
      categories: [],
    });
  });

  it("zero salary, zero allowances and zero deductions gives all zeros", () => {
    const result = calculatePay(
      makeEmployee({
        baseWageToman: 0,
        allowances: zeroAllowances(),
        deductions: zeroDeductions(),
      }),
      [],
    );
    assert.equal(result.grossTotal, 0);
    assert.equal(result.netPay, 0);
  });

  it("negative net pay is kept as computed and carries the negative_net_pay warning", () => {
    const result = calculatePay(
      makeEmployee({
        baseWageToman: 1_000_000,
        allowances: zeroAllowances(),
        deductions: { insurance: 900_000, other: 200_000 },
      }),
      [],
    );
    assert.equal(result.grossTotal, 1_000_000);
    assert.equal(result.deductionTotal, 1_100_000);
    assert.equal(result.netPay, -100_000);
    assert.deepStrictEqual(result.warnings, ["negative_net_pay"]);
    assert.equal(result.status, "payable");
  });

  it("zero net pay has no warning", () => {
    const result = calculatePay(
      makeEmployee({
        baseWageToman: 1_000_000,
        allowances: zeroAllowances(),
        deductions: { insurance: 1_000_000, other: 0 },
      }),
      [],
    );
    assert.equal(result.netPay, 0);
    assert.deepStrictEqual(result.warnings, []);
  });

  it("positive net pay has no warning", () => {
    const result = calculatePay(
      makeEmployee(),
      DEFAULT_CATEGORIES,
      plainEvaluation,
    );
    assert.deepStrictEqual(result.warnings, []);
  });

  it("job level 1 (smallest used in defaults) does not change pay", () => {
    const result = calculatePay(
      makeEmployee({ level: 1 }),
      DEFAULT_CATEGORIES,
      plainEvaluation,
    );
    assert.equal(result.netPay, 17_500_000);
  });

  it("the largest safe integer level does not change pay (the type has no bounds)", () => {
    const result = calculatePay(
      makeEmployee({ level: Number.MAX_SAFE_INTEGER }),
      DEFAULT_CATEGORIES,
      plainEvaluation,
    );
    assert.equal(result.netPay, 17_500_000);
  });

  it("an inactive employee is paid nothing and keeps one zeroed entry per category", () => {
    const result = calculatePay(
      makeEmployee({ active: false }),
      DEFAULT_CATEGORIES,
      plainEvaluation,
    );
    assert.deepStrictEqual(result, {
      status: "inactive",
      allowanceTotal: 0,
      grossTotal: 0,
      kpiBonusTotal: 0,
      deductionTotal: 0,
      netPay: 0,
      warnings: [],
      categories: DEFAULT_CATEGORIES.map((category) => ({
        categoryId: category.id,
        earnedRatio: 0,
        bonusToman: 0,
      })),
    });
  });

  it("an inactive employee with deductions above pay gets no warning", () => {
    const result = calculatePay(
      makeEmployee({
        active: false,
        baseWageToman: 1_000_000,
        deductions: { insurance: 900_000, other: 200_000 },
      }),
      [],
    );
    assert.equal(result.netPay, 0);
    assert.deepStrictEqual(result.warnings, []);
  });

  it("an active employee returns status payable", () => {
    const result = calculatePay(makeEmployee(), DEFAULT_CATEGORIES, undefined);
    assert.equal(result.status, "payable");
  });

  it("an evaluation for another employee throws evaluation_employee_mismatch", () => {
    assert.throws(
      () =>
        calculatePay(makeEmployee(), DEFAULT_CATEGORIES, {
          ...plainEvaluation,
          employeeId: "someone-else",
        }),
      (error: unknown) =>
        error instanceof PayrollInputError &&
        error.code === "evaluation_employee_mismatch",
    );
  });

  it("the employee mismatch check runs before the inactive short-circuit", () => {
    assert.throws(
      () =>
        calculatePay(makeEmployee({ active: false }), DEFAULT_CATEGORIES, {
          ...plainEvaluation,
          employeeId: "someone-else",
        }),
      (error: unknown) =>
        error instanceof PayrollInputError &&
        error.code === "evaluation_employee_mismatch",
    );
  });

  it("an evaluation for another period throws evaluation_period_mismatch when period is given", () => {
    assert.throws(
      () =>
        calculatePay(
          makeEmployee(),
          DEFAULT_CATEGORIES,
          plainEvaluation,
          "2026-12",
        ),
      (error: unknown) =>
        error instanceof PayrollInputError &&
        error.code === "evaluation_period_mismatch",
    );
  });

  it("a matching period does not throw", () => {
    const result = calculatePay(
      makeEmployee(),
      DEFAULT_CATEGORIES,
      plainEvaluation,
      "2026-11",
    );
    assert.equal(result.netPay, 17_500_000);
  });

  it("no period argument skips the period check", () => {
    const result = calculatePay(makeEmployee(), DEFAULT_CATEGORIES, {
      ...plainEvaluation,
      period: "2020-01",
    });
    assert.equal(result.netPay, 17_500_000);
  });
});

describe("calculatePay: input immutability", () => {
  it("does not mutate employee, categories or evaluation", () => {
    const employee = makeEmployee();
    const categories = structuredClone(DEFAULT_CATEGORIES);
    const evaluation = structuredClone(plainEvaluation);
    const before = structuredClone({ employee, categories, evaluation });

    const first = calculatePay(employee, categories, evaluation);
    assert.deepStrictEqual({ employee, categories, evaluation }, before);

    const second = calculatePay(employee, categories, evaluation);
    assert.deepStrictEqual(second, first);
    assert.deepStrictEqual({ employee, categories, evaluation }, before);
  });
});

describe("normalizeScore", () => {
  const cases: Array<[number, KpiScore]> = [
    [0, 0],
    [0.49, 0],
    [0.5, 0.5],
    [0.51, 0],
    [0.99, 0],
    [1, 1],
    [1.01, 0],
    [-1, 0],
    [2, 0],
    [Number.NaN, 0],
  ];
  for (const [input, expected] of cases) {
    it(`normalizeScore(${input}) is ${expected}`, () => {
      assert.equal(normalizeScore(input), expected);
    });
  }
});
