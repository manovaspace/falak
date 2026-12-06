import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { Employee } from "@falak/people";
import {
  employeeProfileDefaults,
  employeeProfileSchema,
  toEmployeeRecord,
} from "./employee-form";

const SAMPLE_EMPLOYEE: Employee = {
  id: "emp-1",
  name: "Ali",
  nameFa: "علی",
  position: "Cook",
  positionFa: "آشپز",
  level: 2,
  active: true,
  baseWageToman: 10_000_000,
  subject: "sub-1",
  allowances: {
    food: 100,
    housing: 200,
    seniority: 0,
    overtime: 0,
    night: 0,
    holiday: 0,
    child: 0,
    marriage: 0,
  },
  deductions: {
    insurance: 500,
    other: 0,
  },
};

describe("employeeProfileSchema", () => {
  it("requires a non-blank name", () => {
    const defaults = employeeProfileDefaults(SAMPLE_EMPLOYEE);
    assert.equal(
      employeeProfileSchema.safeParse({ ...defaults, name: "   " }).success,
      false,
    );
    assert.equal(employeeProfileSchema.safeParse(defaults).success, true);
  });
});

describe("employeeProfileDefaults and toEmployeeRecord", () => {
  it("round-trips employee fields and clears subject when unset", () => {
    const defaults = employeeProfileDefaults(SAMPLE_EMPLOYEE);
    const updated = toEmployeeRecord(SAMPLE_EMPLOYEE, {
      ...defaults,
      subject: undefined,
      baseWageToman: 12_000_000,
    });
    assert.equal(updated.id, "emp-1");
    assert.equal(updated.active, true);
    assert.equal(updated.baseWageToman, 12_000_000);
    assert.equal("subject" in updated, false);
  });
});
