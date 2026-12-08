import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { OpsApiError } from "@falak/core";
import {
  cashToPayMinorUnits,
  extractFractionalItems,
  jalaliPeriodOptions,
  payslipErrorMessageKey,
} from "./payslip-helpers";

describe("payslip-helpers", () => {
  it("computes cashToPayMinorUnits with BigInt integer subtraction", () => {
    assert.equal(cashToPayMinorUnits("120000000", "20000000"), "100000000");
    assert.equal(cashToPayMinorUnits("50000000", "50000000"), "0");
    assert.equal(cashToPayMinorUnits("50000000", "80000000"), "0");
    // Large integer strings beyond Number.MAX_SAFE_INTEGER stay exact.
    assert.equal(
      cashToPayMinorUnits("90071992547409930", "10"),
      "90071992547409920",
    );
  });

  it("generates 24 Jalali period options wrapping across years", () => {
    const options = jalaliPeriodOptions("1405-03", 24);
    assert.equal(options.length, 24);
    assert.equal(options[0]?.value, "1405-03");
    assert.equal(options[2]?.value, "1405-01");
    assert.equal(options[3]?.value, "1404-12");
    assert.equal(options[23]?.value, "1403-04");
  });

  it("extracts fractional_toman items and maps payslip refusal codes", () => {
    const err = new OpsApiError(
      "fractional toman",
      422,
      undefined,
      "fractional_toman",
      {
        items: [
          {
            employee_id: "emp-1",
            employee_name: "سارا محمدی",
            field: "base_pay",
            amount: "12345",
          },
        ],
      },
    );
    assert.equal(payslipErrorMessageKey(err), "payslipsRefusedFractional");
    assert.deepEqual(extractFractionalItems(err), [
      {
        employeeId: "emp-1",
        employeeName: "سارا محمدی",
        field: "base_pay",
        amount: "12345",
      },
    ]);
    assert.equal(
      payslipErrorMessageKey(
        new OpsApiError("conflict", 409, undefined, "version_conflict"),
      ),
      "payslipsRefusedVersion",
    );
    assert.equal(
      payslipErrorMessageKey(
        new OpsApiError("blocked", 422, undefined, "work_blocked"),
      ),
      "payslipsRefusedWorkBlocked",
    );
  });
});
