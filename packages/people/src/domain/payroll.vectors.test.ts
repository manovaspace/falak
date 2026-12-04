import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { describe, it } from "node:test";
import { calculatePay, PayrollInputError } from "./payroll";
import type {
  Employee,
  EmployeeEvaluation,
  KpiCategory,
  PayCalculation,
} from "./types";

// The vectors are shared with the Go port (apps/api/internal/modules/people).
// Both must produce every expected value; change the JSON only with the Go test.
interface VectorCase {
  name: string;
  employee: Employee;
  categories?: KpiCategory[];
  evaluation?: EmployeeEvaluation;
  period?: string;
  expected?: PayCalculation;
  expectedError?: string;
}

interface VectorFile {
  cases: VectorCase[];
  demo: {
    period: string;
    document: {
      employees: Employee[];
      categories: KpiCategory[];
      evaluations: EmployeeEvaluation[];
    };
    expectedByEmployee: Record<string, PayCalculation>;
  };
}

const vectors = JSON.parse(
  readFileSync(
    new URL("../../test-vectors/payroll.json", import.meta.url),
    "utf8",
  ),
) as VectorFile;

describe("calculatePay shared vectors", () => {
  for (const vector of vectors.cases) {
    it(vector.name, () => {
      if (vector.expectedError) {
        assert.throws(
          () =>
            calculatePay(
              vector.employee,
              vector.categories ?? [],
              vector.evaluation,
              vector.period,
            ),
          (error: unknown) =>
            error instanceof PayrollInputError &&
            error.code === vector.expectedError,
        );
        return;
      }
      assert.deepStrictEqual(
        calculatePay(
          vector.employee,
          vector.categories ?? [],
          vector.evaluation,
          vector.period,
        ),
        vector.expected,
      );
    });
  }

  it("demo document pays each employee as expectedByEmployee says", () => {
    const { demo } = vectors;
    for (const employee of demo.document.employees) {
      const evaluation = demo.document.evaluations.find(
        (entry) =>
          entry.employeeId === employee.id && entry.period === demo.period,
      );
      assert.deepStrictEqual(
        calculatePay(
          employee,
          demo.document.categories,
          evaluation,
          demo.period,
        ),
        demo.expectedByEmployee[employee.id],
        employee.id,
      );
    }
  });
});
