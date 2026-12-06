import type { Employee } from "@falak/people";
import { z } from "zod";
import type { MessageKey } from "../../../lib/i18n";

/** Stored values for the employee profile form. */
export type EmployeeProfileFields = {
  name: string;
  subject?: string;
  nameFa: string;
  position: string;
  positionFa: string;
  level: number;
  baseWageToman: number;
  allowances: Employee["allowances"];
  deductions: Employee["deductions"];
};

const allowancesSchema = z.object({
  food: z.number(),
  housing: z.number(),
  seniority: z.number(),
  overtime: z.number(),
  night: z.number(),
  holiday: z.number(),
  child: z.number(),
  marriage: z.number(),
});

const deductionsSchema = z.object({
  insurance: z.number(),
  other: z.number(),
});

/** Validation schema for the employee profile form. Name is required. */
export const employeeProfileSchema = z
  .object({
    name: z.string(),
    subject: z.string().optional(),
    nameFa: z.string(),
    position: z.string(),
    positionFa: z.string(),
    level: z.number(),
    baseWageToman: z.number(),
    allowances: allowancesSchema,
    deductions: deductionsSchema,
  })
  .superRefine((values, ctx) => {
    if (!values.name.trim()) {
      ctx.addIssue({
        code: "custom",
        path: ["name"],
        message: "peopleName" satisfies MessageKey,
      });
    }
  });

/** Starting form values from a stored `Employee`. */
export function employeeProfileDefaults(
  employee: Employee,
): EmployeeProfileFields {
  return {
    name: employee.name,
    ...(employee.subject ? { subject: employee.subject } : {}),
    nameFa: employee.nameFa,
    position: employee.position,
    positionFa: employee.positionFa,
    level: employee.level,
    baseWageToman: employee.baseWageToman,
    allowances: { ...employee.allowances },
    deductions: { ...employee.deductions },
  };
}

/** Merges edited form fields back onto the stored `Employee`. */
export function toEmployeeRecord(
  base: Employee,
  fields: EmployeeProfileFields,
): Employee {
  const { subject: _previous, ...rest } = base;
  return {
    ...rest,
    ...(fields.subject ? { subject: fields.subject } : {}),
    name: fields.name,
    nameFa: fields.nameFa,
    position: fields.position,
    positionFa: fields.positionFa,
    level: fields.level,
    baseWageToman: fields.baseWageToman,
    allowances: { ...fields.allowances },
    deductions: { ...fields.deductions },
  };
}
